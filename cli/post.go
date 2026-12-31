package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type Post struct {
	ID         string
	Title      string
	Authors    []string
	Date       string
	Format     string
	Summary    string
	Tags       []string
	Draft      bool
	URL        string `yaml:"url,omitempty"`
	Embed      string `yaml:"embed,omitempty"`
	Cover      string `yaml:"cover,omitempty"`
	PDF        string `yaml:"pdf,omitempty"`
	Source     string `yaml:"source,omitempty"`
	Updated    string `yaml:"updated,omitempty"`
	body, path string
}

var directive = regexp.MustCompile(`^::(lean|quarto)\[([a-z0-9-]+)\]$`)
var asset = regexp.MustCompile(`\]\(<?((?:\./)?assets/[^)> "]+)`)

func load(id string) Post {
	var p Post
	dir := "entries/" + id + "/"
	md := dir + "index.md"
	y := dir + "entry.yml"
	require(exists(md) != exists(y), "%s 需要唯一入口", dir)
	if exists(md) {
		s := strings.ReplaceAll(string(read(md)), "\r\n", "\n")
		a, b, ok := strings.Cut(strings.TrimPrefix(s, "---\n"), "\n---\n")
		require(ok && strings.HasPrefix(s, "---\n"), "%s 缺少 YAML 头", md)
		must(yaml.Unmarshal([]byte(a), &p))
		p.path = md
		p.body = b
		require(p.Format == "markdown", "format 应为 markdown")
	} else {
		must(yaml.Unmarshal(read(y), &p))
		p.path = y
		require(p.Format == "quarto" || p.Format == "verso" || p.Format == "external", "无效格式")
	}
	require(p.ID == id, "ID 与目录名不一致 %s", id)
	return p
}
func (p Post) modules() map[string]string {
	out := map[string]string{}
	fence := ""
	lines := strings.Split(p.body, "\n")
	for i, line := range lines {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "~~~") || strings.HasPrefix(s, "\x60\x60\x60") {
			if fence == "" {
				fence = s[:3]
			} else if s[:3] == fence {
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		if m := directive.FindStringSubmatch(s); m != nil {
			require((i == 0 || strings.TrimSpace(lines[i-1]) == "") &&
				(i+1 == len(lines) || strings.TrimSpace(lines[i+1]) == ""),
				"模块标记应独占段落，前后留空行 %s", s)
			n := idOK(m[2])
			require(out[n] == "" || out[n] == m[1], "模块重名 %s", n)
			out[n] = m[1]
		} else {
			require(!strings.HasPrefix(s, "::lean[") && !strings.HasPrefix(s, "::quarto["), "模块标记错误 %s", s)
		}
	}
	return out
}
func (p Post) validate(release bool) {
	require(!release || !p.Draft, "%s 仍是草稿，请设置 draft: false", p.ID)
	require(strings.TrimSpace(p.Title) != "" && len(p.Authors) > 0, "缺少标题或作者")
	require(p.Draft || strings.TrimSpace(p.Summary) != "", "请填写摘要 %s", p.ID)
	_, e := time.Parse("2006-01-02", p.Date)
	must(e)
	if p.Updated != "" {
		_, e = time.Parse("2006-01-02", p.Updated)
		must(e)
	}
	var people map[string]any
	must(yaml.Unmarshal(read("authors.yml"), &people))
	for _, a := range p.Authors {
		require(people[idOK(a)] != nil, "未知或重复作者 %s", a)
		delete(people, a)
	}
	for _, u := range []string{p.URL, p.Embed, p.Source} {
		if u != "" {
			v, e := url.Parse(u)
			must(e)
			require(v.Host != "" && (v.Scheme == "https" || v.Scheme == "http"), "地址无效 %s", u)
		}
	}
	require(p.Format == "markdown" || p.URL != "", "请配置 url")
	dir := "entries/" + p.ID + "/"
	check := func(s string) {
		if s == "" || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
			return
		}
		s, e := url.PathUnescape(strings.TrimPrefix(s, "./"))
		must(e)
		require(strings.HasPrefix(s, "assets/") && !strings.Contains(s, "..") && !strings.Contains(s, "\\") && exists(dir+s), "附件缺失或路径错误 %s", s)
	}
	check(p.Cover)
	check(p.PDF)
	for _, m := range asset.FindAllStringSubmatch(p.body, -1) {
		check(m[1])
	}
	for n, k := range p.modules() {
		ds, e := files.ReadDir("templates/" + k)
		must(e)
		for _, d := range ds {
			require(exists(dir+"modules/"+n+"/"+d.Name()), "缺少模块文件 %s/%s", n, d.Name())
		}
	}
}
func (p Post) build() {
	for n, k := range p.modules() {
		fmt.Println("构建", p.ID, k, n)
		buildOne(p.ID, n, k)
	}
}
func buildOne(id, n, k string) {
	dir := "entries/" + id + "/modules/" + n
	tmp, e := os.MkdirTemp("", "kanxe-*")
	must(e)
	defer os.RemoveAll(tmp)
	for _, f := range paths(dir) {
		must(os.MkdirAll(filepath.Dir(filepath.Join(tmp, f)), 0755))
		must(os.WriteFile(filepath.Join(tmp, f), read(dir+"/"+f), 0644))
	}
	run := func(a ...string) {
		c := exec.Command(a[0], a[1:]...)
		c.Dir = tmp
		for _, env := range os.Environ() {
			key, _, _ := strings.Cut(env, "=")
			key = strings.ToUpper(key)
			// Lean bundles Clang. Windows MinGW headers can shadow its stdatomic.h.
			if runtime.GOOS == "windows" && k == "lean" &&
				(key == "CPATH" || key == "C_INCLUDE_PATH" || key == "CPLUS_INCLUDE_PATH") {
				continue
			}
			if key != "GH_TOKEN" && key != "GITHUB_TOKEN" && key != "KANXE_DISPATCH_TOKEN" {
				c.Env = append(c.Env, env)
			}
		}
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		must(c.Run())
	}
	output := tmp
	if k == "lean" {
		if runtime.GOOS == "windows" {
			// Materialize the pinned packages before compiling Verso's embedded assets.
			run("lake", "env", "lean", "--version")
			normalizeVersoPaths(tmp)
		}
		run("lake", "build", "+Proof:olean")
		run("lake", "env", "lean", "--run", "Main.lean", "--output", "build")
		output = filepath.Join(tmp, "build/html-single")
	} else {
		run("quarto", "render", "index.qmd", "--to", "html")
	}
	dst := ".kanxe/build/" + id + "/" + n + "/"
	if exists(dst) {
		must(root.RemoveAll(filepath.Clean(dst)))
	}
	must(filepath.WalkDir(output, func(f string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if f == output {
			return nil
		}
		require(d.Type()&os.ModeSymlink == 0, "禁止符号链接")
		rel, e := filepath.Rel(output, f)
		must(e)
		if k == "quarto" && rel != "index.html" && !regexp.MustCompile(`(?i)\.(png|jpg|webp|svg|js|css|csv|json)$`).MatchString(rel) && strings.Split(filepath.ToSlash(rel), "/")[0] != "index_files" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			b, e := os.ReadFile(f)
			must(e)
			write(dst+filepath.ToSlash(rel), b)
		}
		return nil
	}))
	head := "<link rel=\"stylesheet\" href=\"embed.css\"><script src=\"embed.js\"></script>"
	page := string(read(dst + "index.html"))
	if k == "lean" {
		head += "<style>" + string(embedded("support/mobile.css")) + "</style>"
		page = strings.ReplaceAll(page, "https://cdn.jsdelivr.net/npm/marked@11.1.1/marked.min.js", "marked.min.js")
		for _, f := range []string{"marked.min.js", "marked-LICENSE.md"} {
			write(dst+f, embedded("support/vendor/"+f))
		}
	}
	for _, f := range []string{"embed.css", "embed.js"} {
		write(dst+f, embedded("support/"+f))
	}
	write(dst+"index.html", []byte(strings.Replace(page, "</head>", head+"</head>", 1)))
}

// Verso v4.22.0 strips slash-separated prefixes from search and KaTeX assets.
// Normalize only the disposable Lake checkout, never the author's project.
func normalizeVersoPaths(tmp string) {
	d, err := os.OpenRoot(tmp)
	must(err)
	defer d.Close()
	manifest, err := d.ReadFile("lake-manifest.json")
	if os.IsNotExist(err) {
		return
	}
	must(err)
	if !strings.Contains(string(manifest), "5558ade33633c39dc3cadb5d056704ca2f3e0985") {
		return
	}
	const path = ".lake/packages/verso/src/verso-util/VersoUtil/BinFiles.lean"
	src, err := d.ReadFile(path)
	must(err)
	const before = "(.strVal path.toString)"
	const after = "(.strVal (path.toString.replace \"\\\\\" \"/\"))"
	fixed := strings.Replace(string(src), before, after, 1)
	require(strings.Contains(fixed, after), "无法修复 Verso 4.22.0 的 Windows 资源路径")
	must(d.WriteFile(path, []byte(fixed), 0644))
}

func paths(dir string) []string {
	var list []string
	must(filepath.WalkDir(dir, func(f string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if f == dir {
			return nil
		}
		require(d.Type()&os.ModeSymlink == 0, "不支持符号链接 %s", f)
		if strings.HasPrefix(d.Name(), ".") || d.Name() == "build" || d.Name() == "index_files" || d.Name() == "node_modules" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			r, e := filepath.Rel(dir, f)
			must(e)
			list = append(list, filepath.ToSlash(r))
		}
		return nil
	}))
	return list
}
