# HyperRelay 项目目录结构

项目以原生 Master、Node 和维护工具交付；Linux 支持 amd64、arm64，生产部署使用 systemd。配置模板统一为仓库根目录的 `config.example.yml`。

```text
HyperRelay/
├── cmd/master/               # 主控入口
├── cmd/node/                 # 节点入口
├── cmd/maintenance/          # 离线迁移和本地账号维护
├── internal/master/          # API、鉴权、配置、模型、节点调度
│   └── migration/            # 显式归档、ACL/配置迁移和清理工具
├── internal/node/agent/      # 控制信道、journal、转发计划、签名更新
├── pkg/                      # 转发、隧道、协议、资源预算、计量与缓存
├── frontend/src/             # React 控制台源码、统一导航和头像菜单
├── frontend/tests/           # 当前回归入口与历史辅助脚本
├── public/                   # 根入口、探针、终端和下载脚本
│   └── console/              # 前端构建输出
├── docs/manual/              # 中英文统一使用手册源码与构建脚本
├── docs/noncommercial-scope.json # 当前保留/退役功能清单
├── release/bin/              # 原生 Master、Node、maintenance 二进制
├── release/dist/             # 原生发布归档及 SHA-256 清单
├── release/scripts/          # 构建、离线包制作和原生远程部署
├── scripts/release/          # systemd 管理、证书与节点安装脚本
├── scripts/tests/            # 协议、可靠性、性能及部署回归工具
├── third_party/              # 带本地补丁的上游协议库
├── install.sh                # Linux 原生安装与升级入口
└── config.example.yml        # 唯一部署配置模板
```

主控安装目录为 `/opt/hyperrelay/master`，节点安装目录为 `/opt/hyperrelay/node`，服务名为 `hyperrelay-master.service`；节点使用 `hyperrelay-node.service`。配置、数据库、签名密钥与 journal 需保持持久化，升级不通过清空数据完成。

发布流程在 `.github/workflows/release.yml` 中构建原生二进制、控制台和手册，发布 Linux amd64/arm64 归档。在线和离线节点安装共用 `public/download/hyperrelay-install.sh`，离线包由 `scripts/release/offline.sh` 调用同一安装逻辑。

当前导航包括概览、转发规则、单端隧道、节点探针、节点管理和使用手册。个人资料和退出登录位于右上角头像菜单；节点管理保留管理员鉴权。

当前变更与验收边界见 [去商业化报告](COMMERCIAL_FEATURE_REMOVAL_REPORT.md)，本机部署证据见 [公网 HTTPS 部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。历史性能/验收资料保留为对应版本的证据，不计入当前版本通过项。

运行时目录、配置、密钥、数据和服务文件的统一布局见 [RUNTIME_PATH_LAYOUT.md](RUNTIME_PATH_LAYOUT.md)。
