# 本机公网 HTTPS 部署记录

2026-12-18 22:01 UTC，按用户要求卸载本机主控与节点，删除旧应用数据后，部署刚编译的 Linux arm64 二进制。主控直接通过 HTTPS 监听 18888 端口，使用最新前端及统一使用手册。源码尚未提交。

| 项目 | 当前部署 |
| --- | --- |
| 控制台 | [https://146.56.41.15:18888/console/](https://146.56.41.15:18888/console/) |
| 主控二进制 | `/opt/hyperrelay/master/bin/master` |
| 主控监听 | `0.0.0.0:18888`，直接终止 TLS |
| 本机节点 | `/opt/hyperrelay/node/bin/node`，连接 `https://146.56.41.15:18888`；入口 ID 1，在线 |
| 当前主控构建标识 | `native-20261218221811` |
| 主控配置 | `/opt/hyperrelay/master/config/config.yml`，0600 |
| 管理员凭据 | `/opt/hyperrelay/master/config/admin.env`，0600；用户名 `admin`，随机密码已重新生成 |
| 节点环境 | `/opt/hyperrelay/node/config/node.env`，0600 |
| 数据库 | `/opt/hyperrelay/master/data/data.db`，0600 |
| 节点持久状态 | `/opt/hyperrelay/node/data/state` |
| 运行日志 | 主控 `master/logs/master.log`；节点 `node/logs/node.log`，均位于 `/opt/hyperrelay` 下 |
| TLS 证书和密钥 | `/opt/hyperrelay/master/certs/tls.crt`、`tls.key`；Let's Encrypt YE2 正式 IP 证书，SAN `146.56.41.15` |
| 证书期限 | 2026-12-18 21:00:40 UTC 至 2026-12-25 13:00:39 UTC |
| 自动续签 | `hyperrelay-cert-renew.timer` 每 12 小时检查；实际 helper 为 `master/bin/renew-cert`，验证期间临时监听 80 端口 |
| 自动备份配置 | 每 24 小时，保留 7 份，目录 `/opt/hyperrelay/master/backups` |
| 服务注册 | unit 文件分别位于主控/节点 `systemd/`，通过 `/etc/systemd/system/` 链接注册；主控、节点和续签定时器均 active、enabled |

旧 `/opt/hyperrelay`、`/etc/hyperrelay` 和 `/var/lib/hyperrelay` 已在安装前完全删除，包括数据库、备份、密码、签名密钥、TLS 密钥、ACME 账户与节点 journal；没有保留旧应用数据备份。新密码、节点令牌、签名密钥及 TLS 材料重新生成。临时新安装目录与凭据副本在成功后清除。仓库源码、构建产物和系统共享日志保留。

新数据库包含管理员 1 个、默认节点记录 3 个、转发规则 0 条，完整性检查为 `ok`。商业表和 `chain_outbounds` 未创建。主控提供的在线安装脚本完成本机节点安装，自动下载公钥及签名并校验，节点在线且实际运行文件匹配此次构建：

| 组件 | SHA-256 |
| --- | --- |
| 主控 | `ec82d505a2b3dfe14fa69a72c553407d657bc2a625a8e87c8b5f75c67401f9a2` |
| 节点 | `513c5c23b0ad6aa412cb7bb606a2cabf9181f8b7b44b98f56f2ef7bd14230878` |

公网 HTTPS API、控制台与使用手册返回 HTTP 200；实际返回的前端 HTML、JS、CSS 已与此次构建逐个比对一致。未进行浏览器自动化验收，页面实际查看由用户完成。未执行 Go 单元测试，部署检查不等同于完整测试通过。

查看新密码：

```bash
sudo cat /opt/hyperrelay/master/config/admin.env
```

详细部署记录位于 `/opt/hyperrelay/master/deployment-status.json`。服务管理使用 `systemctl status hyperrelay-master hyperrelay-node`；`hyperrelay status` 为安装在 `/usr/local/bin/hyperrelay` 的链接入口。证书客户端代码位于 `master/tools/acme/`，新账户状态位于 `master/keys/acme/`，证书状态位于 `master/certs/acme/`。

## 主控单独更新

2026-12-18 22:20 UTC，只重新编译 Linux arm64 主控，并替换 `/opt/hyperrelay/master/bin/master`。主控已重启，公网 18888 HTTPS API 和控制台均返回 HTTP 200，实际进程 SHA-256 与新文件一致。更新保留现有配置、账号、数据库、证书、节点二进制和前端静态资源。此次主控更新时，前端静态资源沿用原部署；后续前端更新见下节。

旧主控二进制保存在 `/opt/hyperrelay/master/bin/master.previous-20261218221811`，供回退使用。当前构建与进程信息见 `release/bin/build-manifest.json` 和 `/opt/hyperrelay/master/deployment-status.json`。未执行 Go 单元测试。

## 前端更新

2026-12-18 22:24 UTC，最新前端通过 TypeScript 检查与 Vite 生产构建，部署到 `/opt/hyperrelay/master/public/console`。包含节点编辑与列表精简、探针视角切换移除、转发规则文件夹控件移除等最新界面修改。先发布 JS/CSS，再原子替换入口 HTML，主控无需重启。

公网 HTTPS 返回的 HTML、JS 和 CSS 均为 HTTP 200，SHA-256 与本次构建逐个一致；未执行浏览器自动化。构建标识为 `frontend-20261218222254`，旧控制台备份位于 `/opt/hyperrelay/master/backups/console-20261218222254`。
