package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestSessionLifecycle(t *testing.T) {
	for _, mode := range []string{"early", "unauthorized", "expired", "invalid", "twice", "env", "public", "legacy", "denied", "rotated"} {
		t.Run(mode, func(t *testing.T) {
			keyring.MockInit()
			old, prior := client, opt
			defer func() { client = old; opt = prior }()
			opt = map[string]string{}
			t.Setenv("GH_TOKEN", "")
			s := session{ClientID: "app", Access: "old", Refresh: "refresh1"}
			switch mode {
			case "early":
				s.Until = 1
			case "expired":
				s.RefreshUntil = 1
			case "env":
				t.Setenv("GH_TOKEN", "external")
			case "public":
				opt["public"] = "yes"
				t.Setenv("GH_TOKEN", "external")
			}
			if mode == "legacy" {
				must(keyring.Set("kanxe", "github", "old"))
			} else {
				raw, err := json.Marshal(s)
				must(err)
				must(keyring.Set("kanxe", deviceAccount, string(raw)))
			}
			calls, refreshes := 0, 0
			client = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
				status, body := 200, "{}"
				h := r.Header.Get("Authorization")
				if r.URL.Host == "github.com" {
					refreshes++
					var args map[string]string
					must(json.NewDecoder(r.Body).Decode(&args))
					if h != "" || r.URL.Path != "/login/oauth/access_token" || r.Method != "POST" || len(args) != 3 || args["client_id"] != "app" || args["grant_type"] != "refresh_token" || args["refresh_token"] != "refresh1" {
						t.Fatal("invalid refresh request")
					}
					body = `{"access_token":"new","refresh_token":"refresh2","expires_in":28800,"refresh_token_expires_in":15897600}`
					if mode == "invalid" {
						body = `{"error":"bad_refresh_token"}`
					}
				} else {
					calls++
					if calls > 2 {
						t.Fatal("retry loop")
					}
					switch mode {
					case "public":
						if h != "" {
							t.Fatal("authenticated public request")
						}
					case "env":
						if h != "Bearer external" {
							t.Fatal("env")
						}
						status = 401
					case "denied":
						status = 403
					default:
						if h == "Bearer old" {
							if mode == "early" {
								t.Fatal("stale token")
							}
							if mode == "rotated" {
								saveSession("app", oauthResponse{Token: "new", Refresh: "refresh2", Expires: 28800, RefreshExpires: 15897600})
							}
							status = 401
						} else if h != "Bearer new" {
							t.Fatal("unexpected authorization")
						}
						if mode == "twice" {
							status = 401
						}
					}
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			run := func() {
				_, status := request("GET", "https://api.github.com/user", nil, true)
				if mode == "env" && status == 401 || mode == "denied" && status == 403 {
					return
				}
				if status != 200 {
					t.Fatal(status)
				}
			}
			switch mode {
			case "expired", "invalid", "twice", "legacy":
				reject(t, "kanxe login", run)
			default:
				run()
			}
			expected := 0
			if mode == "early" || mode == "unauthorized" || mode == "invalid" || mode == "twice" {
				expected = 1
			}
			if refreshes != expected {
				t.Fatal("refresh count", refreshes)
			}
			if mode == "early" || mode == "unauthorized" || mode == "rotated" {
				saved := loadSession()
				if saved.Refresh != "refresh2" || saved.Access != "new" || saved.Until == 0 || saved.RefreshUntil <= saved.Until {
					t.Fatal("rotation")
				}
			}
		})
	}
}
