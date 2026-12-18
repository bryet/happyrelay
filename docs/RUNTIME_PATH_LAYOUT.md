# 统一运行目录

所有项目运行文件以 `/opt/hyperrelay` 为根目录，主控与节点分开管理。构建源码及发布归档仍位于仓库中；HTTP 路由保持 `/console/`、`/docs/`、`/download/` 和 `/api/v1/`。

| 内容 | 主控 | 节点 |
| --- | --- | --- |
| 根目录 | `/opt/hyperrelay/master` | `/opt/hyperrelay/node` |
| 二进制 | `bin/master`、`bin/maintenance`、`bin/hyperrelay` | `bin/node` |
| 配置 | `config/config.yml`、`config/admin.env` | `config/node.env` |
| 签名材料 | `keys/release-signing.key`、`keys/release-signing.pub` | `keys/release-signing.pub` |
| TLS 材料 | `certs/tls.crt`、`certs/tls.key`、`certs/master-ca.crt` | `certs/master-ca.crt`、`certs/node-ca-bundle.crt` |
| 数据 | `data/data.db` | `data/state/`，按主控/设备组身份区分默认 journal |
| 备份 | `backups/` | 安装失败恢复材料仅由本次安装暂存 |
| 日志 | `logs/master.log` | `logs/node.log` |
| 服务文件 | `systemd/` | `systemd/` |
| 静态资源 | `public/`，包括控制台、手册、节点下载文件 | 不提供静态站点 |

证书客户端位于主控 `tools/acme/`，账户状态位于 `keys/acme/`，证书状态位于 `certs/acme/`。HTTPS 代理配置和数据也保存在主控目录中。备份定时任务的实际 unit 文件位于主控 `systemd/`。

systemd、系统命令 PATH 和 sysctl 的注册入口仍由操作系统管理；这些入口使用指向上述目录的链接，不在系统目录存放项目二进制、密码、密钥或业务数据。系统 CA 信任库、`/proc` 等共享只读资源不属于项目运行文件。

普通安装和升级保留账号、规则、节点身份、journal、序号及 ACK 水位。旧平铺目录与原 `/etc/hyperrelay`、`/var/lib/hyperrelay` 只作为兼容迁移输入；不会用空 journal 替代未确认批次。显式自定义路径仍作为管理员覆盖选项保留。

主控安装器在取得新发布包后迁移旧平铺目录，保留一致性数据库副本和旧数据用于恢复。节点安装器先停止旧服务，使用 `node traffic-migrate` 转移原显式 journal；失败恢复同样采用该工具保持最新确认状态。无法完成恢复时保留状态和安装备份目录，供运维恢复。

主控卸载操作仅处理主控组件，保留节点目录；主控备份与签名材料仍按卸载命令的说明保留。彻底清空全部数据须另行明确要求。

2026-12-18 22:01 UTC，本机已按用户明确要求清空重装，实际切换到本布局；主控使用公网 HTTPS 18888 端口。当前运行路径与验证记录见 [本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。
