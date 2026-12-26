package agent

import (
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"happyrelay/internal/noderelease"
	"happyrelay/pkg/protocol"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

func maintenanceCapabilities(cfg NodeConfig) *protocol.NodeMaintenance {
	server, err := url.Parse(cfg.MasterURL)
	if err != nil || server.Scheme != "https" || runtime.GOOS != "linux" || (!cfg.RemoteTerminal && !cfg.RemoteUpdate) {
		return nil
	}
	cap := &protocol.NodeMaintenance{Terminal: cfg.RemoteTerminal}
	if cfg.RemoteUpdate && protocol.NodeReleaseName(runtime.GOARCH) != "" && os.Getenv("INVOCATION_ID") != "" {
		if exe, err := os.Open("/proc/self/exe"); err == nil {
			defer exe.Close()
			digest := sha256.New()
			n, err := io.Copy(digest, io.LimitReader(exe, protocol.MaxNodeRelease+1))
			if err == nil && n > 0 && n <= protocol.MaxNodeRelease {
				cap.Update, cap.Arch, cap.Build = true, runtime.GOARCH, hex.EncodeToString(digest.Sum(nil))
				cap.ArchiveUpdate = true
			}
		}
	}
	return cap
}

func (a *Agent) startNodeUpdate(ctx context.Context, conn *websocket.Conn, job protocol.NodeUpdateRequest) {
	if !a.updateMu.TryLock() {
		_ = a.sendControl(conn, protocol.MsgTypeUpdateReport, protocol.NodeUpdateReport{ID: job.ID, State: "failed", Error: "节点正在更新"})
		return
	}
	go func() {
		defer a.updateMu.Unlock()
		a.runNodeUpdate(ctx, conn, job)
	}()
}

func (a *Agent) runNodeUpdate(ctx context.Context, conn *websocket.Conn, job protocol.NodeUpdateRequest) {
	fail := func(err error) {
		_ = a.sendControl(conn, protocol.MsgTypeUpdateReport, protocol.NodeUpdateReport{ID: job.ID, State: "failed", Error: err.Error()})
	}
	if a.maintenance == nil || !a.maintenance.Update {
		fail(errors.New("节点未启用受系统服务管理的远程更新"))
		return
	}
	select {
	case <-a.restart:
		return
	default:
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	executable, err := os.Executable()
	if err == nil {
		executable, err = filepath.EvalSymlinks(executable)
	}
	if err != nil {
		fail(errors.New("无法确定当前节点程序路径"))
		return
	}
	err = installNodeRelease(ctx, a.cfg.MasterURL, executable, a.maintenance.Arch, job)
	if err != nil {
		fail(err)
		return
	}
	if err := a.sendControl(conn, protocol.MsgTypeUpdateReport, protocol.NodeUpdateReport{ID: job.ID, State: "restarting"}); err != nil {
		if err := os.Rename(executable+".previous", executable); err != nil {
			logrus.Error("更新确认未送达且恢复旧二进制失败，请检查备份")
		}
		return
	}
	close(a.restart)
}

func installNodeRelease(ctx context.Context, master, executable, arch string, job protocol.NodeUpdateRequest) error {
	release := protocol.NodeReleaseName(arch)
	if release == "" {
		return errors.New("不支持的节点架构")
	}
	for _, digest := range []string{job.SHA256, job.ArchiveSHA256} {
		if decoded, err := hex.DecodeString(digest); err != nil || len(decoded) != sha256.Size {
			return errors.New("节点压缩包或程序的更新摘要无效")
		}
	}
	endpoint, err := url.Parse(master)
	if err != nil || endpoint.Scheme != "https" || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return errors.New("节点更新需要受信任的 HTTPS 主控")
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	archive, err := fetchRelease(ctx, client, endpoint.JoinPath("download", release).String(), noderelease.MaxArchiveSize)
	if err != nil {
		return fmt.Errorf("下载节点压缩包失败: %w", err)
	}
	defer archive.Close()

	current, err := os.Stat(executable)
	if err != nil || !current.Mode().IsRegular() {
		return errors.New("当前节点程序无法替换")
	}
	staged, err := os.CreateTemp(filepath.Dir(executable), ".happyrelay-update-*")
	if err != nil {
		return errors.New("节点程序目录不可写")
	}
	defer os.Remove(staged.Name())
	defer staged.Close()
	digests, err := noderelease.Extract(staged, archive)
	if err != nil {
		return err
	}
	if digests.Archive != job.ArchiveSHA256 {
		return errors.New("节点压缩包摘要与更新任务不匹配")
	}
	if digests.Binary != job.SHA256 {
		return errors.New("节点程序摘要与更新任务不匹配")
	}
	// A mislabeled archive would otherwise make the service unable to restart.
	image, err := elf.NewFile(staged)
	if err != nil || image.Class != elf.ELFCLASS64 || image.Data != elf.ELFDATA2LSB ||
		(arch == "amd64" && image.Machine != elf.EM_X86_64) || (arch == "arm64" && image.Machine != elf.EM_AARCH64) {
		return errors.New("压缩包内的节点程序无效或与本机架构不匹配")
	}
	if err := staged.Chmod(current.Mode().Perm()); err != nil {
		return errors.New("无法设置节点程序权限")
	}
	if err := staged.Sync(); err != nil {
		return errors.New("无法持久化节点程序")
	}
	if err := staged.Close(); err != nil {
		return errors.New("无法完成节点程序写入")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	prior := staged.Name() + ".previous"
	defer os.Remove(prior)
	if err := os.Link(executable, prior); err != nil {
		return errors.New("无法保留更新前的节点程序")
	}
	if err := os.Rename(prior, executable+".previous"); err != nil {
		return errors.New("无法提交节点备份")
	}
	if err := os.Rename(staged.Name(), executable); err != nil {
		return errors.New("无法替换节点程序")
	}
	return nil
}

func fetchRelease(ctx context.Context, client *http.Client, address string, limit int64) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("无法连接发布端点")
	}
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit {
		resp.Body.Close()
		return nil, fmt.Errorf("发布端点 HTTP %d 或文件过大", resp.StatusCode)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(resp.Body, limit+1), resp.Body}, nil
}
