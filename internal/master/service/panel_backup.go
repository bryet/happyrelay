package service

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"happyrelay/internal/master/model"

	"gorm.io/gorm"
)

// PanelBackup 仅包含面板管理的转发数据。账号凭据、登录会话和审计记录留在本机。
type PanelBackup struct {
	Format       string                       `json:"format"`
	Version      int                          `json:"version"`
	CreatedAt    time.Time                    `json:"created_at"`
	OwnerID      int64                        `json:"owner_id"`
	Groups       []model.DeviceGroup          `json:"device_groups"`
	Rules        []model.ForwardRule          `json:"forward_rules"`
	GroupFolders []model.DeviceGroupFolder    `json:"device_group_folders"`
	GroupLinks   []model.DeviceGroupFolderRel `json:"device_group_folder_rels"`
	RuleFolders  []model.ForwardRuleFolder    `json:"forward_rule_folders"`
	RuleLinks    []model.ForwardRuleFolderRel `json:"forward_rule_folder_rels"`
	Statistics   []model.Statistic            `json:"statistics"`
	TrafficOwner string                       `json:"traffic_owner"`
	Streams      []model.TrafficStream        `json:"traffic_streams"`
}

const panelBackupFormat = "happyrelay"
const panelBackupVersion = 1

func ExportPanelBackup(ctx context.Context, uid uint) (*PanelBackup, error) {
	b := &PanelBackup{Format: panelBackupFormat, Version: panelBackupVersion, OwnerID: int64(uid)}
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		b.CreatedAt = time.Now()
		// 节点已收到接收确认的批次可能仍在等待定时入账。计数和上报进度必须一起备份。
		for {
			n, err := applyPendingTraffic(tx, nil)
			if err != nil {
				return err
			}
			if n == 0 {
				break
			}
		}
		for _, rows := range []any{&b.Groups, &b.Rules, &b.GroupFolders, &b.GroupLinks, &b.RuleFolders, &b.RuleLinks, &b.Statistics} {
			if err := tx.Find(rows).Error; err != nil {
				return err
			}
		}
		return readTrafficPositions(tx, &b.TrafficOwner, &b.Streams)
	})
	if err != nil {
		return nil, errors.New("读取备份数据失败，请稍后重试")
	}
	if err := b.validate(); err != nil {
		return nil, err
	}
	return b, nil
}

// 节点收到接收确认后即移除本地批次。记录已接收的位置，避免恢复后重复计量，
// 不将暂存队列的原始内容作为可导入的数据。
func readTrafficPositions(tx *gorm.DB, owner *string, streams *[]model.TrafficStream) error {
	var kv model.KV
	if err := tx.Where("key = ?", "traffic-owner-v1").Limit(1).Find(&kv).Error; err != nil {
		return err
	}
	*owner = kv.Value
	return tx.Table("traffic_streams AS s").Select(`s.device_group_id, s.stream,
        MAX(s.through, COALESCE((SELECT MAX(i.sequence) FROM traffic_inboxes i
        WHERE i.device_group_id = s.device_group_id AND i.stream = s.stream), 0)) AS through`).
		Joins("JOIN device_groups g ON s.device_group_id = g.id").Find(streams).Error
}

func validTrafficID(id string) bool {
	data, err := hex.DecodeString(id)
	return err == nil && len(data) == 16
}

func (b *PanelBackup) validate() error {
	if b.Format != panelBackupFormat || b.Version != panelBackupVersion || b.CreatedAt.IsZero() || b.OwnerID <= 0 {
		return errors.New("请选择当前版本支持的 happyrelay JSON 备份文件")
	}
	if b.Groups == nil || b.Rules == nil || b.GroupFolders == nil || b.GroupLinks == nil ||
		b.RuleFolders == nil || b.RuleLinks == nil || b.Statistics == nil || b.Streams == nil {
		return errors.New("备份数据不完整")
	}
	if len(b.Groups) > model.MaxPlanGroups || len(b.Rules) > model.MaxPlanRules {
		return errors.New("备份中的节点或规则数量超出限制")
	}
	groups := make(map[uint]model.DeviceGroup, len(b.Groups))
	tokens := make(map[string]bool, len(b.Groups))
	for _, g := range b.Groups {
		if g.ID == 0 || groups[g.ID].ID != 0 || g.UID != b.OwnerID || strings.TrimSpace(g.Name) == "" ||
			strings.TrimSpace(g.Token) == "" || tokens[g.Token] || g.Type == "" || g.ValidateConfiguration() != nil || ValidatePortRange(g.PortRange) != nil || g.TrafficUsed < 0 {
			return fmt.Errorf("节点 #%d 的配置无效或重复", g.ID)
		}
		groups[g.ID] = g
		tokens[g.Token] = true
	}
	rules := make(map[uint]bool, len(b.Rules))
	ports := make(map[[2]int64][]model.ForwardRule, len(b.Rules))
	for _, r := range b.Rules {
		in, out := groups[uint(r.DeviceGroupIn)], groups[uint(r.DeviceGroupOut)]
		port := [2]int64{r.DeviceGroupIn, int64(r.ListenPort)}
		if r.ID == 0 || rules[r.ID] || r.UID != b.OwnerID || r.TrafficUsed < 0 || r.DeviceGroupOut < 0 ||
			checkDeviceGroupPolicy(in, out, r.DeviceGroupIn, r.DeviceGroupOut, true) != nil {
			return fmt.Errorf("规则 #%d 的节点关联无效或规则重复", r.ID)
		}
		if r.ListenPort < 1 || !IsPortAllowed(r.ListenPort, ParsePortRanges(in.PortRange)) {
			return fmt.Errorf("规则 #%d 的监听端口无效或重复", r.ID)
		}
		cfg := r.GetParsedConfig()
		if _, err := DecodeForwardConfig(r.Config, 0); err != nil || ValidateForwardTargets(cfg) != nil {
			return fmt.Errorf("规则 #%d 的转发配置无效", r.ID)
		}
		if err := validateSharedPort(r.ListenPort, cfg, ports[port]); err != nil {
			return fmt.Errorf("规则 #%d 的监听端口冲突: %w", r.ID, err)
		}
		rules[r.ID] = true
		ports[port] = append(ports[port], r)
	}
	groupFolders, ruleFolders := map[uint]bool{}, map[uint]bool{}
	for _, f := range b.GroupFolders {
		if f.ID == 0 || groupFolders[f.ID] {
			return errors.New("节点文件夹无效或重复")
		}
		groupFolders[f.ID] = true
	}
	for _, link := range b.GroupLinks {
		if !groupFolders[link.FolderID] || groups[link.DGID].ID == 0 {
			return errors.New("节点文件夹关联无效")
		}
	}
	for _, f := range b.RuleFolders {
		if f.ID == 0 || f.UID != b.OwnerID || ruleFolders[f.ID] {
			return errors.New("规则文件夹无效或重复")
		}
		ruleFolders[f.ID] = true
	}
	for _, link := range b.RuleLinks {
		if !ruleFolders[link.FolderID] || !rules[link.RuleID] {
			return errors.New("规则文件夹关联无效")
		}
	}
	for _, s := range b.Statistics {
		id, err := strconv.ParseInt(s.Key, 10, 64)
		if err != nil || id <= 0 || s.Number < 0 || (s.Type != "node_traffic" && (s.Type != userRawTrafficStatistic || id != b.OwnerID)) {
			return errors.New("流量统计数据无效")
		}
	}
	if (b.TrafficOwner != "" || len(b.Streams) != 0) && !validTrafficID(b.TrafficOwner) {
		return errors.New("主控流量计量标识无效")
	}
	counts := map[uint]int64{}
	for _, s := range b.Streams {
		counts[s.DeviceGroupID]++
		if groups[s.DeviceGroupID].ID == 0 || !validTrafficID(s.Stream) || s.Through > math.MaxInt64 ||
			counts[s.DeviceGroupID] > trafficAdmissionLimits.groupStreams || int64(len(b.Streams)) > trafficAdmissionLimits.streams {
			return errors.New("节点流量计量记录无效")
		}
	}
	return nil
}

// 同一主控回退配置时，节点仍在用原有序号上报。保留这些流已确认的最新位置。
func (b *PanelBackup) mergeTrafficPositions(current []model.TrafficStream) {
	streams := make(map[uint]map[string]int, len(b.Groups))
	for _, g := range b.Groups {
		streams[g.ID] = map[string]int{}
	}
	for i, s := range b.Streams {
		streams[s.DeviceGroupID][s.Stream] = i
	}
	for _, s := range current {
		positions := streams[s.DeviceGroupID]
		if positions == nil {
			continue
		}
		if i, ok := positions[s.Stream]; ok {
			b.Streams[i].Through = max(b.Streams[i].Through, s.Through)
		} else if int64(len(positions)) < trafficAdmissionLimits.groupStreams && int64(len(b.Streams)) < trafficAdmissionLimits.streams {
			positions[s.Stream] = len(b.Streams)
			b.Streams = append(b.Streams, s)
		}
	}
}

func replaceBackupRows[T any](tx *gorm.DB, rows []T) error {
	if err := tx.Where("1 = 1").Delete(new(T)).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.CreateInBatches(&rows, 1000).Error
}

func RestorePanelBackup(ctx context.Context, uid uint, b *PanelBackup) error {
	if err := b.validate(); err != nil {
		return err
	}
	// 仅恢复到当前面板的唯一账号，不能通过文件指定登录身份。
	var zeroTimeout []uint
	for i := range b.Groups {
		b.Groups[i].UID = int64(uid)
		if b.Groups[i].DownSec == 0 {
			zeroTimeout = append(zeroTimeout, b.Groups[i].ID)
		}
	}
	for i := range b.Rules {
		b.Rules[i].UID = int64(uid)
	}
	for i := range b.RuleFolders {
		b.RuleFolders[i].UID = int64(uid)
	}
	for i := range b.Statistics {
		if b.Statistics[i].Type == userRawTrafficStatistic {
			b.Statistics[i].Key = strconv.FormatUint(uint64(uid), 10)
		}
	}
	manager := GlobalNodeManager
	manager.pushMu.Lock()
	defer manager.pushMu.Unlock()
	var previousOwner string
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current []model.TrafficStream
		if err := readTrafficPositions(tx, &previousOwner, &current); err != nil {
			return err
		}
		if b.TrafficOwner == "" {
			b.TrafficOwner = previousOwner
		}
		if b.TrafficOwner == previousOwner {
			b.mergeTrafficPositions(current)
		}
		if err := tx.Where("1 = 1").Delete(&model.TrafficInbox{}).Error; err != nil {
			return err
		}
		if err := tx.Where("1 = 1").Delete(&model.ForwardRule{}).Error; err != nil {
			return err
		}
		if err := checkRuleQuotaTx(tx, int64(uid), len(b.Rules)); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.Groups); err != nil {
			return err
		}
		// GORM 对插入的零值会套用 down_sec 的默认值 30。
		if len(zeroTimeout) > 0 {
			if err := tx.Model(&model.DeviceGroup{}).Where("id IN ?", zeroTimeout).UpdateColumn("down_sec", 0).Error; err != nil {
				return err
			}
		}
		if len(b.Rules) != 0 {
			if err := tx.CreateInBatches(&b.Rules, 1000).Error; err != nil {
				return err
			}
		}
		if err := replaceBackupRows(tx, b.GroupFolders); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.GroupLinks); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.RuleFolders); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.RuleLinks); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.Statistics); err != nil {
			return err
		}
		if err := replaceBackupRows(tx, b.Streams); err != nil {
			return err
		}
		if b.TrafficOwner != previousOwner {
			if err := tx.Save(&model.KV{Key: "traffic-owner-v1", Value: b.TrafficOwner}).Error; err != nil {
				return err
			}
		}
		return model.ValidatePlanConfiguration(tx)
	})
	if err != nil {
		return errors.New("恢复失败，请检查备份数据和数据库状态。当前数据未更改。")
	}
	// 先撤销已删除或令牌变化的连接，再让保留的节点重新接收规则。
	keep := indexPlanSnapshot(nil, b.Groups, nil)
	if previousOwner != b.TrafficOwner {
		clear(keep.groups)
	}
	manager.prunePlanNodes(keep)
	manager.ScheduleAllRulePlans()
	return nil
}
