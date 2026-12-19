# 统一运行目录

所有项目运行文件以 `/opt/happyrelay` 为根目录，主控与节点分开管理。构建源码及发布归档仍位于仓库中；HTTP 路由保持 `/console/`、`/docs/`、`/download/` 和 `/api/v1/`。

| 内容 | 主控 | 节点 |
| --- | --- | --- |
| 根目录 | `/opt/happyrelay/master` | `/opt/happyrelay/node` |
| 二进制 | `bin/master`、`bin/maintenance`、`bin/happyrelay` | `bin/node` |
| 配置 | `config/config.yml`、`config/admin.env` | `config/node.env` |
| 签名材料 | `keys/release-signing.key`、`keys/release-signing.pub` | `keys/release-signing.pub` |
| TLS 材料 | `certs/tls.crt`、`certs/tls.key`、`certs/master-ca.crt` | `certs/master-ca.crt`、`certs/node-ca-bundle.crt` |
| 数据 | `data/data.db` | `data/state/`，按主控/设备组身份区分默认 journal |
| 备份 | `backups/` | 安装失败恢复材料仅由本次安装暂存 |
| 日志 | `logs/master.log` | `logs/node.log` |
| 服务文件 | `systemd/` | `systemd/` |
| 静态资源 | `public/`，包括控制台、手册、节点下载文件 | 不提供静态站点 |
| 节点分发 | `public/download/`，包含 amd64/arm64 节点程序、签名、公钥和离线包 | 在线安装从主控 `/download/` 获取程序与签名，执行文件位于 `bin/node` |

证书客户端位于主控 `tools/acme/`，账户状态位于 `keys/acme/`，证书状态位于 `certs/acme/`。HTTPS 代理配置和数据也保存在主控目录中。备份定时任务的实际 unit 文件位于主控 `systemd/`。

systemd、系统命令 PATH 和 sysctl 的注册入口仍由操作系统管理；这些入口使用指向上述目录的链接，不在系统目录存放项目二进制、密码、密钥或业务数据。系统 CA 信任库、`/proc` 等共享只读资源不属于项目运行文件。

普通 happyrelay 安装和升级保留账号、规则、节点身份、journal、序号及 ACK 水位。仅处理当前组件布局，不采用旧项目/平铺目录作为兼容输入。显式自定义路径仍作为管理员覆盖选项保留。

主控安装器先验证主控发布包及分发脚本，部署并启动主控，通过健康检查后，从同版本 GitHub Release 下载两个架构的节点程序。默认分发目录为 `/opt/happyrelay/master/public/download`，两份程序均通过 SHA-256/ELF 架构校验后才签名并发布，由主控提供 `/download` 路由。主控发布包不携带节点程序；本地 `--tarball` 安装也需要访问对应 Release。节点安装器保留当前 journal，变更显式目录需使用 `node traffic-migrate`，失败恢复保留最新确认状态。

自签 HTTPS 的节点部署命令自动获取主控 CA，先验证由控制台提供的 SHA-256 指纹，再进行严格 TLS 下载；安装器将持久信任包存放在 `/opt/happyrelay/node/certs/node-ca-bundle.crt`，并通过 `SSL_CERT_FILE` 提供给节点进程。临时证书与脚本在 `/opt/happyrelay/.node-bootstrap.*` 中暂存，命令结束即清理，无需事先准备节点 CA 文件。

节点在线资源下载来源固定为指定主控的 `/download/`，包含安装脚本、CA、签名公钥、程序和签名。下载命令忽略 curl 配置文件，并通过零次重定向限制拒绝跳转；节点下载函数在调用 curl 前拒绝非主控下载地址。主控配置请求不跟随重定向；页面不再提供外站脚本线路。主控获取 Release 文件的流程继续由主控安装器负责。

主控卸载操作仅处理主控组件，保留节点目录；主控备份与签名材料仍按卸载命令的说明保留。彻底清空全部数据须另行明确要求。

2026-12-18 22:01 UTC 的本机部署使用更名前的 `/opt/hyperrelay` 布局，尚未因本次源码更名重新部署。原始运行记录见 [本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。
