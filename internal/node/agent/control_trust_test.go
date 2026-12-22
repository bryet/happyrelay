package agent

import "testing"

func TestValidateControlURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{name: "public HTTP control", url: "http://203.0.113.10:18888", want: true},
		{name: "private HTTP control", url: "http://10.0.0.5:18888", want: true},
		{name: "HTTPS control", url: "https://relay.example.test", want: true},
		{name: "WebSocket control", url: "ws://203.0.113.10:18888", want: true},
		{name: "secure WebSocket control", url: "wss://relay.example.test", want: true},
		{name: "unsupported scheme", url: "ftp://relay.example.test", want: false},
		{name: "missing host", url: "http:///api", want: false},
		{name: "credentials rejected", url: "http://user:pass@relay.example.test", want: false},
		{name: "query rejected", url: "http://relay.example.test?token=secret", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateControlURL(test.url)
			if (err == nil) != test.want {
				t.Fatalf("validateControlURL(%q) error = %v, want success %v", test.url, err, test.want)
			}
		})
	}
}
