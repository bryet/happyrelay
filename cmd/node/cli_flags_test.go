package main

import (
	"context"
	"testing"
)

func TestParseNodeCLI_DefaultsAndEnvFallbacks(t *testing.T) {
	env := map[string]string{
		"HAPPYRELAY_STATE_DIR":             "/opt/happyrelay/node/data/state",
		"HAPPYRELAY_ALLOW_TARGETS":         "10.0.0.0/8,192.168.1.5/32@3306",
		"HAPPYRELAY_BLOCK_TARGETS":         "198.51.100.0/24",
		"HAPPYRELAY_TRUST_PRIVATE_NETWORK": "1",
		"HAPPYRELAY_TUNNEL_POOL_SIZE":      "6",
		"HAPPYRELAY_TLS_SMUX_V2":           "0",
		"HAPPYRELAY_QUIC_UDP_MODE":         "stream",
		"HAPPYRELAY_RUST_QUIC_BINARY":      "/opt/happyrelay/node/bin/rust-quic",
		"HAPPYRELAY_NO_PREWARM":            "1",
		"HAPPYRELAY_REMOTE_TERMINAL":       "1",
		"HAPPYRELAY_REMOTE_UPDATE":         "1",
		"HAPPYRELAY_RELEASE_PUBLIC_KEY":    "/opt/happyrelay/node/keys/custom.pub",
		"HAPPYRELAY_USER_UDP_BUFFER_BYTES": "16777216",
	}
	parsed, err := parseNodeCLI([]string{"-t", "tok-123", "-u", "https://panel.example.com", "-o"}, func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("parseNodeCLI failed: %v", err)
	}
	cfg := parsed.cfg
	if cfg.WSPort != 28888 {
		t.Fatalf("expected outbound WSPort default 28888 with state-dir, got %d", cfg.WSPort)
	}
	if cfg.PoolSize != 6 || cfg.TLSSmuxV2 || !cfg.ForceUDPStream || !cfg.DisablePrewarm || !cfg.TrustPrivateNetwork {
		t.Fatalf("unexpected transport options: %+v", cfg)
	}
	if !cfg.RemoteTerminal || !cfg.RemoteUpdate || cfg.ReleasePublicKey != "/opt/happyrelay/node/keys/custom.pub" {
		t.Fatalf("unexpected maintenance options: %+v", cfg)
	}
	if parsed.rustQUICBinary != "/opt/happyrelay/node/bin/rust-quic" || cfg.UserUDPBufferBytes != 16777216 {
		t.Fatalf("unexpected binary/buffer options: rust=%q udp=%d", parsed.rustQUICBinary, cfg.UserUDPBufferBytes)
	}
	ctx := context.Background()
	if _, err := cfg.DestinationPolicy.Resolve(ctx, "192.168.1.5", 3306, nil); err != nil {
		t.Fatalf("expected allow-targets 192.168.1.5/32@3306 to allow 3306: %v", err)
	}
	if _, err := cfg.DestinationPolicy.Resolve(ctx, "192.168.1.5", 443, nil); err == nil {
		t.Fatal("expected 192.168.1.5:443 to be denied outside @3306 scope")
	}
	if _, err := cfg.DestinationPolicy.Resolve(ctx, "198.51.100.10", 443, nil); err == nil {
		t.Fatal("expected block-targets 198.51.100.0/24 to block 198.51.100.10")
	}
}

func TestParseNodeCLI_ExplicitFlagsOverrideEnvAndValidate(t *testing.T) {
	env := map[string]string{
		"HAPPYRELAY_TLS_SMUX_V2":   "0",
		"HAPPYRELAY_QUIC_UDP_MODE": "stream",
	}
	parsed, err := parseNodeCLI([]string{
		"-t", "tok-abc",
		"-u", "https://panel.example.com",
		"-o",
		"-ws-port", "34567",
		"--tls-smux-v2=true",
		"--quic-udp-mode", "auto",
		"--pool-size", "12",
		"--allow-targets", "10.2.0.0/16",
		"--block-targets", "10.2.3.0/24",
	}, func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("explicit override failed: %v", err)
	}
	if parsed.cfg.WSPort != 34567 || parsed.cfg.PoolSize != 12 || !parsed.cfg.TLSSmuxV2 || parsed.cfg.ForceUDPStream {
		t.Fatalf("unexpected override result: %+v", parsed.cfg)
	}
	ctx := context.Background()
	if _, err := parsed.cfg.DestinationPolicy.Resolve(ctx, "10.2.1.5", 80, nil); err != nil {
		t.Fatalf("expected 10.2.1.5 allowed: %v", err)
	}
	if _, err := parsed.cfg.DestinationPolicy.Resolve(ctx, "10.2.3.5", 80, nil); err == nil {
		t.Fatal("expected block-targets to override allow-targets subset")
	}

	if _, err := parseNodeCLI([]string{"--version"}, nil); err != nil {
		t.Fatalf("--version failed: %v", err)
	}
	if res, err := parseNodeCLI(nil, nil); err != nil || !res.usageOnly {
		t.Fatalf("empty args should return usageOnly, got %+v err=%v", res, err)
	}
	for _, bad := range [][]string{
		{"-t", "only-token"},
		{"-t", "a", "-u", "https://x", "--pool-size", "0"},
		{"-t", "a", "-u", "https://x", "--pool-size", "17"},
		{"-t", "a", "-u", "https://x", "--quic-udp-mode", "invalid"},
		{"-t", "a", "-u", "https://x", "--user-udp-buffer-bytes", "0"},
	} {
		if _, err := parseNodeCLI(bad, nil); err == nil {
			t.Fatalf("expected error for invalid args %v", bad)
		}
	}
}

func TestParseNodeCLIReadsOnlyHappyrelaySettings(t *testing.T) {
	env := map[string]string{
		"HYPERRELAY_STATE_DIR":           "/old/state",
		"HYPERRELAY_REMOTE_UPDATE":       "1",
		"HYPERRELAY_RELEASE_PUBLIC_KEY":  "/old/key.pub",
		"NYANPASS_TRUST_PRIVATE_NETWORK": "1",
		"NYANPASS_RUST_QUIC_BINARY":      "/old/worker",
	}
	parsed, err := parseNodeCLI([]string{"-t", "test-token", "-u", "https://panel.example.com"}, func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if parsed.cfg.StateDir != "" || parsed.cfg.RemoteUpdate || parsed.cfg.TrustPrivateNetwork || parsed.rustQUICBinary != "" || parsed.cfg.ReleasePublicKey != "/opt/happyrelay/node/keys/release-signing.pub" {
		t.Fatal("old environment settings were adopted")
	}
}
