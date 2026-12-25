package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"happyrelay/internal/master/model"
	"happyrelay/pkg/forwarder"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrForwardFolder         = errors.New("分组不存在或无权使用")
	ErrTLSInboundUnsupported = errors.New("当前节点不支持 TLS 入站规则")
	ErrTLSInboundRequired    = errors.New("当前入口节点要求必须启用 TLS 入站规则")
	ErrForwardDestination    = errors.New("目标地址必须包含主机和 1–65535 范围内的端口")
	ErrRuleNotFound          = errors.New("规则不存在")
	ErrRuleUnauthorized      = errors.New("无权操作该规则")
	ErrPortInUse             = errors.New("该入口节点的端口已被占用，请更换端口")
	ErrPortExhausted         = errors.New("入口节点在允许的端口范围内已无可用端口")
)

// ValidateForwardDestination 校验转发目标地址
func ValidateForwardDestination(raw string) error {
	host, port, err := net.SplitHostPort(strings.TrimSpace(raw))
	number, numberErr := strconv.ParseUint(port, 10, 16)
	if err != nil || numberErr != nil || number == 0 || host == "" || strings.ContainsAny(host, " /\\\t\r\n") {
		return ErrForwardDestination
	}
	if ip, parseErr := netip.ParseAddr(host); parseErr == nil && forwarder.AlwaysDeniedDestination(ip) {
		return forwarder.ErrDestinationDenied
	}
	return nil
}

// ValidateForwardInput 校验规则配置结构
func ValidateForwardInput(input map[string]interface{}, depth int) error {
	if depth > 5 {
		return errors.New("规则配置嵌套过深")
	}
	if raw, ok := input["accept_proxy_protocol"]; ok && raw != float64(0) && raw != float64(1) {
		return errors.New("accept_proxy_protocol 必须为 0 或 1")
	}
	if tlsRaw, hasTLS := input["tls"]; hasTLS && tlsRaw != nil {
		if _, _, err := model.ParseTLSInboundList(tlsRaw); err != nil {
			return err
		}
	}
	switch raw := input["config"].(type) {
	case string:
		if strings.TrimSpace(raw) != "" {
			if _, err := DecodeForwardConfig(raw, depth+1); err != nil {
				return err
			}
		}
	case map[string]interface{}:
		if err := ValidateForwardInput(raw, depth+1); err != nil {
			return err
		}
	}
	for _, field := range []string{"dest", "targets"} {
		switch targets := input[field].(type) {
		case nil:
		case []interface{}:
			for _, value := range targets {
				target, ok := value.(string)
				if !ok || ValidateForwardDestination(target) != nil {
					return ErrForwardDestination
				}
			}
		case []string:
			for _, target := range targets {
				if ValidateForwardDestination(target) != nil {
					return ErrForwardDestination
				}
			}
		case string:
			for _, target := range strings.Split(targets, "\n") {
				if strings.TrimSpace(target) != "" && ValidateForwardDestination(target) != nil {
					return ErrForwardDestination
				}
			}
		default:
			return ErrForwardDestination
		}
	}
	if port, ok := input["target_port"]; ok {
		number, ok := port.(float64)
		if !ok || number < 1 || number > 65535 || number != float64(int(number)) {
			return ErrForwardDestination
		}
	}
	return nil
}

// DecodeForwardConfig 解析转发规则高级 JSON 配置
func DecodeForwardConfig(raw string, depth int) (map[string]interface{}, error) {
	var input map[string]interface{}
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	if json.Unmarshal([]byte(raw), &input) != nil || input == nil {
		return nil, errors.New("规则配置必须是有效的 JSON 对象")
	}
	return input, ValidateForwardInput(input, depth)
}

// ValidateForwardTargets 校验 ForwardRuleConfig 中 targets 的合法性
func ValidateForwardTargets(config *model.ForwardRuleConfig) error {
	if len(config.Targets) == 0 {
		if config.TargetPort < 1 || config.TargetPort > 65535 {
			return ErrForwardDestination
		}
		return ValidateForwardDestination(net.JoinHostPort(config.TargetHost, strconv.Itoa(config.TargetPort)))
	}
	for _, target := range config.Targets {
		if err := ValidateForwardDestination(target); err != nil {
			return err
		}
	}
	return nil
}

// RuleDTO 规则出参展示实体
type RuleDTO struct {
	model.ForwardRule
	DisplayName      string `json:"display_name"`
	DisplayTraffic   string `json:"display_traffic"`
	DisplayUpdatedAt string `json:"display_updated_at"`
}

// ForwardRuleSaveRequest 转发规则创建与更新强类型请求体 (Station 6)
type ForwardRuleSaveRequest struct {
	Name                string      `json:"name"`
	ListenPort          int         `json:"listen_port"`
	ConnectPort         *int        `json:"connect_port"`
	DeviceGroupIn       int64       `json:"device_group_in"`
	DeviceGroupOut      *int64      `json:"device_group_out"`
	Paused              *bool       `json:"paused"`
	Config              interface{} `json:"config"`
	Protocol            string      `json:"protocol"`
	Strategy            string      `json:"strategy"`
	TargetHost          string      `json:"target_host"`
	TargetPort          int         `json:"target_port"`
	Targets             interface{} `json:"targets"`
	Dest                interface{} `json:"dest"`
	SNI                 string      `json:"sni"`
	TLS                 interface{} `json:"tls"`
	AcceptProxyProtocol interface{} `json:"accept_proxy_protocol"`
	ProxyProtocol       interface{} `json:"proxy_protocol"`
	Note                string      `json:"note"`
}

// ToMap 将请求体转换为配置字典
func (r *ForwardRuleSaveRequest) ToMap() map[string]interface{} {
	m := make(map[string]interface{})
	if r.Name != "" {
		m["name"] = r.Name
	}
	if r.ListenPort > 0 {
		m["listen_port"] = float64(r.ListenPort)
	}
	if r.DeviceGroupIn > 0 {
		m["device_group_in"] = float64(r.DeviceGroupIn)
	}
	if r.DeviceGroupOut != nil {
		m["device_group_out"] = float64(*r.DeviceGroupOut)
	}
	if r.Paused != nil {
		m["paused"] = *r.Paused
	}
	if r.Protocol != "" {
		m["protocol"] = r.Protocol
	}
	if r.Strategy != "" {
		m["strategy"] = r.Strategy
	}
	if r.TargetHost != "" {
		m["target_host"] = r.TargetHost
	}
	if r.TargetPort > 0 {
		m["target_port"] = float64(r.TargetPort)
	}
	if r.Targets != nil {
		m["targets"] = r.Targets
	}
	if r.Dest != nil {
		m["dest"] = r.Dest
	}
	if r.SNI != "" {
		m["sni"] = r.SNI
	}
	if r.TLS != nil {
		m["tls"] = r.TLS
	}
	if r.AcceptProxyProtocol != nil {
		m["accept_proxy_protocol"] = r.AcceptProxyProtocol
	}
	if r.ProxyProtocol != nil {
		m["proxy_protocol"] = r.ProxyProtocol
	}
	if r.Note != "" {
		m["note"] = r.Note
	}
	if r.Config != nil {
		m["config"] = r.Config
	}
	return m
}

// ForwardRuleService 转发规则领域服务接口 (Station 6)
type ForwardRuleService interface {
	ListRules(ctx context.Context, user *model.User, folderIDStr, idQuery string, filters map[string][]string, orderCol, descend string, page, size int) ([]RuleDTO, int64, error)
	SearchRules(ctx context.Context, user *model.User, req SearchRuleRequest) ([]RuleDTO, error)
	CreateRule(ctx context.Context, user *model.User, folderID uint, req ForwardRuleSaveRequest) (*model.ForwardRule, error)
	UpdateRule(ctx context.Context, user *model.User, ruleID int, req ForwardRuleSaveRequest) (*model.ForwardRule, error)
	DeleteRules(ctx context.Context, user *model.User, ruleIDs []int) error
	ResetTraffic(ctx context.Context, user *model.User, ruleIDs []uint) error
	DiagnoseRule(ctx context.Context, user *model.User, ruleID uint64) (map[string]interface{}, error)
	BatchCreateRules(ctx context.Context, user *model.User, folderID uint, req BatchCreateRequest) (int, int, error)
	BatchUpdateRules(ctx context.Context, user *model.User, items []BatchUpdateItem) error
	BatchChangeRules(ctx context.Context, user *model.User, req BatchChangeRequest) (int, int, error)
	ListRuleFolders(ctx context.Context, user *model.User) ([]RuleFolderItem, int64, error)
	SaveRuleFolder(ctx context.Context, user *model.User, id uint, name string) error
	DeleteRuleFolders(ctx context.Context, user *model.User, ids []uint) error
	BindRulesToFolder(ctx context.Context, user *model.User, folderID uint, itemIDs []uint) error
}

type forwardRuleService struct{}

var DefaultForwardRuleService ForwardRuleService = &forwardRuleService{}

func checkRuleQuotaTx(tx *gorm.DB, ownerUID int64, additionalCount int) error {
	var account model.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&account, ownerUID).Error; err != nil {
		return errors.New("用户不存在")
	}
	if account.MaxRules <= 0 {
		return nil
	}
	var currentCount int64
	if err := tx.Model(&model.ForwardRule{}).Where("uid = ?", ownerUID).Count(&currentCount).Error; err != nil {
		return err
	}
	if currentCount+int64(additionalCount) > account.MaxRules {
		return fmt.Errorf("已达到最大规则数限制 (%d/%d)，请删除无用规则或调整技术策略", currentCount, account.MaxRules)
	}
	return nil
}

func forwardConfigFromMap(input map[string]interface{}) *model.ForwardRuleConfig {
	config := model.ParseForwardRuleConfig("")
	config.MergeWithMap(input)
	return config
}

func validateRuleTLSInboundPolicy(inDG model.DeviceGroup, ruleCfg *model.ForwardRuleConfig) error {
	policy := inDG.GetParsedConfig().TLSInboundPolicy
	hasTLS := ruleCfg != nil && len(ruleCfg.TLS) > 0
	if hasTLS && policy == 0 {
		return ErrTLSInboundUnsupported
	}
	if !hasTLS && policy == 2 {
		return ErrTLSInboundRequired
	}
	if hasTLS && strings.EqualFold(ruleCfg.Protocol, "udp") {
		return errors.New("TLS 入站规则不支持纯 UDP 协议，请使用 TCP")
	}
	return nil
}

func checkPortAndSNIConflictTx(tx *gorm.DB, inDG model.DeviceGroup, excludeRuleID uint, listenPort int, ruleCfg *model.ForwardRuleConfig) error {
	q := tx.Model(&model.ForwardRule{}).Where("device_group_in = ? AND listen_port = ?", inDG.ID, listenPort)
	if excludeRuleID > 0 {
		q = q.Where("id != ?", excludeRuleID)
	}
	var samePort []model.ForwardRule
	if err := q.Select("id, config").Find(&samePort).Error; err != nil {
		return err
	}
	return validateSharedPort(listenPort, ruleCfg, samePort)
}

func validateSharedPort(listenPort int, ruleCfg *model.ForwardRuleConfig, samePort []model.ForwardRule) error {
	if len(samePort) == 0 {
		return nil
	}
	if ruleCfg == nil || len(ruleCfg.TLS) == 0 {
		return ErrPortInUse
	}
	newSNIs := make(map[string]bool, len(ruleCfg.TLS))
	for _, entry := range ruleCfg.TLS {
		newSNIs[model.NormalizeTLSInboundSNI(entry.SNI)] = true
	}
	for _, ex := range samePort {
		exCfg := ex.GetParsedConfig()
		if len(exCfg.TLS) == 0 {
			return ErrPortInUse
		}
		if exCfg.AcceptProxyProtocol != ruleCfg.AcceptProxyProtocol {
			return errors.New("同端口共享 TLS 入站的规则必须保持一致的 Proxy Protocol 接收设置")
		}
		for _, exEntry := range exCfg.TLS {
			sni := model.NormalizeTLSInboundSNI(exEntry.SNI)
			if newSNIs[sni] {
				label := sni
				if label == "" {
					label = "*"
				}
				return fmt.Errorf("端口 %d 上的 TLS SNI (%s) 已被规则 #%d 占用", listenPort, label, ex.ID)
			}
		}
	}
	return nil
}

// CreateRule 创建转发规则并执行配额、节点策略、端口和下发校验。
func (s *forwardRuleService) CreateRule(ctx context.Context, user *model.User, folderID uint, req ForwardRuleSaveRequest) (*model.ForwardRule, error) {
	if user == nil || user.Banned {
		return nil, ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	name := req.Name
	listenPort := req.ListenPort
	deviceGroupIn := req.DeviceGroupIn
	var deviceGroupOut int64
	if req.DeviceGroupOut != nil {
		deviceGroupOut = *req.DeviceGroupOut
	}
	if deviceGroupOut < 0 {
		return nil, errors.New("出口设备组无效")
	}
	connectPort := 0
	if req.ConnectPort != nil {
		if *req.ConnectPort < 0 || *req.ConnectPort > 65535 {
			return nil, errors.New("入口连接端口必须为 1–65535，或留空")
		}
		connectPort = *req.ConnectPort
	}

	// 1. 配额校验
	if err := checkRuleQuotaTx(model.DB.WithContext(ctx), ownerUID, 1); err != nil {
		return nil, err
	}

	// 2. 节点访问策略校验
	if err := CheckDeviceGroupAvailability(user, deviceGroupIn, "入口"); err != nil {
		return nil, err
	}
	if err := CheckDeviceGroupAvailability(user, deviceGroupOut, "出口"); err != nil {
		return nil, err
	}

	// 3. 校验设备组配对策略
	if err := ValidateDeviceGroupPolicy(user, deviceGroupIn, deviceGroupOut); err != nil {
		return nil, err
	}

	reqMap := req.ToMap()
	// 规范化配置模型
	if err := ValidateForwardInput(reqMap, 0); err != nil {
		return nil, err
	}
	ruleCfg := forwardConfigFromMap(reqMap)
	if err := ValidateForwardTargets(ruleCfg); err != nil {
		return nil, err
	}

	paused := false
	if req.Paused != nil {
		paused = *req.Paused
	}
	var rule model.ForwardRule
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := checkRuleQuotaTx(tx, ownerUID, 1); err != nil {
			return err
		}
		var inDG model.DeviceGroup
		if deviceGroupIn > 0 {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inDG, deviceGroupIn).Error; err != nil {
				return err
			}
		}
		if err := validateRuleTLSInboundPolicy(inDG, ruleCfg); err != nil {
			return err
		}
		intervals := ParsePortRanges(inDG.PortRange)
		chosenPort := listenPort
		if chosenPort != 0 {
			if chosenPort < 1 || chosenPort > 65535 || !IsPortAllowed(chosenPort, intervals) {
				return fmt.Errorf("端口 %d 不在入口节点允许的端口范围 [%s] 内", chosenPort, inDG.PortRange)
			}
		} else {
			chosenPort = allocatePortTx(tx, deviceGroupIn, inDG.PortRange)
			if chosenPort <= 0 {
				return ErrPortExhausted
			}
		}
		if err := checkPortAndSNIConflictTx(tx, inDG, 0, chosenPort, ruleCfg); err != nil {
			return err
		}
		ruleName := strings.TrimSpace(name)
		if ruleName == "" {
			ruleName = fmt.Sprintf("规则-%d", chosenPort)
		}
		rule = model.ForwardRule{
			Name:           ruleName,
			UID:            ownerUID,
			Paused:         paused,
			ListenPort:     chosenPort,
			ConnectPort:    connectPort,
			DeviceGroupIn:  deviceGroupIn,
			DeviceGroupOut: deviceGroupOut,
			Config:         ruleCfg.ToJSON(),
			Status:         "normal",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		if folderID > 0 {
			if err := CheckForwardFolder(tx, rule.UID, folderID); err != nil {
				return err
			}
		}
		if err := tx.Create(&rule).Error; err != nil {
			return fmt.Errorf("创建规则失败: %w", err)
		}
		if folderID > 0 {
			if err := tx.Create(&model.ForwardRuleFolderRel{FolderID: folderID, RuleID: rule.ID}).Error; err != nil {
				return fmt.Errorf("创建规则失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	GlobalNodeManager.PushRulesForForwardRule(&rule)
	return &rule, nil
}

// UpdateRule 更新已有转发规则
func (s *forwardRuleService) UpdateRule(ctx context.Context, user *model.User, ruleID int, req ForwardRuleSaveRequest) (*model.ForwardRule, error) {
	var rule model.ForwardRule
	if err := model.DB.WithContext(ctx).First(&rule, ruleID).Error; err != nil {
		return nil, ErrRuleNotFound
	}

	if user == nil || user.Banned || rule.UID != int64(user.ID) {
		return nil, ErrRuleUnauthorized
	}
	reqMap := req.ToMap()
	oldRule := rule
	if req.ConnectPort != nil {
		if *req.ConnectPort < 0 || *req.ConnectPort > 65535 {
			return nil, errors.New("入口连接端口必须为 1–65535，或留空")
		}
		rule.ConnectPort = *req.ConnectPort
	}

	if err := ValidateForwardInput(reqMap, 0); err != nil {
		return nil, err
	}
	if req.Name != "" {
		trimmed := strings.TrimSpace(req.Name)
		if trimmed != "" {
			rule.Name = trimmed
		}
	}
	if req.Paused != nil {
		rule.Paused = *req.Paused
	}

	newDGI := rule.DeviceGroupIn
	if req.DeviceGroupIn > 0 {
		newDGI = req.DeviceGroupIn
		if err := CheckDeviceGroupAvailability(user, newDGI, "入口"); err != nil {
			return nil, err
		}
	}

	newDGO := rule.DeviceGroupOut
	if req.DeviceGroupOut != nil {
		newDGO = *req.DeviceGroupOut
		if newDGO < 0 {
			return nil, errors.New("出口设备组无效")
		}
		if err := CheckDeviceGroupAvailability(user, newDGO, "出口"); err != nil {
			return nil, err
		}
	}

	// 校验设备组策略
	if err := ValidateDeviceGroupPolicy(user, newDGI, newDGO); err != nil {
		return nil, err
	}
	rule.DeviceGroupIn = newDGI
	rule.DeviceGroupOut = newDGO

	checkPort := rule.ListenPort
	portSpecified := false
	if req.ListenPort != 0 {
		checkPort = req.ListenPort
		portSpecified = true
	}

	ruleCfg := rule.GetParsedConfig()
	ruleCfg.MergeWithMap(reqMap)
	if _, configChanged := reqMap["config"]; configChanged || req.Dest != nil || req.TargetHost != "" || req.TargetPort > 0 {
		if err := ValidateForwardTargets(ruleCfg); err != nil {
			return nil, err
		}
	}
	rule.Config = ruleCfg.ToJSON()

	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inDG model.DeviceGroup
		if rule.DeviceGroupIn > 0 {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inDG, rule.DeviceGroupIn).Error; err != nil {
				return err
			}
		}
		if err := validateRuleTLSInboundPolicy(inDG, ruleCfg); err != nil {
			return err
		}
		_, configChanged := reqMap["config"]
		_, tlsChanged := reqMap["tls"]
		_, appChanged := reqMap["accept_proxy_protocol"]
		if (newDGI != oldRule.DeviceGroupIn) || portSpecified {
			intervals := ParsePortRanges(inDG.PortRange)
			if checkPort < 1 || checkPort > 65535 || !IsPortAllowed(checkPort, intervals) {
				return fmt.Errorf("端口 %d 不在入口节点允许的端口范围 [%s] 内", checkPort, inDG.PortRange)
			}
		}
		if (newDGI != oldRule.DeviceGroupIn) || portSpecified || configChanged || tlsChanged || appChanged {
			if err := checkPortAndSNIConflictTx(tx, inDG, rule.ID, checkPort, ruleCfg); err != nil {
				return err
			}
			rule.ListenPort = checkPort
		}
		if err := tx.Save(&rule).Error; err != nil {
			return fmt.Errorf("规则保存失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	GlobalNodeManager.PushRulesForForwardRule(&oldRule)
	GlobalNodeManager.PushRulesForForwardRule(&rule)
	return &rule, nil
}

// DeleteRules 批量删除转发规则
func (s *forwardRuleService) DeleteRules(ctx context.Context, user *model.User, ruleIDs []int) error {
	if user == nil || user.Banned {
		return ErrRuleUnauthorized
	}
	if len(ruleIDs) == 0 {
		return errors.New("请先选择要删除的规则")
	}

	var removed []model.ForwardRule
	err := model.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&model.ForwardRule{}).Where("id IN ?", ruleIDs)
		query = query.Where("uid = ?", user.ID)
		if err := query.Select("id", "device_group_in", "device_group_out").Find(&removed).Error; err != nil || len(removed) == 0 {
			return err
		}
		deleted := make([]uint, 0, len(removed))
		for _, rule := range removed {
			deleted = append(deleted, rule.ID)
		}
		if err := tx.Where("rule_id IN ?", deleted).Delete(&model.ForwardRuleFolderRel{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", deleted).Delete(&model.ForwardRule{}).Error
	})
	if err != nil {
		return err
	}
	ingress := make(map[uint]struct{})
	refreshEgress := false
	for _, rule := range removed {
		if rule.DeviceGroupIn > 0 {
			ingress[uint(rule.DeviceGroupIn)] = struct{}{}
		}
		refreshEgress = refreshEgress || rule.DeviceGroupOut > 0
	}
	for group := range ingress {
		if len(ingress) == 1 {
			GlobalNodeManager.PushRulesForDeviceGroup(group)
		} else {
			GlobalNodeManager.ScheduleRulePush(group)
		}
	}
	if refreshEgress {
		GlobalNodeManager.ScheduleAllRulePlans()
	}
	return nil
}

// ResetTraffic 清空/重置规则流量统计
func (s *forwardRuleService) ResetTraffic(ctx context.Context, user *model.User, ruleIDs []uint) error {
	if user == nil || user.Banned {
		return ErrRuleUnauthorized
	}
	if len(ruleIDs) == 0 {
		return errors.New("请先选择需要清空流量的规则")
	}

	query := model.DB.WithContext(ctx).Model(&model.ForwardRule{})
	query = query.Where("uid = ?", user.ID)
	query = query.Where("id IN ?", ruleIDs)

	return query.Update("traffic_used", 0).Error
}

// DiagnoseRule 诊断转发规则链路、入出口节点与后端目标
func (s *forwardRuleService) DiagnoseRule(ctx context.Context, user *model.User, ruleID uint64) (map[string]interface{}, error) {
	var rule model.ForwardRule
	if err := model.DB.WithContext(ctx).First(&rule, ruleID).Error; err != nil {
		return nil, ErrRuleNotFound
	}

	if user == nil || user.Banned || rule.UID != int64(user.ID) {
		return nil, ErrRuleUnauthorized
	}
	site, err := DefaultConfigService.GetSiteInfo(ctx)
	if err != nil {
		return nil, err
	}
	hideIP := site.DiagnoseHideIP > 0
	address := func(raw string) string {
		if !hideIP {
			return raw
		}
		if peer, err := netip.ParseAddrPort(raw); err == nil {
			return fmt.Sprintf("已隐藏:%d", peer.Port())
		}
		if _, err := netip.ParseAddr(raw); err == nil {
			return "已隐藏"
		}
		return raw
	}

	ruleCfgSummary := rule.GetParsedConfig()
	backendLogs := []string{
		fmt.Sprintf("[Master] 规则 #%d (%s) 查询成功", rule.ID, rule.Name),
		fmt.Sprintf("[Master] 监听端口: %d, 累计流量: %.2f MB", rule.ListenPort, float64(rule.TrafficUsed)/(1024*1024)),
		fmt.Sprintf("[Master] 状态: %s", diagnoseForwardRuleState(rule)),
	}
	if len(ruleCfgSummary.TLS) > 0 {
		tlsTags := make([]string, 0, len(ruleCfgSummary.TLS))
		for _, entry := range ruleCfgSummary.TLS {
			label := entry.SNI
			if label == "" {
				label = "*"
			}
			if entry.Cert != "" {
				label += "(自定义证书)"
			}
			tlsTags = append(tlsTags, label)
		}
		backendLogs = append(backendLogs, fmt.Sprintf("[Master] TLS 入站卸载: %s", strings.Join(tlsTags, ", ")))
	}

	// 1. 入口节点诊断
	inboundData := map[string]interface{}{
		"gn":     "未知入口设备组",
		"gid":    rule.DeviceGroupIn,
		"result": []map[string]interface{}{},
	}
	if rule.DeviceGroupIn > 0 {
		var inDG model.DeviceGroup
		if err := model.DB.WithContext(ctx).First(&inDG, rule.DeviceGroupIn).Error; err == nil {
			inboundData["gn"] = inDG.Name
			inResults := []map[string]interface{}{}
			inNodes := GlobalNodeManager.GetNodesByToken(inDG.Token)
			inOnline := 0
			for _, node := range inNodes {
				if !node.Online {
					continue
				}
				inOnline++
				inResults = append(inResults, map[string]interface{}{
					"name":   fmt.Sprintf("%s (%s)", inDG.Name, address(node.RemoteIP)),
					"result": fmt.Sprintf("节点在线 (CPU: %.1f%%, 内存: %.1f%%, 版本: %s)", node.Metrics.CPUPercent, node.Metrics.MemPercent, node.Version),
				})
				backendLogs = append(backendLogs, fmt.Sprintf("[Inbound] 设备组 #%d (%s) 在线: %s", inDG.ID, inDG.Name, address(node.RemoteIP)))
			}
			if inOnline == 0 {
				inResults = append(inResults, map[string]interface{}{
					"name":   inDG.Name,
					"result": "节点离线或尚未建立控制信道连接",
				})
				backendLogs = append(backendLogs, fmt.Sprintf("[Inbound] 设备组 #%d (%s) 离线", inDG.ID, inDG.Name))
			}
			inboundData["result"] = inResults
		}
	}

	// 2. 出口节点与目标诊断
	outboundsData := []map[string]interface{}{}
	if rule.DeviceGroupOut > 0 {
		var outDG model.DeviceGroup
		if err := model.DB.WithContext(ctx).First(&outDG, rule.DeviceGroupOut).Error; err == nil {
			outResults := []map[string]interface{}{}
			outNodes := GlobalNodeManager.GetNodesByToken(outDG.Token)
			outOnline := 0
			for _, node := range outNodes {
				if !node.Online {
					continue
				}
				outOnline++
				weight := GlobalNodeManager.GetNodeWeightForNode(node)
				extraAddr := ""
				if node.PublicAddr != "" {
					extraAddr = fmt.Sprintf(", 公网隧道: %s", address(node.PublicAddr))
				}
				outResults = append(outResults, map[string]interface{}{
					"name":   fmt.Sprintf("%s (%s)", outDG.Name, address(node.RemoteIP)),
					"result": fmt.Sprintf("出口节点在线 (权重: %d, CPU: %.1f%%, 内存: %.1f%%, 版本: %s%s)", weight, node.Metrics.CPUPercent, node.Metrics.MemPercent, node.Version, extraAddr),
				})
				backendLogs = append(backendLogs, fmt.Sprintf("[Outbound] 设备组 #%d (%s) 在线: %s (权重=%d%s)", outDG.ID, outDG.Name, address(node.RemoteIP), weight, extraAddr))
			}
			if outOnline == 0 {
				outResults = append(outResults, map[string]interface{}{
					"name":   outDG.Name,
					"result": "出口节点离线或尚未连接",
				})
				backendLogs = append(backendLogs, fmt.Sprintf("[Outbound] 设备组 #%d (%s) 离线", outDG.ID, outDG.Name))
			}

			ruleCfg := rule.GetParsedConfig()
			for _, target := range ruleCfg.Targets {
				outResults = append(outResults, map[string]interface{}{
					"name":   address(target),
					"result": fmt.Sprintf("目标后端 (策略: %s)", ruleCfg.DestPolicy),
				})
			}

			outboundsData = append(outboundsData, map[string]interface{}{
				"gn":     outDG.Name,
				"gid":    outDG.ID,
				"result": outResults,
			})
		}
	} else {
		ruleCfg := rule.GetParsedConfig()
		if len(ruleCfg.Targets) > 0 {
			directResults := []map[string]interface{}{}
			for _, target := range ruleCfg.Targets {
				directResults = append(directResults, map[string]interface{}{
					"name":   address(target),
					"result": "直接转发目标",
				})
			}
			outboundsData = append(outboundsData, map[string]interface{}{
				"gn":     "直接转发 (Direct)",
				"gid":    0,
				"result": directResults,
			})
		}
	}

	return map[string]interface{}{
		"inbound":   inboundData,
		"outbounds": outboundsData,
		"backend":   backendLogs,
	}, nil
}

func diagnoseForwardRuleState(rule model.ForwardRule) string {
	if rule.Paused {
		return "已手动暂停"
	}
	if rule.DeviceGroupIn <= 0 {
		return "规则未同步：没有入口设备组"
	}
	sync, online := GlobalNodeManager.GetRuleSyncStatus(uint(rule.DeviceGroupIn))
	if !online {
		return "规则未同步：入口节点离线"
	}
	if len(sync.Instances) > 1 {
		runningCount := 0
		pausedCount := 0
		for _, inst := range sync.Instances {
			if inst.DesiredVersion == 0 || inst.ReportedVersion != inst.DesiredVersion {
				return "规则未同步：等待部分入口节点确认"
			}
			if inst.PlanPhase == "rejected" {
				return "下发异常：部分入口节点拒绝规则计划"
			}
			found := false
			for _, result := range inst.Results {
				if result.RuleID != rule.ID {
					continue
				}
				found = true
				switch result.State {
				case "running":
					runningCount++
				case "paused":
					pausedCount++
				case "failed":
					return "下发异常：部分入口节点未能应用该规则"
				}
				break
			}
			if !found {
				return "规则未同步：部分入口节点当前计划无此规则"
			}
		}
		if runningCount == len(sync.Instances) {
			return fmt.Sprintf("正常运行中（%d 台入口节点）", runningCount)
		}
		if pausedCount == len(sync.Instances) {
			return "节点已暂停该规则"
		}
		return fmt.Sprintf("部分运行中（%d/%d 台入口节点）", runningCount, len(sync.Instances))
	}
	if sync.DesiredVersion == 0 || sync.ReportedVersion != sync.DesiredVersion {
		return "规则未同步：等待节点确认"
	}
	if sync.PlanPhase == "rejected" {
		return "下发异常：节点拒绝规则计划"
	}
	for _, result := range sync.Results {
		if result.RuleID != rule.ID {
			continue
		}
		switch result.State {
		case "running":
			return "正常运行中"
		case "paused":
			return "节点已暂停该规则"
		case "failed":
			return "下发异常：节点未能应用该规则"
		}
	}
	return "规则未同步：当前计划无此规则"
}

// ListRules 获取转发规则列表 (带状态关联、排序、分页与标签统计)
func (s *forwardRuleService) ListRules(ctx context.Context, user *model.User, folderIDStr, idQuery string, filters map[string][]string, orderCol, descend string, page, size int) ([]RuleDTO, int64, error) {
	if user == nil || user.Banned {
		return nil, 0, ErrRuleUnauthorized
	}
	ownerUID := int64(user.ID)
	query := model.DB.WithContext(ctx).Model(&model.ForwardRule{}).Where("uid = ?", ownerUID)

	// 分组过滤: folder_id
	if folderIDStr != "" {
		if folderIDStr == "0" || folderIDStr == "unbound" {
			query = query.Where("id NOT IN (SELECT rule_id FROM forward_rule_folder_rels)")
		} else if fID, err := strconv.ParseUint(folderIDStr, 10, 64); err == nil && fID > 0 {
			query = query.Where("id IN (SELECT rule_id FROM forward_rule_folder_rels WHERE folder_id = ?)", fID)
		}
	}

	// 单规则定位过滤: id
	if idQuery != "" {
		if rID, err := strconv.ParseUint(idQuery, 10, 64); err == nil && rID > 0 {
			query = query.Where("id = ?", rID)
		}
	}

	if names := filters["name"]; len(names) > 0 {
		if name := strings.TrimSpace(names[0]); name != "" {
			literal := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(name)
			query = query.Where("name LIKE ? ESCAPE '!'", "%"+literal+"%")
		}
	}
	for _, field := range []struct {
		key, condition   string
		minimum, maximum int64
	}{
		{"gid_in", "device_group_in = ?", 1, math.MaxInt64},
		{"gid_out", "device_group_out = ?", 0, math.MaxInt64},
		{"listen_port", "listen_port = ?", 1, 65535},
	} {
		if values := filters[field.key]; len(values) > 0 {
			value, err := strconv.ParseInt(values[0], 10, 64)
			if err != nil || value < field.minimum || value > field.maximum {
				return nil, 0, fmt.Errorf("无效筛选条件: %s", field.key)
			}
			query = query.Where(field.condition, value)
		}
	}

	var statusConditions []string
	var statusArgs []interface{}
	failed := GlobalNodeManager.FailedForwardRuleIDs()
	if filters != nil {
		for _, value := range filters["status"] {
			switch value {
			case "paused":
				statusConditions = append(statusConditions, "paused = ?")
				statusArgs = append(statusArgs, true)
			case "unpaused":
				statusConditions = append(statusConditions, "paused = ?")
				statusArgs = append(statusArgs, false)
			case "ForwardRuleStatus_Failed":
				statusConditions = append(statusConditions, "status IN ?")
				statusArgs = append(statusArgs, []string{"ForwardRuleStatus_Failed", "failed"})
				if len(failed) != 0 {
					ids := make([]uint, 0, len(failed))
					for id := range failed {
						ids = append(ids, id)
					}
					statusConditions = append(statusConditions, "id IN ?")
					statusArgs = append(statusArgs, ids)
				}
			}
		}
	}
	if len(statusConditions) != 0 {
		query = query.Where("("+strings.Join(statusConditions, " OR ")+")", statusArgs...)
	}

	allowedCols := map[string]string{
		"name":             "name",
		"device_group_in":  "device_group_in",
		"device_group_out": "device_group_out",
		"traffic_used":     "traffic_used",
		"status":           "status",
		"listen_port":      "listen_port",
		"id":               "id",
	}
	query = ApplySafeOrder(query, OrderSpec{Key: orderCol, Descend: ParseSortDescend(descend)}, allowedCols, "id DESC")

	pageSize := size
	if page > 0 && pageSize <= 0 {
		pageSize = 20
	}
	var total int64
	var rules []model.ForwardRule
	dest := ""
	if values := filters["dest"]; len(values) > 0 {
		dest = strings.TrimSpace(values[0])
	}
	if dest == "" {
		if err := query.Count(&total).Error; err != nil {
			return nil, 0, err
		}
		if err := (PaginationSpec{Page: page, Size: pageSize}).Apply(query).Find(&rules).Error; err != nil {
			return nil, 0, err
		}
	} else {
		var err error
		rules, total, err = listRulesMatchingDestination(query, dest, page, pageSize)
		if err != nil {
			return nil, 0, err
		}
	}

	dtoList := make([]RuleDTO, 0, len(rules))
	for _, r := range rules {
		if _, ok := failed[r.ID]; ok || r.Status == "failed" {
			r.Status = "ForwardRuleStatus_Failed"
		}
		dtoList = append(dtoList, RuleDTO{
			ForwardRule:      r,
			DisplayName:      fmt.Sprintf("%s (#%d)", r.Name, r.ID),
			DisplayTraffic:   fmt.Sprintf("%.2f GiB", float64(r.TrafficUsed)/(1024*1024*1024)),
			DisplayUpdatedAt: r.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return dtoList, total, nil
}

// Legacy rules can store targets as an array, a string or separate host and port fields.
func listRulesMatchingDestination(query *gorm.DB, dest string, page, size int) ([]model.ForwardRule, int64, error) {
	rows, err := query.Rows()
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var rules []model.ForwardRule
	var total int64
	var offset int64
	if page > 0 {
		offset = int64(page-1) * int64(size)
	}
	for rows.Next() {
		var rule model.ForwardRule
		if err := query.ScanRows(rows, &rule); err != nil {
			return nil, 0, err
		}
		if matchesRuleDestination(rule, dest) {
			if page <= 0 || (total >= offset && len(rules) < size) {
				rules = append(rules, rule)
			}
			total++
		}
	}
	return rules, total, rows.Err()
}
