package service

import (
	"encoding/json"
	"errors"
	"hyperrelay/internal/master/model"
	"hyperrelay/pkg/protocol"
	"time"
)

var errPlanPeerPending = errors.New("plan peer identity pending")

// compiledRulePlan is private to one compilation. Nothing is installed or sent
// until compilation and compatibility encoding both succeed.
type compiledRulePlan struct {
	self     model.DeviceGroup
	rules    []protocol.RuleItem
	outbound *protocol.OutboundPolicy
	tunnel   *protocol.TunnelPolicy
}

func compileRulePlan(input *planSnapshot, dgID uint, nodes map[string]routeNode, startedAt, now time.Time) (*compiledRulePlan, error) {
	selfKey := ""
	if self, ok := input.groups[dgID]; ok {
		selfKey = self.Token
	}
	return compileRulePlanForNodes(input, dgID, selfKey, wrapSingleRouteNodes(nodes), startedAt, now)
}

func clampEndpointWeight(w int) int {
	if w < 1 {
		return 1
	}
	if w > 10 {
		return 10
	}
	return w
}

// resolveOutboundBackends 汇总指定出口设备组下全部健康在线物理节点实例，生成加权端点列表。
// 仅当该组内全部实例均离线、超时或权重为 0 时才无健康端点（进而触发 fallback_group 或暂停）。
func resolveOutboundBackends(outDG model.DeviceGroup, peers []routeNode, network string, startedAt, now time.Time, allowPending bool) (endpoints []protocol.TunnelEndpoint, pending bool, routeError string, allDisabled bool) {
	timeout := controlTimeout(outDG.DownSec)
	if len(peers) == 0 {
		if allowPending && now.Sub(startedAt) < timeout {
			return nil, true, "", false
		}
		// Compute address/epoch diagnostics identically to single-node offline behavior.
		var empty routeNode
		if _, err := outboundTunnelAddress(outDG, empty, 0); err != nil {
			routeError = err.Error()
		}
		if _, err := outboundRouteEpoch(outDG, empty, network); err != nil {
			routeError = err.Error()
		}
		if _, peerErr := securityPeer(empty); peerErr != "" {
			routeError = peerErr
		}
		return nil, false, routeError, false
	}

	onlineCount := 0
	disabledCount := 0
	var lastErr string
	for _, peer := range peers {
		if !peer.Online || (!peer.LastSeen.IsZero() && now.Sub(peer.LastSeen) >= timeout) {
			continue
		}
		onlineCount++
		if peer.Disabled {
			disabledCount++
			continue
		}
		address, addrErr := outboundTunnelAddress(outDG, peer, len(peers))
		if addrErr != nil {
			lastErr = addrErr.Error()
			continue
		}
		epoch, epochErr := outboundRouteEpoch(outDG, peer, network)
		if epochErr != nil {
			lastErr = epochErr.Error()
			continue
		}
		peerKey, peerErr := securityPeer(peer)
		if peerErr != "" {
			lastErr = peerErr
			continue
		}
		endpoints = append(endpoints, protocol.TunnelEndpoint{
			Addr:    address,
			PeerKey: peerKey,
			Epoch:   epoch,
			Weight:  clampEndpointWeight(peer.Weight),
		})
	}
	if len(endpoints) > 0 {
		return endpoints, false, "", false
	}
	if onlineCount > 0 && disabledCount == onlineCount {
		return nil, false, "egress disabled by weight", true
	}
	if lastErr != "" {
		return nil, false, lastErr, false
	}
	// All peers present in snapshot are offline or timed out; surface accurate diagnostic.
	sample := peers[0]
	if _, err := outboundTunnelAddress(outDG, sample, len(peers)); err != nil {
		lastErr = err.Error()
	}
	if _, err := outboundRouteEpoch(outDG, sample, network); err != nil {
		lastErr = err.Error()
	}
	if _, peerErr := securityPeer(sample); peerErr != "" {
		lastErr = peerErr
	}
	if lastErr == "" {
		lastErr = "egress node is offline"
	}
	return nil, false, lastErr, false
}

func compileRulePlanForNodes(input *planSnapshot, dgID uint, selfKey string, nodes map[string][]routeNode, startedAt, now time.Time) (*compiledRulePlan, error) {
	self, exists := input.groups[dgID]
	if !exists {
		return nil, errors.New("plan device group unavailable")
	}
	if err := self.ValidateConfiguration(); err != nil {
		return nil, err
	}
	selfNode, _ := findSelfRouteNode(nodes, self.Token, selfKey)
	selfPolicy := serverOutboundPolicy(self)
	tunnelPolicy := compileTunnelPolicyForNodes(input, self, selfKey, nodes, startedAt, now)
	rules, users := input.ingress[dgID], input.users
	udpSourceBind := self.IsInbound() && self.GetParsedConfig().UDPSmartBind && selfNode.UDPSourceBind
	var items []protocol.RuleItem
	for _, r := range rules {
		ruleCfg := r.GetParsedConfig()

		targetHost := ruleCfg.TargetHost
		targetPort := ruleCfg.TargetPort
		protocolType := ruleCfg.Protocol
		targets := ruleCfg.Targets
		destPolicy := ruleCfg.DestPolicy
		acceptProxy := ruleCfg.AcceptProxyProtocol
		sendProxy := ruleCfg.ProxyProtocol
		connLimit := ruleCfg.ConnectionLimit
		ipLimit := ruleCfg.IPLimit
		speedLimit := ruleCfg.SpeedLimit
		tunnelType := ruleCfg.TunnelType

		limits := protocol.PolicyLimits{}
		deviceError := input.ruleDeviceError(r)
		paused := r.Paused || deviceError != ""
		if r.UID > 0 {
			if u, exists := users[r.UID]; exists {
				limits = protocol.PolicyLimits{SpeedLimit: u.SpeedLimit, IPLimit: int(u.IPLimit), ConnectionLimit: u.ConnectionLimit}
				paused = paused || u.Banned
			} else {
				paused = true
			}
		}

		// 解析跨节点出口隧道 (QUIC 隧道 / Outbound 代理 / 1:N 多出口加权选路)
		var tunnelAddr string
		var tunnelEpoch string
		var tunnelBackends []protocol.TunnelEndpoint
		tunnelPeerKey := ""
		routeError := ""
		network := "tcp"
		if protocolType == "udp" || protocolType == "all" {
			network = "udp"
		}
		var outboundType string
		var outboundConfig string

		if !validDeviceConfig(self.Config) {
			routeError = "invalid ingress configuration"
		}
		if deviceError != "" {
			routeError = deviceError
		} else if r.DeviceGroupOut > 0 {
			var outDG model.DeviceGroup
			if value, exists := input.groups[uint(r.DeviceGroupOut)]; !exists {
				routeError = "egress group is unavailable"
			} else {
				outDG = value
				peers := nodes[outDG.Token]
				endpoints, pending, resolveErr, allDisabled := resolveOutboundBackends(outDG, peers, network, startedAt, now, true)
				if pending {
					return nil, errPlanPeerPending
				}
				// 仅当主出口组内全部节点均不可用时，才切入备用出口组
				if len(endpoints) == 0 && value.FallbackGroup > 0 {
					if fallback, exists := input.groups[uint(value.FallbackGroup)]; exists {
						if !input.fallbackAllowed(r, value, fallback) {
							routeError = "fallback egress group is unauthorized"
						} else {
							outDG = fallback
							fbEndpoints, _, fbErr, fbAllDisabled := resolveOutboundBackends(outDG, nodes[outDG.Token], network, startedAt, now, false)
							endpoints, resolveErr, allDisabled = fbEndpoints, fbErr, fbAllDisabled
						}
					} else {
						routeError = "fallback egress group is unavailable"
					}
				}
				config := outDG.GetParsedConfig()
				tunnelType = config.Protocol
				if tunnelType == "" {
					tunnelType = "tls_simple"
				}
				if len(endpoints) > 0 {
					tunnelBackends = endpoints
					tunnelAddr = endpoints[0].Addr
					tunnelEpoch = endpoints[0].Epoch
					tunnelPeerKey = endpoints[0].PeerKey
				} else if routeError == "" {
					// Retain primary address/epoch/key diagnostics when available for troubleshooting.
					if len(nodes[outDG.Token]) > 0 {
						sample := nodes[outDG.Token][0]
						if addr, err := outboundTunnelAddress(outDG, sample, len(nodes[outDG.Token])); err == nil {
							tunnelAddr = addr
						}
						if ep, err := outboundRouteEpoch(outDG, sample, network); err == nil {
							tunnelEpoch = ep
						}
						if pk, pkErr := securityPeer(sample); pkErr == "" {
							tunnelPeerKey = pk
						}
					} else if addr, err := tunnelAddress(outDG.ConnectHost, ""); err == nil {
						tunnelAddr = addr
					}
					if resolveErr != "" {
						routeError = resolveErr
					}
					if allDisabled {
						paused = true
						routeError = "egress disabled by weight"
					}
				}
				// Proxy credentials go only to the node performing the proxy dial.
				outboundType = config.OutboundType
			}
		} else {
			config := self.GetParsedConfig()
			outboundType = config.OutboundType
			outboundConfig = config.OutboundConfig
		}

		// 检查单条规则是否显式指定专属隧道协议 (优先覆盖)
		if ruleCfg.TunnelType != "" {
			tunnelType = ruleCfg.TunnelType
		}

		items = append(items, protocol.RuleItem{
			ID:                  r.ID,
			RouteError:          routeError,
			UserID:              r.UID,
			UserLimits:          limits,
			Name:                r.Name,
			ListenPort:          r.ListenPort,
			TargetHost:          targetHost,
			TargetPort:          targetPort,
			Targets:             targets,
			DestPolicy:          destPolicy,
			AcceptProxyProtocol: acceptProxy,
			ProxyProtocol:       sendProxy,
			UDPSourceBind:       udpSourceBind && (protocolType == "udp" || protocolType == "all"),
			Protocol:            protocolType,
			Paused:              paused,
			SpeedLimit:          speedLimit,
			IPLimit:             ipLimit,
			ConnectionLimit:     connLimit,
			TunnelType:          tunnelType,
			TunnelAddr:          tunnelAddr,
			TunnelEpoch:         tunnelEpoch,
			TunnelPeerKey:       tunnelPeerKey,
			TunnelBackends:      tunnelBackends,
			OutboundType:        outboundType,
			OutboundConfig:      outboundConfig,
		})
	}

	return &compiledRulePlan{self: self, rules: items, outbound: selfPolicy, tunnel: tunnelPolicy}, nil
}

// wirePayload retains the existing authenticated control format and compatibility
// filters. The full desired IDs remain the ACK target; filtering an unsafe rule
// for an old peer must never falsely acknowledge the full desired configuration.
func (p *compiledRulePlan) wirePayload(version uint64, node *ConnectedNode) ([]byte, error) {
	data, _, err := p.encodeWirePayload(version, node)
	return data, err
}
func (p *compiledRulePlan) encodeWirePayload(version uint64, node *ConnectedNode) ([]byte, string, error) {
	items := rulesForPolicyVersion(p.rules, node.PolicyVersion)
	items = rulesForOutboundVersion(items, node.OutboundVersion)
	if node.SecurityVersion < 1 {
		safe := make([]protocol.RuleItem, 0, len(items))
		for _, item := range items {
			if item.TunnelAddr == "" {
				safe = append(safe, item)
			}
		}
		items = safe
	}
	payload := protocol.RuleSyncPayload{Version: version, Rules: items, OutboundPolicy: p.outbound, TunnelPolicy: p.tunnel}
	if err := protocol.ValidateRuleSyncShape(payload); err != nil {
		return nil, "", err
	}
	if node.PlanVersion == protocol.PlanSchema {
		if err := protocol.SealPlan(&payload, node.PlanSession, node.BootID); err != nil {
			return nil, "", err
		}
	}
	data, err := json.Marshal(protocol.Message{Type: protocol.MsgTypeRuleSync, Payload: payload})
	if err == nil && len(data) > protocol.MaxControlBytes {
		return nil, "", errors.New("plan_size_limit")
	}
	digest := ""
	if payload.Plan != nil {
		digest = payload.Plan.Digest
	}
	return data, digest, err
}
