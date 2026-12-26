package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"happyrelay/internal/master/middleware"
	"happyrelay/internal/noderelease"
	"happyrelay/pkg/protocol"

	"github.com/sirupsen/logrus"
)

type NodeUpdateStatus struct {
	ID            string `json:"id"`
	NodeID        uint   `json:"node_id"`
	State         string `json:"state"`
	SHA256        string `json:"sha256"`
	ArchiveSHA256 string `json:"archive_sha256"`
	Error         string `json:"error,omitempty"`
}

type nodeUpdateJob struct {
	NodeUpdateStatus
	owner   uint
	node    *ConnectedNode
	created time.Time
}

func (job *nodeUpdateJob) active() bool { return job.State == "queued" || job.State == "restarting" }

func (m *NodeManager) pruneUpdates(now time.Time) {
	for id, job := range m.updates {
		elapsed := now.Sub(job.created)
		if elapsed >= 30*time.Minute {
			delete(m.updates, id)
		} else if elapsed >= 3*time.Minute && job.active() {
			job.State, job.Error = "failed", "等待节点确认更新超时，请检查节点状态和更新前备份"
		}
	}
}

func (m *NodeManager) QueueNodeUpdates(ctx context.Context, htmlPath string, owner uint, handles []string) ([]NodeUpdateStatus, error) {
	if len(handles) == 0 || len(handles) > 16 {
		return nil, errors.New("请选择 1 至 16 个节点")
	}
	now := time.Now()
	nodes := make([]*ConnectedNode, 0, len(handles))
	releases := make(map[string]noderelease.Digests, 2)
	seen := make(map[string]bool, len(handles))
	for _, handle := range handles {
		if _, err := ownedNodeKey(ctx, owner, handle); err != nil {
			return nil, err
		}
		node, err := m.maintenanceNode(ctx, handle)
		if err != nil {
			return nil, err
		}
		nodeKey := node.InstanceKey()
		if seen[nodeKey] {
			continue
		}
		seen[nodeKey] = true
		cap := node.Maintenance
		if !cap.Update || protocol.NodeReleaseName(cap.Arch) == "" || len(cap.Build) != 64 {
			return nil, fmt.Errorf("节点 #%d 未启用 HTTPS 远程更新", node.ID)
		}
		if !cap.ArchiveUpdate {
			return nil, fmt.Errorf("节点 #%d 不支持压缩包更新，请先使用节点部署命令重新安装一次", node.ID)
		}
		if _, ok := releases[cap.Arch]; !ok {
			hash, err := publishedNodeDigests(htmlPath, cap.Arch)
			if err != nil {
				return nil, err
			}
			releases[cap.Arch] = hash
		}
		if releases[cap.Arch].Binary == cap.Build {
			return nil, fmt.Errorf("节点 #%d 已运行当前发行包", node.ID)
		}
		nodes = append(nodes, node)
	}
	m.maintenanceMu.Lock()
	defer m.maintenanceMu.Unlock()
	m.pruneUpdates(now)
	if len(m.updates)+len(nodes) > 128 {
		return nil, errors.New("节点更新任务已达上限，请稍后再试")
	}
	for _, job := range m.updates {
		if job.node != nil && seen[job.node.InstanceKey()] && job.active() {
			return nil, fmt.Errorf("节点 #%d 已有进行中的更新", job.NodeID)
		}
	}
	if m.updates == nil {
		m.updates = make(map[string]*nodeUpdateJob)
	}
	results := make([]NodeUpdateStatus, 0, len(nodes))
	for _, node := range nodes {
		id := middleware.GenerateToken()
		hash := releases[node.Maintenance.Arch]
		job := &nodeUpdateJob{
			NodeUpdateStatus: NodeUpdateStatus{ID: id, NodeID: node.ID, State: "queued", SHA256: hash.Binary, ArchiveSHA256: hash.Archive},
			owner:            owner, node: node, created: now,
		}
		m.updates[id] = job
		if !sendMaintenance(node, protocol.MsgTypeNodeUpdate, protocol.NodeUpdateRequest{ID: id, SHA256: job.SHA256, ArchiveSHA256: job.ArchiveSHA256}) {
			job.State, job.Error = "failed", "节点控制通道不可用，未能下发"
		}
		logrus.WithFields(logrus.Fields{"actor_id": owner, "node_id": node.ID, "update_state": job.State, "release_sha256": job.SHA256}).Info("节点更新")
		results = append(results, job.NodeUpdateStatus)
	}
	return results, nil
}

func (m *NodeManager) GetNodeUpdate(id string, owner uint) (NodeUpdateStatus, bool) {
	m.maintenanceMu.Lock()
	defer m.maintenanceMu.Unlock()
	m.pruneUpdates(time.Now())
	job := m.updates[id]
	if job == nil || job.owner != owner {
		return NodeUpdateStatus{}, false
	}
	return job.NodeUpdateStatus, true
}

func (m *NodeManager) acceptUpdateReport(node *ConnectedNode, report protocol.NodeUpdateReport) {
	m.maintenanceMu.Lock()
	defer m.maintenanceMu.Unlock()
	job := m.updates[report.ID]
	if job == nil || job.node != node || !job.active() {
		return
	}
	switch report.State {
	case "restarting":
		job.State = report.State
	case "failed":
		if len(report.Error) > 512 {
			report.Error = "节点更新失败"
		}
		job.State, job.Error = report.State, report.Error
	}
}

func (m *NodeManager) observeUpdateRestart(node *ConnectedNode) {
	if node.Maintenance.Build == "" || node.BootID == "" {
		return
	}
	m.maintenanceMu.Lock()
	defer m.maintenanceMu.Unlock()
	nodeKey := node.InstanceKey()
	for _, job := range m.updates {
		if job.active() && job.node != nil && job.node.InstanceKey() == nodeKey && job.node.BootID != node.BootID && job.SHA256 == node.Maintenance.Build {
			job.State, job.Error = "succeeded", ""
			logrus.WithFields(logrus.Fields{"actor_id": job.owner, "node_id": node.ID, "release_sha256": job.SHA256}).Info("节点已重新上线并确认更新")
		}
	}
}

func publishedNodeDigests(htmlPath, arch string) (noderelease.Digests, error) {
	filename := filepath.Join(htmlPath, "download", protocol.NodeReleaseName(arch))
	archive, err := os.Open(filename)
	if err != nil {
		return noderelease.Digests{}, fmt.Errorf("主控尚未发布节点压缩包 %s", filepath.Base(filename))
	}
	defer archive.Close()
	info, err := archive.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > noderelease.MaxArchiveSize {
		return noderelease.Digests{}, errors.New("已发布节点压缩包大小无效")
	}
	return noderelease.Extract(io.Discard, archive)
}
