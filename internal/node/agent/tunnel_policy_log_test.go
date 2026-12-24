package agent

import (
	"testing"

	"happyrelay/pkg/protocol"
)

func TestTunnelPolicyLogKeyIgnoresLeaseRenewal(t *testing.T) {
	grant := protocol.TunnelGrant{Scope: 7, Peer: "peer-key", Protocol: "tcp", Targets: []string{"example.com:443"}}
	status := protocol.TunnelStatus{Ready: true}
	first := protocol.TunnelPolicy{LeaseUntil: 100, Grants: []protocol.TunnelGrant{grant}}
	renewed := protocol.TunnelPolicy{LeaseUntil: 200, Grants: []protocol.TunnelGrant{grant}}
	if tunnelPolicyLogKey(first, status) != tunnelPolicyLogKey(renewed, status) {
		t.Fatal("lease renewal alone should not produce another rule log")
	}
	changed := grant
	changed.Targets = []string{"example.net:443"}
	updated := protocol.TunnelPolicy{LeaseUntil: 200, Grants: []protocol.TunnelGrant{changed}}
	if tunnelPolicyLogKey(first, status) == tunnelPolicyLogKey(updated, status) {
		t.Fatal("a changed target should produce a new rule log")
	}
}
