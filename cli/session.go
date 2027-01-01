package main

import (
	"encoding/json"
	"errors"
	"github.com/zalando/go-keyring"
	"os"
	"time"
)

const deviceAccount = "github-device-v2"

type oauthResponse struct {
	Token          string `json:"access_token"`
	Refresh        string `json:"refresh_token"`
	Expires        int64  `json:"expires_in"`
	RefreshExpires int64  `json:"refresh_token_expires_in"`
	Error          string `json:"error"`
}

type session struct {
	ClientID, Access, Refresh string
	Until, RefreshUntil       int64
}

func saveSession(id string, r oauthResponse) session {
	require(id != "" && r.Token != "", "GitHub 未返回有效凭据，请重新运行 kanxe login")
	s := session{ClientID: id, Access: r.Token, Refresh: r.Refresh}
	now := time.Now().Unix()
	if r.Expires > 0 {
		s.Until = now + r.Expires
	}
	if r.RefreshExpires > 0 {
		s.RefreshUntil = now + r.RefreshExpires
	}
	b, e := json.Marshal(s)
	must(e)
	// Keep the rotating pair in one credential. Older CLIs must never send the pair as a bearer.
	must(keyring.Set("kanxe", deviceAccount, string(b)))
	return s
}

func loadSession() session {
	raw, e := keyring.Get("kanxe", deviceAccount)
	if errors.Is(e, keyring.ErrNotFound) {
		legacy, err := keyring.Get("kanxe", "github")
		require(err == nil && legacy != "", "请先运行 kanxe login 或提供 GH_TOKEN")
		return session{Access: legacy}
	}
	must(e)
	var s session
	require(json.Unmarshal([]byte(raw), &s) == nil && s.Access != "" && s.ClientID != "", "凭据不可用，请重新运行 kanxe login")
	return s
}

func renew(s session) session {
	// A different CLI process may already have rotated this credential.
	current := loadSession()
	if current.Access != s.Access {
		return current
	}
	require(s.Refresh != "" && s.ClientID != "" && (s.RefreshUntil == 0 || time.Now().Unix() < s.RefreshUntil), "缺少有效刷新令牌，请重新运行 kanxe login")
	var r oauthResponse
	call("POST", "https://github.com/login/oauth/access_token", obj{
		"client_id": s.ClientID, "grant_type": "refresh_token", "refresh_token": s.Refresh,
	}, &r)
	if r.Error == "bad_refresh_token" {
		if newer := loadSession(); newer.Access != s.Access {
			return newer
		}
		panic("刷新令牌已失效，请重新运行 kanxe login")
	}
	require(r.Error == "" && r.Token != "" && r.Refresh != "", "GitHub 续期失败，请检查网络或重新运行 kanxe login")
	return saveSession(s.ClientID, r)
}

func authenticatedRequest(method, url string, data obj) ([]byte, int) {
	if token := os.Getenv("GH_TOKEN"); token != "" {
		return send(method, url, data, token)
	}
	s := loadSession()
	refreshed := s.Until > 0 && time.Now().Unix()+60 >= s.Until && s.Refresh != ""
	if refreshed {
		s = renew(s)
	}
	b, status := send(method, url, data, s.Access)
	if status == 401 && !refreshed {
		s = renew(s)
		b, status = send(method, url, data, s.Access)
	}
	require(status != 401, "GitHub 授权已失效，请重新运行 kanxe login")
	return b, status
}
