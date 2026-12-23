package protocol

import "testing"

func TestNormalizePublicAddr(t *testing.T) {
	for raw, want := range map[string]string{
		" :0412 ": ":412", "example.net:41000": "example.net:41000", "[2001:db8::1]:65535": "[2001:db8::1]:65535",
		":0": "", ":65536": "", "host:": "", "host:3:4": "", "http://example.net:33": "", "[host]:22": "", "host:abc": "", "user@host:33": "", "foo bar:33": "", ":+1": "",
	} {
		if got := NormalizePublicAddr(raw); got != want {
			t.Errorf("%q -> %q, want %q", raw, got, want)
		}
	}
}
