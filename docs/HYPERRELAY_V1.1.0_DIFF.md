# HyperRelay v1.1.0 相对 v1.0.9 的变化与 happyrelay 接入清单

核对日期为 2026-12-23。对照对象是 /root/repos/HyperRelay 的 v1.0.9 与 v1.1.0 标签，happyrelay 基线是 eb47c6ef2b469d362af5cdbec84551e987474fa4。本次接入基于上述 happyrelay 提交。参阅[逐文件清单](HYPERRELAY_V1.1.0_FILES.csv)及[部署指南](MANUAL_DEPLOYMENT.md#nat-与-tls-入站)。

**升级前请处理旧出口端口。** 规则级 `tunnel_public_port` 已移除。先按出口实例设置 `--public-addr`，再切换主控。入口的 `port_range` 只包含本机监听端口。HTTPS 安装安全增强和 CA、发布公钥指纹校验未接入。

## 1. 版本范围和统计

| 项目 | v1.0.9 | v1.1.0 |
| --- | --- | --- |
| 提交 | a936f1817515509f2e24859326cb638fb225eb1a | f9016a8414619e3a9d0a59f2dbd7eec559c647ca |
| 文件树 | bd2aa4b3473f23486e23e8f18e02367198a780a2 | 74ec353f05e0efbef8ec872e2f23a8737a5b2a1e |
| 受跟踪文件 | 4,829 | 4,835 |
| 文件差异 |  | 69 个文件，63 个修改，6 个新增 |
| 行差异 |  | 新增 5,054 行，删除 272 行 |

v1.1.0 没有删除原有路径，新增的 6 个文件是 TLS 入站实现、TLS 单元测试、节点同步测试以及两个完整系统 E2E 测试。接入前 happyrelay 保留了 829 个与 v1.1.0 同名的上游路径，另有大量文档、测试、发布资源和第三方工程文件被项目裁剪。路径状态已经按 public/download/hyperrelay-install.sh 到 public/download/happyrelay-install.sh 的本地改名计算。

## 2. 三个上游提交

| 提交 | 日期 | 主题 | 接入判断 |
| --- | --- | --- | --- |
| 9e89d66 | 2026-12-18 | 反代 HTTPS、OTA、终端和 5 命名空间多节点回归测试 | 改为临时主控、节点、反代和本机端口映射测试 |
| 78e41ab | 2026-12-19 | 无域名自动 HTTPS、IP 自签、Docker TLS、SHA-256 pin 的节点部署 | 按要求排除 |
| f9016a8 | 2026-12-22 | 共享端口多 SNI TLS 入站、NAT 端口映射、--public-addr | 接入 TLS 入站和出口实例公网地址，跳过入口端口映射 |

## 3. 功能变化

### 3.1 入站 TLS 终止和共享端口 SNI

规则配置新增 tls 数组。每个条目可包含 sni、alpn、cert、key。SNI 会转为小写并去掉尾部点，* 表示兜底，*.example.com 表示通配符。单条规则最多 32 个 TLS 条目，每个条目最多 8 个 ALPN。证书和私钥必须成对出现，并在主控侧校验格式和匹配关系。

同一入口端口可以由多个 TLS 规则共享。不同 SNI 可以并存，重复 SNI 会拒绝。共享端口中的 accept_proxy_protocol 必须一致。普通 TCP 规则不能与 TLS mux 占用同一端口。节点通过 TLS mux 完成握手和 SNI 选择，再把解密后的明文交给原有 TCP StreamEngine。规则删除和计划切换只移除对应 lease，其他 SNI 继续服务。

没有自定义证书时，节点会按 SNI 动态生成并缓存一年期自签证书。严格校验的客户端需要配置自定义证书或显式信任该自签证书。TLS 入站只支持 TCP，纯 UDP 规则会被拒绝。

重点文件顺序如下

1. pkg/forwarder/tls_inbound.go 新增 TLS mux 和证书缓存。本次新增。
2. pkg/forwarder/listeners.go 增加 mux 资源和 lease 生命周期。保留 happyrelay 的监听接口。
3. pkg/protocol/message.go 增加 TLSInboundConfig 和 RuleItem.TLSInbound。
4. internal/node/agent/rule_runtime.go、rule_reconcile.go、port_manager.go、route_validation.go 接入 TLS 规则。
5. internal/master/model/config_forward.go、forward_rule_service.go、plan_compile.go 完成解析、策略、冲突检查和计划下发。
6. frontend/src/RuleEditor.tsx、DeviceRouteFields.tsx、Rules.tsx 提供控制台编辑和展示。

### 3.2 入口仅使用本机端口

HyperRelay v1.1.0 支持在 `port_range` 中写 `30443->10443`，把公网端口转换为本机监听端口。happyrelay 跳过这项功能。入口的 `port_range` 只接受普通端口与区间，如 `10443,12000-12999`。网关上的公网映射由部署方维护。

创建、分配、冲突检查、批量操作、备份和节点下发均使用规则的 `listen_port`。列表和复制地址也显示这个本机端口。后续合并请跳过上游的 `local_listen_port`、`public_port` 及对应的端口转换和诊断逻辑，保留 TLS 共享端口校验和出口 `public_addr`。

如果曾试用入口映射，切换前应把允许范围和关联规则改为本机端口。包含箭头的范围无法保存或导入。数据库中遗留的无效范围会使该入口的规则暂停，修正后再核对监听情况。普通端口范围无需修改。

### 3.3 NAT 出口节点的公网隧道地址

节点新增 --public-addr，happyrelay 使用环境变量 HAPPYRELAY_PUBLIC_ADDR。格式为 host:port 或 :port。节点在鉴权消息中上报 public_addr，主控保存后在出口拨号地址计算中优先使用它。使用 :port 时沿用节点探测到的公网主机地址，使用完整地址时同时覆盖主机和端口。因此 1:N 出口组中的每台 NAT 节点可以拥有不同公网端口，节点故障后仍可按各自地址切换。

涉及 cmd/node/main.go、internal/node/agent/agent.go、control_session.go、pkg/protocol/message.go、internal/master/service/node_manager.go、control_lifecycle.go、tunnel_security.go、outbound_policy.go 和 plan_compile.go。地址格式由 pkg/protocol/public_addr.go 统一校验。

### 3.4 按要求排除的安装与指纹校验改动

78e41ab 带来的行为包括以下几项

- install.sh 默认进入 ip-auto，无域名时尝试 IP HTTPS，失败时可降级为 IP 自签。
- Docker 首次启动自动生成持久化 IP 自签证书，HYPERRELAY_TLS_MODE=http 可交给前置反代。
- /system/info 暴露发布签名公钥和自签 CA 的 SHA-256 摘要。
- 节点部署命令自动写入 --pub-sha256，自签 HTTPS 场景自动下载并校验 master-ca.crt。
- 在线和离线节点安装器导入 CA，校验发布公钥，默认写入 HYPERRELAY_REMOTE_UPDATE=1。
- Docker 健康检查同时兼容 HTTPS 与 HTTP。

以上为上游行为说明。happyrelay 沿用原有 HTTP/HTTPS、手动 CA、远程维护与更新机制。TLS 入站属于转发业务。为测试反代而生成的临时证书只用于测试目录。

## 4. 旧配置迁移

| 旧配置或需求 | 现在的设置 |
| --- | --- |
| 公网入口 30443 映射到本机 10443 | 入口组允许本机 `10443`，规则填 `10443`，客户端使用 `30443` |
| 原规则 `tunnel_public_port=41000`，出口本机监听 28888 | 对应的出口实例设置 `--ws-port 28888 --public-addr :41000`。若探测主机不适用，填写 `nat.example.com:41000` |
| 一组多出口 | 每台实例分别配置并保留自己的 `node.env`，使用各自地址和原有权重 |
| 同一出口的旧规则填写了不同的端口 | 每个实例只能上报一个地址。选择各入口均可达的地址，或拆分为独立实例。不自动推断映射 |
| 没有映射 | 保持原有端口配置，公网地址留空 |

1. 备份面板数据、主控数据库和各节点配置，记录现有网关转发与旧规则的出口端口。不要向其他人分享带有自定义证书私钥的导出文件。
2. 先升级出口并配置公网地址，升级入口后再切换主控和控制台。旧主控可继续使用原规则的端口设置。新主控忽略历史字段，不批量改写存量数据库。单条规则经正常编辑保存后会按新模型重新序列化。
3. 在节点状态中核对每台出口的公网地址和本机端口。让相关入口和主控均运行新版后再启用 TLS 或出口公网隧道地址，旧节点可能无法应用包含新字段的计划。
4. 开启 TLS 前先把入口策略改为允许，验证所有 SNI 和客户端信任后再考虑强制。强制模式下已有普通规则会暂停。验证 TCP、UDP、故障切换和权重，再保留一份新版备份。
5. 回退前停用新增配置，恢复匹配版本的面板、数据库和节点配置。涉及流量结算时先核对备份后的增量。

## 5. 额外适配和后续合并注意事项

| 本地文件 | 接入前 | 接入后 |
| --- | --- | --- |
| `internal/master/model/config_forward.go`、`internal/master/service/plan_compile.go` | 解析并统一覆盖所有出口端口 | 入口按规则原端口监听，出口按实例拨号，TLS 配置只进入入口规则计划 |
| `internal/master/service/forward_batch_service.go`、`forward_rule_service.go` | 端口独占，按端口找到第一条规则 | 校验共享 SNI、PROXY 和入口策略，拒绝仅按端口更新多个 SNI，按 ID 批量修改后统一检查 |
| `internal/master/model/plan_admission.go`、`internal/master/service/tunnel_security.go` | 估算普通规则大小，授权使用原协议 | 计入新字段和证书大小，TLS 规则只授予 TCP |
| `internal/master/service/panel_backup.go` | 备份拒绝重复端口 | 校验本机端口范围与 SNI 共享条件，保留恢复所需证书 |
| `internal/master/service/device_group_service.go`、`audit_service.go` | 调试接口返回原始规则配置 | 调试时省略 TLS 证书和私钥，包含私钥的审计摘要脱敏 |
| `cmd/node/main.go`、`pkg/protocol/public_addr.go`、`internal/master/service/outbound_policy.go` | 仅本机端口与组地址 | 按实例上报、校验并优先使用公网隧道地址 |
| `frontend/src/RuleEditor.tsx`、`ruleConfig.ts`、`Rules.tsx` | 规则连接端口输入框 | TLS、SNI、ALPN 和本机端口显示。编辑时保留每个 SNI 的证书和独立 ALPN |
| `frontend/src/NodePages.tsx`、`DeviceRouteFields.tsx` | 普通端口范围和部署参数 | TLS 策略、本机端口范围示例、出口实例公网地址及部署参数 |
| `public/download/happyrelay-install.sh`、`scripts/release/{node.env,start-node.sh,offline.sh}` | 只传入监听端口，离线入口只寻找同目录程序 | 保存、覆盖或清空公网地址，兼容现有安装目录和主控离线包 |

## 6. 可复跑的验证

在 happyrelay 根目录运行，前端使用已安装的锁文件依赖。完整系统测试使用临时 SQLite、进程、端口和证书。安装测试只在临时目录模拟 systemd。

```bash
CGO_ENABLED=0 go test -mod=readonly -count=1 ./...
npm --prefix frontend run build
node --test frontend/tests/tls_nat.test.mjs
bash scripts/tests/node_installer_test.sh
CGO_ENABLED=0 python3 scripts/tests/relay_e2e.py
node docs/manual/build_site.mjs
```

- Go 测试覆盖单条和批量写入、共享端口、ALPN、PROXY、备份恢复、路由权重、策略切换和计划同步。
- 系统测试使用一个入口和两个出口，验证真实控制连接、TLS 终止、明文目标、TCP/UDP、热删除、权重调整和出口停机切换。通过本机套接字模拟外部网关，入口只配置本机端口，两个出口各自上报公网隧道地址。反向代理测试仅更新临时节点副本，验证远程终端和更新后重连。
- 前端通过 React 服务端渲染检查表单，未启动真实浏览器。测试未修改宿主机防火墙，未运行上游依赖 iptables 的跨网络命名空间拓扑。保留本地已经裁剪的功能边界。

## 7. 下次跟进

从 HyperRelay `v1.1.0` 开始对比新的上游标签。CSV 中的原始差异数和本地状态以接入前为准，最后一列标明了本次去向。上游同一文件同时含有部署安全与业务改动时，只保留本次选择的业务改动。未来合并时继续核对单账号、入口直出、多实例权重、备份和本地安装目录。
