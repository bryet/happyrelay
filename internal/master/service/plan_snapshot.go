package service

import (
	"context"
	"database/sql"
	"time"

	"gorm.io/gorm"
	"hyperrelay/internal/master/model"
)

// Compilation guards count paused configuration too. These are compile-time
// bounds on one configuration snapshot, not DB write admission or exact RSS.
const (
	maxPlanRules     = model.MaxPlanRules
	maxPlanGroups    = model.MaxPlanGroups
	maxPlanUsers     = model.MaxPlanUsers
	maxPlanTextBytes = model.MaxPlanTextBytes
)

var errPlanSnapshotLimit = model.ErrPlanConfigurationLimit

// A snapshot is request-owned, never cached by version. Indexes point into its
// own rows and become unreachable together after compilation/publication.
type planSnapshot struct {
	rules   []model.ForwardRule
	groups  map[uint]model.DeviceGroup
	users   map[int64]model.User
	ingress map[uint][]model.ForwardRule
	egress  map[uint][]model.ForwardRule
}

func loadPlanSnapshot(db *gorm.DB) (*planSnapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var rules []model.ForwardRule
	var groups []model.DeviceGroup
	var users []model.User
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := model.CheckPlanStorageBudget(tx); err != nil {
			return err
		}
		// Select only fields used by compilation; passwords, account notes, device
		// metadata and billing persistence fields never enter this snapshot.
		for _, load := range []func() error{
			func() error {
				return tx.Select("id,name,uid,paused,listen_port,device_group_in,device_group_out,config").Order("id ASC").Limit(maxPlanRules + 1).Find(&rules).Error
			},
			func() error {
				return tx.Select("id,type,uid,token,connect_host,config,down_sec,fallback_group,access_mode,allowed_user_ids,allowed_in,allowed_out,port_range").Order("id ASC").Limit(maxPlanGroups + 1).Find(&groups).Error
			},
			func() error {
				return tx.Select("id,admin,speed_limit,ip_limit,connection_limit,banned").Order("id ASC").Limit(maxPlanUsers + 1).Find(&users).Error
			},
		} {
			if err := load(); err != nil {
				return err
			}
		}
		if len(rules) > maxPlanRules || len(groups) > maxPlanGroups || len(users) > maxPlanUsers {
			return errPlanSnapshotLimit
		}
		return nil
	}, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, err
	}
	return indexPlanSnapshot(rules, groups, users), nil
}

func (s *planSnapshot) ruleDeviceError(r model.ForwardRule) string {
	if r.UID <= 0 {
		return "missing rule owner"
	}
	in := s.groups[uint(r.DeviceGroupIn)]
	out := s.groups[uint(r.DeviceGroupOut)]
	if r.UID > 0 {
		user, exists := s.users[r.UID]
		if !exists || checkForwardDeviceAccess(&user, r.UID, in, "入口") != nil ||
			(r.DeviceGroupOut > 0 && checkForwardDeviceAccess(&user, r.UID, out, "出口") != nil) {
			return "device group access revoked"
		}
	}
	if err := checkDeviceGroupPolicy(in, out, r.DeviceGroupIn, r.DeviceGroupOut, true); err != nil {
		return "device group routing policy disallows this rule"
	}
	if !IsPortAllowed(r.ListenPort, ParsePortRanges(in.PortRange)) {
		return "listen port outside the current ingress range"
	}
	return ""
}

func (s *planSnapshot) fallbackAllowed(r model.ForwardRule, primary, fallback model.DeviceGroup) bool {
	if !fallback.IsOutbound() || fallback.ID == primary.ID {
		return false
	}
	if primary.IsSingleTunnel() && fallback.IsSingleTunnel() && fallback.UID != primary.UID {
		return false
	}
	in := s.groups[uint(r.DeviceGroupIn)]
	if r.UID > 0 {
		user, exists := s.users[r.UID]
		if !exists || checkForwardDeviceAccess(&user, r.UID, fallback, "出口") != nil {
			return false
		}
	}
	return checkDeviceGroupPolicy(in, fallback, r.DeviceGroupIn, int64(fallback.ID), true) == nil
}

func indexPlanSnapshot(rules []model.ForwardRule, groups []model.DeviceGroup, users []model.User) *planSnapshot {
	s := &planSnapshot{rules: rules, groups: make(map[uint]model.DeviceGroup, len(groups)), users: make(map[int64]model.User, len(users)), ingress: make(map[uint][]model.ForwardRule), egress: make(map[uint][]model.ForwardRule)}
	for _, g := range groups {
		s.groups[g.ID] = g
	}
	for _, u := range users {
		s.users[int64(u.ID)] = u
	}
	for _, r := range rules {
		s.ingress[uint(r.DeviceGroupIn)] = append(s.ingress[uint(r.DeviceGroupIn)], r)
		s.egress[uint(r.DeviceGroupOut)] = append(s.egress[uint(r.DeviceGroupOut)], r)
	}
	return s
}
