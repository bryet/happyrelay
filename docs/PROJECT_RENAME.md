# happyrelay 项目更名

项目名称统一为 `happyrelay`，仅使用当前名称的模块、配置、协议与安装文件。按用户最新要求，旧版兼容处理已删除；远端由用户稍后自行设置，本次不修改 Git 远端，也不预设安装/升级仓库。

| 类型 | 当前值 |
| --- | --- |
| Go 模块 | `happyrelay` |
| 前端包 | `happyrelay-console` |
| 主控 CLI | `happyrelay` |
| 服务 | `happyrelay-master.service`、`happyrelay-node.service` |
| 根目录 | `/opt/happyrelay/master`、`/opt/happyrelay/node` |
| 安装/下载配置 | `happyrelay-install.sh`、`happyrelay_config.json`、`happyrelay_update.json` |
| 发布包 | `happyrelay-linux-<arch>.tar.gz`、`happyrelay-offline-linux-<arch>.tar.gz` |
| 节点二进制 | `node_linux_amd64`、`node_linux_arm64`；无旧 basename 别名 |
| 离线包节点成员 | `node`、`node.sig` |
| 环境变量 | 仅 `HAPPYRELAY_*` |
| 浏览器会话/偏好 | 仅 `happyrelay.*` |
| TLS/QUIC/WebSocket | 仅 `happyrelay-*` 协议标识 |
| 隧道签名域 | `happyrelay-server-v2`、`happyrelay-client-v2` |
| metrics | `happyrelay_*` |

已移除旧环境变量回退、浏览器 key 迁移、旧脚本/JSON/CLI 别名、旧发布包回退、旧目录/服务/CA 的自动采用和旧 journal 目录自动查找。Go、Rust 节点和浏览器端同时使用新的握手标识及签名域。常规 happyrelay 升级仍保留自己的配置、数据和 journal；显式的持久状态迁移、失败恢复与原始计量不因取消旧名称兼容而删除。

在线安装和 CLI 更新必须明确设置 `HAPPYRELAY_REPO=owner/repository`。未配置时返回设置提示，不尝试旧仓库或空地址。本地 `--tarball` 安装不要求远端；GitHub Actions 使用运行时的实际仓库配置。README 不预设旧项目仓库或交流群链接。

历史提交 `8bf9069` 的逐文件记录、带日期的原始验收/性能证据、更名前本机部署路径/校验值，以及既有版权归属保留原文。这些记录不是当前兼容入口。

本次执行源码/文档修改与验证，尚未替换本机部署。当前本机仍是更名前的 `/opt/hyperrelay` 部署，实际情况见 `LOCAL_HTTPS_DEPLOYMENT.md`；工作区物理目录仍为 `/root/repos/HyperRelay`。

本阶段验证：Linux arm64 主控/节点编译、前端 TypeScript 检查、节点 CLI 旧环境变量拒绝用例、隧道握手防重放/篡改用例及 token 轮换目录稳定性用例均通过。5 个当前安装/CLI 脚本、发布 JavaScript/JSON 语法、未配置远端时拒绝在线更新、当前入口旧名称扫描以及原始 501 文件历史清单检查通过。仅生成验证产物，未替换本机服务；未执行完整应用/浏览器回归。
