# 去商业化修改与验证记录

执行日期：2026-12-18。基线：`a936f1817515509f2e24859326cb638fb225eb1a`；工作分支：`refactor/remove-commercial`。修改留在工作区，未提交；已按用户授权完成本机新库公网 HTTPS 部署，见 [本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。浏览器实际检查由用户自行完成。

## 当前修改

- 删除 R01–R13 的路由、组件、商业表单/工具、代管规则入口以及概览/资料/注册中的商业内容。保留六个主业务页面、两种语言、四种风格、移动端结构及辅助审计/探针/终端。
- 退役 API 在鉴权前返回 HTTP 410，涵盖支付回调和返回跳转；没有收款成功响应或入账调用。未知 API 使用真实 404。删除套餐、订单、返佣、兑换、订阅、金额和原用户组服务及专属 API。
- 设备组使用 `access_mode` 与 `allowed_user_ids` 直接 UID ACL；空受限集合、非法列表、缺失/封禁身份拒绝访问。自有隧道、备用出口、链式拓扑、角色、目标保护与技术资源限制保留。用户规则入口按当前 UID 隔离，管理员也不能利用原代管入口跨用户操作。
- 删除套餐到期/计费耗尽停用、倍率、计费余数和用户扣额度。规则与设备组保存原始字节；用户原始统计按规则计算一次。统计改为整数，并校验大字节值精度和溢出事务回滚。旧未应用收据的倍率字段仅作为兼容 JSON 忽略；已应用批次、水位、digest 与 ACK 身份保留。
- `operations` 部署配置替代原设置页和 admin KV。站点公开数据使用白名单 DTO；默认关闭公开注册。Telegram、离线通知、备份与 metrics 保留，秘密支持环境覆盖。包含秘密的配置要求私有权限。
- 新增离线 `maintenance`：`check`、`dry-run`、`archive`、`apply`、`verify`、显式 `cleanup`、本地 `accounts`/`account`。归档含 SHA-256、行数和精确历史金额/次数合计；归档和配置文件权限为 0600。旧库在 ACL 迁移前拒绝启动。存量商业数据不由服务启动删除。
- 根路径切到 `/console/`；删除两份旧面板 bundle。现行中英手册及搜索索引重新生成；旧截图移除。原生发布流程从当前源码构建控制台/手册并提供维护工具。历史报告已标注版本边界。

## 已执行验证

环境：Go `1.27.5 linux/arm64`；Node `26.15.1`。前端依赖已安装。Go 使用 `/tmp/hyperrelay-go-cache`，网络协议测试在允许本机套接字的隔离执行环境中运行。

| 命令/检查 | 实际结果 |
| --- | --- |
| `CGO_ENABLED=0 go test -count=1 ./...` | 全部通过，包含 Master、Node Agent 和 `pkg/` 所有测试包（失败项修复后重新执行） |
| 修复前独立源码运行该 Node 用例 | 同样失败：`traffic state fenced for migration; resume explicit traffic-migrate`；随后确认是测试夹具使用了系统状态目录，已修正测试隔离 |
| journal 用例 `go test -count=20` | 连续 20 次通过；完整序号、pending、backlog 和源目录 fencing 校验通过 |
| journal/迁移相关回归 | 通过，覆盖 ACK、重启、故障回滚、迁移恢复和所有权绑定 |
| race 专项 | 未运行：当前环境缺少 GCC，`CGO_ENABLED=1 go test -race` 无法编译；不计入通过项 |
| `go build ./cmd/master ./cmd/node ./cmd/maintenance` | 通过 |
| 前端 `npm ci`、`npm run typecheck`、`npm run build` | 通过 |
| `node docs/manual/build_site.mjs` | 中英手册与搜索索引重新生成；不依赖旧 Windows 绝对路径或已有截图目录 |
| `node frontend/tests/noncommercial_static.mjs` | 保留/退役路由、生产 bundle、手册与根入口检查通过 |
| SQLite 迁移、重复执行、部分清理后的重试 | 通过；UID、设备 ID/令牌保持，受限 ACL 映射及空受限集合验证通过 |
| 大整数原始计量、旧收据重放、溢出回滚 | 通过；原始字节不乘倍率、不按两端重复计用户量；失败收据保留 |
| 退役 API 负向验证 | 不同凭据和 HTTP 方法均返回 410，不创建业务数据 |
| MySQL 隔离迁移夹具 | 已提供；`NONCOMMERCIAL_MYSQL_TEST_DSN` 未配置，明确跳过 |
| `git diff --check` | 通过 |

初次全量测试还出现过 `TestRF03FinalNativeAndBudgetCycles` 的计量时序失败；最终一轮该用例通过。该现象保留为环境/时序观察，不能用来宣称性能验收完成。

## 验收矩阵状态

| 项目 | 状态与边界 |
| --- | --- |
| T01 红框导航/直接访问 | 源码及静态检查通过；中英桌面/移动端浏览器实际检查由用户负责 |
| T02 旧版/发布资源 | 两份旧 bundle 删除；当前构建与候选归档静态检查通过；后续已移除容器交付，仅保留原生二进制发布 |
| T03 API 负向测试 | 通过，退役处理不读写商业模型 |
| T04 概览/资料/注册 | 后端身份/2FA测试及构建检查通过；浏览器由用户负责 |
| T05 登录与隔离 | Master 权限/会话/封禁/跨 UID 测试通过 |
| T06 ACL 迁移 | SQLite 夹具通过；真实存量映射及 MySQL 待验证 |
| T07 套餐状态不再停用 | 商业状态字段及依赖删除；调度/隧道身份与封禁测试通过 |
| T08 保留核心功能 | 相关后端与构建测试通过；页面实际交互由用户检查 |
| T09 协议回归 | 完整 Go 回归通过，包含 Node Agent、`pkg/forwarder`、`pkg/tunnel`、`pkg/relay` |
| T10 原始计量 | 精确大整数及不重复计用户测试通过；不能恢复的历史日期保留不可还原标记 |
| T11 批次可靠性 | Master 重复/乱序/失败重试/旧收据与 Node journal/迁移测试通过；原失败项已修复 |
| T12 调度与隧道安全 | Master 安全租约、目标/拓扑、身份与资源限制测试通过 |
| T13 拨测退役 | Master 不再下发任务，Node 仅保留旧 wire 请求的明确拒绝分支；规则诊断保留 |
| T14 非商业运维配置 | Telegram/2FA/备份/metrics/审计后端测试通过，部署配置与私密字段隔离已实现 |
| T15 数据库迁移 | SQLite 新库/旧库/重复/部分重试通过；MySQL、完整备份恢复、生产清理待验证或授权 |
| T16 文档/测试 | 当前中英手册和新测试入口已同步；旧 Station 数量不用于当前验收，浏览器截图待用户检查 |
| T17 构建与运行 | Go/前端构建通过，完整 Go 测试通过；race 专项缺少 GCC 未执行 |

## 维护与发布边界

先停写并备份数据库、配置、密钥引用和匹配发布文件，再运行 `maintenance -command archive -database <DSN> -archive <私有文件>`；`apply` 需要该归档和 `-export-config <新文件>`。审阅导出的配置并合并到部署配置后，再启动验证。

`cleanup` 要求独立数据删除批准、财务核对和完整备份，命令显式加 `-approve-cleanup`。工具会检查剩余商业表与归档一致；MySQL DDL 逐步提交，失败必须按备份恢复，不假定事务回滚。当前没有对存量数据库执行清理，也没有操作外部支付平台。用户随后授权的本机新库部署已完成。

本地账号核对：`maintenance -command accounts -database <DSN>`。创建/改密通过 `MAINTENANCE_PASSWORD`；`account` 可设置封禁、角色和直接技术限制，账号操作采用事务并撤销有关会话。

尚需：用户浏览器检查、MySQL 迁移验证、完整数据库恢复演练、真实混合版本/同拓扑性能观察、存量资金处置与清理批准、其他环境上线授权。本机新库公网 HTTPS 部署已完成。因此本次交付是代码修改及可复核验证结果，不把所有 NC06/NC07 门禁记为完成。

## 本地候选产物

候选归档位于 `/tmp/hyperrelay-noncommercial-candidate.tar.gz`，仅供隔离检查，未发布。归档已检查：含当前 Master、Node、维护工具、控制台与手册，未包含旧商业面板或退役支付/商城入口。

| 产物 | SHA-256 |
| --- | --- |
| Master (Linux arm64) | `7f5ba6ee113d8a306c64b60b371c930b9a8a75b42e42f969b654b0c38363b410` |
| Node (Linux arm64) | `88db2a2a36a44d9b0e87d3a5a4dd1941a5616117b9cb94631217df46a11415af` |
| maintenance (Linux arm64) | `2e9a4d57e9e6a10716dd1fac10d845fa82db86ec9927dabc5778ce8942955824` |
| 候选归档 | `0a4504e0947fdf99aaa763252aff199458aba4d94b4604b06c67e58374afe504` |

切换当天如旧历史缺少原始计量，迁移会在新批次到来前写入不可还原标记；之后产生的部分当日原始计数不会被当成完整历史展示。相关回归已通过。

## 失败项修复记录

`TestGroupTrafficDirectoryIndependentOfTokenAndAdoptsLegacyDir` 原本用 `XDG_STATE_HOME` 试图隔离测试数据。但 root 服务明确使用 `/var/lib/hyperrelay/state`，该环境变量没有改变测试实际使用的目录。先前运行留下的源目录迁移标记被后续测试再次读到，从而报 `traffic state fenced for migration`；沙箱内则表现为系统目录只读。

测试现改为仅在 `t.TempDir()` 中建立旧/新 journal 夹具，并保留生产计算出的目录身份用于验证 token 轮换。补充 backlog、完整持久状态及迁移源不可再次写入的断言。生产路径策略和 journal/migration 实现未改动，也没有清除真实系统状态。

验证：原失败用例连续 20 次通过；journal/迁移相关回归通过；重新执行 `CGO_ENABLED=0 go test -count=1 ./...` 全部通过，`git diff --check` 通过。此项只涉及测试与报告，不影响前述候选运行二进制的校验值。

## 已授权本机部署

主控与节点已通过 systemd 启动并设置开机自启，正式 IP 证书、自动续签和自动备份均已验证。公网入口、实际运行文件校验值和服务信息见 [本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。未执行存量数据删除或外部资金操作。

## 容器功能退役

按用户要求删除根目录及 release 中的 Dockerfile、Compose、忽略配置、容器入口和静态副本，移除镜像构建/推送任务及 packages 写权限。发布使用根目录 config.example.yml。部署、诊断和旧回归工具已改为 systemd；现行说明同步为原生部署。历史原始证据保留，不代表当前容器支持。此轮只修改源码，没有编译、测试、重启服务或处理外部镜像仓库。

## 用户授权完全重装

2026-12-18 后续用户明确要求“本机已安装的主控和节点全部卸载，数据全部删除，然后重新安装刚编译的”。已据此完成一次完全重置，不保留旧应用数据备份。重新安装刚编译的 Linux arm64 主控/节点，并构建、部署最新前端和使用手册。

旧密码、节点令牌和签名密钥已重新生成，当前仅含初始化管理员和默认节点组，无转发规则。HTTPS、进程文件哈希、节点在线、开机自启、新版安装脚本和离线包均已验证。旧的“未执行本机存量数据删除”描述只对应先前阶段；本次显式删除授权覆盖本机完全重置。详见 [本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)。未操作其他服务器或外部资金平台。
