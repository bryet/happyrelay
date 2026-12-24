package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"

	"happyrelay/pkg/protocol"

	"github.com/sirupsen/logrus"
)

// applyTunnelPolicy applies the egress authorization policy and emits a concise
// rule-level record whenever the received policy changes.
func (a *Agent) applyTunnelPolicy(policy protocol.TunnelPolicy) {
	if a.security == nil {
		return
	}
	status := a.security.Apply(policy)
	key := tunnelPolicyLogKey(policy, status)
	if key == a.tunnelPolicyLogKey {
		return
	}
	a.tunnelPolicyLogKey = key

	if status.Error != "" {
		logrus.Warnf("出口隧道规则授权拒绝: %s", status.Error)
		return
	}
	if policy.Pending {
		logrus.Warn("出口隧道规则授权处于待同步状态，当前连接已暂停")
		return
	}

	logrus.Infof("出口隧道规则授权已同步: active=%d pending=%d ready=%t", len(policy.Grants), len(policy.PendingGrants), status.Ready)
	grants := append([]protocol.TunnelGrant(nil), policy.Grants...)
	sort.Slice(grants, func(i, j int) bool {
		if grants[i].Scope != grants[j].Scope {
			return grants[i].Scope < grants[j].Scope
		}
		return grants[i].Peer < grants[j].Peer
	})
	for _, grant := range grants {
		logrus.Infof("出口隧道规则 #%d: protocol=%s ingress_peer=%s targets=%s", grant.Scope, strings.ToUpper(grant.Protocol), shortTunnelPeer(grant.Peer), strings.Join(grant.Targets, ", "))
	}
	for _, grant := range policy.PendingGrants {
		logrus.Infof("出口隧道规则 #%d: pending protocol=%s ingress_peer=%s targets=%s", grant.Scope, strings.ToUpper(grant.Protocol), shortTunnelPeer(grant.Peer), strings.Join(grant.Targets, ", "))
	}
}

func shortTunnelPeer(peer string) string {
	if len(peer) <= 16 {
		return peer
	}
	return peer[:8] + "..." + peer[len(peer)-8:]
}

func tunnelPolicyLogKey(policy protocol.TunnelPolicy, status protocol.TunnelStatus) string {
	value := struct {
		Pending       bool                   `json:"pending"`
		Grants        []protocol.TunnelGrant `json:"grants"`
		PendingGrants []protocol.TunnelGrant `json:"pending_grants"`
		Error         string                 `json:"error"`
		Ready         bool                   `json:"ready"`
	}{policy.Pending, policy.Grants, policy.PendingGrants, status.Error, status.Ready}
	encoded, _ := json.Marshal(value)
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:])
}

func lenTunnelGrants(policy *protocol.TunnelPolicy) int {
	if policy == nil {
		return 0
	}
	return len(policy.Grants)
}
