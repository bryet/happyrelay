package service

import (
	"context"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"happyrelay/internal/master/config"
	"happyrelay/internal/master/model"
	"happyrelay/pkg/tunnel"
)

func TestIngressLocalPortRanges(t *testing.T) {
	if ValidatePortRange("") != nil || !IsPortAllowed(443, ParsePortRanges("")) {
		t.Fatal("empty range must allow any valid local port")
	}
	const spec = " 10443, 12000-12999, 65535 "
	if err := ValidatePortRange(spec); err != nil {
		t.Fatal(err)
	}
	ports := ParsePortRanges(spec)
	for _, port := range []int{10443, 12000, 12600, 12999, 65535} {
		if !IsPortAllowed(port, ports) {
			t.Errorf("rejected local port %d", port)
		}
	}
	for _, port := range []int{0, 10444, 11999, 13000, 30443, 65536} {
		if IsPortAllowed(port, ports) {
			t.Errorf("accepted out-of-range port %d", port)
		}
	}
	for _, invalid := range []string{"30443->10443", "10443,30001-30050->10001-10050", "65536", "1-65536", "0", "100-99", "1,,2"} {
		if ValidatePortRange(invalid) == nil || IsPortAllowed(10443, ParsePortRanges(invalid)) || IsPortAllowed(30443, ParsePortRanges(invalid)) {
			t.Errorf("invalid port range %q must not enable listeners", invalid)
		}
		if p := allocatePortTx(nil, 1, invalid); p != 0 {
			t.Errorf("allocated port %d for invalid range %q", p, invalid)
		}
	}
}

func TestOutboundTunnelAddress_NATPublicAddr_MultiNode(t *testing.T) {
	outDG := model.DeviceGroup{ID: 2, Type: model.DGTypeOutboundBySite, ConnectHost: "ignored.example.com:28888"}
	peer1 := routeNode{ProbeIP: netip.MustParseAddr("198.51.100.1"), TunnelPort: 28888, PublicAddr: "nat1.example.com:41111"}
	peer2 := routeNode{ProbeIP: netip.MustParseAddr("198.51.100.2"), TunnelPort: 28888, PublicAddr: ":42222"}

	addr1, err := outboundTunnelAddress(outDG, peer1, 2)
	if err != nil || addr1 != "nat1.example.com:41111" {
		t.Fatalf("peer1 full public_addr failed: addr=%q err=%v", addr1, err)
	}
	addr2, err := outboundTunnelAddress(outDG, peer2, 2)
	if err != nil || addr2 != "198.51.100.2:42222" {
		t.Fatalf("peer2 :port public_addr failed: addr=%q err=%v", addr2, err)
	}
}

func TestRuleConnectPortIsOptionalAndSeparateFromListener(t *testing.T) {
	openSingleAccountServiceDB(t)
	ctx := context.Background()
	user := &model.User{Username: "panel"}
	if err := model.DB.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	group := model.DeviceGroup{
		UID: int64(user.ID), Name: "ingress", Type: model.DGTypeInbound,
		Token: "connect-port-ingress", PortRange: "10443", Config: `{"direct_policy":1}`,
	}
	if err := model.DB.Create(&group).Error; err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	connectPort := 30443
	rule, err := DefaultForwardRuleService.CreateRule(ctx, user, 0, ForwardRuleSaveRequest{
		Name: "mapped", DeviceGroupIn: int64(group.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, ConnectPort: &connectPort, Dest: []string{"127.0.0.1:9000"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rule.ListenPort != 10443 || rule.ConnectPort != 30443 {
		t.Fatalf("unexpected ports after create: listener=%d connect=%d", rule.ListenPort, rule.ConnectPort)
	}

	updatedConnectPort := 40443
	rule, err = DefaultForwardRuleService.UpdateRule(ctx, user, int(rule.ID), ForwardRuleSaveRequest{ConnectPort: &updatedConnectPort})
	if err != nil || rule.ConnectPort != 40443 || rule.ListenPort != 10443 {
		t.Fatalf("unexpected ports after update: rule=%+v err=%v", rule, err)
	}
	emptyConnectPort := 0
	rule, err = DefaultForwardRuleService.UpdateRule(ctx, user, int(rule.ID), ForwardRuleSaveRequest{ConnectPort: &emptyConnectPort})
	if err != nil || rule.ConnectPort != 0 || rule.ListenPort != 10443 {
		t.Fatalf("empty connection port did not fall back to listener: rule=%+v err=%v", rule, err)
	}
	invalidConnectPort := 65536
	if _, err := DefaultForwardRuleService.UpdateRule(ctx, user, int(rule.ID), ForwardRuleSaveRequest{ConnectPort: &invalidConnectPort}); err == nil {
		t.Fatal("accepted out-of-range connection port")
	}

	imported, err := parseBatchRule(`{"listen_port":10443,"connect_port":30443,"dest":["127.0.0.1:9000"]}`, nil, 0)
	if err != nil || imported.ListenPort != 10443 || imported.ConnectPort != 30443 {
		t.Fatalf("batch import lost connection port: rule=%+v err=%v", imported, err)
	}
	if _, err := parseBatchRule(`{"listen_port":10443,"connect_port":65536,"dest":["127.0.0.1:9000"]}`, nil, 0); err == nil {
		t.Fatal("batch import accepted out-of-range connection port")
	}
}

func TestTLSInbound_Policy_SharedPortSNI_And_LocalPortCompile(t *testing.T) {
	openSingleAccountServiceDB(t)
	db := model.DB
	ctx := context.Background()

	admin := &model.User{Username: "admin"}
	db.Create(admin)

	// 1. Default ingress (tls_inbound_policy=0) must reject TLS inbound rule
	inDisabled := model.DeviceGroup{
		Name: "NoTLS-In", Type: model.DGTypeInbound, Token: "tok-notls",
		PortRange: "10000-10010", Config: `{"direct_policy":1}`,
	}
	db.Create(&inDisabled)
	zero := int64(0)
	_, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "r-denied", DeviceGroupIn: int64(inDisabled.ID), DeviceGroupOut: &zero,
		ListenPort: 10001, Dest: []string{"1.1.1.1:443"},
		Config: `{"tls":[{"sni":"baidu.com","alpn":["http/1.1"]}]}`,
	})
	if err != ErrTLSInboundUnsupported {
		t.Fatalf("expected ErrTLSInboundUnsupported on policy=0, got %v", err)
	}

	// 2. TLS allowed on the local ingress port
	inTLS := model.DeviceGroup{
		Name: "TLS-In", Type: model.DGTypeInbound, Token: "tok-tls",
		ConnectHost: "in.example.com",
		PortRange:   "10443,10001-10010",
		Config:      `{"direct_policy":1,"tls_inbound_policy":1}`,
	}
	db.Create(&inTLS)

	// Rule 1 on shared port 10443 with SNI baidu.com + ALPN http/1.1
	r1, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "tls-baidu", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Protocol: "all", Dest: []string{"1.1.1.1:8080"},
		Config: `{"tls":[{"sni":"baidu.com","alpn":["http/1.1"]}]}`,
	})
	if err != nil {
		t.Fatalf("create TLS rule 1 failed: %v", err)
	}

	// Rule 2 on SAME port 10443 with DIFFERENT SNI cloudflare.com -> MUST SUCCEED!
	r2, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "tls-cf", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Protocol: "tcp", Dest: []string{"1.0.0.1:8080"},
		Config: `{"tls":[{"sni":"cloudflare.com","alpn":["h2"]}]}`,
	})
	if err != nil {
		t.Fatalf("create shared-port TLS rule 2 failed: %v", err)
	}

	// Rule 3 on SAME port 10443 with DUPLICATE SNI baidu.com -> MUST FAIL!
	if _, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "tls-dup", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Dest: []string{"8.8.8.8:8080"},
		Config: `{"tls":[{"sni":"BAIDU.COM"}]}`,
	}); err == nil {
		t.Fatalf("expected duplicate SNI error on shared port 10443")
	}

	// Plain rule on SAME port 10443 -> MUST FAIL!
	if _, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "plain-conflict", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Dest: []string{"8.8.8.8:8080"},
	}); err == nil {
		t.Fatalf("expected plain rule rejected on TLS shared port 10443")
	}

	// The panel and node must use the same listener port.
	dtos, total, err := DefaultForwardRuleService.ListRules(ctx, admin, "", "", nil, "", "", 1, 20)
	if err != nil || total != 2 {
		t.Fatalf("ListRules failed: total=%d err=%v", total, err)
	}
	for _, d := range dtos {
		if d.ListenPort != 10443 {
			t.Fatalf("expected listen_port=10443, got %d", d.ListenPort)
		}
	}

	// TLS uses TCP and keeps the configured port.
	snap := indexPlanSnapshot([]model.ForwardRule{*r1, *r2}, []model.DeviceGroup{inTLS}, []model.User{*admin})
	now := time.Now()
	plan, err := compileRulePlanForNodes(snap, inTLS.ID, inTLS.Token, map[string][]routeNode{
		inTLS.Token: {{Online: true, LastSeen: now, InstanceKey: inTLS.Token}},
	}, now, now)
	if err != nil || len(plan.rules) != 2 {
		t.Fatalf("compileRulePlanForNodes failed: len=%d err=%v", len(plan.rules), err)
	}
	for _, item := range plan.rules {
		if item.ListenPort != 10443 || item.Paused || item.Protocol != "tcp" || len(item.TLSInbound) != 1 {
			t.Fatalf("unexpected compiled TLS item: %+v", item)
		}
	}

	// A stored legacy range must not start a listener on the former public port.
	legacy := inTLS
	legacy.PortRange = "30443->10443"
	oldRule := *r1
	oldRule.ListenPort = 30443
	snap = indexPlanSnapshot([]model.ForwardRule{oldRule}, []model.DeviceGroup{legacy}, []model.User{*admin})
	plan, err = compileRulePlanForNodes(snap, legacy.ID, legacy.Token, nil, now, now)
	if err != nil || len(plan.rules) != 1 || !plan.rules[0].Paused {
		t.Fatalf("expected paused rule with obsolete port range, plan=%+v err=%v", plan, err)
	}

	// 3. Policy=2 (TLS required) must reject plain rule
	inReq := model.DeviceGroup{
		Name: "ReqTLS-In", Type: model.DGTypeInbound, Token: "tok-reqtls",
		PortRange: "443", Config: `{"direct_policy":1,"tls_inbound_policy":2}`,
	}
	db.Create(&inReq)
	if _, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "plain-denied", DeviceGroupIn: int64(inReq.ID), DeviceGroupOut: &zero,
		ListenPort: 443, Dest: []string{"1.1.1.1:80"},
	}); err != ErrTLSInboundRequired {
		t.Fatalf("expected ErrTLSInboundRequired on policy=2, got %v", err)
	}
}

func TestTLSInbound_BatchValidation_ClearTLS_PolicyToggle_And_Diagnose(t *testing.T) {
	openSingleAccountServiceDB(t)
	db := model.DB
	ctx := context.Background()

	admin := &model.User{Username: "admin"}
	db.Create(admin)
	zero := int64(0)

	inNoTLS := model.DeviceGroup{
		Name: "NoTLS-Batch", Type: model.DGTypeInbound, Token: "tok-notls-batch",
		PortRange: "20001-20010", Config: `{"direct_policy":1}`,
	}
	db.Create(&inNoTLS)
	rPlain, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "plain-1", DeviceGroupIn: int64(inNoTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 20001, Dest: []string{"1.1.1.1:80"},
	})
	if err != nil {
		t.Fatalf("create plain rule: %v", err)
	}

	// 1. BatchChangeRules must reject injecting TLS onto a tls_inbound_policy=0 group
	updated, rejected, err := DefaultForwardRuleService.BatchChangeRules(ctx, admin, BatchChangeRequest{
		DeviceGroupIn: int64(inNoTLS.ID),
		Content:       `{"listen_port":20001,"dest":["1.0.0.1:80"],"tls":[{"sni":"hack.example.com"}]}`,
	})
	if err != nil || updated != 0 || rejected != 1 {
		t.Fatalf("expected BatchChangeRules to reject TLS on policy=0: updated=%d rejected=%d err=%v", updated, rejected, err)
	}
	var refreshedPlain model.ForwardRule
	db.First(&refreshedPlain, rPlain.ID)
	if len(refreshedPlain.GetParsedConfig().TLS) != 0 {
		t.Fatalf("plain rule must remain without TLS")
	}

	// 2. Shared-port TLS rules on the ingress group
	inTLS := model.DeviceGroup{
		Name: "Batch-TLS", Type: model.DGTypeInbound, Token: "tok-batch-tls",
		PortRange: "10443,10444", Config: `{"direct_policy":1,"tls_inbound_policy":1}`,
	}
	db.Create(&inTLS)
	r1, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "sni-1", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Dest: []string{"1.1.1.1:8080"},
		Config: `{"tls":[{"sni":"a.example.com"}]}`,
	})
	if err != nil {
		t.Fatalf("create r1: %v", err)
	}
	r2, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "sni-2", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10443, Dest: []string{"1.0.0.1:8080"},
		Config: `{"tls":[{"sni":"b.example.com"}]}`,
	})
	if err != nil {
		t.Fatalf("create r2: %v", err)
	}

	// 3. BatchUpdateRules patching accept_proxy_protocol on ONLY ONE sibling of a shared port must fail & roll back
	if err := DefaultForwardRuleService.BatchUpdateRules(ctx, admin, []BatchUpdateItem{{
		IDs:    []uint{r1.ID},
		Column: "config_patch",
		Value:  map[string]interface{}{"accept_proxy_protocol": float64(1)},
	}}); err == nil {
		t.Fatalf("expected accept_proxy_protocol mismatch error when patching only 1 of 2 shared-port TLS rules")
	}

	// 4. Patching BOTH siblings together on the shared port must succeed!
	if err := DefaultForwardRuleService.BatchUpdateRules(ctx, admin, []BatchUpdateItem{{
		IDs:    []uint{r1.ID, r2.ID},
		Column: "config_patch",
		Value:  map[string]interface{}{"accept_proxy_protocol": float64(1)},
	}}); err != nil {
		t.Fatalf("expected patching both shared-port siblings together to succeed, got: %v", err)
	}

	// 5. DiagnoseRule reports TLS inbound SNI
	diag, err := DefaultForwardRuleService.DiagnoseRule(ctx, admin, uint64(r1.ID))
	if err != nil {
		t.Fatalf("DiagnoseRule failed: %v", err)
	}
	logs, _ := diag["backend"].([]string)
	joined := strings.Join(logs, "\n")
	if !strings.Contains(joined, "TLS 入站卸载: a.example.com") {
		t.Fatalf("DiagnoseRule missing TLS summary:\n%s", joined)
	}

	// 6. Runtime policy toggle: admin disables tls_inbound_policy -> compileRulePlanForNodes pauses existing TLS rules
	inTLSDisabled := inTLS
	inTLSDisabled.Config = `{"direct_policy":1,"tls_inbound_policy":0}`
	now := time.Now()
	snap := indexPlanSnapshot([]model.ForwardRule{*r1, *r2}, []model.DeviceGroup{inTLSDisabled}, []model.User{*admin})
	plan, err := compileRulePlanForNodes(snap, inTLSDisabled.ID, inTLSDisabled.Token, map[string][]routeNode{
		inTLSDisabled.Token: {{Online: true, LastSeen: now, InstanceKey: inTLSDisabled.Token}},
	}, now, now)
	if err != nil {
		t.Fatalf("compileRulePlanForNodes after policy toggle failed: %v", err)
	}
	if len(plan.rules) != 2 || !plan.rules[0].Paused || !plan.rules[1].Paused {
		t.Fatalf("expected both TLS rules to be paused when tls_inbound_policy becomes 0: %+v", plan.rules)
	}

	// 7. UpdateRule with TLS=false clears TLS cleanly (on non-shared port 10444)
	rSolo, err := DefaultForwardRuleService.CreateRule(ctx, admin, 0, ForwardRuleSaveRequest{
		Name: "solo-tls", DeviceGroupIn: int64(inTLS.ID), DeviceGroupOut: &zero,
		ListenPort: 10444, Dest: []string{"1.1.1.1:8080"},
		Config: `{"tls":[{"sni":"solo.example.com"}]}`,
	})
	if err != nil {
		t.Fatalf("create solo-tls: %v", err)
	}
	cleared, err := DefaultForwardRuleService.UpdateRule(ctx, admin, int(rSolo.ID), ForwardRuleSaveRequest{
		Config: map[string]interface{}{"dest": []string{"1.1.1.1:8080"}, "protocol": "tcp"},
		TLS:    false,
	})
	if err != nil {
		t.Fatalf("clear TLS via UpdateRule failed: %v", err)
	}
	if len(cleared.GetParsedConfig().TLS) != 0 {
		t.Fatalf("expected TLS cleared, still got: %+v", cleared.GetParsedConfig().TLS)
	}
}

func TestTLSSharedPortBackupAndBatch(t *testing.T) {
	openSingleAccountServiceDB(t)
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	user := &model.User{Username: "panel"}
	must(model.DB.Create(user).Error)
	dg := model.DeviceGroup{UID: int64(user.ID), Type: model.DGTypeInbound, Token: "shared", Name: "shared", PortRange: "10443-10445", Config: `{"direct_policy":1,"tls_inbound_policy":1}`}
	must(model.DB.Create(&dg).Error)
	service := DefaultForwardRuleService
	in := int64(dg.ID)
	created, rejected, err := service.BatchCreateRules(ctx, user, 0, BatchCreateRequest{DeviceGroupIn: in,
		Config: `{"dest":["localhost:8080"]}`,
		Content: `{"listen_port":10443,"tls":{"sni":"a.test"}}
{"listen_port":10443,"tls":{"sni":"b.test"}}
{"listen_port":10443,"tls":{"sni":"A.TEST."}}`})
	must(err)
	if created != 2 || rejected != 1 {
		t.Fatalf("created %d rejected %d", created, rejected)
	}
	if p := AllocatePort(in, dg.PortRange); p != 10444 {
		t.Fatalf("next port %d", p)
	}
	results, err := service.SearchRules(ctx, user, SearchRuleRequest{GidIn: in, ListenPort: 10443})
	must(err)
	if len(results) != 2 || results[0].ListenPort != 10443 {
		t.Fatal("missing local port")
	}
	updated, rejected, err := service.BatchChangeRules(ctx, user, BatchChangeRequest{DeviceGroupIn: in, Content: "10443,localhost:9090"})
	must(err)
	if updated != 0 || rejected != 1 {
		t.Fatal("ambiguous edit must be rejected")
	}
	err = service.BatchUpdateRules(ctx, user, []BatchUpdateItem{{IDs: []uint{results[0].ID}, Column: "config", Value: results[1].Config}})
	if err == nil {
		t.Fatal("duplicate SNI accepted in full config replacement")
	}
	snap, err := ExportPanelBackup(ctx, user.ID)
	must(err)
	must(RestorePanelBackup(ctx, user.ID, snap))
	snap.Rules[0].Config = snap.Rules[1].Config
	if snap.validate() == nil {
		t.Fatal("restore accepted duplicate SNI")
	}
	dg.ID = 0
	dg.Name = "required"
	dg.Token = "required"
	dg.Config = `{"direct_policy":1,"tls_inbound_policy":2}`
	must(model.DB.Create(&dg).Error)
	must(service.BatchUpdateRules(ctx, user, []BatchUpdateItem{{IDs: []uint{results[0].ID, results[1].ID}, Column: "device_group_in", Value: dg.ID}}))
}

func TestTLSInputValidation(t *testing.T) {
	for _, cfg := range []string{`{"tls_inbound_policy":-1}`, `{"tls_inbound_policy":3}`, `{"tls_inbound_policy":"1"}`, `{"tls_inbound_policy":1.5}`} {
		group := model.DeviceGroup{Type: model.DGTypeInbound, Config: cfg}
		if group.ValidateConfiguration() == nil {
			t.Errorf("accepted %s", cfg)
		}
	}
	for _, cfg := range []string{`{"tls":[{}, {"sni":"*"}]}`, `{"tls":{"key":"invalid"}}`, `{"tls":{"sni":"a*b.net"}}`, `{"tls":{"cert":3,"key":3}}`, `{"tls":{"alpn":[1]}}`, `{"tls":{"alpn":"1,2,3,4,5,6,7,8,9"}}`} {
		if _, err := DecodeForwardConfig(cfg, 0); err == nil {
			t.Errorf("accepted %s", cfg)
		}
	}
	for _, raw := range []string{`{"tls":{"key":"sensitive"}}`, `{"config":"{\"key\":\"-----BEGIN PRIVATE KEY-----sensitive\"}"}`, `{"key":"-----BEGIN PRIVATE KEY-----sensitive`} {
		if strings.Contains(SanitizeAuditPayload([]byte(raw)), "sensitive") {
			t.Fatal("key appeared in audit")
		}
	}
}

func TestPublicAddrWeightedEgressSelection(t *testing.T) {
	now := time.Now()
	out := model.DeviceGroup{ID: 2, Type: model.DGTypeOutboundBySite, ConnectHost: "other.test:28888"}
	peers := []routeNode{
		{Online: true, LastSeen: now, Weight: 2, PublicAddr: ":40001", ProbeIP: netip.MustParseAddr("192.0.2.1"), SecurityVersion: 1, TunnelPublicKey: tunnel.NewIdentity().PublicKey()},
		{Online: true, LastSeen: now, Weight: 7, PublicAddr: "two.test:40002", SecurityVersion: 1, TunnelPublicKey: tunnel.NewIdentity().PublicKey()},
	}
	resolve := func() []string {
		eps, _, msg, _ := resolveOutboundBackends(out, peers, "tcp", now, now, false)
		if msg != "" {
			t.Fatal(msg)
		}
		var names []string
		for _, ep := range eps {
			names = append(names, ep.Addr)
			if ep.Weight != 2 && ep.Weight != 7 {
				t.Fatalf("weight %d", ep.Weight)
			}
		}
		return names
	}
	if got := strings.Join(resolve(), ","); got != "192.0.2.1:40001,two.test:40002" {
		t.Fatalf("endpoints %q", got)
	}
	peers[0].Disabled = true
	if got := strings.Join(resolve(), ","); got != "two.test:40002" {
		t.Fatal(got)
	}
	peers[0].Disabled = false
	peers[1].Online = false
	if got := strings.Join(resolve(), ","); got != "192.0.2.1:40001" {
		t.Fatal(got)
	}
}

func TestControlHTTPSRequiresTrustedProxy(t *testing.T) {
	old := config.GlobalConfig.TrustedProxies
	t.Cleanup(func() { config.GlobalConfig.TrustedProxies = old })
	config.GlobalConfig.TrustedProxies = []string{"127.0.0.1"}
	req := httptest.NewRequest("GET", "http://localhost/api/v1/client/ws", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.RemoteAddr = "127.0.0.2:51000"
	if isHTTPSControlRequest(req) {
		t.Fatal("untrusted source")
	}
	req.RemoteAddr = "127.0.0.1:51000"
	if !isHTTPSControlRequest(req) {
		t.Fatal("trusted proxy not recognized")
	}
}
