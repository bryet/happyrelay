package service

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"testing"
	"time"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/model"
)

func newProbeTest(t *testing.T, groups []model.DeviceGroup) (*NodeManager, *model.User) {
	t.Helper()
	openSingleAccountServiceDB(t)
	previous, cfg := GlobalNodeManager, config.GlobalConfig
	t.Cleanup(func() { GlobalNodeManager, config.GlobalConfig = previous, cfg })
	GlobalNodeManager = &NodeManager{nodes: make(map[string]*ConnectedNode)}
	config.GlobalConfig = config.Config{}
	user := &model.User{Username: "panel"}
	if err := model.DB.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	for i := range groups {
		groups[i].UID = int64(user.ID)
		if err := model.DB.Create(&groups[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	return GlobalNodeManager, user
}

func assertProbeStatus(t *testing.T, user *model.User, want map[string]bool) {
	t.Helper()
	rows, err := GlobalNodeManager.GetStatusList(context.Background(), user)
	if err != nil || rows == nil {
		t.Fatalf("probe status = %v, err = %v", rows, err)
	}
	got := make(map[string]bool)
	for _, row := range rows {
		servers := row.(map[string]interface{})["servers"].([]map[string]interface{})
		if len(servers) == 0 {
			t.Fatal("probe returned an empty group")
		}
		for _, server := range servers {
			got[server["handle"].(string)] = server["online"].(bool)
		}
	}
	if !maps.Equal(got, want) {
		t.Fatalf("probe instances = %v, want %v", got, want)
	}
}

func assertProbeCleanup(t *testing.T, user *model.User, handle string, want int) {
	t.Helper()
	count, err := DefaultTelemetryService.ClearOfflineProbes(context.Background(), user, handle)
	if err != nil || count != want {
		t.Fatalf("clear %q = %d, %v, want %d", handle, count, err, want)
	}
}

func TestProbeCleanupPreservesConfigurationAndTraffic(t *testing.T) {
	groups := []model.DeviceGroup{
		{Name: "in", Type: "in", Token: "a", TrafficUsed: 128, PortRange: "10000-11000"},
		{Name: "out", Type: "out", Token: "b", TrafficUsed: 256},
		{Name: "unused", Type: "in", Token: "c"},
		{Name: "hidden", Type: "in", Token: "d", HideStatus: 1},
	}
	m, user := newProbeTest(t, groups)
	rule := model.ForwardRule{UID: int64(user.ID), DeviceGroupIn: int64(groups[0].ID), DeviceGroupOut: int64(groups[1].ID), ListenPort: 10032, Name: "test", Config: "{}", TrafficUsed: 32}
	stream := model.TrafficStream{DeviceGroupID: groups[0].ID, Stream: "sample", Through: 18}
	if err := model.DB.Create(&rule).Error; err != nil {
		t.Fatal(err)
	}
	if err := model.DB.Create(&stream).Error; err != nil {
		t.Fatal(err)
	}
	assertProbeStatus(t, user, nil)
	assertProbeCleanup(t, user, "", 0)
	for _, g := range groups {
		n := &ConnectedNode{ID: g.ID, Token: g.Token, InstanceID: "old", LastSeen: time.Now()}
		m.nodes[n.InstanceKey()] = n
	}
	live := &ConnectedNode{ID: groups[0].ID, Token: groups[0].Token, InstanceID: "live", Online: true, LastSeen: time.Now()}
	m.nodes[live.InstanceKey()] = live
	old := m.nodes["a#old"]
	assertProbeStatus(t, user, map[string]bool{
		old.Handle(): false, live.Handle(): true,
		m.nodes["b#old"].Handle(): false, m.nodes["c#old"].Handle(): false,
	})
	assertProbeCleanup(t, user, old.Handle(), 1)
	assertProbeCleanup(t, user, old.Handle(), 0)
	assertProbeCleanup(t, user, "", 2)
	assertProbeCleanup(t, user, "", 0)
	assertProbeStatus(t, user, map[string]bool{live.Handle(): true})
	if m.nodes["d#old"] == nil || !live.Online {
		t.Fatal("cleanup affected a hidden or online instance")
	}
	// A confirmation opened before the reconnect must not disconnect the new session.
	reconnected := &ConnectedNode{ID: old.ID, Token: old.Token, InstanceID: old.InstanceID, Online: true, LastSeen: time.Now()}
	m.nodes[old.InstanceKey()] = reconnected
	assertProbeCleanup(t, user, old.Handle(), 0)
	assertProbeStatus(t, user, map[string]bool{old.Handle(): true, live.Handle(): true})

	for _, g := range groups {
		var stored model.DeviceGroup
		if err := model.DB.First(&stored, g.ID).Error; err != nil || stored.Token != g.Token || stored.HideStatus != g.HideStatus || stored.TrafficUsed != g.TrafficUsed || stored.PortRange != g.PortRange {
			t.Fatalf("cleanup changed group %d, err = %v", g.ID, err)
		}
	}
	var saved model.ForwardRule
	if err := model.DB.First(&saved, rule.ID).Error; err != nil || saved.TrafficUsed != rule.TrafficUsed || saved.Config != rule.Config || saved.DeviceGroupIn != rule.DeviceGroupIn || saved.DeviceGroupOut != rule.DeviceGroupOut {
		t.Fatalf("cleanup changed forwarding rule, err = %v", err)
	}
	var ledger model.TrafficStream
	if err := model.DB.First(&ledger).Error; err != nil || ledger != stream {
		t.Fatalf("cleanup changed traffic stream, err = %v", err)
	}
}

func TestProbeCleanupDoesNotChangeOutboundRoutes(t *testing.T) {
	groups := []model.DeviceGroup{{Name: "out", Type: "out", Token: "out", ConnectHost: "egress.example:28888"}}
	m, user := newProbeTest(t, groups)
	for _, id := range []string{"one", "two", "live"} {
		n := &ConnectedNode{ID: groups[0].ID, Token: "out", InstanceID: id, Online: id == "live", LastSeen: time.Now()}
		m.nodes[n.InstanceKey()] = n
	}
	live := m.nodes["out#live"]
	live.RemoteIP = "192.0.2.1:4000"
	before := m.routeSnapshot()
	assertProbeCleanup(t, user, "", 2)
	assertProbeStatus(t, user, map[string]bool{live.Handle(): true})
	if !reflect.DeepEqual(m.routeSnapshot(), before) {
		t.Fatal("probe cleanup changed the peers used for egress address selection")
	}
	m.pruneOfflineNodes(time.Now().Add(48*time.Hour), offlineSettings{})
	if len(m.nodes) != 1 || m.nodes[live.InstanceKey()] != live {
		t.Fatal("offline records should still expire normally")
	}
}

func TestProbeCleanupFollowsStatusTimeoutAndHeartbeat(t *testing.T) {
	groups := []model.DeviceGroup{{Name: "short", Token: "short"}, {Name: "long", Token: "long", DownSec: 90}}
	m, user := newProbeTest(t, groups)
	config.GlobalConfig.Operations = map[string]interface{}{"device-offline-notify-config": offlineSettings{
		Default: offlinePolicy{GraceEnabled: true, GraceSeconds: 20},
		Groups:  map[uint]offlinePolicy{groups[1].ID: {GraceEnabled: true, GraceSeconds: 60}},
	}}
	now := time.Now()
	short := &ConnectedNode{ID: groups[0].ID, Token: "short", InstanceID: "s", Online: true, LastSeen: now.Add(-25 * time.Second)}
	long := &ConnectedNode{ID: groups[1].ID, Token: "long", InstanceID: "l", Online: true, LastSeen: now.Add(-40 * time.Second)}
	m.nodes[short.InstanceKey()], m.nodes[long.InstanceKey()] = short, long
	assertProbeStatus(t, user, map[string]bool{short.Handle(): false, long.Handle(): true})
	assertProbeCleanup(t, user, "", 1)
	assertProbeCleanup(t, user, "", 0)
	assertProbeStatus(t, user, map[string]bool{long.Handle(): true})
	if !short.Online || m.nodes[short.InstanceKey()] != short {
		t.Fatal("cleanup interrupted an open control connection")
	}
	short.markSeenLocked(time.Now())
	assertProbeStatus(t, user, map[string]bool{short.Handle(): true, long.Handle(): true})
	short.LastSeen = now.Add(-20 * time.Second)
	assertProbeCleanup(t, user, short.Handle(), 1)
	m.disconnectNode(short)
	m.disconnectNode(long)
	assertProbeStatus(t, user, map[string]bool{long.Handle(): false})
	m.pruneOfflineNodes(now.Add(48*time.Hour), readOfflineSettings(context.Background()))
	assertProbeStatus(t, user, nil)
}

func TestProbeDisconnectAndFailedCleanup(t *testing.T) {
	groups := []model.DeviceGroup{{Name: "test", Token: "test"}}
	m, user := newProbeTest(t, groups)
	n := &ConnectedNode{ID: groups[0].ID, Token: "test", InstanceID: "one", Online: true, LastSeen: time.Now()}
	m.nodes[n.InstanceKey()] = n
	ctx := context.Background()
	if err := DefaultTelemetryService.KickNode(ctx, user, n.Handle()); err != nil {
		t.Fatal(err)
	}
	if err := DefaultTelemetryService.KickNode(ctx, user, n.Handle()); !errors.Is(err, ErrProbeChanged) {
		t.Fatalf("stale disconnect err = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if count, err := DefaultTelemetryService.ClearOfflineProbes(canceled, user, ""); err == nil || count != 0 {
		t.Fatalf("failed database lookup returned %d, %v", count, err)
	}
	assertProbeStatus(t, user, map[string]bool{n.Handle(): false})
	assertProbeCleanup(t, user, n.Handle(), 1)
	assertProbeStatus(t, user, nil)
}
