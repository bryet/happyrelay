# happyrelay 项目更名

项目名称统一为 `happyrelay`，仅使用当前名称的模块、配置、协议与安装文件。按用户最新要求，旧版兼容处理已删除；远端已由用户设置为 `https://github.com/bryet/happyrelay.git`，安装与更新脚本默认使用 `bryet/happyrelay`，本次不修改 Git 远端。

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

在线安装和 CLI 更新默认使用 `bryet/happyrelay`，可通过 `HAPPYRELAY_REPO=owner/repository` 指定其他仓库。API 版本查询、发布包、校验清单与更新脚本地址均由同一仓库值生成；本地 `--tarball` 只替代主控包下载，节点程序仍从该包 `VERSION` 或 `--version` 指定的同版本 Release 获取，缺少版本或版本不一致时拒绝安装。GitHub Actions 使用运行时的实际仓库配置。README 不提供旧项目链接或旧版兼容入口。

历史提交 `8bf9069` 的逐文件记录、带日期的原始验收/性能证据、更名前本机部署路径/校验值，以及既有版权归属保留原文。这些记录不是当前兼容入口。

本次执行源码/文档修改与验证，尚未替换本机部署。当前本机仍是更名前的 `/opt/hyperrelay` 部署，实际情况见 `LOCAL_HTTPS_DEPLOYMENT.md`；工作区物理目录仍为 `/root/repos/HyperRelay`。

本阶段验证：Linux arm64 主控/节点编译、前端 TypeScript 检查、节点 CLI 旧环境变量拒绝用例、隧道握手防重放/篡改用例及 token 轮换目录稳定性用例均通过。5 个当前安装/CLI 脚本、发布 JavaScript/JSON 语法、此前未配置远端时的拒绝检查、当前入口旧名称扫描以及原始 501 文件历史清单检查通过。仅生成验证产物，未替换本机服务；未执行完整应用/浏览器回归。

## 安装脚本仓库更新

2026-12-19，安装和 CLI 更新的默认仓库改为 `bryet/happyrelay`，保留自定义仓库覆盖。README 与安装帮助同步提供实际一键安装命令。升级判断以组件配置文件为准，识别 SQLite 文件或 URI 配置，并在更新前拒绝其他数据库类型；发现本地数据库但配置缺失时停止，避免覆盖不完整的既有安装。本次不执行本机安装或重启服务。

## SQLite-only 存储

2026-12-19，按用户要求删除 MySQL 驱动、专用夹具和 SQL 分支，项目只使用纯 Go SQLite。配置、数据库初始化和离线维护共用 SQLite 路径/URI 校验，拒绝其他数据库连接串，不将其作为文件创建。SQLite 单写者连接池、原始统计 upsert、备份及离线迁移保留；文件 URI 的本地 backing file 会用于维护检查和磁盘/备份元数据。

安装器只处理当前 SQLite 布局，升级前拒绝其他数据库配置；有数据库但缺配置时停止，且不会在缺少备份工具时复制活跃 `.db` 代替一致备份。本次不连接、清空或迁移本机已部署数据库。

SQLite-only 验证：`pkg/storage`、配置、模型和离线迁移测试通过，原始大整数统计、旧批次原始字节应用及收据去重测试通过；Linux arm64 主控和维护工具编译通过。维护工具已验证拒绝其他数据库连接串，并且不会因缺少 SQLite URI 文件而创建新库。安装脚本在临时目录中通过默认/自定义仓库、版本 API、8 个 SQLite 配置预检和5种安装状态的检查；未执行本机安装或完整应用/浏览器回归。

## 主控节点分发目录

主控使用 `/opt/happyrelay/master/public/download` 存储两种架构的节点程序、签名、公钥和离线包。主控安装器先检查主控包并启动服务，通过健康检查后，从同版本 GitHub Release 下载 `node_linux_amd64`、`node_linux_arm64`，复用该 Release 的 SHA-256 清单并校验架构，两份程序均验证通过后才使用主控本机私钥签名并发布。主控包不再携带节点程序。节点在线安装的程序、签名与首次公钥均来自指定主控的 `/download`。开发用远程部署工具仍使用本地构建的两份节点程序和远端现有私钥，生成当前 `node`/`node.sig` 离线包。

节点分发验证：主控下载路由验证原始文件字节与缺失文件 404；开发用远程部署打包辅助函数验证双架构拷贝及缺失/错误架构拒绝。主控安装器的 8 个隔离测试通过，覆盖同版本下载、自定义仓库与代理、清单复用、五类下载/校验失败保留旧文件、实际签名和离线包内容、主控包不携带节点程序、包预检与版本匹配。在线节点下载夹具确认公钥、程序和签名均使用指定主控的 `/download`。完整安装 E2E 夹具改为模拟独立 Release 资产，不再将节点程序装入主控包。未执行本机或远程安装/部署。

## 自签 HTTPS 节点首次安装修复

根据 `/root/cs/test_log`，部署命令缺少自签证书信任，手工补充的 CA 路径也不存在。节点部署页面及主控证书工具现生成自动下载 CA 并验证 SHA-256 指纹的命令；只有指纹匹配后才严格校验 TLS 下载和执行脚本。在线/离线共用该流程，无需手动复制证书或签名公钥。持久信任仍位于节点 `certs/node-ca-bundle.crt`，由 `SSL_CERT_FILE` 提供给进程。

TypeScript 与隔离命令验证通过，包含正确证书、证书被替换时拒绝、正常 HTTPS/HTTP 及临时文件清理。尚未构建或替换已部署前端，也未在日志对应主机执行安装。

## 节点在线安装资源来源限制

节点在线安装的脚本、CA、签名公钥、程序及签名只能从指定主控获取。页面固定 `/download/happyrelay-install.sh`，删除外站脚本覆盖及海外线路；所有相关 curl 下载忽略配置文件并拒绝重定向，节点资源下载在请求前验证主控下载目录。节点获取主控配置也拒绝重定向。主控继续从 GitHub Release 获取并存放节点程序。

TypeScript、隔离在线命令及双架构节点签名/架构检查、配置请求来源测试通过；尚未构建或替换部署。
