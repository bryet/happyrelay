package model

import (
	"encoding/json"
	"errors"
	"math"
	"strings"

	"gorm.io/gorm"
	"hyperrelay/pkg/protocol"
)

const (
	MaxPlanRules     = 16384
	MaxPlanGroups    = 4096
	MaxPlanUsers     = 65536
	MaxPlanTextBytes = 32 << 20
)

var ErrPlanConfigurationLimit = errors.New("configuration exceeds plan admission budget")

// Used by both writes and the read-only compiler transaction. Paused rows are
// deliberately included. SQL lengths precede materializing configuration text.
func CheckPlanStorageBudget(tx *gorm.DB) error {
	textBytes := int64(0)
	for _, table := range []struct {
		model any
		limit int
		text  []string
	}{
		{&ForwardRule{}, MaxPlanRules, []string{"name", "config"}},
		{&DeviceGroup{}, MaxPlanGroups, []string{"type", "token", "connect_host", "config", "access_mode", "allowed_user_ids", "allowed_in", "allowed_out", "port_range"}},
		{&User{}, MaxPlanUsers, nil},
	} {
		var count int64
		if err := tx.Model(table.model).Count(&count).Error; err != nil {
			return err
		}
		if count > int64(table.limit) {
			return ErrPlanConfigurationLimit
		}
		if len(table.text) == 0 {
			continue
		}
		expr := make([]string, len(table.text))
		for i, col := range table.text {
			if tx.Dialector.Name() == "sqlite" {
				col = "CAST(" + col + " AS BLOB)"
			}
			expr[i] = "COALESCE(length(" + col + "),0)"
		}
		var size int64
		if err := tx.Model(table.model).Select("COALESCE(SUM(" + strings.Join(expr, "+") + "),0)").Scan(&size).Error; err != nil {
			return err
		}
		if size > MaxPlanTextBytes-textBytes {
			return ErrPlanConfigurationLimit
		}
		textBytes += size
	}
	return nil
}

func planConfigObject(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return true
	}
	var object map[string]json.RawMessage
	return json.Unmarshal([]byte(raw), &object) == nil && object != nil
}

// Application writes use GORM transactions. Validation runs after mutation but
// before commit, against that same transaction, so a rejected Save/Updates/bulk
// mutation cannot leave an over-budget row persisted. Billing-only maps bypass
// this configuration scan and retain their existing short transaction behavior.
func InstallPlanAdmission(db *gorm.DB) error {
	const name = "hyperrelay:plan_admission"
	if db.Callback().Create().Get(name) != nil {
		return nil
	}
	wanted := func(tx *gorm.DB, create bool) bool {
		switch tx.Statement.Table {
		case "users":
			return create
		case "forward_rules", "device_groups":
			if create {
				return true
			}
			if changes, ok := tx.Statement.Dest.(map[string]interface{}); ok {
				for column := range changes {
					switch strings.ToLower(column) {
					case "config", "name", "listen_port", "device_group_in", "device_group_out", "uid", "type", "token", "connect_host", "fallback_group", "access_mode", "allowed_user_ids":
						return true
					}
				}
				return false
			}
			return true
		}
		return false
	}
	before := func(create bool) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			if tx.Error == nil && !tx.DryRun && wanted(tx, create) {
				if _, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok {
					tx.AddError(errors.New("configuration writes require a transaction"))
				}
			}
		}
	}
	after := func(create bool) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			if tx.Error != nil || tx.DryRun || !wanted(tx, create) {
				return
			}
			q := tx.Session(&gorm.Session{NewDB: true})
			if tx.Statement.Table == "users" {
				var count int64
				if err := q.Model(&User{}).Count(&count).Error; err != nil {
					tx.AddError(err)
				} else if count > MaxPlanUsers {
					tx.AddError(ErrPlanConfigurationLimit)
				}
				return
			}
			tx.AddError(ValidatePlanConfiguration(q))
		}
	}
	if err := db.Callback().Create().Before("gorm:before_create").Register(name+":transaction", before(true)); err != nil {
		return err
	}
	if err := db.Callback().Create().After("gorm:after_create").Before("gorm:commit_or_rollback_transaction").Register(name, after(true)); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:before_update").Register(name+":transaction", before(false)); err != nil {
		return err
	}
	if err := db.Callback().Update().After("gorm:after_update").Before("gorm:commit_or_rollback_transaction").Register(name, after(false)); err != nil {
		return err
	}
	return nil
}

// Conservative per-node wire estimates reserve maximum admitted route fields,
// not a throughput or exact memory capacity. Actual compiled output is checked
// again. This prevents saved paused rules from expanding beyond control bounds
// when resumed or when a peer's address/authorization becomes available.
func ValidatePlanConfiguration(tx *gorm.DB) error {
	if err := CheckPlanStorageBudget(tx); err != nil {
		return err
	}
	var rows []DeviceGroup
	var rules []ForwardRule
	// Group names are not compiler snapshot fields, so check their independent
	// per-field byte bound before loading them for management admission.
	length := "length(name)"
	if tx.Dialector.Name() == "sqlite" {
		length = "length(CAST(name AS BLOB))"
	}
	var largestName int64
	if err := tx.Model(&DeviceGroup{}).Select("COALESCE(MAX(" + length + "),0)").Scan(&largestName).Error; err != nil {
		return err
	}
	if largestName > protocol.MaxConfigNameBytes {
		return ErrPlanConfigurationLimit
	}
	if err := tx.Select("id,name,type,uid,token,connect_host,config,fallback_group").Limit(MaxPlanGroups + 1).Find(&rows).Error; err != nil {
		return err
	}
	if err := tx.Select("id,name,device_group_in,device_group_out,config").Limit(MaxPlanRules + 1).Find(&rules).Error; err != nil {
		return err
	}
	groups := make(map[uint]DeviceGroup, len(rows))
	for _, g := range rows {
		if err := g.ValidateConfiguration(); err != nil {
			return err
		}
		if len(g.Config) > protocol.MaxConfigBytes || len(g.Name) > protocol.MaxConfigNameBytes || len(g.Type) > 128 || len(g.Token) > 256 || len(g.ConnectHost) > 512 || !planConfigObject(g.Config) {
			return ErrPlanConfigurationLimit
		}
		cfg := g.GetParsedConfig()
		if len(cfg.Protocol) > 64 || len(cfg.OutboundType) > 64 || len(cfg.OutboundConfig) > protocol.MaxConfigBytes {
			return ErrPlanConfigurationLimit
		}
		groups[g.ID] = g
	}
	type nodeBudget struct {
		bytes, refs, grants int
		ids                 map[uint]bool
	}
	budgets := map[uint]*nodeBudget{}
	get := func(id uint) *nodeBudget {
		b := budgets[id]
		if b == nil {
			g := groups[id]
			cfg := g.GetParsedConfig()
			policy, _ := json.Marshal(protocol.OutboundPolicy{Type: cfg.OutboundType, Link: cfg.OutboundConfig})
			b = &nodeBudget{bytes: (64 << 10) + len(policy), ids: map[uint]bool{}}
			budgets[id] = b
		}
		return b
	}
	add := func(id, scope uint, bytes, refs int, grant bool) error {
		if id == 0 {
			return nil
		}
		b := get(id)
		b.bytes += bytes
		b.refs += refs
		if grant {
			b.grants++
		} else {
			if b.ids[scope] {
				return errors.New("colliding generated rule identity")
			}
			b.ids[scope] = true
		}
		if b.bytes > protocol.MaxControlBytes || b.refs > protocol.MaxPlanTargetRefs || b.grants > protocol.MaxPlanGrants || len(b.ids) > protocol.MaxNodeRules {
			return ErrPlanConfigurationLimit
		}
		return nil
	}
	for _, r := range rules {
		if len(r.Config) > protocol.MaxConfigBytes || len(r.Name) > protocol.MaxConfigNameBytes || !planConfigObject(r.Config) {
			return ErrPlanConfigurationLimit
		}
		cfg := r.GetParsedConfig()
		if len(cfg.Targets) > protocol.MaxRuleTargets || len(cfg.TargetHost) > 512 || len(cfg.Protocol) > 32 || len(cfg.TunnelType) > 64 || len(cfg.DestPolicy) > 64 {
			return ErrPlanConfigurationLimit
		}
		for _, target := range cfg.Targets {
			if len(target) > 512 {
				return ErrPlanConfigurationLimit
			}
		}
		self := groups[uint(r.DeviceGroupIn)]
		selfCfg := self.GetParsedConfig()
		item := protocol.RuleItem{ID: r.ID, Name: r.Name, ListenPort: 65535, TargetHost: cfg.TargetHost, TargetPort: 65535, Targets: cfg.Targets, Protocol: cfg.Protocol, DestPolicy: cfg.DestPolicy, TunnelType: strings.Repeat("x", 64), TunnelAddr: strings.Repeat("x", 512), TunnelEpoch: strings.Repeat("x", 256), TunnelPeerKey: strings.Repeat("x", 128), RouteError: strings.Repeat("x", 256), OutboundType: strings.Repeat("x", 64), UserID: math.MaxInt64, UserLimits: protocol.PolicyLimits{SpeedLimit: math.MaxInt64, IPLimit: math.MaxInt, ConnectionLimit: math.MaxInt64}, SpeedLimit: math.MaxInt64, IPLimit: math.MaxInt, ConnectionLimit: math.MaxInt64, AcceptProxyProtocol: 1, ProxyProtocol: 3}
		if r.DeviceGroupOut <= 0 {
			item.OutboundConfig = selfCfg.OutboundConfig
		}
		encoded, _ := json.Marshal(item)
		if err := add(uint(r.DeviceGroupIn), r.ID, len(encoded)+1, len(cfg.Targets), false); err != nil {
			return err
		}
		out, exists := groups[uint(r.DeviceGroupOut)]
		if !exists {
			continue
		}
		grant, _ := json.Marshal(protocol.TunnelGrant{Scope: r.ID, Peer: strings.Repeat("x", 128), Protocol: cfg.Protocol, Targets: cfg.Targets, ExpiresAt: math.MaxInt64})
		if !out.IsOutbound() {
			continue
		}
		if err := add(out.ID, r.ID, len(grant)+1, len(cfg.Targets), true); err != nil {
			return err
		}
		if out.FallbackGroup > 0 && uint(out.FallbackGroup) != out.ID {
			if err := add(uint(out.FallbackGroup), r.ID, len(grant)+1, len(cfg.Targets), true); err != nil {
				return err
			}
		}
	}
	return nil
}

func CreateDeviceGroupWithPlan(db *gorm.DB, group *DeviceGroup) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(group).Error
	})
}
func UpdateDeviceGroupWithPlan(db *gorm.DB, group *DeviceGroup, updates map[string]interface{}) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(group).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.First(group, group.ID).Error; err != nil {
			return err
		}
		return nil
	})
}
