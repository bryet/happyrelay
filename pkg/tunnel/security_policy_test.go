package tunnel

import (
	"errors"
	"io"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"happyrelay/pkg/protocol"
)

func testGrant(t *testing.T, s *ServerSecurity, expiresAt int64) (protocol.TunnelGrant, authorizedRequest) {
	t.Helper()
	grant := protocol.TunnelGrant{
		Peer: NewIdentity().PublicKey(), Scope: 7, Protocol: "all",
		Targets: []string{"example.org:443"}, ExpiresAt: expiresAt,
	}
	status := s.Apply(protocol.TunnelPolicy{
		LeaseUntil: time.Now().Add(90 * time.Second).Unix(),
		Grants:     []protocol.TunnelGrant{grant},
	})
	if !status.Ready {
		t.Fatalf("apply grant: %+v", status)
	}
	return grant, authorizedRequest{peer: grant.Peer, scope: grant.Scope, host: "example.org", port: 443}
}

func echoTarget(_, _ string) (net.Conn, error) {
	conn, peer := net.Pipe()
	go func() {
		defer peer.Close()
		_, _ = io.Copy(peer, peer)
	}()
	return conn, nil
}

func checkEcho(t *testing.T, conn net.Conn) {
	t.Helper()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(conn, buf); err != nil || string(buf) != "ping" {
		t.Fatalf("echo = %q, err = %v", buf, err)
	}
}

func checkDenied(t *testing.T, s *ServerSecurity, request authorizedRequest) {
	t.Helper()
	_, err := s.Dial(request, func(_, _ string) (net.Conn, error) {
		t.Error("unauthorized request reached the dialer")
		return nil, nil
	})
	if !errors.Is(err, ErrTunnelAuthorization) {
		t.Fatalf("expected authorization rejection, got %v", err)
	}
}

func TestTunnelSurvivesControlOutage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewServerSecurity(NewIdentity())
		defer s.Close()
		grant, req := testGrant(t, s, 0)
		conn, err := s.Dial(req, echoTarget)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		checkEcho(t, conn)
		s.Disconnected()
		time.Sleep(5 * time.Minute)
		s.Disconnected() // another failed attempt to reach the controller
		checkEcho(t, conn)
		if !s.AllowsPeer(req.peer) || s.AllowsPeer(NewIdentity().PublicKey()) {
			t.Fatal("disconnect changed authorized peers")
		}
		udp := req
		udp.mode = 1
		packet, err := s.Dial(udp, echoTarget)
		if err != nil {
			t.Fatal(err)
		}
		defer packet.Close()
		checkEcho(t, packet)
		wrongPeer, wrongScope, wrongTarget := req, req, req
		wrongPeer.peer = NewIdentity().PublicKey()
		wrongScope.scope++
		wrongTarget.port++
		for _, denied := range []authorizedRequest{wrongPeer, wrongScope, wrongTarget} {
			checkDenied(t, s, denied)
		}

		// A restarting controller may see the egress before the ingress.
		pending := grant
		pending.Peer = ""
		lease := time.Now().Add(90 * time.Second).Unix()
		s.Apply(protocol.TunnelPolicy{LeaseUntil: lease, PendingGrants: []protocol.TunnelGrant{pending}})
		checkEcho(t, conn)
		checkDenied(t, s, req)
		s.Apply(protocol.TunnelPolicy{LeaseUntil: lease, Grants: []protocol.TunnelGrant{grant}})
		checkEcho(t, conn)
		checkEcho(t, packet)

		s.Apply(protocol.TunnelPolicy{LeaseUntil: lease}) // explicit revocation
		synctest.Wait()
		if count := s.Status().ActiveTargets; count != 0 {
			t.Fatalf("revoked targets still active: %d", count)
		}
		s.Disconnected()
		checkDenied(t, s, req)
	})
}

func TestTunnelGrantExpiryAndShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewServerSecurity(NewIdentity())
		defer s.Close()
		_, req := testGrant(t, s, time.Now().Add(2*time.Minute).Unix())
		conn, err := s.Dial(req, echoTarget)
		if err != nil {
			t.Fatal(err)
		}
		s.Disconnected()
		time.Sleep(100 * time.Second)
		checkEcho(t, conn)
		time.Sleep(25 * time.Second)
		synctest.Wait()
		checkDenied(t, s, req)
		if s.Status().ActiveTargets != 0 || s.AllowsPeer(req.peer) {
			t.Fatal("explicit grant expiry did not close active connection")
		}

		_, req = testGrant(t, s, 0)
		if _, err := s.Dial(req, echoTarget); err != nil {
			t.Fatal(err)
		}
		s.Disconnected()
		s.Close()
		checkDenied(t, s, req)
		if s.Status().ActiveTargets != 0 {
			t.Fatal("node shutdown did not release offline connections")
		}
	})
}

func TestDisconnectCannotRestoreInvalidGrants(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewServerSecurity(NewIdentity())
		defer s.Close()
		_, req := testGrant(t, s, 0)
		time.Sleep(91 * time.Second) // already stale before disconnect
		s.Disconnected()
		checkDenied(t, s, req)

		grant, req := testGrant(t, s, 0)
		s.Disconnected()
		s.Apply(protocol.TunnelPolicy{Pending: true})
		s.Disconnected()
		checkDenied(t, s, req)

		grant.Protocol = "tcp"
		policy := protocol.TunnelPolicy{LeaseUntil: time.Now().Add(time.Minute).Unix(), Grants: []protocol.TunnelGrant{grant}}
		s.Apply(policy)
		s.Disconnected()
		udp := req
		udp.mode = 1
		checkDenied(t, s, udp)
		if _, err := s.Dial(req, echoTarget); err != nil {
			t.Fatal(err)
		}
		s.Revoke()
		s.Disconnected()
		synctest.Wait()
		if s.Status().ActiveTargets != 0 || s.AllowsPeer(req.peer) {
			t.Fatal("control denial left an offline grant active")
		}
		checkDenied(t, s, req)

		s.Apply(policy)
		s.Disconnected()
		policy.LeaseUntil = time.Now().Unix()
		if status := s.Apply(policy); status.Error == "" {
			t.Fatal("accepted invalid lease")
		}
		s.Disconnected()
		checkDenied(t, s, req)
	})
}
