package agent

import (
	"context"
	"encoding/json"

	"happyrelay/pkg/protocol"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

func (a *Agent) readControlMessages(ctx context.Context, conn *websocket.Conn, plan *planControlSession, refresh func() error) error {
	var shell *nodeTerminal
	defer func() { shell.close() }()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		_ = refresh()

		var msg struct {
			Type    protocol.MsgType `json:"type"`
			Payload json.RawMessage  `json:"payload"`
		}
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		switch msg.Type {
		case protocol.MsgTypeTrafficAck:
			a.handleTrafficAck(msg.Payload)
		case protocol.MsgTypeRuleSync:
			if err := a.handleRuleSync(ctx, conn, plan, msg.Payload); err != nil {
				return err
			}
		case protocol.MsgTypeLookingGlassReq:
			var request protocol.LookingGlassReqPayload
			if json.Unmarshal(msg.Payload, &request) == nil {
				go a.replyLookingGlass(conn, request)
			}
		case protocol.MsgTypeTerminal:
			var frame protocol.TerminalFrame
			if json.Unmarshal(msg.Payload, &frame) == nil {
				shell = handleTerminal(ctx, shell, a.maintenance != nil && a.maintenance.Terminal, frame, func(frame protocol.TerminalFrame) error {
					return a.sendControl(conn, protocol.MsgTypeTerminal, frame)
				})
			}
		case protocol.MsgTypeNodeUpdate:
			var job protocol.NodeUpdateRequest
			if json.Unmarshal(msg.Payload, &job) == nil && len(job.ID) == 48 {
				a.startNodeUpdate(ctx, conn, job)
			}
		}
	}
}

func (a *Agent) handleTrafficAck(data json.RawMessage) {
	var ack protocol.TrafficAckPayload
	if err := json.Unmarshal(data, &ack); err != nil {
		return
	}
	j := a.journal()
	if j == nil {
		return
	}
	if err := j.acknowledge(ack); err != nil {
		logrus.Error("流量批次确认持久化失败，将保留重试状态")
	}
	if len(ack.Rejected) > 0 {
		logrus.Warnf("流量批次部分规则已删除或不属于本节点，拒绝计费规则 ID: %v", ack.Rejected)
	}
}

func (a *Agent) handleRuleSync(ctx context.Context, conn *websocket.Conn, plan *planControlSession, data json.RawMessage) error {
	var syncPayload protocol.RuleSyncPayload
	if err := json.Unmarshal(data, &syncPayload); err != nil {
		return nil
	}
	accepted, err := plan.admit(syncPayload)
	if err != nil {
		if syncPayload.Plan == nil {
			logrus.Warn("计划预检失败，保留先前有效计划")
			return nil
		}
		return a.sendControl(conn, protocol.MsgTypeRuleSyncAck, protocol.RuleSyncAckPayload{
			Version: syncPayload.Version,
			Plan:    protocol.Receipt(syncPayload, "rejected", err.Error()),
		})
	}
	if !accepted {
		return nil
	}
	if syncPayload.Plan != nil {
		ack := protocol.RuleSyncAckPayload{
			Version: syncPayload.Version,
			Plan:    protocol.Receipt(syncPayload, "prepared", ""),
		}
		if err := a.sendControl(conn, protocol.MsgTypeRuleSyncAck, ack); err != nil {
			return err
		}
	}

	if a.cfg.IsOutbound {
		if syncPayload.OutboundPolicy != nil {
			a.applyOutboundPolicy(*syncPayload.OutboundPolicy)
		}
		if syncPayload.TunnelPolicy != nil {
			a.applyTunnelPolicy(*syncPayload.TunnelPolicy)
		}
	}
	if a.cfg.IsOutbound {
		logrus.Infof("收到主控规则与出口授权同步指令：入口监听规则=%d，出口授权=%d", len(syncPayload.Rules), lenTunnelGrants(syncPayload.TunnelPolicy))
	} else {
		logrus.Infof("收到主控规则同步指令，总计 %d 条规则", len(syncPayload.Rules))
	}
	a.ruleControl.submit(ctx, conn, syncPayload)
	return nil
}

// Old Masters receive a terminal failure; no probe command is executed.
func (a *Agent) replyLookingGlass(conn *websocket.Conn, request protocol.LookingGlassReqPayload) {
	_ = a.sendControl(conn, protocol.MsgTypeLookingGlassResp, protocol.LookingGlassRespPayload{ReqID: request.ReqID, Error: "network probing has been retired"})
}
