package service

import "testing"

func TestReserveSingleTokenNodeLocked(t *testing.T) {
	active := &ConnectedNode{Token: "same-token", InstanceID: "active", Online: true}
	manager := &NodeManager{nodes: map[string]*ConnectedNode{active.InstanceKey(): active}}
	candidate := &ConnectedNode{Token: "same-token", InstanceID: "candidate", Online: true}
	got, _, full := manager.reserveSingleTokenNodeLocked(candidate)
	if got != active || full {
		t.Fatalf("duplicate token admission = active=%v full=%t", got, full)
	}
	if len(manager.nodes) != 1 || manager.nodes[active.InstanceKey()] != active {
		t.Fatal("active node should remain registered")
	}

	active.Online = false
	got, _, full = manager.reserveSingleTokenNodeLocked(candidate)
	if got != nil || full {
		t.Fatalf("reconnect after offline record = active=%v full=%t", got, full)
	}
	if len(manager.nodes) != 1 || manager.nodes[candidate.InstanceKey()] != candidate {
		t.Fatal("offline record should be replaced by the new node")
	}

	current := &ConnectedNode{Token: "same-token", InstanceID: "same-instance", Online: true}
	manager = &NodeManager{nodes: map[string]*ConnectedNode{current.InstanceKey(): current}}
	reconnect := &ConnectedNode{Token: "same-token", InstanceID: "same-instance", Online: true}
	got, stale, full := manager.reserveSingleTokenNodeLocked(reconnect)
	if got != nil || full || len(stale) != 0 {
		t.Fatalf("same instance reconnect admission = active=%v stale=%d full=%t", got, len(stale), full)
	}
	if len(manager.nodes) != 1 || manager.nodes[reconnect.InstanceKey()] != reconnect {
		t.Fatal("same instance reconnect should replace the previous connection")
	}
}
