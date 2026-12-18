package service

import (
	"happyrelay/internal/master/model"
	"happyrelay/pkg/protocol"
	"happyrelay/pkg/tunnel"
	"testing"
	"time"
)

func TestSecurityHandshakeRegistersAdvertisedIdentity(t *testing.T) {
	node := &ConnectedNode{}
	identity := tunnel.NewIdentity()
	if !node.captureTunnelIdentity(protocol.AuthPayload{SecurityVersion: 1, TunnelPublicKey: identity.PublicKey()}, model.DeviceGroup{Type: "out", AccessMode: "shared"}) || node.SecurityVersion != 1 || node.TunnelPublicKey != identity.PublicKey() || !node.isTunnelServer {
		t.Fatal("authenticated node identity was not registered")
	}
	if node.captureTunnelIdentity(protocol.AuthPayload{SecurityVersion: 1, TunnelPublicKey: "invalid"}, model.DeviceGroup{Type: "out", AccessMode: "shared"}) {
		t.Fatal("invalid node key accepted")
	}
}

func TestSecurityMasterScopesFallbackAndRevocation(t *testing.T) {
	db := trafficTestDB(t)
	db.Model(&model.DeviceGroup{AccessMode: "shared"}).Where("id = ?", 901).Updates(map[string]interface{}{"type": "out", "fallback_group": 902})
	db.Create(&model.DeviceGroup{ID: 902, Type: "out", Token: "backup", AccessMode: "shared"})
	db.Model(&model.ForwardRule{}).Where("id = ?", 900).Update("config", `{"target_host":"127.0.0.1","target_port":53533,"protocol":"tcp"}`)
	alice, bob := tunnel.NewIdentity(), tunnel.NewIdentity()
	nodes := map[string]routeNode{"traffic-in": {Online: true, SecurityVersion: 1, TunnelPublicKey: alice.PublicKey()}, "traffic-out": {Online: true, SecurityVersion: 1, TunnelPublicKey: bob.PublicKey()}}
	manager := &NodeManager{startedAt: time.Now()}
	var out model.DeviceGroup
	db.First(&out, 901)
	policy, e := manager.serverTunnelPolicy(out, nodes)
	if e != nil || len(policy.Grants) != 1 || policy.Grants[0].Peer != alice.PublicKey() || policy.Grants[0].Scope != 900 {
		t.Fatal(policy, e)
	}
	var fallback model.DeviceGroup
	db.First(&fallback, 902)
	policy, e = manager.serverTunnelPolicy(fallback, nodes)
	if e != nil || len(policy.Grants) != 1 {
		t.Fatal("fallback missing scoped authorization", policy, e)
	}
	db.Model(&model.User{}).Where("id = ?", 900).Update("banned", true)
	policy, e = manager.serverTunnelPolicy(out, nodes)
	if e != nil || len(policy.Grants) != 0 {
		t.Fatal("banned user remains authorized", policy, e)
	}
	db.Model(&model.User{}).Where("id = ?", 900).Update("banned", false)
	delete(nodes, "traffic-in")
	policy, e = manager.serverTunnelPolicy(out, nodes)
	if e != nil || len(policy.PendingGrants) != 1 {
		t.Fatal("startup missing identity revoked existing grants prematurely", policy, e)
	}
}
