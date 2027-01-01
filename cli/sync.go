package main

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

type index map[string]string
type revision struct {
	SHA  string
	Tree struct{ SHA string }
}
type snapshot struct {
	Repo  string
	Files index
}

func hash(b []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(b))
	h.Write(b)
	return fmt.Sprintf("%x", h.Sum(nil))
}
func state() index {
	if !exists(".kanxe/state.json") {
		return index{}
	}
	var s snapshot
	must(json.Unmarshal(read(".kanxe/state.json"), &s))
	require(s.Repo == cfg.Repo, "仓库已更改，请新建工作区")
	return s.Files
}
func save(files index) {
	b, e := json.Marshal(snapshot{cfg.Repo, files})
	must(e)
	write(".kanxe/state.tmp", b)
	must(root.Rename(".kanxe/state.tmp", ".kanxe/state.json"))
}
func remote() (revision, index) {
	require(repository.MatchString(cfg.Repo), "请在 .kanxe.toml 中配置 Repo")
	var r revision
	call("GET", "/git/ref/heads/main", nil, &struct{ Object *revision }{&r})
	call("GET", "/git/commits/"+r.SHA, nil, &r)
	var tree struct {
		Tree      []struct{ Type, Path, SHA, Mode string }
		Truncated bool
	}
	call("GET", "/git/trees/"+r.Tree.SHA+"?recursive=1", nil, &tree)
	require(!tree.Truncated, "远端目录过大，停止同步")
	files := index{}
	for _, f := range tree.Tree {
		if f.Type != "blob" || !(f.Path == "authors.yml" || strings.HasPrefix(f.Path, "entries/")) {
			continue
		}
		parts := strings.Split(f.Path, "/")
		if len(parts) > 1 && (len(parts) < 3 || !slug.MatchString(parts[1])) {
			continue
		}
		for _, part := range parts {
			require(!strings.HasPrefix(part, ".") && !strings.ContainsAny(part, "\\:"), "拒绝路径 %s", f.Path)
		}
		require(f.Mode != "120000", "不支持远端符号链接")
		files[f.Path] = f.SHA
	}
	require(files["authors.yml"] != "", "远端缺少 authors.yml")
	return r, files
}
func localHash(f string) string {
	if !exists(f) {
		return ""
	}
	return hash(read(f))
}
func union(a, b index) index {
	u := index{}
	for k := range a {
		u[k] = ""
	}
	for k := range b {
		u[k] = ""
	}
	return u
}
func syncWork(status bool) {
	old := state()
	next := old
	if cfg.Repo != "" {
		_, next = remote()
	} else {
		require(status, "离线工作区，请配置 Repo")
	}
	all := union(old, next)
	all["authors.yml"] = ""
	for _, id := range ids("") {
		dir := "entries/" + id + "/"
		for _, f := range paths(dir) {
			all[dir+f] = ""
		}
	}
	changes := index{}
	conflict := false
	for f := range all {
		l := localHash(f)
		o, n := old[f], next[f]
		if n == o {
			if l != n {
				fmt.Println("本地", f)
			}
			continue
		}
		if l == n {
			continue
		}
		if l != o {
			fmt.Println("冲突", f)
			conflict = true
			continue
		}
		fmt.Println("远端", f)
		changes[f] = n
	}
	if status {
		return
	}
	require(!conflict, "检测到冲突，已停止同步，未改动文件。请备份本地修改并在新工作区合并")
	for f, sha := range changes {
		if sha == "" {
			continue
		}
		var b struct{ Content string }
		call("GET", "/git/blobs/"+sha, nil, &b)
		data, e := base64.StdEncoding.DecodeString(b.Content)
		must(e)
		require(hash(data) == sha, "内容校验失败")
		write(".kanxe/incoming/"+f, data)
	}
	for f, sha := range changes {
		require(localHash(f) == old[f], "同步期间文件发生变化 %s", f)
		if old[f] != "" {
			write(fmt.Sprintf(".kanxe/backups/%d/%s", time.Now().UnixNano(), f), read(f))
		}
		if sha == "" {
			must(root.Remove(f))
		} else {
			write(f, read(".kanxe/incoming/"+f))
			must(root.Remove(".kanxe/incoming/" + f))
		}
	}
	for _, id := range ids("") {
		dir := "entries/" + id
		if !exists(dir+"/index.md") && !exists(dir+"/entry.yml") &&
			(old[dir+"/index.md"] != "" || old[dir+"/entry.yml"] != "") {
			pruneEmpty(dir)
		}
	}
	save(next)
	fmt.Println("同步完成", len(changes))
}

var sleep = time.Sleep

func waitRun(workflow, sha string) {
	for i := 0; i < 180; i++ {
		var res struct {
			Runs []struct {
				Status, Conclusion string
				URL                string `json:"html_url"`
			} `json:"workflow_runs"`
		}
		call("GET", "/actions/workflows/"+workflow+".yml/runs?head_sha="+sha, nil, &res)
		if len(res.Runs) > 0 {
			r := res.Runs[0]
			if r.Status == "completed" {
				require(r.Conclusion == "success", "检查失败 %s", r.URL)
				return
			}
		}
		sleep(10 * time.Second)
	}
	panic("等待 " + workflow + " 超时，请检查 Actions")
}

var allowed = regexp.MustCompile(`^(index\.md|entry\.yml|assets/[^\\]+\.(png|webp|jpe?g|gif|avif|pdf|json|csv|tsv|svg)|modules/[a-z0-9-]+/(index\.qmd|Proof\.lean|Main\.lean|lakefile\.toml|lean-toolchain|lake-manifest\.json|[a-zA-Z0-9_-]+\.(csv|png|json|svg|webp|jpg|css|js)))$`)

func publish(id string) {
	p := load(id)
	p.validate(true)
	r, tree := remote()
	old := state()
	require(tree["authors.yml"] == localHash("authors.yml"), "请先同步作者资料")
	dir := "entries/" + id + "/"
	all := union(old, tree)
	var changes []obj
	for _, f := range paths(dir) {
		require(allowed.MatchString(f), "未授权上传的文件类型，请移出文章目录 %s", f)
		all[dir+f] = ""
	}
	pending := index{}
	for f := range all {
		if !strings.HasPrefix(f, dir) {
			continue
		}
		l := localHash(f)
		require(tree[f] == old[f] || l == tree[f], "远程文章已变化，请先 sync %s", f)
		if l == tree[f] {
			continue
		}
		require(l != "", "检测到远端文件会被删除，请在 GitHub 单独审查删除 %s", f)
		require(allowed.MatchString(strings.TrimPrefix(f, dir)), "无法上传 %s", f)
		pending[f] = l
	}
	for f, l := range pending {
		data := read(f)
		require(hash(data) == l, "文件已更改")
		var b revision
		call("POST", "/git/blobs", obj{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(data)}, &b)
		require(b.SHA == l, "GitHub 上传校验失败")
		changes = append(changes, obj{"path": f, "mode": "100644", "type": "blob", "sha": l})
		fmt.Println("上传", f)
	}
	require(len(changes) > 0, "没有待发布的更改")
	var t, c struct{ SHA string }
	call("POST", "/git/trees", obj{"base_tree": r.Tree.SHA, "tree": changes}, &t)
	call("POST", "/git/commits", obj{"message": "更新文章 " + p.Title, "tree": t.SHA, "parents": []string{r.SHA}}, &c)
	branch := fmt.Sprintf("kanxe/%s-%d", id, time.Now().UnixNano())
	call("POST", "/git/refs", obj{"ref": "refs/heads/" + branch, "sha": c.SHA}, nil)
	var pr struct {
		Number int
		URL    string `json:"html_url"`
	}
	call("POST", "/pulls", obj{"title": p.Title, "base": "main", "head": branch}, &pr)
	fmt.Println("PR", pr.URL)
	if opt["review"] != "" {
		return
	}
	waitRun("check", c.SHA)
	head, _ := remote()
	require(head.SHA == r.SHA, "主分支已更新，请在 PR 中重新检查")
	var merged struct {
		Merged       bool
		SHA, Message string
	}
	call("PUT", fmt.Sprintf("/pulls/%d/merge", pr.Number), obj{"sha": c.SHA, "merge_method": "squash"}, &merged)
	require(merged.Merged, "合并未完成 %s", merged.Message)
	fmt.Println("已合并", merged.SHA)
	for _, ch := range changes {
		old[ch["path"].(string)] = ch["sha"].(string)
	}
	save(old)
	waitRun("assets", merged.SHA)
	fmt.Println("附件工作流成功", merged.SHA)
	if cfg.Site != "" {
		owner := strings.Split(cfg.Site, "/")[0]
		url := "https://" + owner + ".github.io/kanxe-release.json"
		for i := 0; i < 60; i++ {
			b, s := request("GET", url+"?revision="+merged.SHA, nil, false)
			if s == 200 && strings.TrimSpace(string(b)) == quote(merged.SHA) {
				fmt.Println("已部署", strings.TrimSuffix(url, "kanxe-release.json")+"posts/"+id+"/")
				return
			}
			if i == 0 && s == 404 {
				fmt.Fprintln(os.Stderr, "等待主站，请确认已配置 KANXE_DISPATCH_TOKEN")
			}
			sleep(10 * time.Second)
		}
		panic("已合并，主站尚未确认，请检查 Pages 或手动发布 " + merged.SHA)
	}
}

func pruneEmpty(dir string) {
	entries, e := os.ReadDir(dir)
	must(e)
	for _, d := range entries {
		if d.IsDir() {
			pruneEmpty(dir + "/" + d.Name())
		}
	}
	entries, e = os.ReadDir(dir)
	must(e)
	if len(entries) == 0 {
		must(root.Remove(dir))
	}
}
