package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) {
	t.Chdir(t.TempDir())
	openRoot()
	t.Cleanup(func() { root.Close() })
	cfg.Author = "day"
	cfg.Repo = "demo/content"
	cfg.Site = ""
	t.Setenv("GH_TOKEN", "mock")
	opt = map[string]string{}
	write("authors.yml", []byte("day:\n  name: Day\nlin:\n  name: Lin\n"))
}
func reject(t *testing.T, msg string, f func()) {
	t.Helper()
	defer func() {
		e := recover()
		if e == nil || !strings.Contains(fmt.Sprint(e), msg) {
			t.Fatalf("expected %s, got %v", msg, e)
		}
	}()
	f()
}
func TestTemplates(t *testing.T) {
	fixture(t)
	for _, name := range []string{"markdown", "mixed", "math", "external", "lean", "quarto"} {
		opt = map[string]string{"template": name, "authors": "day,lin", "url": "https://example.org/"}
		newPost(name)
		p := load(name)
		p.validate(false)
		if !p.Draft || len(p.Authors) != 2 {
			t.Fatal(p)
		}
		if name == "mixed" && len(p.modules()) != 2 {
			t.Fatal("missing modules")
		}
		reject(t, "草稿", func() { p.validate(true) })
		reject(t, "已存在", func() { newPost(name) })
	}
	reject(t, "无效 ID", func() { newPost("../outside") })
	p := load("math")
	p.Cover = "./assets/missing.png"
	reject(t, "缺失", func() { p.validate(false) })
	p.Cover = ""
	p.Authors = []string{"day", "day"}
	reject(t, "重复作者", func() { p.validate(false) })
}
func TestGitHub(t *testing.T) {
	for _, mode := range []string{"ok", "review", "failed", "conflict", "moved", "stale-site"} {
		t.Run(mode, func(t *testing.T) {
			fixture(t)
			newPost("sample")
			newPost("private")
			path := "entries/sample/index.md"
			doc := strings.Replace(strings.Replace(string(read(path)), "draft: true", "draft: false", 1), "summary: \"\"", "summary: demo", 1)
			write(path, []byte(doc))
			merged, pr, heads := 0, 0, 0
			authors := read("authors.yml")
			old := index{"authors.yml": hash(authors)}
			save(old)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer mock" {
					t.Error("auth")
				}
				uri := strings.TrimPrefix(r.URL.Path, "/repos/demo/content")
				var data obj
				if r.Body != nil {
					_ = json.NewDecoder(r.Body).Decode(&data)
				}
				reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
				switch uri {
				case "/git/ref/heads/main":
					heads++
					head := "base"
					if mode == "moved" && heads > 1 {
						head = "next"
					}
					reply(obj{"object": obj{"sha": head}})
				case "/git/commits/base", "/git/commits/next":
					reply(obj{"tree": obj{"sha": "tree"}})
				case "/git/trees/tree":
					files := []obj{{"type": "blob", "path": "authors.yml", "sha": hash(authors)}}
					if mode == "conflict" {
						files = append(files, obj{"type": "blob", "path": path, "sha": "other"})
					}
					reply(obj{"tree": files})
				case "/git/blobs":
					b, e := base64.StdEncoding.DecodeString(data["content"].(string))
					if e != nil || string(b) != doc {
						t.Error("unexpected upload")
					}
					reply(obj{"sha": hash(b)})
				case "/git/trees":
					changes := data["tree"].([]any)
					if len(changes) != 1 || changes[0].(obj)["path"] != path {
						t.Error("scope")
					}
					reply(obj{"sha": "updated", "tree": changes})
				case "/git/commits", "/git/refs":
					reply(obj{"sha": "commit"})
				case "/pulls":
					pr++
					reply(obj{"number": 42})
				case "/actions/workflows/check.yml/runs", "/actions/workflows/assets.yml/runs":
					result := "success"
					if mode == "failed" {
						result = "failure"
					}
					reply(obj{"workflow_runs": []obj{{"status": "completed", "conclusion": result}}})
				case "/pulls/42/merge":
					if data["sha"] != "commit" {
						t.Error("head")
					}
					merged++
					reply(obj{"merged": true, "sha": "merged"})
				default:
					t.Error(uri)
					http.Error(w, "unknown", 404)
				}
			}))
			defer server.Close()
			api = server.URL
			cfg.Site = "demo/demo.github.io"
			oldClient := client
			defer func() { client = oldClient }()
			polls := 0
			client = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host == server.Listener.Addr().String() {
					return http.DefaultTransport.RoundTrip(r)
				}
				if r.URL.String() != "https://demo.github.io/kanxe-release.json?revision=merged" ||
					r.Header.Get("Authorization") != "" || merged != 1 {
					t.Fatal("unexpected Pages request")
				}
				polls++
				body := `"merged"`
				if polls == 1 || mode == "stale-site" {
					body = `"previous"`
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			sleep = func(time.Duration) {
				if polls == 0 {
					t.Fatal("unexpected retry")
				}
			}
			defer func() { api = "https://api.github.com"; sleep = time.Sleep }()
			run := func() { publish("sample") }
			switch mode {
			case "review":
				opt["review"] = "yes"
				run()
			case "conflict":
				reject(t, "冲突", func() { syncWork(false) })
				if string(read(path)) != doc {
					t.Fatal("local file changed")
				}
				reject(t, "远程", run)
			case "failed":
				reject(t, "检查失败", run)
			case "moved":
				reject(t, "主分支", run)
			case "stale-site":
				reject(t, "主站尚未确认", run)
				if polls != 60 || state()[path] != hash(read(path)) {
					t.Fatal("merged state lost or stale release accepted")
				}
			default:
				run()
				if polls != 2 || state()[path] != hash(read(path)) {
					t.Fatal("state")
				}
			}
			if (mode == "ok" || mode == "stale-site") != (merged == 1) || (mode != "conflict") != (pr == 1) {
				t.Fatalf("pr %d, merged %d", pr, merged)
			}
		})
	}
}

func TestSync(t *testing.T) {
	fixture(t)
	newPost("local")
	path := "entries/remote/index.md"
	remoteData := []byte("remote draft")
	authors := read("authors.yml")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch strings.TrimPrefix(r.URL.Path, "/repos/demo/content") {
		case "/git/ref/heads/main":
			reply(obj{"object": obj{"sha": "base"}})
		case "/git/commits/base":
			reply(obj{"tree": obj{"sha": "tree"}})
		case "/git/trees/tree":
			reply(obj{"tree": []obj{{"type": "blob", "path": "authors.yml", "sha": hash(authors)}, {"type": "blob", "path": path, "sha": hash(remoteData)}}})
		case "/git/blobs/" + hash(remoteData):
			reply(obj{"content": base64.StdEncoding.EncodeToString(remoteData)})
		default:
			t.Error(r.URL.Path)
			http.Error(w, "unexpected", 404)
		}
	}))
	defer server.Close()
	api = server.URL
	defer func() { api = "https://api.github.com" }()
	syncWork(false)
	if state()[path] != hash(remoteData) || string(read(path)) != string(remoteData) || !exists("entries/local/index.md") {
		t.Fatal("sync")
	}
	write(path, []byte("local edit"))
	syncWork(false)
	if string(read(path)) != "local edit" {
		t.Fatal("edit lost")
	}
}

func TestModuleParagraph(t *testing.T) {
	fixture(t)
	opt = map[string]string{"template": "markdown"}
	newPost("note")
	path := "entries/note/index.md"
	write(path, append(read(path), []byte("正文")...))
	add("note", "quarto", "projection")
	p := load("note")
	p.validate(false)
	if !strings.Contains(view("note"), "尚未构建") {
		t.Fatal("missing preview placeholder")
	}
	for _, body := range []string{"正文\n::lean[test]", "::lean[test]\n正文"} {
		reject(t, "独占段落", func() { Post{body: body}.modules() })
	}
}

func TestVersoWindowsPaths(t *testing.T) {
	fixture(t)
	const path = ".lake/packages/verso/src/verso-util/VersoUtil/BinFiles.lean"
	const src = "(.strVal path.toString)"
	write(path, []byte(src))
	write("lake-manifest.json", []byte("{}"))
	normalizeVersoPaths(".")
	if string(read(path)) != src {
		t.Fatal("changed an unrelated dependency")
	}
	write("lake-manifest.json", []byte(`{"packages":[{"name":"verso","rev":"5558ade33633c39dc3cadb5d056704ca2f3e0985"}]}`))
	normalizeVersoPaths(".")
	normalizeVersoPaths(".")
	if string(read(path)) != `(.strVal (path.toString.replace "\\" "/"))` {
		t.Fatal(string(read(path)))
	}
}
