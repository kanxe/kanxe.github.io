package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/zalando/go-keyring"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type obj = map[string]any

var api = "https://api.github.com"
var client = &http.Client{Timeout: 90 * time.Second}
var token string

func request(method, url string, data obj, auth bool) ([]byte, int) {
	var buf bytes.Buffer
	if data != nil {
		must(json.NewEncoder(&buf).Encode(data))
	}
	req, e := http.NewRequest(method, url, &buf)
	must(e)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if auth {
		if token == "" {
			token = os.Getenv("GH_TOKEN")
			if token == "" {
				token, _ = keyring.Get("kanxe", "github")
			}
		}
		require(token != "", "请先运行 kanxe login 或提供 GH_TOKEN")
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := client.Do(req)
	must(e)
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 80<<20))
	must(e)
	return b, res.StatusCode
}
func call(method, path string, data obj, out any) {
	url := api + "/repos/" + cfg.Repo + path
	if strings.HasPrefix(path, "https://github.com/login/") {
		url = path
	}
	b, status := request(method, url, data, strings.HasPrefix(url, api+"/"))
	if status < 200 || status >= 300 {
		var msg struct{ Message string }
		_ = json.Unmarshal(b, &msg)
		panic(fmt.Sprintf("GitHub %s %s HTTP %d %s", method, path, status, msg.Message))
	}
	if out != nil {
		must(json.Unmarshal(b, out))
	}
}
func login() {
	id := val(opt["client-id"], os.Getenv("KANXE_CLIENT_ID"))
	require(id != "", "请配置 GitHub OAuth App 的 --client-id 或 KANXE_CLIENT_ID")
	var code struct {
		Device   string `json:"device_code"`
		User     string `json:"user_code"`
		URI      string `json:"verification_uri"`
		Interval int
		Expires  int `json:"expires_in"`
	}
	call("POST", "https://github.com/login/device/code", obj{"client_id": id, "scope": "public_repo"}, &code)
	require(code.Device != "" && code.User != "" && code.URI != "" && code.Expires > 0, "GitHub 未返回有效的设备授权信息")
	fmt.Println("请打开", code.URI, "输入", code.User)
	for deadline := time.Now().Add(time.Duration(code.Expires) * time.Second); time.Now().Before(deadline); {
		time.Sleep(time.Duration(max(5, code.Interval)) * time.Second)
		if !time.Now().Before(deadline) {
			break
		}
		var r struct {
			Token string `json:"access_token"`
			Error string
		}
		call("POST", "https://github.com/login/oauth/access_token", obj{"client_id": id, "device_code": code.Device, "grant_type": "urn:ietf:params:oauth:grant-type:device_code"}, &r)
		switch r.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			code.Interval += 5
			continue
		}
		require(r.Token != "", "登录失败 %s", r.Error)
		must(keyring.Set("kanxe", "github", r.Token))
		fmt.Println("GitHub 登录成功")
		return
	}
	panic("登录超时")
}
func update() {
	require(repository.MatchString(cfg.Site), "请配置 Site 主站仓库")
	b, s := request("GET", api+"/repos/"+cfg.Site+"/releases", nil, false)
	require(s == 200, "无法获取版本信息")
	var rel []struct {
		Tag               string `json:"tag_name"`
		Prerelease, Draft bool
	}
	must(json.Unmarshal(b, &rel))
	name := "kanxe-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, r := range rel {
		if !strings.HasPrefix(r.Tag, "cli-v") || r.Draft || r.Prerelease || strings.ContainsAny(r.Tag, "/\\") {
			continue
		}
		if r.Tag == "cli-v"+version {
			fmt.Println("已是最新版", version)
			return
		}
		base := "https://github.com/" + cfg.Site + "/releases/download/" + r.Tag + "/"
		sums, status := request("GET", base+"SHA256SUMS", nil, false)
		require(status == 200, "无法获取校验值")
		data, status := request("GET", base+name, nil, false)
		require(status == 200 && strings.Contains("\n"+string(sums)+"\n", fmt.Sprintf("\n%x  %s\n", sha256.Sum256(data), name)), "下载校验失败")
		exe, e := os.Executable()
		must(e)
		exe, e = filepath.EvalSymlinks(exe)
		must(e)
		tmp, e := os.CreateTemp(filepath.Dir(exe), "kanxe-update-*")
		must(e)
		defer os.Remove(tmp.Name())
		_, e = tmp.Write(data)
		must(e)
		must(tmp.Chmod(0755))
		must(tmp.Close())
		if runtime.GOOS == "windows" {
			must(os.Rename(exe, exe+".previous"))
			if e = os.Rename(tmp.Name(), exe); e != nil {
				_ = os.Rename(exe+".previous", exe)
				panic(e)
			}
		} else {
			must(os.Rename(tmp.Name(), exe))
		}
		fmt.Println("已更新工具和内置模板到", r.Tag)
		return
	}
	panic("未找到 CLI 正式版本")
}
