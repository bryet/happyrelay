package forwarder

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestDestinationPolicyLocalPortException(t *testing.T) {
	ctx := context.Background()
	protected := ProtectedDestinations{
		Master: []netip.Addr{netip.MustParseAddr("23.27.48.198")},
		Local:  []netip.Addr{netip.MustParseAddr("61.15.36.73")},
	}

	defaultPolicy, err := NewDestinationPolicy("", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := defaultPolicy.ResolveProtected(ctx, "61.15.36.73", 1445, protected); !errors.Is(err, ErrDestinationDenied) {
		t.Fatalf("expected default policy to deny local NIC target, got %v", err)
	}

	cidrOnlyPolicy, err := NewDestinationPolicy("61.15.36.73/32", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cidrOnlyPolicy.ResolveProtected(ctx, "61.15.36.73", 1445, protected); !errors.Is(err, ErrDestinationDenied) {
		t.Fatalf("expected CIDR-only allowlist to deny local NIC without explicit port, got %v", err)
	}

	scopedPolicy, err := NewDestinationPolicy("61.15.36.73/32@1445,23.27.48.198/32@18888,127.0.0.1/32@1445,169.254.169.254/32@80", "")
	if err != nil {
		t.Fatal(err)
	}
	addrs, err := scopedPolicy.ResolveProtected(ctx, "61.15.36.73", 1445, protected)
	if err != nil || len(addrs) != 1 || addrs[0].String() != "61.15.36.73" {
		t.Fatalf("expected explicit port exception on local NIC to be allowed, got addrs=%v err=%v", addrs, err)
	}
	for _, tc := range []struct {
		host string
		port uint16
	}{
		{"61.15.36.73", 0},
		{"61.15.36.73", 22},
		{"61.15.36.73", 28888},
		{"23.27.48.198", 18888},
		{"169.254.169.254", 80},
	} {
		if _, err := scopedPolicy.ResolveProtected(ctx, tc.host, tc.port, protected); !errors.Is(err, ErrDestinationDenied) {
			t.Fatalf("expected %s:%d to remain denied, got %v", tc.host, tc.port, err)
		}
	}

	blockedPolicy, err := NewDestinationPolicy("61.15.36.73/32@1445", "61.15.36.73/32")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := blockedPolicy.ResolveProtected(ctx, "61.15.36.73", 1445, protected); !errors.Is(err, ErrDestinationDenied) {
		t.Fatalf("expected blocklist to override allowlist, got %v", err)
	}

	if _, err := scopedPolicy.Resolve(ctx, "61.15.36.73", 1445, protected.Local); !errors.Is(err, ErrDestinationDenied) {
		t.Fatalf("expected legacy Resolve to keep flat protected list denied, got %v", err)
	}
}

func TestDestinationPolicyLoopbackTargets(t *testing.T) {
	policy, err := NewDestinationPolicy("", "")
	if err != nil {
		t.Fatal(err)
	}
	protected := ProtectedDestinations{
		Master: []netip.Addr{netip.MustParseAddr("192.0.2.10")},
		Local:  []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("::1")},
	}
	for _, host := range []string{"127.0.0.1", "127.0.0.2", "::1", "::ffff:127.0.0.1", "localhost", "LOCALHOST."} {
		t.Run(host, func(t *testing.T) {
			addresses, err := policy.ResolveProtected(context.Background(), host, 8080, protected)
			if err != nil || len(addresses) == 0 {
				t.Fatalf("loopback service rejected: %v", err)
			}
			for _, address := range addresses {
				if !address.IsLoopback() {
					t.Fatalf("localhost resolved outside the node: %v", address)
				}
			}
		})
	}
	blocked, err := NewDestinationPolicy("", "127.0.0.0/8,::1/128")
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"127.0.0.1", "::1", "localhost"} {
		if _, err := blocked.ResolveProtected(context.Background(), host, 8080, protected); !errors.Is(err, ErrDestinationDenied) {
			t.Fatalf("explicit loopback block ignored: %s: %v", host, err)
		}
	}
	protected.Master = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	if _, err := policy.ResolveProtected(context.Background(), "127.0.0.1", 18888, protected); !errors.Is(err, ErrDestinationDenied) {
		t.Fatal("protected Master target must remain denied")
	}
	for _, host := range []string{"0.0.0.0", "::", "169.254.169.254", "224.0.0.1", "ff02::1"} {
		if _, err := policy.ResolveProtected(context.Background(), host, 8080, ProtectedDestinations{}); !errors.Is(err, ErrDestinationDenied) {
			t.Fatalf("unsafe destination accepted: %s: %v", host, err)
		}
	}
	if _, err := policy.ResolveProtected(context.Background(), "127.0.0.1", 0, ProtectedDestinations{}); !errors.Is(err, ErrDestinationDenied) {
		t.Fatal("zero target port accepted")
	}
}

func TestDestinationPolicyDialLocalService(t *testing.T) {
	policy, err := NewDestinationPolicy("", "")
	if err != nil {
		t.Fatal(err)
	}
	protected := ProtectedDestinations{Local: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, err := policy.DialProtected(ctx, "tcp", "localhost:8080", protected, func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "tcp" || address != "127.0.0.1:8080" {
			t.Fatalf("unexpected local service dial: %s %s", network, address)
		}
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			_, _ = io.Copy(server, server)
		}()
		return client, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("local service")); err != nil {
		t.Fatal(err)
	}
	response := make([]byte, len("local service"))
	if _, err := io.ReadFull(conn, response); err != nil || string(response) != "local service" {
		t.Fatalf("local target data round trip failed: %q: %v", response, err)
	}
}
