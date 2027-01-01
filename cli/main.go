package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

//go:embed templates support preview
var files embed.FS
var version = "0.1.0"
var slug = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
var repository = regexp.MustCompile("^[a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+$")
var in = bufio.NewReader(os.Stdin)
var cfg struct{ Author, Repo, Site, Editor string }
var args []string
var opt = map[string]string{}
var root *os.Root

const usage = `kanxe · 写作工具
init [目录] --author day [--repo owner/content] [--site owner/owner.github.io] [--editor code]
login [--client-id GitHub-OAuth-App-ID]     login --refresh
new [id] [--template markdown|math|quarto|lean|mixed|external] [--title 标题] [--authors day,lin] [--open]
add quarto|lean 名称 [--id 文章]     list     edit [id]     check [id]
preview [id] [--build] [--no-open] [--port 4321]     render [id]
status [--public]     sync [--public]     publish [id] [--review]     update     version
在文章目录中可省略 id。发布前请写好摘要并将 draft 改为 false。`

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func require(ok bool, s string, a ...any) {
	if !ok {
		panic(fmt.Errorf(s, a...))
	}
}
func val(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
func ask(s, d string) string {
	fmt.Printf("%s [%s] ", s, d)
	t, e := in.ReadString('\n')
	if t == "" && e != nil && d == "" {
		panic("缺少 " + s)
	}
	return val(strings.TrimSpace(t), d)
}
func arg(n int) string {
	if len(args) > n {
		return args[n]
	}
	return ""
}
func idOK(s string) string { require(slug.MatchString(s), "无效 ID %q", s); return s }
func read(p string) []byte { b, e := root.ReadFile(filepath.FromSlash(p)); must(e); return b }
func write(p string, b []byte) {
	must(root.MkdirAll(filepath.Dir(p), 0755))
	must(root.WriteFile(p, b, 0644))
}
func exists(p string) bool {
	_, e := root.Stat(p)
	if errors.Is(e, fs.ErrNotExist) {
		return false
	}
	must(e)
	return true
}
func encoded(v any) []byte     { b, e := yaml.Marshal(v); must(e); return b }
func quote(v string) string    { b, e := json.Marshal(v); must(e); return string(b) }
func embedded(p string) []byte { b, e := files.ReadFile(p); must(e); return b }
func main() {
	defer func() {
		if e := recover(); e != nil {
			fmt.Fprintln(os.Stderr, "kanxe:", e)
			os.Exit(1)
		}
	}()
	a := os.Args[1:]
	if len(a) == 0 {
		fmt.Println(usage)
		return
	}
	cmd := a[0]
	for i := 1; i < len(a); i++ {
		v := a[i]
		if !strings.HasPrefix(v, "--") {
			args = append(args, v)
			continue
		}
		k := v[2:]
		switch k {
		case "public", "refresh", "open", "no-open", "review", "published", "build":
			opt[k] = "yes"
		case "author", "authors", "repo", "site", "editor", "template", "id", "title", "client-id", "port", "url":
			i++
			require(i < len(a) && !strings.HasPrefix(a[i], "--"), "缺少参数 %s", v)
			opt[k] = a[i]
		default:
			panic("未知选项 " + v)
		}
	}
	require(opt["public"] == "" || cmd == "sync" || cmd == "status", "--public 仅用于 sync 或 status")
	require(opt["refresh"] == "" || cmd == "login", "--refresh 仅用于 login")
	switch cmd {
	case "version", "--version":
		fmt.Println(version)
		return
	case "help", "--help", "-h":
		fmt.Println(usage)
		return
	case "login":
		if opt["refresh"] != "" {
			require(os.Getenv("GH_TOKEN") == "", "请先取消当前终端的 GH_TOKEN 覆盖")
			renew(loadSession())
			fmt.Println("GitHub 授权续期成功")
			return
		}
		login()
		return
	case "init":
		dir := val(arg(0), ".")
		must(os.MkdirAll(dir, 0755))
		must(os.Chdir(dir))
		openRoot()
		require(!exists(".kanxe.toml") && !exists("authors.yml") && !exists("entries"), "请选择空工作区")
		cfg.Author = opt["author"]
		if cfg.Author == "" {
			cfg.Author = ask("作者 ID", "")
			if opt["repo"] == "" {
				if repo := ask("GitHub 仓库 owner/content，离线按回车", "-"); repo != "-" {
					opt["repo"] = repo
				}
			}
			if opt["editor"] == "" {
				opt["editor"] = ask("编辑器命令", "code")
			}
		}
		idOK(cfg.Author)
		cfg.Repo = opt["repo"]
		cfg.Editor = opt["editor"]
		cfg.Site = opt["site"]
		if cfg.Repo != "" {
			require(repository.MatchString(cfg.Repo), "仓库应为 owner/content")
			owner := strings.Split(cfg.Repo, "/")[0]
			cfg.Site = val(cfg.Site, owner+"/"+owner+".github.io")
		}
		b, e := toml.Marshal(cfg)
		must(e)
		write(".kanxe.toml", b)
		must(root.MkdirAll("entries", 0755))
		if cfg.Repo != "" {
			syncWork(false)
		} else {
			write("authors.yml", []byte(cfg.Author+":\n  name: "+quote(cfg.Author)+"\n"))
		}
		fmt.Println("工作区已创建", dir)
		return
	}
	cwd, e := os.Getwd()
	must(e)
	for {
		if _, e := os.Stat(".kanxe.toml"); e == nil {
			break
		}
		p, e := os.Getwd()
		must(e)
		require(filepath.Dir(p) != p, "请先运行 kanxe init 或进入工作区")
		must(os.Chdir(".."))
	}
	openRoot()
	must(toml.Unmarshal(read(".kanxe.toml"), &cfg))
	base, e := os.Getwd()
	must(e)
	rel, e := filepath.Rel(base, cwd)
	must(e)
	parts := strings.Split(filepath.ToSlash(rel), "/")
	id := arg(0)
	if cmd == "add" {
		id = opt["id"]
	}
	if id == "" && len(parts) > 1 && parts[0] == "entries" {
		id = parts[1]
	}
	if id != "" {
		idOK(id)
	}
	switch cmd {
	case "new":
		newPost(id)
	case "add":
		add(idOK(id), arg(0), arg(1))
	case "list", "check", "render":
		for _, n := range ids(id) {
			p := load(n)
			if p.Draft && opt["published"] != "" {
				continue
			}
			if cmd != "list" {
				p.validate(false)
			}
			fmt.Println(n, p.Title, map[bool]string{true: "草稿", false: "已就绪"}[p.Draft])
			if cmd == "render" {
				p.build()
			}
		}
	case "edit":
		edit(idOK(id))
	case "preview":
		serve(idOK(id))
	case "status", "sync":
		syncWork(cmd == "status")
	case "publish":
		publish(idOK(id))
	case "update":
		update()
	default:
		panic(usage)
	}
}
func openRoot() { r, e := os.OpenRoot("."); must(e); root = r }
func ids(id string) []string {
	if id != "" {
		return []string{id}
	}
	ds, e := os.ReadDir("entries")
	must(e)
	var a []string
	for _, d := range ds {
		if d.IsDir() && !strings.HasPrefix(d.Name(), ".") {
			a = append(a, idOK(d.Name()))
		}
	}
	return a
}
func edit(id string) {
	p := load(id)
	c := exec.Command(val(cfg.Editor, val(os.Getenv("EDITOR"), "code")), p.path)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	must(c.Run())
}
func newPost(id string) {
	interactive := id == ""
	title := opt["title"]
	if interactive {
		title = ask("标题", title)
		id = ask("文章 ID", "")
	}
	idOK(id)
	t := opt["template"]
	authors := val(opt["authors"], cfg.Author)
	if interactive {
		t = ask("模板 markdown/math/quarto/lean/mixed/external", "markdown")
		authors = ask("作者 ID，用逗号分隔", authors)
	}
	t = val(t, "markdown")
	a := strings.Split(authors, ",")
	for i, s := range a {
		a[i] = idOK(strings.TrimSpace(s))
	}
	dir := "entries/" + id + "/"
	require(!exists(dir), "文章已存在")
	p := Post{ID: id, Title: val(title, id), Authors: a, Date: time.Now().Format("2006-01-02"), Format: "markdown", Draft: true}
	if t == "external" {
		p.Format = t
		p.URL = opt["url"]
		write(dir+"entry.yml", encoded(p))
	} else {
		body := "\n## 引言\n\n"
		switch t {
		case "math":
			body += "$$\n\\sum_{k=1}^n k = \\frac{n(n+1)}{2}\n$$\n\n## 证明\n"
		case "markdown", "mixed", "quarto", "lean":
		default:
			panic("未知模板 " + t)
		}
		write(dir+"index.md", []byte("---\n"+string(encoded(p))+"---\n"+body))
		for _, k := range []string{"quarto", "lean"} {
			if t == "mixed" || t == k {
				add(id, k, k+"-1")
			}
		}
	}
	must(root.MkdirAll(dir+"assets", 0755))
	fmt.Println(dir)
	if opt["open"] != "" || interactive && cfg.Editor != "" {
		edit(id)
	}
}
func add(id, k, n string) {
	idOK(n)
	require(k == "quarto" || k == "lean", "请选择 quarto 或 lean")
	dir := "entries/" + id + "/"
	path := dir + "index.md"
	body := read(path)
	dst := dir + "modules/" + n + "/"
	require(!exists(dst), "模块已存在")
	ds, e := files.ReadDir("templates/" + k)
	must(e)
	for _, d := range ds {
		write(dst+d.Name(), embedded("templates/"+k+"/"+d.Name()))
	}
	if len(body) > 0 && body[len(body)-1] != '\n' {
		body = append(body, '\n')
	}
	write(path, append(body, []byte("\n::"+k+"["+n+"]\n\n")...))
	fmt.Println(dst)
}
