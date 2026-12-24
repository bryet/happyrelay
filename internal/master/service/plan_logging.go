package service

import (
	"fmt"
	"strings"

	"happyrelay/pkg/protocol"
)

func compiledPlanLogDetails(plan *compiledRulePlan) string {
	if plan == nil {
		return ""
	}
	parts := make([]string, 0, len(plan.rules)+lenTunnelGrants(plan.tunnel))
	for _, rule := range plan.rules {
		parts = append(parts, fmt.Sprintf("规则#%d", rule.ID))
	}
	if plan.tunnel != nil {
		for _, grant := range plan.tunnel.Grants {
			parts = append(parts, fmt.Sprintf("出口授权#%d[%s -> %s]", grant.Scope, strings.ToUpper(grant.Protocol), strings.Join(grant.Targets, ",")))
		}
		for _, grant := range plan.tunnel.PendingGrants {
			parts = append(parts, fmt.Sprintf("出口授权#%d[pending %s -> %s]", grant.Scope, strings.ToUpper(grant.Protocol), strings.Join(grant.Targets, ",")))
		}
	}
	if len(parts) == 0 {
		return "无规则授权"
	}
	return strings.Join(parts, " | ")
}

func lenTunnelGrants(policy *protocol.TunnelPolicy) int {
	if policy == nil {
		return 0
	}
	return len(policy.Grants) + len(policy.PendingGrants)
}
