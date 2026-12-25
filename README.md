# happyrelay

happyrelay 是自托管的 TCP/UDP 转发与节点运维系统，由 Go 主控、React 控制台和 Go 节点组成。主控使用 SQLite，节点通过 TLS、QUIC、WebSocket 或 HTTP 隧道转发业务流量。

## 部署

Linux amd64/arm64 可使用主控安装脚本：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/bryet/happyrelay/main/install.sh)
```

安装脚本默认使用 `18888` 端口监听纯 HTTP，适合部署完成后由 Nginx 反向代理提供 HTTPS。需要直接启用证书时，再显式传入 `--domain` 或 `--tls-mode`。

如已将对应架构的主控压缩包放在 `/root`，并把安装脚本保存为 `/root/install.sh`，直接运行 `bash /root/install.sh` 即可。脚本会自动使用 `/root/happyrelay-linux-amd64.tar.gz` 或 `/root/happyrelay-linux-arm64.tar.gz`，不再从 GitHub 下载主控压缩包。也可通过 `--tarball <路径>` 指定其他位置。离线模式要求系统已具备所需命令和 systemd。

安装后的主控和节点目录分别为 `/opt/happyrelay/master`、`/opt/happyrelay/node`。节点安装脚本从主控下载对应架构的节点压缩包；主控下载目录包含两个节点压缩包和在线安装脚本。

纯手动操作请阅读[主控与节点手动部署指南](docs/MANUAL_DEPLOYMENT.md)，主控和节点均可直接解压发布包、修改预置配置并启动。

## 从源码构建

Go 版本以 [go.mod](go.mod) 为准。前端 Node.js 版本以 [frontend/package.json](frontend/package.json) 为准。

```bash
mkdir -p build
CGO_ENABLED=0 go build -trimpath -o build/master ./cmd/master
CGO_ENABLED=0 go build -trimpath -o build/node ./cmd/node
npm --prefix frontend ci
npm --prefix frontend run build
node docs/manual/build_site.mjs
mkdir -p public/console public/docs
cp -a frontend/dist/. public/console/
cp -a docs/manual/site/. public/docs/
```

创建主控配置可参考 [config.example.yml](config.example.yml)。初始面板账号设置、HTTPS、systemd 与节点接入步骤见手动部署指南。

`deps/smux`、`deps/quic-go` 是 `go.mod` 指定的本地依赖源码，构建时必须保留。`internal/master/geoip/country.mmdb.gz` 是内嵌地区数据库；`public/` 中的终端和控制台静态资源也是主控运行资源。

## 使用

- 控制台：`/console/`；使用手册：`/docs/`。
- 节点管理统一提供隧道入口和隧道出口。
- 个人面板只有一个登录账号。首次安装默认用户名为 `admin`，可用 `--panel-user` 自定义。登录后可在右上角的「个人资料」中修改用户名或密码。修改成功后，所有设备都需要重新登录。升级保留已有账号。
- 点击右上角头像左侧的齿轮，选择「备份恢复」即可下载或导入带时间的 JSON 备份。文件包含节点令牌，请妥善保管。恢复前请先[了解覆盖范围](docs/MANUAL_DEPLOYMENT.md#备份恢复)。
- 入口节点的「允许端口范围」和规则的「监听端口」都填本机端口。若网关把公网 `30443` 转到本机 `10443`，规则填 `10443`，用户访问 `30443`。
- 出口经过 NAT 时，在部署弹窗为每台实例设置「公网映射地址」，如 `nat.example.com:41000` 或 `:41000`。旧版按规则设置的端口已停用，升级前请参阅[迁移步骤](docs/HYPERRELAY_V1.1.0_DIFF.md)。
- 入口可允许或强制 TLS。不同 SNI 可共享 TCP 端口，支持 ALPN 和自定义证书。详见[节点配置](docs/MANUAL_DEPLOYMENT.md#nat-与-tls-入站)。
- 回环目标指向执行目标拨号的节点本机；出入口配对策略、目标校验和资源限制仍生效。
- 节点保持持久 journal 和流量确认水位，升级时保留数据、配置和持久状态。

## 文档

- [商业功能移除计划与记录](docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md)
- [主控与节点纯手动部署指南](docs/MANUAL_DEPLOYMENT.md)

在线使用手册 `/docs/` 由保留的手动部署指南生成；英文入口提供同一份部署文档。

## 发布

[GitHub 工作流](.github/workflows/release.yml) 为 Linux amd64 和 arm64 构建主控与节点，并将控制台和使用手册打入主控包。Release 只附带主控包和节点包。每个包都包含完整目录结构，可直接解压到 `/opt`，主控包的 `/download/` 中含两个节点包和在线安装脚本。安装默认仓库为 `bryet/happyrelay`。

源码仓库不保存依赖缓存、编译产物、历史测试脚本或原始实验数据。`frontend/dist`、`docs/manual/site` 等目录由构建生成。

许可证见 [LICENSE](LICENSE)。保留的第三方资源附有各自许可证。
