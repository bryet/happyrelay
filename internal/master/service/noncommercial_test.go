package service

import (
	"context"
	"encoding/json"
	"hyperrelay/internal/master/model"
	"testing"
	"time"
)

func TestTechnicalACLAndOwnership(t *testing.T) {
	user := &model.User{ID: 7}
	group := model.DeviceGroup{ID: 10, AccessMode: "restricted"}
	for _, ids := range []string{"", "8", "7,broken"} {
		group.AllowedUserIDs = ids
		if checkDeviceGroupPermission(user, group, "entry") == nil {
			t.Fatal("ACL allowed", ids)
		}
	}
	group.AllowedUserIDs = "7"
	if checkDeviceGroupPermission(user, group, "entry") != nil {
		t.Fatal("allowed UID denied")
	}
	if checkDeviceGroupPermission(nil, group, "entry") == nil {
		t.Fatal("missing identity allowed")
	}
	user.Banned = true
	if checkDeviceGroupPermission(user, group, "entry") == nil {
		t.Fatal("banned identity allowed")
	}
	user.Banned = false
	group.Type = model.DGTypeOutboundByUser
	group.UID = 8
	if checkForwardDeviceAccess(user, 7, group, "entry") == nil {
		t.Fatal("foreign single tunnel allowed")
	}
}
func TestPendingLegacyEntriesUseRawBytesExactlyOnce(t *testing.T) {
	db := trafficTestDB(t)
	// Preserve old receipt JSON verbatim, including ignored ratio fields.
	if _, err := AcceptTrafficBatch(900, testTrafficStream, trafficReport(1, 123)); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.TrafficInbox{}).Where("device_group_id = ? AND stream = ?", 900, testTrafficStream).Update("entries", `[{"RuleID":900,"Bytes":123,"UID":900,"In":900,"Out":901,"InRatio":"9.5","OutRatio":"7"}]`).Error; err != nil {
		t.Fatal(err)
	}
	agg := NewTrafficAggregator(time.Second)
	agg.Flush()
	agg.Flush()
	var rule model.ForwardRule
	db.First(&rule, 900)
	if rule.TrafficUsed != 123 {
		t.Fatal(rule.TrafficUsed)
	}
	var stat model.Statistic
	if err := db.Where("type = ?", userRawTrafficStatistic).Take(&stat).Error; err != nil || stat.Number != 123 {
		t.Fatal(stat.Number, err)
	}
	var count int64
	db.Where("type = ?", "user_traffic").Model(&model.Statistic{}).Count(&count)
	if count != 0 {
		t.Fatal("billed statistic written")
	}
	info, err := DefaultUserService.GetUserInfo(context.Background(), 900)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(info)
	var fields map[string]interface{}
	json.Unmarshal(raw, &fields)
	for _, key := range []string{"balance", "plan_id", "group_id", "traffic_enable", "traffic_used", "expire", "invite_code"} {
		if _, ok := fields[key]; ok {
			t.Fatal("commercial DTO field", key)
		}
	}
}

func TestRawCountersPreserveLargeIntegersAndRejectOverflow(t *testing.T) {
	db := trafficTestDB(t)
	const n = uint64(1<<53) + 1
	if _, err := AcceptTrafficBatch(900, testTrafficStream, trafficReport(1, n)); err != nil {
		t.Fatal(err)
	}
	agg := NewTrafficAggregator(time.Second)
	agg.Flush()
	var stat model.Statistic
	db.Where("type = ?", userRawTrafficStatistic).Take(&stat)
	if stat.Number != int64(n) {
		t.Fatal("integer precision lost", stat.Number)
	}
	db.Model(&stat).Update("number", int64(1<<63-1))
	if _, err := AcceptTrafficBatch(900, testTrafficStream, trafficReport(2, 1)); err != nil {
		t.Fatal(err)
	}
	agg.Flush()
	var rule model.ForwardRule
	db.First(&rule, 900)
	if rule.TrafficUsed != int64(n) {
		t.Fatal("overflow transaction escaped", rule.TrafficUsed)
	}
	var pending int64
	db.Model(&model.TrafficInbox{}).Where("applied = ?", false).Count(&pending)
	if pending != 1 {
		t.Fatal("overflow receipt was acknowledged as applied", pending)
	}
}

func TestHistoricalRawGapIsNotPresentedAsACompleteDay(t *testing.T) {
	db := trafficTestDB(t)
	day := trafficDay(time.Now()).Unix()
	for _, kind := range []string{userRawTrafficStatistic, "user_raw_unavailable"} {
		if err := db.Create(&model.Statistic{Type: kind, Key: "900", Time: day, Number: 7}).Error; err != nil {
			t.Fatal(err)
		}
	}
	data, err := DefaultUserService.GetUserStatistic(context.Background(), 900)
	if err != nil || data["traffic_today"] != nil {
		t.Fatal("partial cutover day claimed complete", data, err)
	}
}
