package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"html"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"
)

func view(id string) (page string) {
	defer func() {
		if e := recover(); e != nil {
			page = "<meta charset=utf-8><pre>" + html.EscapeString(fmt.Sprint(e)) + "</pre>"
		}
	}()
	p := load(id)
	p.validate(false)
	var b bytes.Buffer
	math := regexp.MustCompile(`(?s)\$\$.+?\$\$|\$[^\n$]+\$`)
	var eq []string
	src := math.ReplaceAllStringFunc(p.body, func(s string) string { eq = append(eq, s); return fmt.Sprintf("KANXEEQ%dEND", len(eq)) })
	must(goldmark.New(goldmark.WithExtensions(extension.GFM)).Convert([]byte(src), &b))
	body := b.String()
	for i, s := range eq {
		body = strings.ReplaceAll(body, fmt.Sprintf("KANXEEQ%dEND", i+1), html.EscapeString(s))
	}
	for n, k := range p.modules() {
		part := "<blockquote>" + k + " · " + n + "　尚未构建，运行 kanxe render " + id + "</blockquote>"
		if exists(".kanxe/build/" + id + "/" + n + "/index.html") {
			part = `<div class="research-view"><iframe title="` + n + `" src="/modules/` + n + `/index.html?kanxe=inline"></iframe></div>`
		}
		body = strings.ReplaceAll(body, "<p>::"+k+"["+n+"]</p>", part)
	}
	if p.Format != "markdown" && p.URL != "" {
		body = `<a href="` + html.EscapeString(p.URL) + `">` + html.EscapeString(p.Summary) + `</a>`
	}
	if p.Embed != "" {
		body = `<div class="research-view"><iframe src="` + html.EscapeString(p.Embed) + `"></iframe></div>`
	}
	title := html.EscapeString(p.Title)
	state := "待发布"
	if p.Draft {
		state = "草稿"
	}
	return `<!doctype html><html lang=zh><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>` + title + `</title><link rel=stylesheet href="/static/style.css"><link rel=stylesheet href="/static/katex.min.css">
 <style>.katex-display{overflow-x:auto;overflow-y:hidden;padding:6px 0}.prose{line-height:1.9}.prose pre{overflow:auto;background:#162334;color:white;padding:1em}.mast{display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid var(--rule);padding:20px 0}.mast b{font:700 24px Georgia;color:var(--accent)}.mast span,.sign{font-size:14px;color:var(--dim)}.prose blockquote{border-left:3px solid var(--accent);margin:1em 0;padding:.7em 1em}</style>
 <main class=wrap><div class=mast><b>∧ kanxe</b><span>本地预览　/　` + state + `</span></div><article class=reading><h1>` + title + `</h1><p class=sign>` + strings.Join(p.Authors, " ∧ ") + `　·　` + p.Date + `</p><div class=prose>` + body + `</div></article></main>
 <script src="/static/katex.min.js"></script><script src="/static/auto-render.min.js"></script>
 <script>renderMathInElement(document.querySelector('article'),{delimiters:[{left:'$$',right:'$$',display:true},{left:'$',right:'$',display:false}],throwOnError:false});
 for(const f of document.querySelectorAll('iframe')){f.onload=()=>f.contentWindow.postMessage({type:'kanxe:theme',theme:'day'},new URL(f.src).origin);addEventListener('message',e=>{if(e.source===f.contentWindow&&e.origin===new URL(f.src).origin&&e.data?.type==='kanxe:height')f.style.height=Math.min(4096,e.data.height)+'px'})}</script>`
}
func serve(id string) {
	if opt["build"] != "" {
		load(id).build()
	}
	listener, e := net.Listen("tcp", "127.0.0.1:"+val(opt["port"], "4321"))
	must(e)
	addr := listener.Addr().String()
	url := "http://" + addr + "/"
	fmt.Println(url)
	mux := http.NewServeMux()
	sub, e := fs.Sub(files, "preview")
	must(e)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServerFS(sub)))
	for name, path := range map[string]string{"assets": "entries/" + id + "/assets", "modules": ".kanxe/build/" + id} {
		prefix := "/" + name + "/"
		mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
			d, e := root.OpenRoot(path)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			defer d.Close()
			http.StripPrefix(prefix, http.FileServerFS(d.FS())).ServeHTTP(w, r)
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/stamp" {
			http.NotFound(w, r)
			return
		}
		body := view(id)
		stamp := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
		if r.URL.Path == "/stamp" {
			fmt.Fprint(w, stamp)
			return
		}
		fmt.Fprint(w, body, `<script>setInterval(async()=>{if(await (await fetch('/stamp')).text()!=='`, stamp, `')location.reload()},1200)</script>`)
	})
	if opt["no-open"] == "" {
		op := []string{"xdg-open", url}
		if runtime.GOOS == "darwin" {
			op = []string{"open", url}
		} else if runtime.GOOS == "windows" {
			op = []string{"rundll32", "url.dll,FileProtocolHandler", url}
		}
		_ = exec.Command(op[0], op[1:]...).Start()
	}
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "invalid Host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})}
	must(server.Serve(listener))
}
