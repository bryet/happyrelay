package service

import (
	"testing"

	"happyrelay/internal/master/model"
)

func TestBindTrafficProducerAllowsOfflineReplacementAndPreservesLedger(t *testing.T) {
	openSingleAccountServiceDB(t)
	group := model.DeviceGroup{Name: "offline-replacement", Type: model.DGTypeInbound, Token: "node-token"}
	if err := model.DB.Create(&group).Error; err != nil {
		t.Fatalf("create node: %v", err)
	}

	oldStream := "11111111111111111111111111111111"
	newStream := "22222222222222222222222222222222"
	if err := model.DB.Create(&model.TrafficStream{DeviceGroupID: group.ID, Stream: oldStream, Through: 7}).Error; err != nil {
		t.Fatalf("create previous stream: %v", err)
	}
	applied := model.TrafficInbox{DeviceGroupID: group.ID, Stream: oldStream, Sequence: 7, Digest: "applied", Entries: "[]", Applied: true}
	pending := model.TrafficInbox{DeviceGroupID: group.ID, Stream: oldStream, Sequence: 8, Digest: "pending", Entries: "[]", Applied: false}
	if err := model.DB.Create(&[]model.TrafficInbox{applied, pending}).Error; err != nil {
		t.Fatalf("create traffic receipts: %v", err)
	}

	if _, through, err := bindTrafficProducer(group.ID, newStream); err != nil {
		t.Fatalf("bind replacement server stream: %v", err)
	} else if through != 0 {
		t.Fatalf("new stream watermark = %d, want 0", through)
	}

	var streams []model.TrafficStream
	if err := model.DB.Where("device_group_id = ?", group.ID).Order("stream").Find(&streams).Error; err != nil {
		t.Fatal(err)
	}
	if len(streams) != 2 || streams[0].Stream != oldStream || streams[0].Through != 7 || streams[1].Stream != newStream {
		t.Fatalf("replacement changed stream history: %+v", streams)
	}
	var receipts []model.TrafficInbox
	if err := model.DB.Where("device_group_id = ?", group.ID).Order("sequence").Find(&receipts).Error; err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 2 || !receipts[0].Applied || receipts[1].Applied {
		t.Fatalf("replacement changed accepted or pending traffic receipts: %+v", receipts)
	}
}
