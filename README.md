# happyrelay

happyrelay 是自托管的 TCP/UDP 转发与节点运维系统，由 Go 主控、React 控制台和 Go 节点组成。主控使用 SQLite，节点通过 TLS、QUIC、WebSocket 或 HTTP 隧道转发业务流量。

## 部署

Linux amd64/arm64 可使用主控安装脚本：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/bryet/happyrelay/main/install.sh)
```

安装脚本默认使用 `18888` 端口监听纯 HTTP，适合部署完成后由 Nginx 反向代理提供 HTTPS。需要直接启用证书时，再显式传入 `--domain` 或 `--tls-mode`。

安装后的主控和节点目录分别为 `/opt/happyrelay/master`、`/opt/happyrelay/node`。节点安装脚本和二进制从指定主控获取；主控安装包内置两种架构的节点程序，安装脚本将它们发布到主控下载目录。

纯手动操作请阅读[主控与节点手动部署指南](docs/MANUAL_DEPLOYMENT.md)，主控和节点均可直接解压发布包、修改预置配置并启动。

## 从源码构建

Go 版本以 [go.mod](go.mod) 为准。前端 Node.js 版本以 [frontend/package.json](frontend/package.json) 为准。

```bash
mkdir -p build
CGO_ENABLED=0 go build -trimpath -o build/master ./cmd/master
CGO_ENABLED=0 go build -trimpath -o build/node ./cmd/node
CGO_ENABLED=0 go build -trimpath -o build/maintenance ./cmd/maintenance
npm --prefix frontend ci
npm --prefix frontend run build
node docs/manual/build_site.mjs
mkdir -p public/console public/docs
cp -a frontend/dist/. public/console/
cp -a docs/manual/site/. public/docs/
```

创建主控配置可参考 [config.example.yml](config.example.yml)。管理员首次初始化、HTTPS、systemd 与节点接入步骤见手动部署指南。

`deps/smux`、`deps/quic-go` 是 `go.mod` 指定的本地依赖源码，构建时必须保留。`internal/master/geoip/country.mmdb.gz` 是内嵌地区数据库；`public/` 中的探针、终端及其静态资源也是主控运行资源。

## 使用

- 控制台：`/console/`；使用手册：`/docs/`。
- 节点管理提供隧道入口、隧道出口；单端隧道使用左侧独立页面。
- 规则弹窗第一行是隧道入口和监听端口，第二行是隧道出口和连接端口。
- 连接端口可指定 NAT 公网映射；出口继续共用原隧道监听，默认 `28888` 或节点既有配置。
- 回环目标指向执行目标拨号的节点本机；规则与 UID 授权、私网策略和资源预算仍生效。
- 节点保持持久 journal 和流量确认水位，升级时保留数据、配置和持久状态。

## 文档

- [商业功能移除计划与记录](docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md)
- [主控与节点纯手动部署指南](docs/MANUAL_DEPLOYMENT.md)

在线使用手册 `/docs/` 由保留的手动部署指南生成；英文入口提供同一份部署文档。

## 发布

[GitHub 工作流](.github/workflows/release.yml) 构建 Linux amd64/arm64 主控、节点、维护工具、控制台和使用手册。主控归档包含可直接编辑的配置文件和双架构节点程序。Release 同时提供节点部署包和独立节点二进制。主控安装脚本从归档中读取节点程序并发布到主控下载目录。安装默认仓库为 `bryet/happyrelay`。

源码仓库不保存依赖缓存、编译产物、历史测试脚本或原始实验数据。`frontend/dist`、`docs/manual/site` 等目录由构建生成。

许可证见 [LICENSE](LICENSE)。保留的第三方资源附有各自许可证。
