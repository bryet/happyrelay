package service

import (
	"strings"
	"testing"

	"happyrelay/internal/master/model"
	"happyrelay/pkg/protocol"
)

func TestPanelBackupOnFreshMaster(t *testing.T) {
	openSingleAccountServiceDB(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PANEL_USER", "panel")
	must(model.BootstrapDefaultData(model.DB, "test-pass"))
	must(model.DB.Create(&model.ForwardRule{
		ID: 9, UID: 1, DeviceGroupIn: 1, DeviceGroupOut: 2, ListenPort: 12221,
		Config: `{"dest":["example.org:443"],"protocol":"tcp"}`,
	}).Error)
	stream := strings.Repeat("c", 32)
	owner, _, err := bindTrafficProducer(1, stream)
	must(err)
	// More than one aggregator batch is waiting to be applied at export time.
	report := protocol.RuleReportPayload{Stream: stream, Stats: []protocol.TrafficStatItem{{RuleID: 9, Bytes: 10}}}
	for report.Sequence = 1; report.Sequence <= 17; report.Sequence++ {
		_, err = AcceptTrafficBatch(1, stream, report)
		must(err)
	}
	snapshot, err := ExportPanelBackup(t.Context(), 1)
	must(err)
	if len(snapshot.Streams) != 1 || snapshot.Streams[0].Through != 17 || snapshot.Rules[0].TrafficUsed != 170 {
		t.Fatal("pending traffic missing from backup")
	}

	openSingleAccountServiceDB(t)
	must(model.DB.Create(&model.User{ID: 42, Username: "destination"}).Error)
	empty, err := ExportPanelBackup(t.Context(), 42)
	must(err)
	oldManager := GlobalNodeManager
	t.Cleanup(func() { GlobalNodeManager = oldManager })
	stale := &ConnectedNode{ID: 1, Token: "obsolete", Online: true}
	GlobalNodeManager = &NodeManager{nodes: map[string]*ConnectedNode{stale.Token: stale}}
	must(RestorePanelBackup(t.Context(), 42, snapshot))
	if stale.Online || len(GlobalNodeManager.nodes) != 0 {
		t.Fatal("obsolete connection survived restore")
	}
	gotOwner, through, err := bindTrafficProducer(1, stream)
	must(err)
	if gotOwner != owner || through != 17 {
		t.Fatal("node could not resume its accounting stream")
	}
	report.Sequence = 17
	_, err = AcceptTrafficBatch(1, stream, report)
	must(err)
	restored, err := ExportPanelBackup(t.Context(), 42)
	must(err)
	if restored.Groups[0].UID != 42 || restored.Rules[0].UID != 42 || restored.Rules[0].TrafficUsed != 170 {
		t.Fatal("restore did not preserve rule ownership or counted replayed traffic twice")
	}
	var total model.Statistic
	must(model.DB.Where("type = ? AND key = ?", userRawTrafficStatistic, "42").First(&total).Error)
	if total.Number != 170 {
		t.Fatal("account traffic missing")
	}
	must(RestorePanelBackup(t.Context(), 42, empty))
	must(model.BootstrapDefaultData(model.DB, ""))
	restarted, err := ExportPanelBackup(t.Context(), 42)
	must(err)
	if len(restarted.Groups) != 0 || len(restarted.Rules) != 0 || len(restarted.Streams) != 0 {
		t.Fatal("restarting after restoring an empty panel recreated nodes")
	}
}
