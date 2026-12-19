package agent

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type masterResourceTransport func(*http.Request) (*http.Response, error)

func (f masterResourceTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchDeviceGroupMetaOnlyFromMaster(t *testing.T) {
	previous := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = previous })
	for _, redirect := range []string{"", "https://outside.example.test/config", "/another-config"} {
		t.Run(redirect, func(t *testing.T) {
			requests := 0
			http.DefaultTransport = masterResourceTransport(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.URL.Host != "master.example.test:18888" || req.URL.Path != "/api/v1/client/config_v2" {
					t.Errorf("unexpected resource request: %s", req.URL)
				}
				if req.URL.Query().Get("token") != "fixture-token" {
					t.Error("missing node token")
				}
				status := http.StatusOK
				header := make(http.Header)
				if redirect != "" {
					status = http.StatusFound
					header.Set("Location", redirect)
				}
				return &http.Response{
					StatusCode: status, Header: header, Request: req,
					Body: io.NopCloser(strings.NewReader(`{"code":0,"data":{"device_group":{"id":7,"connect_host":"node.example.test"}}}`)),
				}, nil
			})
			id, host, err := fetchDeviceGroupMeta(context.Background(), "https://master.example.test:18888", "fixture-token")
			if redirect == "" {
				if err != nil || id != 7 || host != "node.example.test" {
					t.Fatalf("valid Master response rejected: %d %q %v", id, host, err)
				}
			} else if err == nil {
				t.Error("Master redirect must be rejected")
			}
			if requests != 1 {
				t.Fatalf("expected one request to Master, got %d", requests)
			}
		})
	}
}
