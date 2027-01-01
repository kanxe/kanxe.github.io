package main

import (
	"github.com/zalando/go-keyring"
	"io"
	"net/http"
	"strings"
	"testing"
)

type mockTransport func(*http.Request) (*http.Response, error)

func (m mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }

func TestDeviceLogin(t *testing.T) {
	keyring.MockInit()
	old := client
	defer func() { client = old }()
	opt = map[string]string{"client-id": "test-app"}
	client = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || r.URL.Host != "github.com" || r.Method != "POST" {
			t.Fatal("unexpected request")
		}
		result := ""
		switch r.URL.Path {
		case "/login/device/code":
			result = `{"user_code":"test-only","device_code":"test","verification_uri":"https://github.com/login/device","interval":5,"expires_in":900}`
		case "/login/oauth/access_token":
			result = `{"access_token":"test-credential"}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(result))}, nil
	})}
	login()
	v := loadSession()
	if v.Access != "test-credential" || v.ClientID != "test-app" {
		t.Fatal("credential was not stored")
	}
}

func TestUpdateCurrent(t *testing.T) {
	fixture(t)
	cfg.Site = "demo/demo.github.io"
	old := client
	defer func() { client = old }()
	client = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || r.URL.Path != "/repos/demo/demo.github.io/releases" {
			t.Fatal("unexpected release request")
		}
		data := `[{"tag_name":"website"},{"tag_name":"cli-v` + version + `"}]`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	update()
}
