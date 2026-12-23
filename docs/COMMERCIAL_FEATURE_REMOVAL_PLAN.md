# happyrelay 去商业化执行计划

> 编写日期：2026-12-18\
> 调研基线：`9aee390`（执行时重新记录实际 Git SHA）\
> 参考截图：`/root/cs/QQ_2026-12-18_12-04-11.png`\
> 截图 SHA-256：`00f3374dd10b7e428a3ff06e228299958419e7ae0a0884959560a2813fd9af81`\
> 当前状态：**已完成本轮个人自用面板调整。单端隧道功能已从前端入口、节点类型和后端创建逻辑移除。注册接口与注册页面已移除。所有有效登录会话统一使用面板操作权限，旧 `/admin` 路径仅作为兼容路由分组保留。旧数据库中的单端隧道节点会在启动时迁移为普通出口节点。**

## 当前变更记录

本次变更涉及前端路由、节点类型、节点管理页面、认证中间件、设备组服务、访问策略、数据库启动迁移、API 文档和手动部署文档。前端删除单端隧道菜单和自助创建表单，节点管理页面只保留入口与出口。后端删除注册路由和注册服务，所有有效会话获得同一套面板操作权限，节点目标策略也不再按管理员角色区分。旧的管理员路由前缀继续存在，作用是兼容控制台和客户端调用，不再执行管理员角色判定。旧数据库中的 `single`、`tunnel`、`user` 和 `outbound_by_user` 节点会在启动迁移为普通出口节点，保留节点 ID、令牌和转发规则。数据库中的旧角色字段保留用于兼容历史数据，运行时权限统一。

## 1. 目标与执行边界

将项目从带有套餐销售、充值、返佣和会员权益的运营面板，精简为自托管的网络转发、隧道与节点运维系统。

执行范围必须同时满足：

1. **截图红框内的 13 个页面全部移除**，不能只移除名称明显与收费有关的页面。
2. 商业能力从导航、页面、API、业务服务、后台任务、配置、模型、默认数据、测试和发布资源中完整退役，而不是通过隐藏菜单或关闭开关保留整套业务。
3. 未标红的核心功能继续工作；计费移除不等于流量计量、身份鉴权、访问隔离和资源防护移除。
4. 常规安装/升级不自动清库、不批量删除现有账号、规则或节点；用户后续明确要求的本机完全清空重装已执行，例外范围见第 11 节。退款和外部支付平台操作不在此次执行范围。

### 1.1 本计划采用的明确假设

- **页面范围以红框为准**：网络拨测、管理概览、用户管理、用户组、系统设置、推送设置，即使包含非商业功能，也删除整个原页面及其专属入口。
- **保留单一登录入口**：保留登录、封禁状态、会话和密码修改。注册入口、管理员/普通用户的界面差异和权限差异已移除，旧用户表字段只用于历史数据兼容。
- **非商业运维能力不随设置页面一起误删**：2FA、审计、数据库备份及节点离线清理保留。配置改由受控部署配置管理，不另建一套替代“系统设置/推送设置”页面。
- **移除付费权益来源，保留技术防护**：套餐期限、流量扣额度及等级门槛删除；规则数、限速、IP/连接数限制只允许作为直接技术策略存在，不依赖套餐、价格、余额或用户组等级。
- 截图未展示但代码存在的紧凑探针、节点终端和审计日志属于辅助运维功能，保留；不恢复任何红框页面的隐藏子页面。

上述保留项指底层能力，不代表仍保留相应页面入口。通知配置已从个人资料页面移除，登录鉴权及非商业后端能力继续保留。最终界面还包括统一使用手册和侧栏、三种转发节点类型、节点表单/列表精简、探针视角切换移除、规则文件夹控件移除。具体后续要求与实际执行见第 11 节。

## 2. 截图红框逐项映射

以下路由为控制台 Hash 路由，完整形式为 `/console/#<路由>`。

| 编号 | 红框区域 | 页面 | 当前路由 | 必须退役的关联功能 |
| --- | --- | --- | --- | --- |
| R01 | 用户区第一个红框 | 网络拨测 | `/looking_glass` | 页面、开放开关、独立拨测 API、Master/Node 拨测任务 |
| R02 | 用户区第一个红框 | 套餐商城 | `/shop` | 套餐展示、购买、充值、支付链接、卡密兑换 |
| R03 | 用户区第一个红框 | 我的订单 | `/orders` | 用户订单列表、详情、继续支付、取消订单 |
| R04 | 用户区第一个红框 | 邀请返佣 | `/afflog` | 邀请链接、返佣策略、佣金余额、佣金转入余额 |
| R05 | 管理区第二个红框 | 管理概览 | `/admin/main` | 原管理大盘、收入统计、商业排行/聚合接口 |
| R06 | 管理区第二个红框 | 用户管理 | `/admin/users` | Web 用户 CRUD、套餐权益编辑、返佣配置、无效用户清理、跨用户管理入口 |
| R07 | 管理区第二个红框 | 用户组 | `/admin/user_group` | 用户组 CRUD、排序、等级分组及其设备访问门槛 |
| R08 | 管理区第三个红框 | 套餐管理 | `/admin/plans` | 套餐 CRUD、上下架、排序、订阅同步 |
| R09 | 管理区第三个红框 | 订单管理 | `/admin/orders` | 订单 CRUD、手工资金记账、确认收款 |
| R10 | 管理区第三个红框 | 返佣记录 | `/admin/afflog` | 佣金流水、手工佣金记账、删除记录 |
| R11 | 管理区第三个红框 | 兑换码管理 | `/admin/redeem` | 卡密导入、折扣、次数、关联套餐及兑换 |
| R12 | 管理区第三个红框 | 系统设置 | `/admin/settings` | 原配置页面，包括邀请返佣、支付通道等表单及 JSON 编辑入口 |
| R13 | 管理区第三个红框 | 推送设置 | `/admin/push_settings` | 原推送配置页面、收款订阅设置；非商业配置迁往部署配置 |

**不得遗漏的旁路：**`/admin/users/:id/rules` 代管规则子页面、个人资料中的充值/续费/邀请码按钮、概览中的“订阅与余额”、支付返回跳转、带邀请码的注册链接、旧版根路径面板及遗留静态资源副本。

## 3. 目标功能与导航

### 3.1 保留的主要页面

| 区域 | 页面/入口 | 目标行为 |
| --- | --- | --- |
| 统一侧栏 | 概览 `/` | 规则数量、今日/昨日/累计原始转发流量、公告、必要版本信息；不显示商业额度、余额或套餐期限 |
| 统一侧栏 | 转发规则 `/forward_rules` | CRUD、批量操作、导入导出、规则诊断、暂停恢复、原始流量统计；移除文件夹新建、筛选及移动控件 |
| 统一侧栏 | 单端隧道 `/device_group` | 创建与维护自有隧道、部署、令牌、协议、备用出口、原始流量统计 |
| 统一侧栏 | 节点探针 `/nodes` | 详细/紧凑视图、在线状态、硬件/网卡指标；按账号权限展示，移除用户/管理员视角切换及本地偏好字段 |
| 统一侧栏，管理员可见 | 节点管理 `/nodemg` | 隧道入口、隧道出口、单端隧道三种类型与分类按钮；部署、令牌、技术路由参数、下发状态；移除链式/仅监控类型及文件夹控件 |
| 统一侧栏 | 使用手册 | 合并用户/管理员手册，保留中英文与主题切换，移除右上角双手册按钮及分区过滤 |
| 头像菜单，辅助页 | 个人资料 `/userinfo` | 修改用户名或密码后，所有设备均需重新登录。头像菜单提供个人资料和退出登录 |

左侧不再区分用户区域与管理区域，共 **5 个业务页面 + 1 个使用手册入口**，其中节点管理仅对管理员显示。个人资料、紧凑探针、节点终端和审计日志为辅助页面；个人资料移至右上角头像菜单，审计日志从节点管理进入。

添加和编辑节点弹窗均移除可见性、备注、访问模式、允许的 UID、允许的出口和允许的入口字段；节点列表移除备用节点、备注、访问模式和允许的 UID 列。已有后端 ACL、访问限制和备用出口能力继续执行，界面字段移除不清空现有数据。

### 3.2 必须保留的底层能力

- TCP/UDP 转发、直连、QUIC/TLS/smux/WS/HTTP 隧道、备用出口、多实例选路、PROXY Protocol；链式出口及仅监控类型按后续明确要求完整退役。
- 节点控制信道、心跳、计划编译与回执、mTLS/隧道目标授权、节点签名更新、受控终端。
- 身份认证、角色检查、会话过期、密码哈希、2FA、封禁、UID 所有权隔离。
- 规则/设备组原始流量、可靠 journal、批次去重、重试、乱序窗口、ACK 和收据压缩。
- 全局配置准入、连接/内存/报文预算、队列背压、磁盘健康、目标私网隔离、端口范围及入口/出口限制。
- SQLite 持久化、可选 Redis、备份、审计、非商业监控指标。

**注意命名：**`model.Plan` 是已退役的商城套餐；`plan_compile.go`、`plan_snapshot.go`、`plan_schedule.go`、`model/plan_admission.go` 和 `pkg/protocol/plan.go` 是仍保留的节点配置计划，不能按 `plan*` 文件名前缀批量删除。`UserGroup` 已退役，`DeviceGroup` 保留为节点记录；`ChainOutbound`、跳板配置和中继授权按后续要求删除，新库不再创建 `chain_outbounds`。

## 4. 调研基线的关键耦合与处理要求

下表描述改造前的依赖及拆分方向。最终保留范围以第 3 节为准，已经删除或修改的文件逐项记录在第 12 节。

| 位置 | 当前耦合 | 处理要求 |
| --- | --- | --- |
| `frontend/src/routes.tsx`、`App.tsx` | 用户/管理员导航、隐藏子路由、带邀请码注册路径 | 删除 R01–R13 注册与渲染，退役代管规则子路由，普通注册不再解析邀请码 |
| `frontend/src/UserPages.tsx` | 概览和资料混入余额/订阅/续费/邀请码；商业通知类型 | 保留概览/资料/基础注册，拆掉商业区块与请求 |
| `frontend/src/AdminPages.tsx`、`ManagementSettings.tsx`、`LedgerLists.ts` | 管理大盘、用户/用户组、商业列表、支付及配置页面 | 移除原页面；非商业审计组件保留，配置表单不留隐藏入口 |
| `frontend/src/NodePages.tsx` | 设备编辑依赖 `/admin/usergroup`、倍率；同文件包含拨测、探针、终端 | 保留 Devices/Nodes/Terminal，替换组等级限制，删除 LookingGlass |
| `internal/master/router/router.go` | 支付、商城、返佣、用户/用户组、通用 KV 等路由 | 按第 5 节清理；不能仅删前端 |
| `cmd/master/main.go` | 启动 `StartAutoRenewal`，同时启动备份、离线节点清理和计量任务 | 只删除自动续费；其他任务按非商业用途拆分保留 |
| `service/user_service.go` | `GetUserInfo` 查询套餐/用户组并补邀请码；注册、更新、统计与商业字段共用一个服务 | 拆出最小身份服务/DTO；删除商业查询与写入，保留鉴权和改密 |
| `service/subscription_service.go` | `RenewalDue` 被调度和隧道授权调用，不只是自动续费使用 | 先替换运行判断，再删除订阅服务，避免编译失败或错误放行 |
| `service/plan_compile.go`、`plan_snapshot.go` | 用户到期/耗尽暂停、用户组访问校验 | 去掉商业状态，保留封禁、缺失用户拒绝、技术 ACL 和路由校验 |
| `service/tunnel_security.go` | `activeRule` 使用 `RenewalDue`，`TunnelGrant.ExpiresAt` 来源于用户套餐期限 | 去掉套餐期限来源，保留安全租约和授权撤销机制 |
| `service/traffic_inbox.go`、`traffic_apply.go`、`traffic_billing.go` | 原始字节与倍率计费在收据、聚合事务中混合 | 收据/原始计量保留；去掉倍率、余数与用户扣额度 |
| `service/traffic_aggregator.go` | 原始聚合后执行 `enforceQuotas` | 删除商业配额停用，保留 Flush、事务、去重和错误重试 |
| `service/forward_rule_service.go`、`forward_batch_service.go` | `quota_blocked`、套餐规则上限提示、到期用户查询 | 删除商业状态和提示，规则资源限制改为直接技术策略 |
| `service/policy.go`、`device_visibility.go` | `GroupID` / `EnableForGID` 影响设备可见性和转发授权 | 先迁移到技术 ACL；不能直接删校验使资源全开放 |
| `service/backup_service.go` | `/metrics` 调用商业 `DefaultStatisticService`，查询订单、输出收入 | 保留控制台使用的原始流量/节点统计，移除单独面向 Prometheus 的导出接口 |
| `model/models.go`、`bootstrap.go`、`db.go` | 商业模型自动迁移、默认商业套餐、管理员默认额度与到期时间 | 取消商业模型/种子；旧库结构须显式迁移，不能依赖 AutoMigrate 自动删除 |
| `public/index.html`、`public/assets/index-DkqF5UhK.js` | 根路径仍发布完整旧版业务面板 | 根路径切到精简控制台，退役旧面板 bundle |
| `.github/workflows/release.yml`、`install.sh` | 原生发布包包含静态资源与手册 | 清理所有打包来源，重新生成手册，验证最终归档而不只检查源码 |

本节路径除注明外均位于 `internal/master/` 下；执行时再次搜索引用，不能把“列出一个文件”等同于“该功能所有引用已清除”。

## 5. API 与后台能力退役清单

以下路径统一以前缀 `/api/v1` 开头。

### 5.1 删除的接口族

| 接口族 | 退役范围 |
| --- | --- |
| `/payment/*` | cashier/simulate、ePay/EPUSDT notify、return；不再创建支付链接、验签入账或跳回订单 |
| `/user/shop/*` | plan、purchase、redeem、order、payment_info、deposit、get_deposit、订单取消 |
| `/user/aff/*` | config、log、deposit |
| `/user/renew` | 手动续费 |
| `/user/update_column` | 当前用途为邀请码/自动续费；删除接口及对应写入白名单，不保留任意列修改后门 |
| `/admin/shop/*` | 套餐、订单、兑换码及 push/reorder/accounting/manual_callback/import |
| `/admin/aff/*` | 返佣查询、记账、删除 |
| `/admin/usergroup*` | CRUD、排序及删除别名 |
| `/admin/user*` 的运营管理接口 | 用户 CRUD、重置他人密码/2FA、无效账号/孤儿规则清理、指定用户规则代管接口 |
| `/admin/forward/batch_update`、`DELETE /admin/forward` | 原用户管理的跨用户操作入口；普通规则页自身需要的 `/user/forward/*` 保留并严格按 UID 校验 |
| `/admin/statistic` | 原管理概览接口；原始流量的内部查询改由独立非商业查询复用 |
| `/admin/kv/:key` | 原系统/推送配置读写入口；本地配置替代，不保留商业 key 的通用写入旁路 |
| `/user/devicegroup/looking_glass` | 独立网络拨测任务 |

- 过渡版本的退役接口统一返回 **HTTP 410 + 明确的停用响应**，处理器不得读写订单、余额或套餐；下一版本可移除 tombstone，返回真实 HTTP 404。
- 现有 `NoRoute` 对未知 API 使用 HTTP 200 + `code:404`，退役路径不能落入该行为而被误认为成功；也不能回退为旧 HTML 面板。
- 支付回调必须返回失败/停用，绝不返回支付平台认可的 `success`；普通页面跳转不能触发充值或订单创建。
- 外部网关停止收单、取消回调、退款/结清是发布前的人工运维门禁，需单独获准执行，本计划不代替资金处置授权。

### 5.2 保留但要改造的接口/服务

- `/auth/login`、`logout`、不含邀请码的 `register`、验证码接口。
- `/user/info`、自助改密、2FA 等底层接口改用不含商业属性的 DTO；个人资料页面只调用自助改密功能。
- `/user/statistic`：仅原始转发统计、规则数量及直接技术策略，不返回计费额度和套餐期限。
- `/user/forward/*`、`/user/devicegroup/*`、`/admin/devicegroup/*`、探针、节点终端/更新与规则状态接口保留；文件夹后端接口/模型为兼容现有数据继续保留，当前规则及节点页面不再提供文件夹操作。
- `/guest/kv/site_info`、`/user/kv/site_notice`：只返回由部署配置生成的必要公开数据，拒绝商业 key，不暴露秘密。
- `/system/info`：删除 `license_expire` 和 `enable_functions` 中的 `shop`，保留版本与技术能力元数据。
- `/admin/backup/*`、`/admin/audit_logs`：保留原鉴权；不再访问商业表，不另建设置页。独立 `/metrics` 导出接口已退役。
- `AdminAuditMiddleware` 保留，资金相关动作类别退役，其他写操作仍审计。

### 5.3 删除的服务与任务

- 套餐、订单、支付、返佣、兑换、订阅：`plan_service.go`、`order_service.go`、`payment_service.go`、`affiliate_service.go`、`redeem_service.go`、`subscription_service.go`。
- 商业金额和计费：`money.go`、`billing.go`、`traffic_billing.go`；先处理共享调用，不能遗留未编译引用。
- 原用户组服务 `usergroup_service.go`、原运营大盘统计服务；其中仍有用的原始统计查询先抽离。
- 通知中的 `income`、`order_paid`、`balance` 及对应订阅/入队/默认设置。保留 `updown`、`device_offline` 和身份相关消息。
- 拨测在 `api/looking_glass.go`、`telemetry_service.go`、`node_manager.go`、Node `control_messages.go` 和 `pkg/protocol/message.go` 中的专属分支。
- **转发规则诊断不是网络拨测页面**：保留规则诊断、目标安全检查和转发状态检查。滚动升级期间新版 Node 对旧 Master 的拨测任务明确拒绝，不执行命令；旧消息标识如需短期保留，只用于拒绝/兼容，不保留执行能力。

## 6. 数据、权限与计量设计

### 6.1 模型处理

| 数据 | 目标处理 |
| --- | --- |
| `orders`、`plans`、`redeem_codes`、`affiliate_logs`、`user_groups` | 从 `AllModels()`、运行代码和默认种子移除；存量数据先外部归档，再执行显式清理迁移 |
| `users.balance`、`aff_balance`、`inviter`、`invite_config`、`invite_code`、`plan_id`、`group_id`、`auto_renew`、`expire`、`traffic_enable`、原计费 `traffic_used` | 从请求/响应和业务模型退役；存量列先归档，后显式删除 |
| User 的虚拟字段 `GroupName`、`PlanName`、`RenewPrice` | 删除；`UsedRules` 可保留为技术统计 |
| User 的 ID、凭据、Admin/Banned、2FA、AllowDevice、技术限制 | 保留最小身份与技术策略；原技术限制数值迁为直接策略，不再由套餐更新 |
| `device_groups.ratio` | 删除请求/响应、模型及计费来源 |
| `device_groups.enable_for_gid` | 先转技术 ACL，再退役旧字段 |
| `forward_rules.billing_remainder` | 归档旧计费余数后删除；不能让余数继续影响原始流量 |
| `ForwardRule.TrafficUsed`、`DeviceGroup.TrafficUsed` | 保留，含义始终是原始转发字节；不能因同名误删 |
| `statistics` | 保留 `user_raw_traffic`、`node_traffic` 等技术统计；旧 `user_traffic` 为计费统计，外部归档后退役，不改名伪装成原始字节 |
| `traffic_streams`、`traffic_inboxes` | 保留 ID、序号、digest、拒绝信息、已应用状态和连续水位；持久批次必须能跨版本继续处理 |
| `kvs` | 保留必要内部元数据；商业配置 key 删除，非商业配置完成导出/切换后不再作为与 YAML 竞争的配置源 |
| `ChainOutbound`、`config.chain`、中继专用协议字段 | 删除模型、配置解析、链路展开、逐跳规则和授权、节点中继拨号及计量豁免；拒绝已退役节点类型与链式配置；新库不创建旧表，常规升级不自动清空历史记录 |

`UserSession.TokenExpire`、隧道 `LeaseUntil`、安全票据有效期不是套餐期限，必须保留。

### 6.2 用户组退役不能破坏访问隔离

采用设备组的直接技术 ACL，不引入新的会员组系统：

1. 增加明确的 `access_mode`（共享/受限）和 `allowed_user_ids`；单端隧道继续强制 UID 所有权。
2. 在删除 `users.group_id` 前，根据旧 `EnableForGID` 和用户所属组展开每个设备组的实际允许 UID 集合。
3. 旧配置没有等级限制的设备组迁为“共享（已认证用户）”；有组限制的设备组迁为“受限”。
4. **受限但允许集合为空必须拒绝全部普通用户**，不得将空列表解释为全部开放。无效组、不存在的用户和解析异常默认拒绝并报告。
5. 管理员角色、隐藏状态、自有隧道、入口/出口限制和备用出口校验继续生效；链式跳板类型与实现已删除。
6. 统一更新列表可见性、规则创建/编辑、快照编译、备用路由和隧道授权，避免 UI 可见性与实际授权不一致。

节点页面不再请求已删除的 `/admin/usergroup`；UID ACL 由后端继续执行，相关编辑字段已从添加/编辑弹窗移除。账号 UID 核对由本机维护工具完成，不恢复用户管理页面。

### 6.3 原始计量替代商业扣额度

- 单条规则上报原始双向业务字节 `N`，规则累计增加 `N`，用户原始日统计增加 `N`；入口、出口各自的设备组统计可各增加 `N`，但用户累计/全站流量不能再按两端合计重复计算。
- 删除入口/出口倍率求和、分数余数、余额扣费、套餐流量耗尽暂停，以及自动续费补额度。
- `traffic_apply.go` 不再更新旧 `users.traffic_used` 计费列；用户概览沿用原始统计和规则计数/累计查询。
- 持久收据继续按批次身份去重；旧 `Entries` 中的 `InRatio/OutRatio` 只作为兼容旧 JSON 的可忽略字段，不参与新计量，不改变 digest 或序号。
- 已应用的旧批次不重放；未应用旧批次按原始 `Bytes` 应用一次。Node journal 和 Master 收据不得清空来“简化迁移”。
- 原计费历史不能无损反推出原始字节；缺少 `user_raw_traffic` 的旧日期展示“不可还原/—”，不能展示虚构的 0 或简单除倍率。
- 保持计量溢出检查、事务原子性、故障重试和队列容量；这是可靠性，不是商业能力。

### 6.4 配置与最小账号运维

删除系统/推送页前，先落地以下替代方式：

- 在现有 `config.yml` 体系中增加非商业配置组：站点/公告、注册与验证码、单端隧道开放策略、技术资源策略、节点离线清理和自动备份。
- 迁移工具将旧 KV 中的非商业配置导出到受限本地文件；管理员审阅后启用。文件为唯一权威来源，不允许旧 KV 静默覆盖新配置；记录需要重启生效的项。
- 不再保留第三方消息平台令牌、推送地址或消息接收配置。
- 保留现有 `ADMIN`/`ADMIN_PASS`、`-admin-pass` 初始化/恢复路径；补齐最小的**本地**账号维护命令或受控维护工具，用于创建、重置、封禁、角色和直接技术策略管理。不得变成新的 Web 用户管理后台。
- 基础注册去掉邀请码及 `register_policy` 商业关联；新部署默认关闭公开注册，现有部署由迁移后的显式配置决定是否开放，不在升级时擅自打开。
- 原用户技术限制数值在切换时保留为直接策略，管理员可本地调整；不得出现“升级套餐/充值后解锁”的提示或路径。
- 备份/指标/非商业告警先验证配置读写和实际行为，再删除原设置页；不能只删除页面而留下无人能配置的能力。

## 7. 分阶段执行步骤

阶段编号用于检查表与验收记录。勾选表示相应代码/文档动作或注明的验证已执行，不表示最终版本已通过全部测试。第 11 节区分初期验证、后续范围变更和最终部署证据。

### NC00：冻结范围与准备隔离基线

- [x] 记录实际 Git SHA、工作区状态、Go/Node 工具链、配置和发布来源；执行代码修改时建立独立工作分支。
- [x] 将 R01–R13、旁路入口、保留页、接口族和商业模型形成可机读清单，供自动化验收使用。
- [x] 记录当前构建/测试基线；失败或缺少环境单列，不能把历史通过结果当作当前结果。
- [x] 用隔离数据库建立升级夹具：非管理员、管理员、2FA、组 ACL、自有隧道、规则、商业历史及未应用计量批次。
- [ ] 制定数据库/配置/静态资源/二进制备份及恢复流程；无恢复验证不进入破坏性迁移。

**交付/门禁：**范围清单、基线记录、隔离夹具、备份恢复验证；不访问生产支付服务。

### NC01：先拆共享依赖与配置来源

- [x] 拆出最小用户 DTO、身份操作和直接技术策略，替换套餐/用户组查询及邀请码自动补写。
- [x] 实现技术 ACL 和旧组成员映射迁移，更新所有授权路径。
- [x] 实现非商业部署配置、秘密覆盖、公开字段白名单和本地账号维护方式。
- [x] 曾抽出非商业原始统计供监控使用，后续按用户要求移除独立 `/metrics` 导出接口。
- [x] 移除第三方消息平台事件、绑定、改密和节点告警推送。

**交付/门禁：**仍保留核心访问隔离，非商业运维能力不依赖待删除页面/商业服务；单元测试覆盖空受限 ACL、跨 UID 和缺失用户。

### NC02：退役页面、旁路与旧面板

- [x] 删除 13 个路由、对应 import/render/nav、商业组件和仅用于商业页面的表单/列表工具。
- [x] 删除 `/admin/users/:id/rules` 与用户管理专属跨用户前端操作。
- [x] 改造概览、个人资料、注册，删除余额/订阅/到期/续费/邀请码/授权到期区块及请求。
- [x] 节点表单删除倍率、用户组和后续指定的可见性/备注/ACL 编辑字段；保留部署和技术路由参数，移除节点/规则页面文件夹操作。
- [x] 保留审计辅助入口，保持角色隔离；不新增替代设置或运营页面。
- [x] 将 `public/index.html` 改为精简控制台入口，移除遗留发布副本；旧面板 JS/CSS 退役。
- [x] 检查共享 vendor 资源用途后清理，不误删探针、终端依赖；同步删除全部发布来源中的旧面板 bundle。
- [x] 清理专用样式、图标、i18n 字典、提示文案和页面链接；四套风格、中英文及移动端保留。

**交付/门禁：**菜单仅剩目标主页面；红框 Hash/旧书签不渲染旧组件、不会发起商业 API；旧根路径不能绕回完整商业面板。

### NC03：退役商业 API、任务与运行限制

- [x] 设置第 5 节退役接口的明确拒绝响应，删除业务调用和回调入账能力。
- [x] 移除 `StartAutoRenewal`、商业订阅/订单/返佣/兑换/金额服务及专属 API；清理通用 reorder、用户服务、审计类别中的商业分支。
- [x] 替换 `RenewalDue` / `renewalDueSQL` 全部调用：规则调度仅受暂停、封禁、技术策略、路由/身份等条件影响。
- [x] 删除商业 `quota_blocked` 计算与前端“额度受限”状态；保留技术资源拒绝的独立错误。
- [x] 隧道授权不再绑定套餐 `Expire`，保留短期安全租约、失联撤销、mTLS 与目标 ACL。
- [x] 保留原始计量并删除倍率/余数/用户扣额度/`enforceQuotas`；兼容未应用旧收据。
- [x] 完整退役拨测 API、Master 任务和 Node 执行分支；保留转发规则诊断。
- [x] 删除商业 KV 默认值、校验、缓存以及接口白名单外的商业读写；删除 license 模拟元数据、收入/订单 metrics。

**交付/门禁：**无运行路径创建订单、扣余额、发佣金、续费或计费停用；过期/额度耗尽的旧用户在具备技术权限时可正常转发；封禁/越权仍拒绝。

### NC04：显式数据迁移与模型退役

- [x] 移除商业模型自动迁移和商业默认种子；空库不再创建“免费套餐”或占位商业数据。
- [x] 提供版本化迁移工具，至少具备检查、dry-run、归档、apply、状态验证和清理步骤；命令名称实现时确定，不能把自动启动当清库开关。
- [x] 实现并在 SQLite 隔离夹具中验证商业历史、用户字段、ACL 与非商业配置导出，以及行数、精确金额/次数和 SHA-256 核对；秘密归档与报告分开。
- [x] 应用技术 ACL/配置迁移与原始统计切换，保持 UID、规则 ID、设备组 ID、令牌及 journal/ACK 身份。
- [x] 实现商业表/列和旧 KV 的显式清理，并完成 SQLite 隔离重试验证；真实存量迁移和完整恢复仍按门禁单独验收。
- [ ] 在 SQLite 上验证新库、旧库、重复执行、部分失败重试和完整恢复；其他数据库不再属于支持范围。

**交付/门禁：**活动代码不读写商业数据；最终清理无商业表/字段残留。未获得数据清理批准时，本阶段标记为受阻，不得声称全量迁移已完成。

### NC05：同步测试、文档与发布链

- [x] 从 Go 测试中退役纯商业用例；混合测试保留权限、计量、可靠性内容，改用非商业身份/技术策略夹具。
- [x] 更新当前前端回归、手册检查、legacy 编排与完整 Station 入口，使用非商业初始化。保留的旧版 Station/性能脚本逐文件记录路径调整，不能视为全部已适配或通过新接口。
- [x] 不再按旧“19 页/18 Station”数量机械宣告通过；建立新的保留功能覆盖表，并补退役入口反向测试。
- [x] 同步 `README.md`、`frontend/README.md`、交接/目录/测试指南，以及 `docs/manual/user/`、`admin/`、`en/`。
- [x] 删除当前手册中的商业章节、拨测和原管理页面操作说明；重写概览/个人资料/设备 ACL/部署配置操作。
- [x] 修正 `docs/manual/build_site.mjs` 当前硬编码的 `d:\nyanpass\docs\manual` 根目录，改为脚本相对路径或显式参数，然后更新中英 `DOC_PAGES` 清单。
- [x] 重新生成 `docs/manual/site/` 与中英搜索索引；删除过时截图、旧导航和商业章节，不只修改 Markdown。浏览器及新截图检查由用户负责。
- [x] 检查 `.github/workflows/release.yml`、原生安装/升级及离线打包脚本，确认最终归档使用精简资源且不合并遗留旧页面。
- [x] 历史验收/性能报告保留为历史证据，标明其版本与已退役功能，不能改写成当前测试通过；当前用户可访问手册不保留商业功能操作指南。

**交付/门禁：**全新测试夹具无需商业 API；当前文档和最终构建产物一致；Node journal/旧版本兼容的技术用例没有被误当商业测试删除。

### NC06：完整验收与候选发布

- [ ] 执行第 9 节全部验收项目，保存通过/失败/未覆盖证据。
- [ ] 验证干净构建、所有 Go 测试、前端类型检查/生产构建、浏览器回归以及最终发布归档内容。
- [ ] 在隔离环境完成混合版本、计量重放、配置迁移、数据库恢复及核心协议转发验证。
- [ ] 做同拓扑的轻量性能/长连接观察，确认去商业化没有引入明显性能回退或资源泄漏；不把本次当作网络架构重构。
- [ ] 冻结候选 Git SHA、数据库版本、迁移摘要、Master/Node/前端/手册校验值和回滚资料。

**交付/门禁：**所有必测项有证据；任何跳过、未批准的清理或外部资金处置均单独记录，不并入通过项。

### NC07：获准后受控上线与结案

- [ ] 核对存量订单/余额/佣金处置方案，获准后先停止新增收单与商业入口；外部退款/回调调整另行审批。
- [ ] 取得数据库、配置、签名密钥引用、二进制和静态资源的一致备份，确认维护窗口和恢复能力。
- [ ] 执行显式迁移、发布同一 SHA 的 Master/前端/手册，确认旧资源不存在；Node 按兼容测试结果分批更新。
- [ ] 验证登录、保留页面、节点回连、授权、真实转发、原始计量、备份与指标；记录最终运行文件哈希。
- [x] 汇总源码提交、阶段记录、部署记录和本计划逐文件变化；秘密、数据库和忽略的构建产物不纳入 Git 提交。

**交付/门禁：**本机完全清空重装、主控替换与前端更新已按用户明确授权执行；原存量迁移/完整恢复/真实转发/外部资金门禁不能据此标记完成。

已执行的本机操作另列：

- [x] 按用户要求卸载主控/节点并删除旧应用数据，使用新数据库和签名/TLS 材料重装；主控公网 HTTPS 使用 18888 端口。
- [x] 重新编译并替换 Linux arm64 主控，核对实际进程哈希与 HTTPS 健康状态。
- [x] 构建最新前端并替换部署，核对线上 HTML、JS、CSS 的 HTTP 状态和 SHA-256。

**依赖顺序：**NC00 → NC01 → NC02 → NC03 → NC04 → NC05 → NC06 → NC07。各阶段应保持可构建；商业模型及订阅服务的最终删除必须晚于共享调用替换。

## 8. 存量数据与回滚门禁

常规存量迁移仍适用以下门禁。用户明确要求销毁本机全部旧应用数据并全新安装的操作已执行，未保留旧应用数据备份；该授权仅覆盖本机，不等同于其他环境或外部资金处置授权。

### 8.1 清理前必须完成

1. 不以“空套餐、无限额度、永久到期”模拟去商业化；不批量覆盖财务数据为 0 来代替归档。
2. 先核对未支付/已支付未履约订单、用户余额、佣金、卡密剩余次数等历史，资金处置交由获授权的管理员独立完成。
3. 备份包含数据库一致状态、配置和秘密引用、旧发布产物、Node journal/相关持久数据；SQLite 使用一致性备份，不能只复制正在写入的 `.db` 而忽略 WAL。
4. ACL 映射必须在原用户组数据删除之前完成；完成后逐设备组比较普通用户访问结果，不得造成隐式全开放。
5. 在切换点记录原始统计与未应用批次；明确旧计费历史的归档边界，重复迁移不得重复增加统计。
6. SQLite 删除列/重建表保持主键、索引和引用，并记录失败恢复方法；仅验证 SQLite。

### 8.2 回滚原则

- 商业表尚未清理前，也不能只恢复旧 Master 而忽略新 ACL/配置/计量语义；先核对兼容性。
- 商业表/列清理后，旧二进制不能直接对新库启动；必须恢复匹配的数据库、配置和静态资源。
- 完整数据库回滚可能丢失切换后的规则修改和计量，必须记录恢复边界并核对 journal、ACK 水位，避免重复计量或丢失已确认批次。
- 需要恢复旧版收款时，必须另行授权，不能因为技术回滚自动重新开放支付通道。
- 若无可接受的恢复方案，停止清理和上线，保留隔离验证结果；不要把生产清库作为最后一步“修复”。

## 9. 验收矩阵

| 编号 | 验收项 | 通过条件 |
| --- | --- | --- |
| T01 | 红框导航与直接访问 | 管理员/普通用户、中英、桌面/移动端均无 R01–R13；直接 Hash、旧书签、子页面不渲染旧业务 |
| T02 | 旧版与发布资源 | `/`、`/console/`、遗留副本、在线手册和最终归档均无可运行的商业旧面板 |
| T03 | API 负向测试 | 游客、普通用户、管理员请求退役路径均明确 410/404；无 HTML 回退、跳支付、写订单或金额变化 |
| T04 | 概览/资料/注册 | 无套餐、余额、续费、邀请码、计费额度或 license 到期；基础身份、改密、2FA 正常 |
| T05 | 登录和权限 | 会话撤销/过期、封禁、管理员角色、跨 UID 规则与隧道隔离不退化；无商业属性自动补写 |
| T06 | ACL 迁移 | 原受限节点允许集合一致，空受限集合拒绝；备用出口与探针可见性无越权；旧链式/仅监控类型明确拒绝 |
| T07 | 套餐状态不再停用 | 无套餐、旧套餐到期、额度耗尽、余额为 0 的有效账号仍按技术策略转发；无续费任务/付费解锁 |
| T08 | 核心功能 | 保留页 CRUD、批量、部署、令牌、下发状态、规则诊断及管理员维护正常；文件夹控件和指定节点字段不再展示 |
| T09 | 协议回归 | TCP/UDP 直连、入口出口隧道、支持的 QUIC/TLS/WS/HTTP 模式、备用出口和 PROXY Protocol 正常；不再要求链式出口通过 |
| T10 | 精确原始计量 | 受控 `N` 字节样本不乘倍率、不重复按两端扣计；历史计费不伪装原始，统计口径有说明 |
| T11 | 批次可靠性 | 未应用旧 Entries、重复/乱序/重启/断线批次正常去重和 ACK；不清 journal、不丢未确认数据 |
| T12 | 调度和隧道安全 | 无用户套餐 Expire 依赖；短租约、失联撤销、mTLS、私网目标隔离、技术资源预算仍生效 |
| T13 | 拨测完全退役 | 无独立拨测 UI/API/执行任务；混合版本收到旧请求明确拒绝；规则诊断保留 |
| T14 | 配置和非商业运维 | 无原系统/推送页和 admin KV 旁路；部署配置、备份、审计及离线节点清理实际可用 |
| T15 | 数据库迁移 | 新库不生商业表/种子；SQLite 旧库迁移、重复执行、部分失败及恢复有证据；清理获准后无残留 |
| T16 | 文档和测试 | 中英手册/搜索/截图/导航为新基线；测试不靠商业 API 初始化，不沿用旧页数冒充全量通过 |
| T17 | 构建和运行 | Go 与前端构建/测试通过，发布内容可复核；启动后无缺表、缺列、缺文件或后台商业错误 |

退役入口的测试应比较数据库前后状态，而不只是检查页面文字。核心转发测试必须使用隔离账号、受控目标和隔离数据库，不在现网批量创建/删除规则。

### 9.1 执行时的基础验证命令

以下为验证入口，实际结果及未覆盖项以执行报告为准：

```bash
# 在仓库根目录运行
CGO_ENABLED=0 go test -count=1 ./...
go build ./cmd/master ./cmd/node

npm --prefix frontend ci
npm --prefix frontend run typecheck
npm --prefix frontend run build

# 完成去商业化适配之后才运行，旧脚本尚不能用于新基线验收
bash frontend/tests/run-linux.sh
node frontend/tests/manual_parity_e2e.mjs
bash scripts/tests/full_system_suite/run-linux.sh

git diff --check
```

追加静态扫描和自动化断言：

- 以 R01–R13 清单验证导航/路由/浏览器网络请求，而不是仅搜索中文菜单名。
- 搜索商业模型、订阅/金额服务、`RenewalDue`、`renewalDueSQL`、`quota_blocked`、倍率/余数、支付 key、license 元数据及旧面板 bundle 引用。
- 对历史证据、迁移归档兼容字段和接口 tombstone 设置**窄范围、说明原因的例外**；不能因历史报告含“套餐”而要求删除技术历史，也不能用例外放行活动商业代码。
- 对干净数据库、导出的路由表、生产 bundle、手册搜索索引和原生发布 tar 分别检查；镜像/容器交付已删除。仅源码搜索无命中不足以证明发布物干净。
- race/平台专项在具备对应工具链的 Linux 环境补跑；测试失败和环境缺失明确列出，不记为通过。

## 10. 完成定义与范围限制

只有同时满足以下条件，才能标记去商业化完成：

- [ ] 13 个红框页面和关联旁路已退役，5 个主业务页面、统一使用手册和头像个人资料入口符合最终范围，浏览器交互有验收结果。
- [x] 商业 API、回调、服务、后台任务、配置、模型和默认数据已退役，原始计量和必要技术策略保留。
- [ ] 原始计量、账号/节点授权、跨 UID 隔离及资源可靠性没有退化。
- [ ] 数据归档、ACL/配置迁移、显式商业数据清理与恢复验证完成；外部资金事项有明确处置记录。
- [ ] 当前中英文文档、测试基线和所有发布产物同步更新。
- [ ] T01–T17 已逐项记录真实结果，未批准、失败、跳过及未覆盖项单独列明。

不属于本计划的额外工作：修改开源许可证、重写转发引擎、切换数据库/框架、设计新的会员/租户运营系统、全站视觉重做、重写 Git 历史、自动操作真实资金或未获准直接上线。

## 11. 最终范围、进度和证据

执行基线：`a936f1817515509f2e24859326cb638fb225eb1a`。源码汇总提交：`8bf9069bf04b2433852a85fdeb76e63c7a213ffc`，父提交即执行基线，分支为 `refactor/remove-commercial`。工具链为 Go `1.27.5 linux/arm64`、Node `26.15.1`。本次计划文档更新发生在该汇总提交之后，第 12 节统计固定对应汇总提交，不把这次文档整理混入 501 个文件的计数。

### 11.1 阶段状态

| 阶段 | 实际状态 | 证据与限制 |
| --- | --- | --- |
| NC00 基线与隔离夹具 | 已记录基线、分支、机读范围和 SQLite 夹具 | SQLite 完整数据库恢复未完成；MySQL 已删除 |
| NC01 依赖与配置拆分 | 代码完成，初期相关后端测试通过 | 身份 DTO、UID ACL、部署配置、本地维护、原始统计供控制台使用，独立 `/metrics` 导出接口已移除，非商业通知已落地 |
| NC02 页面与旧面板退役 | 代码完成，最终前端类型检查及构建通过 | R01–R13、代管入口和旧面板 bundle 删除；后续界面调整已部署；浏览器由用户检查 |
| NC03 商业后端退役 | 代码完成，初期相关后端测试通过 | 410 拒绝、商业服务/任务删除、原始整数计量、旧拨测请求拒绝；后续链式/仅监控实现已删除 |
| NC04 显式数据迁移 | 工具及 SQLite 隔离验证完成 | 此前未配置 MySQL DSN，该支持现已删除；SQLite 完整恢复和其他存量环境未验证；本机已按用户销毁数据要求全新安装 |
| NC05 测试、手册、发布链 | 当前入口、文档、手册及原生发布链已调整 | 旧 Station/性能脚本中部分仅迁移路径或保留历史内容，不能据此宣称新基线全量通过 |
| NC06 完整验收 | 部分完成 | 初期全量 Go 测试及 journal 失败项修复通过；最终主控/节点编译及前端构建通过；后续全部修改未重新执行完整 Go/浏览器回归，race 缺 GCC |
| NC07 本机部署 | 已按用户明确授权执行 | 22:01 清空重装、22:20 主控更新、22:24 前端更新完成；未执行外部资金操作或其他服务器上线 |
| 源码提交 | 已完成 | 501 文件：新增 23、修改 328、删除 150；文本新增 5607 行、删除 28887 行；提交完成时工作区干净 |

[执行报告](COMMERCIAL_FEATURE_REMOVAL_REPORT.md)中的全量 Go 测试等结果对应初期去商业化/失败项修复阶段；不能覆盖后续链式类型删除、路径和界面调整后的最终版本。[本机部署记录](LOCAL_HTTPS_DEPLOYMENT.md)记录后续部署和校验，当前阶段不把构建成功或 HTTP 200 等同于全部 T01–T17 通过。

### 11.2 用户后续明确要求与实现

| 范围变化 | 实际处理 | 主要文件 |
| --- | --- | --- |
| 统一手册与侧栏，个人资料移至头像 | 合并为使用手册，不区分用户/管理区域；头像提供个人资料与退出登录 | `frontend/src/App.tsx`、`routes.tsx`、`styles.css`、`docs/manual/` |
| 个人资料只保留改密 | 删除资料、技术策略、2FA、通知区块及页面相关请求，保留后端身份能力 | `frontend/src/UserPages.tsx`、`i18n_en.ts` |
| 节点安装自动完成公钥/签名获取 | 在线/离线共用安装实现，HTTPS 下载、签名和架构验证、失败恢复、journal 迁移 | `public/download/hyperrelay-install.sh`、兼容别名、`scripts/release/offline.sh`、`release/scripts/package_offline.js` |
| Docker 功能全部删除 | 删除镜像/Compose/入口及容器静态副本，移除镜像发布权限/任务，改为原生 systemd | 根 Docker 文件、`.github/workflows/release.yml`、`release/docker/`、部署/QA 脚本 |
| 所有运行路径统一到 `/opt/hyperrelay` | 主控和节点分目录，配置、数据、密钥、证书、日志、unit 位于各自目录；系统注册使用链接 | `pkg/apppath/paths.go`、Go 入口/配置、原生安装器、发布与测试工具 |
| 设备组管理更名节点管理 | 表头/编辑/删除/部署/令牌等用节点表述，新建按钮与弹窗标题改为添加节点 | `frontend/src/NodePages.tsx`、`routes.tsx`、`i18n_en.ts` |
| 类型统一为三种转发节点 | 只提供隧道入口、隧道出口和单端隧道，分类按钮替代节点文件夹 | `frontend/src/NodeTypes.ts`、`NodePages.tsx`、`DeviceRouteFields.tsx` |
| 删除链式出口与仅监控 | 删除类型、配置解析、数据模型、跳点索引、逐跳编译/授权、节点中继拨号/计量豁免及专用用例；后端拒绝旧类型和 `config.chain` | `internal/master/model/`、`service/plan_*`、`tunnel_security.go`、Node Agent、`pkg/protocol`、`pkg/tunnel` |
| 添加/编辑节点同步精简 | 两种弹窗移除可见性、备注、访问模式、UID、允许入口/出口；列表移除备用节点、备注、访问模式和 UID 列；后端限制不清空 | `frontend/src/NodePages.tsx` |
| 节点探针删除角色视角切换 | 删除切换按钮、偏好字段和相关翻译，管理员功能直接按登录账号权限显示 | `frontend/src/NodePages.tsx`、`ProbePreferences.tsx`、`i18n_en.ts` |
| 转发规则移除文件夹控件 | 删除新建/筛选/移动、状态、请求参数及空工具条，删除无引用的 `FolderActions.tsx`；兼容后端模型/API 保留 | `frontend/src/Rules.tsx`、`styles.css`、`i18n_en.ts` |
| 本机完全删除数据后重装 | 旧应用目录、数据库、备份、密码、签名/TLS 密钥、ACME 账户和 journal 清除，新环境重新初始化 | `docs/LOCAL_HTTPS_DEPLOYMENT.md` 及本机部署记录 |
| 主控 18888 公网 HTTPS | 新库重装后主控/节点 active，节点在线；主控和前端随后分别更新，校验值吻合 | `docs/LOCAL_HTTPS_DEPLOYMENT.md`、本机 `/opt/hyperrelay/master/deployment-status.json` |

### 11.3 最后构建与部署记录

以下构建在源码汇总提交之前完成。二进制的 Git 元数据为执行基线加 dirty 状态；`8bf9069` 是对应修改的源码汇总提交，不声称构建发生在该提交之后。

| 对象 | 构建/部署记录 | SHA-256 或结果 |
| --- | --- | --- |
| 主控 Linux arm64 | `native-20261218221811`，22:20 替换本机主控 | `ec82d505a2b3dfe14fa69a72c553407d657bc2a625a8e87c8b5f75c67401f9a2`；进程哈希一致，18888 HTTPS 200 |
| 节点 Linux arm64 | 22:01 新库重装时安装、鉴权在线；主控单独更新未替换节点 | `513c5c23b0ad6aa412cb7bb606a2cabf9181f8b7b44b98f56f2ef7bd14230878` |
| 主控 Linux amd64 | 较早的原生交叉编译完成，未部署到本机 | `48018b42a8952cdcf3be241f5ed07a97e2ddc0837d5ca88c491d1571e20906fb` |
| 节点 Linux amd64 | 较早的原生交叉编译完成，签名离线包已提供 | `68ed44841eaf4fbcafd2ba1b32af362f4437525dc1d68aa8d64d5540be700b00` |
| 维护工具 Linux arm64 | 新库重装前编译并安装 | `2a29b463b88f3c68d1c5a905ec351f39fdcac5c86c888ef56e70e37003d1edc0` |
| 前端 | `frontend-20261218222254`，22:24 部署；TypeScript/Vite 通过 | 线上 HTML/JS/CSS 均 HTTP 200，SHA-256 与构建一致，未进行浏览器自动化 |
| 前端入口 HTML | `/opt/hyperrelay/master/public/console/index.html` | `58c3bda58834e49a23e25a91b0275aae546102c89ddc7cfde2f841accf4f6a47` |
| 前端 JS | `assets/index-DhS3c46t.js` | `f2bbfa9f0cda980361aaaf17c5b190e8075b0c54ecefa3db62763eb42f85f2e4` |
| 前端 CSS | `assets/index-CRJllf7L.css` | `4dff38ae3ee05b7e8dc8a57923e474a15264f57437c6f534c48c941030d46025` |

本机访问地址为 [https://146.56.41.15:18888/console/](https://146.56.41.15:18888/console/)。主控位于 `/opt/hyperrelay/master/bin/master`，节点位于 `/opt/hyperrelay/node/bin/node`，当前资料/密钥/业务数据只存于组件目录。常规升级继续保留数据；完全重装时的销毁行为来自用户对本机的明确授权。

## 12. 本次提交的逐文件修改清单

统计依据为 `git diff --no-renames --name-status/--numstat a936f1817515509f2e24859326cb638fb225eb1a 8bf9069bf04b2433852a85fdeb76e63c7a213ffc`，按文件逐项列出，未折叠目录。修改说明包含去商业化本身以及用户随后明确要求的原生部署、节点类型、路径与界面调整。

- **501 个文件**：新增 **23**、修改 **328**、删除 **150**。
- 文本新增 **5607 行**、删除 **28887 行**；**66 个二进制资源文件**不计入文本行数，表中以 `二进制` 标记。
- `新增/修改/删除` 表示 Git 状态，`+/-` 为该汇总提交的文本增删行数，不是本次计划补记后的行数。
- Go/前端测试文件的变化说明记录夹具或断言修改；历史脚本仅迁移路径、保留旧场景的情况单独说明，不代表已运行或已全部适配新接口。
- 已删除文件可用 `git show a936f1817515509f2e24859326cb638fb225eb1a:<路径>` 查看原内容；逐文件差异可用 `git diff a936f1817515509f2e24859326cb638fb225eb1a 8bf9069bf04b2433852a85fdeb76e63c7a213ffc -- <路径>` 复核。

### 12.1 分类统计

| 分类 | 新增 | 修改 | 删除 | 合计 |
| --- | ---: | ---: | ---: | ---: |
| 仓库配置、说明与可执行入口 | 1 | 9 | 3 | 13 |
| 主控 API、路由与鉴权 | 3 | 13 | 17 | 33 |
| 主控配置、模型与离线迁移 | 4 | 10 | 0 | 14 |
| 主控领域服务与对应测试 | 2 | 45 | 22 | 69 |
| 节点运行与共享协议/路径 | 1 | 14 | 0 | 15 |
| 前端界面、API 与测试入口 | 2 | 25 | 3 | 30 |
| 计划、报告、架构与历史文档 | 6 | 11 | 0 | 17 |
| 使用手册源文件、生成站点与截图 | 4 | 39 | 80 | 123 |
| Web 根资源与节点下载入口 | 0 | 3 | 2 | 5 |
| 发布构建、离线包与容器资源删除 | 0 | 3 | 20 | 23 |
| 原生安装、部署与维护脚本 | 0 | 7 | 1 | 8 |
| 实机验证、故障注入与回归脚本 | 0 | 149 | 2 | 151 |
| **总计** | **23** | **328** | **150** | **501** |

### 12.2 完整逐文件记录

#### 12.2.1 仓库配置、说明与可执行入口（13 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F001 | `.dockerignore` | 删除 | +0 / -21 | 删除根目录 Docker 构建上下文忽略配置，退役容器交付。 |
| F002 | `.gitattributes` | 修改 | +0 / -1 | 删除 Dockerfile 的行尾规则，保留 Shell/YAML 的 LF 规则。 |
| F003 | `.github/workflows/release.yml` | 修改 | +9 / -55 | 移除镜像构建、推送和 packages 写权限；使用原生双架构二进制、维护工具、当前前端/手册及签名离线包。 |
| F004 | `.gitignore` | 修改 | +0 / -5 | 删除 release/docker 专用忽略项，继续忽略二进制、依赖、运行配置与构建输出。 |
| F005 | `Dockerfile` | 删除 | +0 / -57 | 删除根目录主控镜像构建文件。 |
| F006 | `README.md` | 修改 | +27 / -53 | 更新去商业化功能、统一手册、原生安装/目录和节点能力说明；删除镜像及链式出口的当前支持声明。 |
| F007 | `cmd/maintenance/main.go` | 新增 | +163 / -0 | 新增离线检查、归档、ACL/配置迁移、显式清理、验证以及最小账号维护入口。 |
| F008 | `cmd/master/main.go` | 修改 | +2 / -2 | 保留主控启动、鉴权、计量、备份与通知；删除自动续费启动，默认配置位于 master/config。 |
| F009 | `cmd/node/cli_flags_test.go` | 修改 | +5 / -5 | 将状态目录、Rust QUIC worker 和自定义公钥的环境回退/断言路径迁到 node 组件目录。 |
| F010 | `cmd/node/main.go` | 修改 | +3 / -2 | 节点状态/公钥使用统一组件路径，保留转发、资源预算和签名更新参数。 |
| F011 | `config.example.yml` | 修改 | +29 / -3 | 统一数据库、静态资源和备份路径；以 operations 配置非商业能力，删除商业配置示例。 |
| F012 | `docker-compose.yml` | 删除 | +0 / -16 | 删除根目录容器编排配置。 |
| F013 | `install.sh` | 修改 | +98 / -31 | 安装主控到组件目录，使用原生发布和 systemd；兼容旧平铺数据/配置并保留失败恢复路径。 |

#### 12.2.2 主控 API、路由与鉴权（33 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F014 | `internal/master/api/admin.go` | 修改 | +0 / -4 | 移除商业实体排序分支和运营管理耦合，保留非商业节点管理操作。 |
| F015 | `internal/master/api/admin_aff.go` | 删除 | +0 / -144 | 删除管理员返佣实现/用例，对应入口已退役。 |
| F016 | `internal/master/api/admin_order.go` | 删除 | +0 / -103 | 删除管理员订单实现/用例，对应入口已退役。 |
| F017 | `internal/master/api/admin_plan.go` | 删除 | +0 / -101 | 删除管理员套餐实现/用例，对应入口已退役。 |
| F018 | `internal/master/api/admin_redeem.go` | 删除 | +0 / -91 | 删除管理员兑换码实现/用例，对应入口已退役。 |
| F019 | `internal/master/api/admin_statistic.go` | 删除 | +0 / -27 | 删除原运营大盘统计实现/用例，对应入口已退役。 |
| F020 | `internal/master/api/admin_user.go` | 删除 | +0 / -136 | 删除原 Web 用户管理实现/用例，对应入口已退役。 |
| F021 | `internal/master/api/admin_usergroup.go` | 删除 | +0 / -99 | 删除用户组管理实现/用例，对应入口已退役。 |
| F022 | `internal/master/api/affiliate.go` | 删除 | +0 / -125 | 删除用户邀请/返佣实现/用例，对应入口已退役。 |
| F023 | `internal/master/api/audit.go` | 修改 | +0 / -10 | 审计动作去掉商业资金管理分支，保留非商业写操作审计。 |
| F024 | `internal/master/api/auth.go` | 修改 | +1 / -62 | 注册不再补写邀请码/套餐商业字段，保留验证码、登录和基础身份行为。 |
| F025 | `internal/master/api/captcha_registration_test.go` | 修改 | +9 / -9 | 更新 captcha_registration 的非商业测试夹具/断言，保留该领域的技术回归内容。 |
| F026 | `internal/master/api/deployment_test.go` | 新增 | +39 / -0 | 新增公开部署配置/退役通用 KV 的权限与响应检查。 |
| F027 | `internal/master/api/forward_rule.go` | 修改 | +1 / -18 | 规则接口移除商业状态/代管入口依赖，保留当前 UID CRUD/诊断/统计。 |
| F028 | `internal/master/api/forward_rule_batch.go` | 修改 | +2 / -35 | 批量处理删除商业配额关联，按当前 UID 和直接技术限制处理规则。 |
| F029 | `internal/master/api/looking_glass.go` | 删除 | +0 / -34 | 删除独立网络拨测实现/用例，对应入口已退役。 |
| F030 | `internal/master/api/manual_gaps_api_test.go` | 修改 | +12 / -134 | 移除商业字段/模型或用户组夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F031 | `internal/master/api/ops_features_test.go` | 修改 | +42 / -194 | 移除商业字段/模型或用户组夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F032 | `internal/master/api/order_cancel_test.go` | 删除 | +0 / -113 | 删除订单取消专属测试实现/用例，对应入口已退役。 |
| F033 | `internal/master/api/order_helper.go` | 删除 | +0 / -91 | 删除订单共享处理实现/用例，对应入口已退役。 |
| F034 | `internal/master/api/payment.go` | 删除 | +0 / -97 | 删除支付/回调/返回跳转实现/用例，对应入口已退役。 |
| F035 | `internal/master/api/payment_test.go` | 删除 | +0 / -148 | 删除支付专属测试实现/用例，对应入口已退役。 |
| F036 | `internal/master/api/plan_admission_test.go` | 修改 | +4 / -4 | 补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F037 | `internal/master/api/shop.go` | 删除 | +0 / -204 | 删除商城/购买/充值/兑换实现/用例，对应入口已退役。 |
| F038 | `internal/master/api/shop_redeem_test.go` | 删除 | +0 / -109 | 删除商城兑换专属测试实现/用例，对应入口已退役。 |
| F039 | `internal/master/api/subscription.go` | 删除 | +0 / -82 | 删除订阅/续费实现/用例，对应入口已退役。 |
| F040 | `internal/master/api/subscription_test.go` | 删除 | +0 / -134 | 删除订阅专属测试实现/用例，对应入口已退役。 |
| F041 | `internal/master/api/totp.go` | 修改 | +1 / -15 | 删除运营用户管理专属的他人 2FA 操作入口，保留自助身份安全接口。 |
| F042 | `internal/master/middleware/auth_test.go` | 修改 | +6 / -2 | 移除商业字段/模型或用户组夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F043 | `internal/master/middleware/config_body_test.go` | 修改 | +1 / -1 | 仅整理 Go 导入顺序，保留配置体限制测试行为。 |
| F044 | `internal/master/router/retired.go` | 新增 | +34 / -0 | 新增退役 API 的 410 拒绝层，覆盖多方法/尾斜杠/旧旁路，避免支付成功或旧 HTML 回退。 |
| F045 | `internal/master/router/retired_test.go` | 新增 | +45 / -0 | 新增不同方法、身份、路径变体的退役接口 410/非成功响应断言。 |
| F046 | `internal/master/router/router.go` | 修改 | +2 / -87 | 删除商业、运营管理与拨测注册，接入退役接口拒绝；保留鉴权、原始统计、节点/规则和静态站点。 |

#### 12.2.3 主控配置、模型与离线迁移（14 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F047 | `internal/master/config/config.go` | 修改 | +40 / -19 | 新增 operations 白名单和私密配置权限校验，默认数据库/静态资源使用 master 组件目录。 |
| F048 | `internal/master/geoip/country.go` | 修改 | +1 / -1 | 仅调整 Go 导入排版；嵌入 GeoIP 数据及地区查询行为不变。 |
| F049 | `internal/master/migration/commercial.go` | 新增 | +444 / -0 | 新增 noncommercial-v1 离线归档、精确摘要、UID ACL/配置迁移和获准清理，保留批次身份与技术策略。 |
| F050 | `internal/master/migration/commercial_test.go` | 新增 | +105 / -0 | 新增 SQLite 旧库、新库、重复迁移、部分清理重试、ACL/历史摘要等隔离用例。 |
| F051 | `internal/master/migration/mysql_test.go` | 新增 | +43 / -0 | 新增独立 MySQL 迁移夹具；需 NONCOMMERCIAL_MYSQL_TEST_DSN，未配置时明确跳过。 |
| F052 | `internal/master/model/bootstrap.go` | 修改 | +3 / -40 | 删除默认用户组/套餐/额度/到期种子，保留安全初始化管理员和三种默认转发节点。 |
| F053 | `internal/master/model/config_device_group.go` | 修改 | +34 / -62 | 删除链式/仅监控常量、辅助方法和 chain 解析；未知类型及 config.chain 拒绝，保留三种转发节点和普通旧类型兼容。 |
| F054 | `internal/master/model/config_test.go` | 修改 | +21 / -17 | 移除链式配置断言，验证三种转发类型以及旧类型/config.chain 的拒绝。 |
| F055 | `internal/master/model/credential_safe_logger_test.go` | 修改 | +2 / -2 | 补充 AccessMode=shared 节点夹具，保留 SQL 日志不得输出节点凭据的原断言。 |
| F056 | `internal/master/model/db.go` | 修改 | +6 / -0 | 增加旧库 ACL/配置兼容检查，拒绝未迁移旧权限；非商业 AutoMigrate 不自动删除历史商业数据。 |
| F057 | `internal/master/model/models.go` | 修改 | +47 / -165 | 删除商业模型及用户商业字段、倍率/计费余数和 ChainOutbound 注册；保留身份、原始整数计量、规则文件夹与审计模型。 |
| F058 | `internal/master/model/plan_admission.go` | 修改 | +13 / -121 | 移除链式拓扑预算、派生表写入和中继展开；保留原子配置准入、规模/文本/线协议预算及节点配置校验。 |
| F059 | `internal/master/model/plan_admission_test.go` | 修改 | +21 / -64 | 删除链式派生表原子提交用例，验证普通配置预算和退役类型/配置拒绝后的事务回滚。 |
| F060 | `internal/master/model/technical_acl.go` | 新增 | +24 / -0 | 新增共享/受限 UID ACL 校验和旧库兼容门禁，空受限列表拒绝普通用户。 |

#### 12.2.4 主控领域服务与对应测试（69 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F061 | `internal/master/service/affiliate_service.go` | 删除 | +0 / -402 | 删除邀请/返佣服务/计算实现，拆除共享运行依赖。 |
| F062 | `internal/master/service/affiliate_service_test.go` | 删除 | +0 / -186 | 删除邀请/返佣专属测试。 |
| F063 | `internal/master/service/allow_targets.go` | 修改 | +5 / -32 | 删除链式末跳解析；目标白名单只来源于普通入口、出口/备用出口，继续做私网和 UID 检查。 |
| F064 | `internal/master/service/allow_targets_test.go` | 修改 | +7 / -42 | 删除链式末跳/仅监控白名单夹具，保留入口/出口/备用出口与 UID 私网权限检查。 |
| F065 | `internal/master/service/backup_service.go` | 修改 | +17 / -18 | metrics 改用原始统计/节点查询，解除订单/收入依赖；备份默认位于 master/backups。 |
| F066 | `internal/master/service/billing.go` | 删除 | +0 / -176 | 删除商业金额/计费服务/计算实现，拆除共享运行依赖。 |
| F067 | `internal/master/service/billing_test.go` | 删除 | +0 / -90 | 删除商业金额/计费专属测试。 |
| F068 | `internal/master/service/chain_routing_test.go` | 删除 | +0 / -112 | 删除链式目标/授权专属测试。 |
| F069 | `internal/master/service/config_service.go` | 修改 | +44 / -180 | 以部署 operations 为非商业配置权威来源，公开字段白名单与秘密环境覆盖替代通用商业 KV。 |
| F070 | `internal/master/service/config_service_test.go` | 修改 | +23 / -120 | 将配置测试改为部署 operations 权威来源，移除旧通用 KV/缓存用例，验证公开字段过滤、商业 key 拒绝及禁止 KV 写入。 |
| F071 | `internal/master/service/deployment_test.go` | 新增 | +42 / -0 | 新增部署配置设置辅助与公开/私密字段、环境覆盖的服务用例。 |
| F072 | `internal/master/service/device_group_folder_service_test.go` | 修改 | +4 / -0 | 隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F073 | `internal/master/service/device_group_service.go` | 修改 | +68 / -62 | 删除倍率/用户组请求字段，新增 UID ACL/三类型校验，移除链式派生表维护，保留节点/令牌/原始流量操作。 |
| F074 | `internal/master/service/device_group_service_test.go` | 修改 | +39 / -26 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F075 | `internal/master/service/device_visibility.go` | 修改 | +1 / -12 | 设备等级限制替换为 UID ACL，继续过滤隐藏、自有、缺失或封禁身份。 |
| F076 | `internal/master/service/diagnostics_test.go` | 修改 | +1 / -1 | 更新 diagnostics 的非商业测试夹具/断言，保留该领域的技术回归内容。 |
| F077 | `internal/master/service/folder_service_test.go` | 修改 | +6 / -2 | 改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F078 | `internal/master/service/forward_batch_service.go` | 修改 | +3 / -7 | 批量规则保留当前 UID/技术数量限制，删除套餐配额和计费停用依赖。 |
| F079 | `internal/master/service/forward_rule_batch_test.go` | 修改 | +11 / -7 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F080 | `internal/master/service/forward_rule_service.go` | 修改 | +6 / -75 | 移除到期/商业额度状态和提示，规则 CRUD、统计及批量只依赖所有权和直接技术策略。 |
| F081 | `internal/master/service/forward_rule_service_test.go` | 修改 | +7 / -10 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F082 | `internal/master/service/linkage_gaps_test.go` | 修改 | +13 / -146 | 移除商业字段/模型或用户组夹具；补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F083 | `internal/master/service/manual_gaps_service_test.go` | 修改 | +7 / -665 | 移除商业字段/模型或用户组夹具；补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F084 | `internal/master/service/money.go` | 删除 | +0 / -105 | 删除金额运算服务/计算实现，拆除共享运行依赖。 |
| F085 | `internal/master/service/money_test.go` | 删除 | +0 / -99 | 删除金额运算专属测试。 |
| F086 | `internal/master/service/multi_node_test.go` | 修改 | +10 / -26 | 移除商业字段/模型或用户组夹具；补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F087 | `internal/master/service/node_manager.go` | 修改 | +4 / -88 | 删除独立拨测、用户套餐运行判断和链式跳点推送；更新节点/规则计划调度与统计。 |
| F088 | `internal/master/service/noncommercial_test.go` | 新增 | +120 / -0 | 新增无商业字段身份、原始计量/大整数/旧收据、技术策略和退役状态的回归断言。 |
| F089 | 通知服务 | 删除 | — | 移除第三方消息通知和相关配置。 |
| F090 | 通知服务测试 | 删除 | — | 移除第三方消息通知专属测试。 |
| F091 | `internal/master/service/order_service.go` | 删除 | +0 / -345 | 删除订单/手工记账服务/计算实现，拆除共享运行依赖。 |
| F092 | `internal/master/service/order_service_test.go` | 删除 | +0 / -229 | 删除订单/手工记账专属测试。 |
| F093 | `internal/master/service/outbound_policy.go` | 修改 | +4 / -6 | 删除链式中继 epoch/代理豁免，普通出口继续校验代理配置、网络支持和确认代际。 |
| F094 | `internal/master/service/outbound_policy_test.go` | 修改 | +6 / -9 | 删除中继绕过代理策略的期望，保留普通出口确认代际、网络支持和非法配置拒绝。 |
| F095 | `internal/master/service/p0_p1_security_test.go` | 修改 | +23 / -108 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F096 | `internal/master/service/payment_service.go` | 删除 | +0 / -515 | 删除支付/回调服务/计算实现，拆除共享运行依赖。 |
| F097 | `internal/master/service/payment_service_test.go` | 删除 | +0 / -153 | 删除支付/回调专属测试。 |
| F098 | `internal/master/service/plan_compile.go` | 修改 | +53 / -158 | 删除订阅/额度停用与逐跳中继规则生成，按 UID/封禁/技术策略编译普通转发和备用出口。 |
| F099 | `internal/master/service/plan_compile_test.go` | 修改 | +20 / -27 | 移除商业/链式快照字段与表依赖，更新普通计划、UID、失败/删除/兼容及预算断言。 |
| F100 | `internal/master/service/plan_lifecycle_test.go` | 修改 | +14 / -15 | 删除断链短路授权场景，增加旧类型不获得可用路由/授权的断言，保留生命周期索引回收。 |
| F101 | `internal/master/service/plan_service.go` | 删除 | +0 / -284 | 删除商城套餐服务/计算实现，拆除共享运行依赖。 |
| F102 | `internal/master/service/plan_service_test.go` | 删除 | +0 / -152 | 删除商城套餐专属测试。 |
| F103 | `internal/master/service/plan_snapshot.go` | 修改 | +15 / -60 | 快照只加载必要用户技术字段；删除链式表读取/索引，保留原子数据库快照与授权检查。 |
| F104 | `internal/master/service/policy.go` | 修改 | +46 / -24 | 用户组权限替换为 UID ACL，删除仅监控和链式维护函数，校验入口/出口真实类型与配对策略。 |
| F105 | `internal/master/service/probe_location_test.go` | 修改 | +1 / -1 | 补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F106 | `internal/master/service/query_builder_test.go` | 修改 | +4 / -0 | 隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F107 | `internal/master/service/redeem_service.go` | 删除 | +0 / -169 | 删除兑换码服务/计算实现，拆除共享运行依赖。 |
| F108 | `internal/master/service/redeem_service_test.go` | 删除 | +0 / -129 | 删除兑换码专属测试。 |
| F109 | `internal/master/service/sqlite_concurrency_test.go` | 修改 | +2 / -2 | 更新 sqlite_concurrency 的非商业测试夹具/断言，保留该领域的技术回归内容。 |
| F110 | `internal/master/service/statistic_service.go` | 删除 | +0 / -250 | 删除运营收入/订单大盘统计服务/计算实现，拆除共享运行依赖。 |
| F111 | `internal/master/service/statistic_service_test.go` | 删除 | +0 / -91 | 删除运营收入/订单大盘统计专属测试。 |
| F112 | `internal/master/service/subscription_service.go` | 删除 | +0 / -254 | 删除订阅/续费/期限服务/计算实现，拆除共享运行依赖。 |
| F113 | `internal/master/service/subscription_service_test.go` | 删除 | +0 / -172 | 删除订阅/续费/期限专属测试。 |
| F114 | 消息推送服务 | 删除 | — | 移除第三方消息发送、轮询、绑定和节点告警推送。 |
| F115 | `internal/master/service/notify_service.go` | 删除 | — | 移除第三方消息绑定和通知设置服务。 |
| F116 | `internal/master/service/telemetry_service.go` | 修改 | +3 / -97 | 移除 license/商城/独立拨测元数据和执行能力，保留版本及技术能力。 |
| F117 | `internal/master/service/telemetry_service_test.go` | 修改 | +7 / -52 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F118 | `internal/master/service/totp_service.go` | 修改 | +6 / -150 | 保留自助 TOTP、恢复码和会话安全，移除第三方消息密码找回。 |
| F119 | `internal/master/service/traffic_aggregator.go` | 修改 | +0 / -46 | 原始计量刷新不再执行计费耗尽停用和自动续费配额处理。 |
| F120 | `internal/master/service/traffic_apply.go` | 修改 | +22 / -62 | 原始 Bytes 以整数原子落库，不乘倍率、不保留余数、不扣用户额度；保留溢出与去重保护。 |
| F121 | `internal/master/service/traffic_billing.go` | 删除 | +0 / -46 | 删除倍率/余数/扣额度服务/计算实现，拆除共享运行依赖。 |
| F122 | `internal/master/service/traffic_inbox.go` | 修改 | +2 / -25 | 旧 Entries 兼容只保留原始字节和批次身份，删除倍率计费应用，保留 digest/水位/失败重试。 |
| F123 | `internal/master/service/traffic_inbox_test.go` | 修改 | +12 / -12 | 移除商业字段/模型或用户组夹具；补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F124 | `internal/master/service/tunnel_security.go` | 修改 | +15 / -48 | 删除订阅期限、链式逐跳与中继授权，三种转发节点按身份/目标获得短期安全租约。 |
| F125 | `internal/master/service/tunnel_security_test.go` | 修改 | +5 / -21 | 删除逐跳中继授权场景，保留身份、普通出口/备用出口、封禁撤销和 pending 授权断言。 |
| F126 | `internal/master/service/user_service.go` | 修改 | +32 / -553 | 精简注册/资料/统计与身份维护，删除套餐、余额、邀请码、续费和用户组依赖，保留直接技术限制及原始流量。 |
| F127 | `internal/master/service/user_service_test.go` | 修改 | +6 / -371 | 移除商业字段/模型或用户组夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F128 | `internal/master/service/usergroup_service.go` | 删除 | +0 / -162 | 删除用户组等级/成员服务/计算实现，拆除共享运行依赖。 |
| F129 | `internal/master/service/usergroup_service_test.go` | 删除 | +0 / -91 | 删除用户组等级/成员专属测试。 |

#### 12.2.5 节点运行与共享协议/路径（15 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F130 | `internal/node/agent/agent.go` | 修改 | +0 / -1 | 移除 ServerSecurity 的中继专用拨号注册。 |
| F131 | `internal/node/agent/billing_test.go` | 修改 | +4 / -7 | 删除中继不计量期望，改为普通转发双向成功业务字节计量断言。 |
| F132 | `internal/node/agent/control_messages.go` | 修改 | +2 / -42 | 旧独立拨测请求只返回明确拒绝，不执行拨测；保留普通规则控制和维护消息。 |
| F133 | `internal/node/agent/control_session.go` | 修改 | +7 / -0 | 流量持久状态默认使用 node 组件目录，旧目录仅作为显式迁移/兼容输入。 |
| F134 | `internal/node/agent/outbound_policy.go` | 修改 | +0 / -31 | 删除中继拨号和 loopback 中继目标索引校验，普通目标仍经过出口/目的地址策略。 |
| F135 | `internal/node/agent/port_manager.go` | 修改 | +12 / -19 | 删除中继目标索引，保留规则生命周期；所有普通转发规则统一绑定原始计量生产者。 |
| F136 | `internal/node/agent/rule_coordinator.go` | 修改 | +2 / -2 | 删除 Relay 比较/专用监听固定逻辑，普通规则监听复用与提交所有权继续保留。 |
| F137 | `internal/node/agent/rule_runtime.go` | 修改 | +4 / -7 | 删除中继计量/准入豁免和专用监听参数，所有转发统一计量并应用资源准入。 |
| F138 | `internal/node/agent/traffic_journal.go` | 修改 | +4 / -27 | 默认 journal 路径切换到 node/data/state，兼容旧位置并维持 fencing、批次及水位。 |
| F139 | `internal/node/agent/traffic_journal_test.go` | 修改 | +20 / -5 | 默认身份断言同步组件路径，旧/新 journal 夹具改用 t.TempDir，避免 root 系统目录污染及 fencing 失败。 |
| F140 | `pkg/apppath/paths.go` | 新增 | +31 / -0 | 新增跨平台统一路径定义，主控/节点分别拥有二进制、配置、数据、公钥、静态资源和备份目录。 |
| F141 | `pkg/forwarder/listeners.go` | 修改 | +8 / -15 | 删除链式 loopback 监听/固定参数，保留普通 TCP/UDP socket 租约、交接和资源预算。 |
| F142 | `pkg/protocol/message.go` | 修改 | +2 / -3 | 删除 RuleItem.Relay，更新旧拨测载荷注释以限定为明确拒绝兼容；普通流量和规则消息保留。 |
| F143 | `pkg/protocol/tunnel_security.go` | 修改 | +0 / -1 | 删除 TunnelGrant.Relay，中继不再拥有特殊授权字段。 |
| F144 | `pkg/tunnel/security_policy.go` | 修改 | +1 / -10 | 删除中继目标的 DialRelay 绕过，所有授权拨号使用普通目的地址/出口保护。 |

#### 12.2.6 前端界面、API 与测试入口（30 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F145 | `frontend/README.md` | 修改 | +5 / -73 | 说明去商业化后的页面、角色、构建和回归入口，标注旧验收范围。 |
| F146 | `frontend/src/AdminPages.tsx` | 修改 | +3 / -675 | 删除运营大盘、Web 用户/用户组及商业页面，保留辅助审计页面。 |
| F147 | `frontend/src/App.tsx` | 修改 | +76 / -23 | 统一侧栏，头像菜单提供个人资料/退出登录；移除商业注册跳转及手册分区入口。 |
| F148 | `frontend/src/DeviceRouteFields.tsx` | 修改 | +9 / -46 | 仅提供三种转发节点类型，删除链式跳板编辑/解析，保留直出策略、协议和备用出口参数。 |
| F149 | `frontend/src/FolderActions.tsx` | 删除 | +0 / -43 | 删除已无调用的文件夹 Hook 与新建/筛选/移动对话框实现。 |
| F150 | `frontend/src/LedgerLists.ts` | 删除 | +0 / -59 | 删除商业订单/返佣等列表使用的共享工具。 |
| F151 | `frontend/src/ManagementSettings.tsx` | 删除 | +0 / -290 | 删除原系统/推送设置和商业管理表单，不保留隐藏页面。 |
| F152 | `frontend/src/NodePages.tsx` | 修改 | +60 / -155 | 节点管理更名并使用三类筛选；移除指定表单/列表字段、文件夹与拨测；探针按真实角色显示，删除视角切换。 |
| F153 | `frontend/src/NodeTypes.ts` | 新增 | +20 / -0 | 新增三种节点的统一显示/分类映射；不再将链式或仅监控映射为普通转发节点。 |
| F154 | `frontend/src/ProbePreferences.tsx` | 修改 | +4 / -4 | 排序名称改为节点名称，删除 userView 类型、默认值和本地存储读取。 |
| F155 | `frontend/src/RuleEditor.tsx` | 修改 | +1 / -1 | 移除商业配额/到期限制，出口选择不再包含链式类型，保留转发与技术策略参数。 |
| F156 | `frontend/src/Rules.tsx` | 修改 | +23 / -40 | 删除计费停用状态、文件夹控件/Hook/参数和移动操作；保留当前 UID 的规则、批量、诊断和原始流量。 |
| F157 | `frontend/src/UserPages.tsx` | 修改 | +21 / -390 | 删除概览/注册的商业内容；个人资料只保留改密，移除账号信息、2FA、通知及相关请求。 |
| F158 | `frontend/src/api.ts` | 修改 | +2 / -3 | 删除商业 DTO/接口属性与任意列更新旁路，规则/用户统计改用原始流量和直接技术策略。 |
| F159 | `frontend/src/i18n_en.ts` | 修改 | +38 / -149 | 同步非商业界面、节点命名、统一手册和改密提示，删除链式/仅监控及视角切换翻译。 |
| F160 | `frontend/src/routes.tsx` | 修改 | +7 / -33 | 移除 R01–R13 与代管子路由；保留五个业务页，节点管理仅管理员可见，个人资料为头像辅助页。 |
| F161 | `frontend/src/ruleConfig.ts` | 修改 | +0 / -1 | 删除 quota_blocked 对应的额度受限显示，状态只依据暂停和下发结果。 |
| F162 | `frontend/src/styles.css` | 修改 | +9 / -10 | 增加头像菜单样式并同步统一导航；清理已移除组件及文件夹选择器样式，保留四套主题。 |
| F163 | `frontend/tests/RESULTS.md` | 修改 | +2 / -0 | 同步历史验收说明和原生运行路径，旧业务结果不代表最终去商业化验收。 |
| F164 | `frontend/tests/acceptance_edits_live.py` | 修改 | +4 / -4 | 更新运行路径，并将仅监控夹具替换为普通入口；保留的旧版场景不构成最终全量通过结论。 |
| F165 | `frontend/tests/admin_live.py` | 修改 | +1 / -1 | 更新原生运行引用，替换仅监控节点创建夹具为入口类型。 |
| F166 | `frontend/tests/audit_fixes_live.py` | 修改 | +2 / -16 | 删除链式表单/派生结果验证，按新入口/出口分类选择节点，并同步运行位置。 |
| F167 | `frontend/tests/coverage_fixture.py` | 修改 | +0 / -13 | 删除 chain_rows 派生表查询与 HTTP fixture 入口，更新测试运行路径。 |
| F168 | `frontend/tests/coverage_live.py` | 修改 | +2 / -4238 | 更新覆盖编排与原生测试路径；旧版商业/链式案例的保留不代表现行回归已全部通过。 |
| F169 | `frontend/tests/installer_namespace.sh` | 修改 | +1 / -1 | 隔离安装器测试路径改为组件目录，保留既有公钥/签名、持久状态和失败恢复验证内容。 |
| F170 | `frontend/tests/legacy_suite.py` | 修改 | +2 / -176 | 调整旧版编排与原生运行路径，当前保留范围不按旧页面/Station 数量判定。 |
| F171 | `frontend/tests/manual_parity_e2e.mjs` | 修改 | +2 / -973 | 更新非商业页面/手册覆盖映射及原生运行路径，作为可执行回归入口保留。 |
| F172 | `frontend/tests/noncommercial_static.mjs` | 新增 | +20 / -0 | 新增退役/保留路由、生产 bundle、手册与旧根面板资源的静态反向检查。 |
| F173 | `frontend/tests/regression.mjs` | 修改 | +35 / -443 | 调整保留/退役页面、非商业初始化和原生测试路径；浏览器结果需另行实际执行。 |
| F174 | `frontend/tests/run-linux.sh` | 修改 | +4 / -0 | 当前 Linux 前端入口改用非商业初始化/原生部署，不执行完整旧商业流程。 |

#### 12.2.7 计划、报告、架构与历史文档（17 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F175 | `docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md` | 新增 | +412 / -0 | 新增去商业化范围、分阶段动作、数据/权限/计量设计及验收门禁；本次文档整理进一步记录最终范围与全部文件变化。 |
| F176 | `docs/COMMERCIAL_FEATURE_REMOVAL_REPORT.md` | 新增 | +103 / -0 | 新增初期修改、Go/SQLite/前端验证、失败项修复与后续部署边界记录。 |
| F177 | `docs/DIRECTORY_STRUCTURE.md` | 修改 | +29 / -207 | 重写目录说明为非商业、原生交付结构，移除 Docker/商业模块目录说明。 |
| F178 | `docs/FORWARDING_ARCHITECTURE_AND_CODE_LOGIC.md` | 修改 | +3 / -3 | 更新原生运行路径与当前转发/计划编译架构，删除链式的当前支持说明，历史验证记录保持版本边界。 |
| F179 | `docs/FORWARDING_OBSERVABILITY.md` | 修改 | +2 / -2 | 更新观察工具/数据路径，删除当前预算描述中的链式中继。 |
| F180 | `docs/FORWARDING_REVIEW_EXECUTION_LOG.md` | 修改 | +2 / -0 | 历史执行记录中的运行路径/生命周期命令同步为原生部署，既有计量/性能数据保留为历史。 |
| F181 | `docs/LEGACY_FRONTEND_ACCEPTANCE.md` | 修改 | +2 / -0 | 仅增加历史版本证据提示与去商业化报告链接，原页面/Station 数量和旧结果不代表当前版本通过。 |
| F182 | `docs/LEGACY_FRONTEND_TEST_COVERAGE.md` | 修改 | +2 / -0 | 仅增加历史版本证据提示与去商业化报告链接，原页面/Station 数量和旧结果不代表当前版本通过。 |
| F183 | `docs/LINUX_UI_TEST_COVERAGE_2026-11-11.md` | 修改 | +2 / -0 | 仅增加历史版本证据提示与去商业化报告链接，原页面/Station 数量和旧结果不代表当前版本通过。 |
| F184 | `docs/LOCAL_HTTPS_DEPLOYMENT.md` | 新增 | +53 / -0 | 新增本机清空重装、18888 HTTPS、主控单独替换和最新前端部署的路径/哈希/验证记录。 |
| F185 | `docs/NODE_TYPE_REMOVAL.md` | 新增 | +17 / -0 | 新增三种转发节点及链式/仅监控退役说明，区分新库与历史类型处理。 |
| F186 | `docs/PROJECT_HANDOVER.md` | 修改 | +20 / -21 | 同步非商业功能、统一导航/手册和原生部署交接信息，移除当前商业交付说明。 |
| F187 | `docs/RUNTIME_PATH_LAYOUT.md` | 新增 | +28 / -0 | 新增 /opt/hyperrelay 主控/节点分目录约定、系统注册链接、旧目录兼容及本机切换记录。 |
| F188 | `docs/SECURITY_HARDENING_REVIEW_2026-11-13.md` | 修改 | +2 / -0 | 仅增加历史测试环境/容器退役提示及本机部署记录引用；原始拓扑、运行路径与验收证据未改写。 |
| F189 | `docs/SECURITY_P0_VERIFICATION_2026-11-13.md` | 修改 | +2 / -0 | 仅增加历史测试环境/容器退役提示及本机部署记录引用；原始拓扑、运行路径与验收证据未改写。 |
| F190 | `docs/TEST_ENVIRONMENT_INFRASTRUCTURE.md` | 修改 | +2 / -0 | 仅增加历史测试环境/容器退役提示及本机部署记录引用；原始拓扑、运行路径与验收证据未改写。 |
| F191 | `docs/noncommercial-scope.json` | 新增 | +12 / -0 | 新增可机读的退役页面/API/表与保留路由清单，供负向检查使用。 |

#### 12.2.8 使用手册源文件、生成站点与截图（123 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F192 | `docs/manual/README.md` | 修改 | +11 / -54 | 合并中文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |
| F193 | `docs/manual/admin/01-dashboard-users-groups.md` | 删除 | +0 / -96 | 删除原管理概览/用户管理章节的源 Markdown。 |
| F194 | `docs/manual/admin/02-device-groups-and-json.md` | 修改 | +5 / -93 | 更新中文三种转发节点与后端技术 ACL说明；删除商业或已退役功能内容。 |
| F195 | `docs/manual/admin/03-node-deployment-and-ops.md` | 修改 | +10 / -95 | 更新中文原生节点、公钥/签名自动验证与持久状态维护说明；删除商业或已退役功能内容。 |
| F196 | `docs/manual/admin/04-commerce-plans-redeem.md` | 删除 | +0 / -79 | 删除商城/订单/返佣/兑换章节的源 Markdown。 |
| F197 | `docs/manual/admin/04-deployment-config.md` | 新增 | +34 / -0 | 新增中文operations 配置、秘密、本地维护和升级说明；删除商业或已退役功能内容。 |
| F198 | `docs/manual/admin/05-settings-push-and-linkage.md` | 删除 | +0 / -141 | 删除原系统/推送设置章节的源 Markdown。 |
| F199 | `docs/manual/admin/README.md` | 修改 | +2 / -35 | 合并中文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |
| F200 | `docs/manual/assets/screenshots/admin-afflog.png` | 删除 | 二进制 | 删除返佣记录的过时截图源文件；新截图/浏览器由用户检查。 |
| F201 | `docs/manual/assets/screenshots/admin-dashboard.png` | 删除 | 二进制 | 删除运营大盘的过时截图源文件；新截图/浏览器由用户检查。 |
| F202 | `docs/manual/assets/screenshots/admin-device-edit-outbound.png` | 删除 | 二进制 | 删除旧出口编辑的过时截图源文件；新截图/浏览器由用户检查。 |
| F203 | `docs/manual/assets/screenshots/admin-device-groups.png` | 删除 | 二进制 | 删除旧设备组管理的过时截图源文件；新截图/浏览器由用户检查。 |
| F204 | `docs/manual/assets/screenshots/admin-nodes-probe.png` | 删除 | 二进制 | 删除旧管理员探针的过时截图源文件；新截图/浏览器由用户检查。 |
| F205 | `docs/manual/assets/screenshots/admin-orders.png` | 删除 | 二进制 | 删除订单管理的过时截图源文件；新截图/浏览器由用户检查。 |
| F206 | `docs/manual/assets/screenshots/admin-plan-edit-gb.png` | 删除 | 二进制 | 删除套餐编辑的过时截图源文件；新截图/浏览器由用户检查。 |
| F207 | `docs/manual/assets/screenshots/admin-plans.png` | 删除 | 二进制 | 删除套餐列表的过时截图源文件；新截图/浏览器由用户检查。 |
| F208 | `docs/manual/assets/screenshots/admin-push-settings.png` | 删除 | 二进制 | 删除推送设置的过时截图源文件；新截图/浏览器由用户检查。 |
| F209 | `docs/manual/assets/screenshots/admin-redeem.png` | 删除 | 二进制 | 删除兑换码的过时截图源文件；新截图/浏览器由用户检查。 |
| F210 | `docs/manual/assets/screenshots/admin-settings.png` | 删除 | 二进制 | 删除系统设置的过时截图源文件；新截图/浏览器由用户检查。 |
| F211 | `docs/manual/assets/screenshots/admin-user-edit-gb.png` | 删除 | 二进制 | 删除用户权益编辑的过时截图源文件；新截图/浏览器由用户检查。 |
| F212 | `docs/manual/assets/screenshots/admin-user-groups.png` | 删除 | 二进制 | 删除用户组的过时截图源文件；新截图/浏览器由用户检查。 |
| F213 | `docs/manual/assets/screenshots/admin-users.png` | 删除 | 二进制 | 删除Web 用户管理的过时截图源文件；新截图/浏览器由用户检查。 |
| F214 | `docs/manual/assets/screenshots/auth-login.png` | 删除 | 二进制 | 删除旧登录的过时截图源文件；新截图/浏览器由用户检查。 |
| F215 | `docs/manual/assets/screenshots/auth-register.png` | 删除 | 二进制 | 删除旧注册的过时截图源文件；新截图/浏览器由用户检查。 |
| F216 | `docs/manual/assets/screenshots/ui-style-emerald.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图源文件；新截图/浏览器由用户检查。 |
| F217 | `docs/manual/assets/screenshots/ui-style-infra.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图源文件；新截图/浏览器由用户检查。 |
| F218 | `docs/manual/assets/screenshots/ui-style-obsidian.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图源文件；新截图/浏览器由用户检查。 |
| F219 | `docs/manual/assets/screenshots/ui-style-swiss.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图源文件；新截图/浏览器由用户检查。 |
| F220 | `docs/manual/assets/screenshots/user-affiliate.png` | 删除 | 二进制 | 删除邀请返佣的过时截图源文件；新截图/浏览器由用户检查。 |
| F221 | `docs/manual/assets/screenshots/user-dashboard.png` | 删除 | 二进制 | 删除旧概览的过时截图源文件；新截图/浏览器由用户检查。 |
| F222 | `docs/manual/assets/screenshots/user-deploy-dialog.png` | 删除 | 二进制 | 删除旧部署弹窗的过时截图源文件；新截图/浏览器由用户检查。 |
| F223 | `docs/manual/assets/screenshots/user-looking-glass.png` | 删除 | 二进制 | 删除网络拨测的过时截图源文件；新截图/浏览器由用户检查。 |
| F224 | `docs/manual/assets/screenshots/user-nodes-probe.png` | 删除 | 二进制 | 删除旧用户探针的过时截图源文件；新截图/浏览器由用户检查。 |
| F225 | `docs/manual/assets/screenshots/user-orders.png` | 删除 | 二进制 | 删除我的订单的过时截图源文件；新截图/浏览器由用户检查。 |
| F226 | `docs/manual/assets/screenshots/user-profile.png` | 删除 | 二进制 | 删除旧个人资料的过时截图源文件；新截图/浏览器由用户检查。 |
| F227 | `docs/manual/assets/screenshots/user-rule-diagnose.png` | 删除 | 二进制 | 删除旧规则诊断的过时截图源文件；新截图/浏览器由用户检查。 |
| F228 | `docs/manual/assets/screenshots/user-rule-editor.png` | 删除 | 二进制 | 删除旧规则编辑的过时截图源文件；新截图/浏览器由用户检查。 |
| F229 | `docs/manual/assets/screenshots/user-rules-list.png` | 删除 | 二进制 | 删除旧规则列表的过时截图源文件；新截图/浏览器由用户检查。 |
| F230 | `docs/manual/assets/screenshots/user-shop.png` | 删除 | 二进制 | 删除商城的过时截图源文件；新截图/浏览器由用户检查。 |
| F231 | `docs/manual/assets/screenshots/user-single-tunnel.png` | 删除 | 二进制 | 删除旧单端隧道的过时截图源文件；新截图/浏览器由用户检查。 |
| F232 | `docs/manual/build_site.mjs` | 修改 | +132 / -286 | 站点根目录改为脚本相对位置，重写中英 DOC_PAGES、统一手册导航和搜索，移除双手册按钮/分区。 |
| F233 | `docs/manual/en/README.md` | 修改 | +11 / -54 | 合并英文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |
| F234 | `docs/manual/en/admin/01-dashboard-users-groups.md` | 删除 | +0 / -97 | 删除原管理概览/用户管理章节的源 Markdown。 |
| F235 | `docs/manual/en/admin/02-device-groups-and-json.md` | 修改 | +4 / -94 | 更新英文三种转发节点与后端技术 ACL说明；删除商业或已退役功能内容。 |
| F236 | `docs/manual/en/admin/03-node-deployment-and-ops.md` | 修改 | +10 / -95 | 更新英文原生节点、公钥/签名自动验证与持久状态维护说明；删除商业或已退役功能内容。 |
| F237 | `docs/manual/en/admin/04-commerce-plans-redeem.md` | 删除 | +0 / -79 | 删除商城/订单/返佣/兑换章节的源 Markdown。 |
| F238 | `docs/manual/en/admin/04-deployment-config.md` | 新增 | +34 / -0 | 新增英文operations 配置、秘密、本地维护和升级说明；删除商业或已退役功能内容。 |
| F239 | `docs/manual/en/admin/05-settings-push-and-linkage.md` | 删除 | +0 / -141 | 删除原系统/推送设置章节的源 Markdown。 |
| F240 | `docs/manual/en/admin/README.md` | 修改 | +2 / -35 | 合并英文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |
| F241 | `docs/manual/en/user/01-account-and-overview.md` | 修改 | +4 / -118 | 更新英文账号、概览与只保留改密的个人资料说明；删除商业或已退役功能内容。 |
| F242 | `docs/manual/en/user/02-forward-rules.md` | 修改 | +5 / -85 | 更新英文非商业规则、原始计量和诊断说明；删除商业或已退役功能内容。 |
| F243 | `docs/manual/en/user/03-single-tunnel-and-tools.md` | 修改 | +4 / -78 | 更新英文自有单端隧道与节点探针说明；删除商业或已退役功能内容。 |
| F244 | `docs/manual/en/user/04-shop-orders-affiliate.md` | 删除 | +0 / -80 | 删除商城/订单/返佣/兑换章节的源 Markdown。 |
| F245 | `docs/manual/en/user/README.md` | 修改 | +2 / -32 | 合并英文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |
| F246 | `docs/manual/site/admin/01-dashboard-users-groups.html` | 删除 | +0 / -148 | 删除原管理概览/用户管理章节的生成 HTML。 |
| F247 | `docs/manual/site/admin/02-device-groups-and-json.html` | 修改 | +16 / -54 | 更新中文三种转发节点与后端技术 ACL静态页面及统一手册导航。 |
| F248 | `docs/manual/site/admin/03-node-deployment-and-ops.html` | 修改 | +21 / -57 | 更新中文原生节点、公钥/签名自动验证与持久状态维护静态页面及统一手册导航。 |
| F249 | `docs/manual/site/admin/04-commerce-plans-redeem.html` | 删除 | +0 / -152 | 删除商城/订单/返佣/兑换章节的生成 HTML。 |
| F250 | `docs/manual/site/admin/04-deployment-config.html` | 新增 | +132 / -0 | 新增中文operations 配置、秘密、本地维护和升级静态页面及统一手册导航。 |
| F251 | `docs/manual/site/admin/05-settings-push-and-linkage.html` | 删除 | +0 / -167 | 删除原系统/推送设置章节的生成 HTML。 |
| F252 | `docs/manual/site/admin/index.html` | 修改 | +1 / -136 | 旧用户/管理员索引作为兼容地址跳转统一手册。 |
| F253 | `docs/manual/site/assets/app.js` | 修改 | +2 / -17 | 移除用户/管理员手册分区状态与过滤操作，保留统一导航、搜索、语言和主题切换。 |
| F254 | `docs/manual/site/assets/screenshots/admin-afflog.png` | 删除 | 二进制 | 删除返佣记录的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F255 | `docs/manual/site/assets/screenshots/admin-dashboard.png` | 删除 | 二进制 | 删除运营大盘的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F256 | `docs/manual/site/assets/screenshots/admin-device-edit-outbound.png` | 删除 | 二进制 | 删除旧出口编辑的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F257 | `docs/manual/site/assets/screenshots/admin-device-groups.png` | 删除 | 二进制 | 删除旧设备组管理的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F258 | `docs/manual/site/assets/screenshots/admin-nodes-probe.png` | 删除 | 二进制 | 删除旧管理员探针的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F259 | `docs/manual/site/assets/screenshots/admin-orders.png` | 删除 | 二进制 | 删除订单管理的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F260 | `docs/manual/site/assets/screenshots/admin-plan-edit-gb.png` | 删除 | 二进制 | 删除套餐编辑的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F261 | `docs/manual/site/assets/screenshots/admin-plans.png` | 删除 | 二进制 | 删除套餐列表的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F262 | `docs/manual/site/assets/screenshots/admin-push-settings.png` | 删除 | 二进制 | 删除推送设置的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F263 | `docs/manual/site/assets/screenshots/admin-redeem.png` | 删除 | 二进制 | 删除兑换码的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F264 | `docs/manual/site/assets/screenshots/admin-settings.png` | 删除 | 二进制 | 删除系统设置的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F265 | `docs/manual/site/assets/screenshots/admin-user-edit-gb.png` | 删除 | 二进制 | 删除用户权益编辑的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F266 | `docs/manual/site/assets/screenshots/admin-user-groups.png` | 删除 | 二进制 | 删除用户组的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F267 | `docs/manual/site/assets/screenshots/admin-users.png` | 删除 | 二进制 | 删除Web 用户管理的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F268 | `docs/manual/site/assets/screenshots/auth-login.png` | 删除 | 二进制 | 删除旧登录的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F269 | `docs/manual/site/assets/screenshots/auth-register.png` | 删除 | 二进制 | 删除旧注册的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F270 | `docs/manual/site/assets/screenshots/ui-style-emerald.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F271 | `docs/manual/site/assets/screenshots/ui-style-infra.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F272 | `docs/manual/site/assets/screenshots/ui-style-obsidian.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F273 | `docs/manual/site/assets/screenshots/ui-style-swiss.png` | 删除 | 二进制 | 删除四套主题的旧版界面的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F274 | `docs/manual/site/assets/screenshots/user-affiliate.png` | 删除 | 二进制 | 删除邀请返佣的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F275 | `docs/manual/site/assets/screenshots/user-dashboard.png` | 删除 | 二进制 | 删除旧概览的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F276 | `docs/manual/site/assets/screenshots/user-deploy-dialog.png` | 删除 | 二进制 | 删除旧部署弹窗的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F277 | `docs/manual/site/assets/screenshots/user-looking-glass.png` | 删除 | 二进制 | 删除网络拨测的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F278 | `docs/manual/site/assets/screenshots/user-nodes-probe.png` | 删除 | 二进制 | 删除旧用户探针的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F279 | `docs/manual/site/assets/screenshots/user-orders.png` | 删除 | 二进制 | 删除我的订单的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F280 | `docs/manual/site/assets/screenshots/user-profile.png` | 删除 | 二进制 | 删除旧个人资料的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F281 | `docs/manual/site/assets/screenshots/user-rule-diagnose.png` | 删除 | 二进制 | 删除旧规则诊断的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F282 | `docs/manual/site/assets/screenshots/user-rule-editor.png` | 删除 | 二进制 | 删除旧规则编辑的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F283 | `docs/manual/site/assets/screenshots/user-rules-list.png` | 删除 | 二进制 | 删除旧规则列表的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F284 | `docs/manual/site/assets/screenshots/user-shop.png` | 删除 | 二进制 | 删除商城的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F285 | `docs/manual/site/assets/screenshots/user-single-tunnel.png` | 删除 | 二进制 | 删除旧单端隧道的过时截图静态站点副本；新截图/浏览器由用户检查。 |
| F286 | `docs/manual/site/assets/search-data-en.js` | 修改 | +1 / -1 | 重新生成英文非商业手册搜索数据，去掉已删除章节并使用统一分组。 |
| F287 | `docs/manual/site/assets/search-data.js` | 修改 | +1 / -1 | 重新生成中文非商业手册搜索数据，去掉已删除章节并使用统一分组。 |
| F288 | `docs/manual/site/assets/search-index-en.json` | 修改 | +29 / -64 | 重新生成英文非商业手册搜索数据，去掉已删除章节并使用统一分组。 |
| F289 | `docs/manual/site/assets/search-index.json` | 修改 | +29 / -64 | 重新生成中文非商业手册搜索数据，去掉已删除章节并使用统一分组。 |
| F290 | `docs/manual/site/assets/style.css` | 修改 | +0 / -24 | 移除双手册标签/分区隐藏样式，统一使用手册布局。 |
| F291 | `docs/manual/site/en/admin/01-dashboard-users-groups.html` | 删除 | +0 / -148 | 删除原管理概览/用户管理章节的生成 HTML。 |
| F292 | `docs/manual/site/en/admin/02-device-groups-and-json.html` | 修改 | +15 / -54 | 更新英文三种转发节点与后端技术 ACL静态页面及统一手册导航。 |
| F293 | `docs/manual/site/en/admin/03-node-deployment-and-ops.html` | 修改 | +21 / -57 | 更新英文原生节点、公钥/签名自动验证与持久状态维护静态页面及统一手册导航。 |
| F294 | `docs/manual/site/en/admin/04-commerce-plans-redeem.html` | 删除 | +0 / -152 | 删除商城/订单/返佣/兑换章节的生成 HTML。 |
| F295 | `docs/manual/site/en/admin/04-deployment-config.html` | 新增 | +132 / -0 | 新增英文operations 配置、秘密、本地维护和升级静态页面及统一手册导航。 |
| F296 | `docs/manual/site/en/admin/05-settings-push-and-linkage.html` | 删除 | +0 / -167 | 删除原系统/推送设置章节的生成 HTML。 |
| F297 | `docs/manual/site/en/admin/index.html` | 修改 | +1 / -136 | 旧用户/管理员索引作为兼容地址跳转统一手册。 |
| F298 | `docs/manual/site/en/index.html` | 修改 | +16 / -52 | 生成英文统一使用手册入口及无商业章节的导航。 |
| F299 | `docs/manual/site/en/user/01-account-and-overview.html` | 修改 | +15 / -59 | 更新英文账号、概览与只保留改密的个人资料静态页面及统一手册导航。 |
| F300 | `docs/manual/site/en/user/02-forward-rules.html` | 修改 | +16 / -52 | 更新英文非商业规则、原始计量和诊断静态页面及统一手册导航。 |
| F301 | `docs/manual/site/en/user/03-single-tunnel-and-tools.html` | 修改 | +15 / -48 | 更新英文自有单端隧道与节点探针静态页面及统一手册导航。 |
| F302 | `docs/manual/site/en/user/04-shop-orders-affiliate.html` | 删除 | +0 / -153 | 删除商城/订单/返佣/兑换章节的生成 HTML。 |
| F303 | `docs/manual/site/en/user/index.html` | 修改 | +1 / -136 | 旧用户/管理员索引作为兼容地址跳转统一手册。 |
| F304 | `docs/manual/site/index.html` | 修改 | +16 / -52 | 生成中文统一使用手册入口及无商业章节的导航。 |
| F305 | `docs/manual/site/user/01-account-and-overview.html` | 修改 | +16 / -61 | 更新中文账号、概览与只保留改密的个人资料静态页面及统一手册导航。 |
| F306 | `docs/manual/site/user/02-forward-rules.html` | 修改 | +16 / -56 | 更新中文非商业规则、原始计量和诊断静态页面及统一手册导航。 |
| F307 | `docs/manual/site/user/03-single-tunnel-and-tools.html` | 修改 | +15 / -48 | 更新中文自有单端隧道与节点探针静态页面及统一手册导航。 |
| F308 | `docs/manual/site/user/04-shop-orders-affiliate.html` | 删除 | +0 / -153 | 删除商城/订单/返佣/兑换章节的生成 HTML。 |
| F309 | `docs/manual/site/user/index.html` | 修改 | +1 / -136 | 旧用户/管理员索引作为兼容地址跳转统一手册。 |
| F310 | `docs/manual/user/01-account-and-overview.md` | 修改 | +5 / -121 | 更新中文账号、概览与只保留改密的个人资料说明；删除商业或已退役功能内容。 |
| F311 | `docs/manual/user/02-forward-rules.md` | 修改 | +5 / -101 | 更新中文非商业规则、原始计量和诊断说明；删除商业或已退役功能内容。 |
| F312 | `docs/manual/user/03-single-tunnel-and-tools.md` | 修改 | +4 / -78 | 更新中文自有单端隧道与节点探针说明；删除商业或已退役功能内容。 |
| F313 | `docs/manual/user/04-shop-orders-affiliate.md` | 删除 | +0 / -80 | 删除商城/订单/返佣/兑换章节的源 Markdown。 |
| F314 | `docs/manual/user/README.md` | 修改 | +2 / -32 | 合并中文手册目录/介绍，更新头像菜单及去商业化后的操作入口。 |

#### 12.2.9 Web 根资源与节点下载入口（5 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F315 | `public/assets/index-DVfozmhv.css` | 删除 | +0 / -1 | 删除完整旧商业面板 CSS bundle。 |
| F316 | `public/assets/index-DkqF5UhK.js` | 删除 | +0 / -452 | 删除完整旧商业面板 JavaScript bundle。 |
| F317 | `public/download/hyperrelay-install.sh` | 修改 | +363 / -221 | 原生节点安装到独立组件目录；自动获取公钥/签名，验证 ELF/架构，保留配置与 journal，失败可恢复。 |
| F318 | `public/download/nyanpass-install.sh` | 修改 | +369 / -171 | 兼容旧文件名，内容同步为同一新版原生节点安装器。 |
| F319 | `public/index.html` | 修改 | +1 / -6 | 根入口改为 /console/，避免进入旧商业面板。 |

#### 12.2.10 发布构建、离线包与容器资源删除（23 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F320 | `release/docker/Dockerfile` | 删除 | +0 / -25 | 删除容器镜像、编排或容器配置文件，交付改为原生二进制。 |
| F321 | `release/docker/Dockerfile.dockerignore` | 删除 | +0 / -18 | 删除容器镜像、编排或容器配置文件，交付改为原生二进制。 |
| F322 | `release/docker/config.example.yml` | 删除 | +0 / -7 | 删除容器镜像、编排或容器配置文件，交付改为原生二进制。 |
| F323 | `release/docker/docker-compose.yml` | 删除 | +0 / -17 | 删除容器镜像、编排或容器配置文件，交付改为原生二进制。 |
| F324 | `release/docker/public/assets/index-DVfozmhv.css` | 删除 | +0 / -1 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F325 | `release/docker/public/assets/index-DkqF5UhK.js` | 删除 | +0 / -400 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F326 | `release/docker/public/assets/tz2-Bq8IiKgL.js` | 删除 | +0 / -5 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F327 | `release/docker/public/assets/tz2-noV01nkQ.css` | 删除 | +0 / -1 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F328 | `release/docker/public/assets/vendor/mdui-1.0.2/dist/icons/material-icons/MaterialIcons-Regular.woff` | 删除 | 二进制 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F329 | `release/docker/public/assets/vendor/mdui-1.0.2/dist/icons/material-icons/MaterialIcons-Regular.woff2` | 删除 | 二进制 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F330 | `release/docker/public/download/hyperrelay-install.sh` | 删除 | +0 / -185 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F331 | `release/docker/public/download/hyperrelay_config.json` | 删除 | +0 / -9 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F332 | `release/docker/public/download/hyperrelay_update.json` | 删除 | +0 / -6 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F333 | `release/docker/public/download/nyanpass-install.sh` | 删除 | +0 / -185 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F334 | `release/docker/public/download/nyanpass_config.json` | 删除 | +0 / -9 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F335 | `release/docker/public/download/nyanpass_update.json` | 删除 | +0 / -6 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F336 | `release/docker/public/index.html` | 删除 | +0 / -6 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F337 | `release/docker/public/terminal.html` | 删除 | +0 / -1273 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F338 | `release/docker/public/tz.html` | 删除 | +0 / -712 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F339 | `release/docker/public/tz2.html` | 删除 | +0 / -4 | 删除容器交付中的静态页面、资源或安装/元数据副本，不再维护镜像资源来源。 |
| F340 | `release/scripts/build_node.js` | 修改 | +11 / -25 | 构建 Linux amd64/arm64 节点并保留 amd64 别名及 Windows 构建；使用 CGO=0/trimpath。 |
| F341 | `release/scripts/deploy_remote_master.js` | 修改 | +2 / -27 | 远程部署从容器切换到 systemd/原生二进制，并使用统一主控目录。 |
| F342 | `release/scripts/package_offline.js` | 修改 | +51 / -97 | 从双架构节点生成签名离线包，在线/离线共用安装实现，发布公钥和校验摘要。 |

#### 12.2.11 原生安装、部署与维护脚本（8 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F343 | `scripts/check_vm_state.js` | 修改 | +2 / -2 | 诊断主控改用 systemd 和统一配置/二进制位置。 |
| F344 | `scripts/deploy_master_live.js` | 修改 | +101 / -48 | 主控原生部署到 master 组件目录，保留配置/数据库和回退文件，替换容器生命周期操作。 |
| F345 | `scripts/deploy_nodes_fixed.js` | 修改 | +24 / -55 | 节点原生部署到 node 组件目录，统一配置/状态/二进制引用。 |
| F346 | `scripts/release/cert.sh` | 修改 | +74 / -105 | 证书、ACME、代理配置和续签 unit 归入 master；支持原生公网 HTTPS，系统只保留注册链接。 |
| F347 | `scripts/release/docker-entrypoint.sh` | 删除 | +0 / -104 | 删除容器专用启动/健康检查入口。 |
| F348 | `scripts/release/hyperrelay.sh` | 修改 | +46 / -36 | 主控 CLI 使用组件目录并维护原生 systemd、备份、状态与证书；移除 Docker 操作。 |
| F349 | `scripts/release/offline.sh` | 修改 | +5 / -140 | 离线节点安装复用当前在线实现，统一路径和签名流程，移除容器入口。 |
| F350 | `scripts/remote.js` | 修改 | +1 / -1 | 默认远程诊断命令由 docker ps 改为 systemctl 检查主控/节点状态及 ss 监听检查。 |

#### 12.2.12 实机验证、故障注入与回归脚本（151 文件）

| 编号 | 文件路径 | 状态 | 文本 + / - | 具体变化 |
| --- | --- | --- | ---: | --- |
| F351 | `scripts/tests/forwarding_review/audit_l08_multicore.js` | 修改 | +5 / -5 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F352 | `scripts/tests/forwarding_review/audit_review.js` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F353 | `scripts/tests/forwarding_review/b02_db_fault.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F354 | `scripts/tests/forwarding_review/b03_db_lock.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/B03`。 |
| F355 | `scripts/tests/forwarding_review/build_l08_diagnostic.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08/profiles`。 |
| F356 | `scripts/tests/forwarding_review/build_p03_stage_trace.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P03-stage-`。 |
| F357 | `scripts/tests/forwarding_review/calibrate_p02_netem_tcp.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F358 | `scripts/tests/forwarding_review/collect_l08_traces.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08/profiles`、`/opt/hyperrelay/review-tests/L08/profiles/`。 |
| F359 | `scripts/tests/forwarding_review/complete_m02_init.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/M02-init/node`、`/opt/hyperrelay/review-backups/M02/node`。 |
| F360 | `scripts/tests/forwarding_review/configure_l08_perf.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/L08-perf`、`/opt/hyperrelay/review-backups/L08-perf/benchmark-env-before.json`。 |
| F361 | `scripts/tests/forwarding_review/configure_m03_tcp.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/M03`、`/opt/hyperrelay/review-backups/M03/benchmark-env-before.json`。 |
| F362 | `scripts/tests/forwarding_review/configure_o01_lab.js` | 修改 | +6 / -6 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/config/config.yml`、`/opt/hyperrelay/review-backups/O01`、`/opt/hyperrelay/review-backups/O01/config.next`。 |
| F363 | `scripts/tests/forwarding_review/configure_p01.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P01`、`/opt/hyperrelay/review-backups/P01/benchmark-env-before.json`。 |
| F364 | `scripts/tests/forwarding_review/configure_p05.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P05`、`/opt/hyperrelay/review-backups/P05/benchmark-env-before.json`。 |
| F365 | `scripts/tests/forwarding_review/configure_s02_lab.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/S02`。 |
| F366 | `scripts/tests/forwarding_review/deploy.js` | 修改 | +14 / -14 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/master/tmp/master_review_next`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F367 | `scripts/tests/forwarding_review/inspect_l08_traces.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08/profiles`。 |
| F368 | `scripts/tests/forwarding_review/l08_fixture.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08`。 |
| F369 | `scripts/tests/forwarding_review/l08_pair_switch.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/L08`。 |
| F370 | `scripts/tests/forwarding_review/l08_safety.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/L08`。 |
| F371 | `scripts/tests/forwarding_review/migrate_p01_nic.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P01-vmxnet3/`。 |
| F372 | `scripts/tests/forwarding_review/p02_fixture_node.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/P02`。 |
| F373 | `scripts/tests/forwarding_review/p03_stage_session.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`。 |
| F374 | `scripts/tests/forwarding_review/p07_fixture.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P07`。 |
| F375 | `scripts/tests/forwarding_review/p07_ledger.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F376 | `scripts/tests/forwarding_review/p07_safety.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/P07`。 |
| F377 | `scripts/tests/forwarding_review/perf_sampler.py` | 修改 | +1 / -1 | 将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F378 | `scripts/tests/forwarding_review/prepare_l08_harness.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08/profiles`。 |
| F379 | `scripts/tests/forwarding_review/recover_m03_sleep.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/M03/`。 |
| F380 | `scripts/tests/forwarding_review/release_l08.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/L08-release`。 |
| F381 | `scripts/tests/forwarding_review/release_memory_stage.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/`。 |
| F382 | `scripts/tests/forwarding_review/release_p03_lowat.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/P03-lowat`。 |
| F383 | `scripts/tests/forwarding_review/render_p03_lowat_report.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P03-lowat/node`、`/opt/hyperrelay/review-tests/P03-stage-`。 |
| F384 | `scripts/tests/forwarding_review/render_p03_window_fix.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P03/node`。 |
| F385 | `scripts/tests/forwarding_review/report_l08_progress.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/L08-release/node`。 |
| F386 | `scripts/tests/forwarding_review/run_go_tests.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`。 |
| F387 | `scripts/tests/forwarding_review/run_l08_multicore_batch.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08`。 |
| F388 | `scripts/tests/forwarding_review/run_l08_multicore_comparison.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/L08/paired-`。 |
| F389 | `scripts/tests/forwarding_review/run_l08_paired_comparison.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/L08/paired-`。 |
| F390 | `scripts/tests/forwarding_review/run_l08_paired_perf.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08`、`/opt/hyperrelay/review-tests/L08/`、`/opt/hyperrelay/review-tests/L08/perf_sampler.py`。 |
| F391 | `scripts/tests/forwarding_review/run_l08_perf.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/L08`、`/opt/hyperrelay/review-tests/L08/`、`/opt/hyperrelay/review-tests/L08/perf_sampler.py`。 |
| F392 | `scripts/tests/forwarding_review/run_m01.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/M01/`。 |
| F393 | `scripts/tests/forwarding_review/run_m03_memory.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/M03/`。 |
| F394 | `scripts/tests/forwarding_review/run_m03_tcp.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/M03`、`/opt/hyperrelay/review-tests/M03/`、`/opt/hyperrelay/review-tests/M03/perf_sampler.py`。 |
| F395 | `scripts/tests/forwarding_review/run_p01.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P01`、`/opt/hyperrelay/review-tests/P01/`、`/opt/hyperrelay/review-tests/P01/perf_sampler.py`。 |
| F396 | `scripts/tests/forwarding_review/run_p05.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P05`、`/opt/hyperrelay/review-tests/P05/`、`/opt/hyperrelay/review-tests/P05/perf_sampler.py`。 |
| F397 | `scripts/tests/forwarding_review/run_p06.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P06/`。 |
| F398 | `scripts/tests/forwarding_review/s02_target_fixture.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/S02/target-events.jsonl`。 |
| F399 | `scripts/tests/forwarding_review/settle_traffic.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`。 |
| F400 | `scripts/tests/forwarding_review/summarize_p02_packet_age.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/P02`。 |
| F401 | `scripts/tests/forwarding_review/validate_m03_fairness.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F402 | `scripts/tests/forwarding_review/verify_b01.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/billing_fixture.py`。 |
| F403 | `scripts/tests/forwarding_review/verify_b01_failover.js` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/control_drop.py`、`/opt/hyperrelay/review-tests/udp_route_echo.py`。 |
| F404 | `scripts/tests/forwarding_review/verify_b02.js` | 修改 | +8 / -8 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`、`/opt/hyperrelay/review-tests`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F405 | `scripts/tests/forwarding_review/verify_b03.js` | 修改 | +7 / -7 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/B03`、`/opt/hyperrelay/review-tests/B03/b03_db_lock.py`。 |
| F406 | `scripts/tests/forwarding_review/verify_f01.js` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`、`/opt/hyperrelay/review-tests/policy_client.py`。 |
| F407 | `scripts/tests/forwarding_review/verify_f02.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/F02`。 |
| F408 | `scripts/tests/forwarding_review/verify_f02_before.js` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-backups/F02`、`/opt/hyperrelay/review-backups/F02/outbound-config-before.json`、`/opt/hyperrelay/review-tests/tcp_echo_server.py`。 |
| F409 | `scripts/tests/forwarding_review/verify_f03.js` | 删除 | +0 / -43 | 删除链式最终目标/多跳计量的专用验证脚本，不再作为当前能力门禁。 |
| F410 | `scripts/tests/forwarding_review/verify_l05.js` | 修改 | +6 / -6 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests`、`/opt/hyperrelay/review-tests/rule_lifecycle_client.py`、`/opt/hyperrelay/review-tests/tcp_echo_server.py`。 |
| F411 | `scripts/tests/forwarding_review/verify_l07.js` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/control_drop.py`、`/opt/hyperrelay/review-tests/control_recovery_client.py`、`/opt/hyperrelay/review-tests/udp_route_echo.py`。 |
| F412 | `scripts/tests/forwarding_review/verify_l08_faults.js` | 修改 | +6 / -6 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/node/data/state`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F413 | `scripts/tests/forwarding_review/verify_m01_pidfd_probe.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/M01/pidfd-probe-`。 |
| F414 | `scripts/tests/forwarding_review/verify_m03_fairness.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F415 | `scripts/tests/forwarding_review/verify_m03_limits.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`、`/opt/hyperrelay/review-tests/policy_client.py`。 |
| F416 | `scripts/tests/forwarding_review/verify_master_restart.js` | 修改 | +5 / -5 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/tcp_control_survival_client.py`、`/opt/hyperrelay/review-tests/tcp_echo_server.py`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F417 | `scripts/tests/forwarding_review/verify_o01.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/O01`、`/opt/hyperrelay/review-tests/O01/`。 |
| F418 | `scripts/tests/forwarding_review/verify_o01_cost.js` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/O01/billing_fixture.py`、`/opt/hyperrelay/review-tests/diagnostic_load.py`。 |
| F419 | `scripts/tests/forwarding_review/verify_p01_mixed.js` | 修改 | +7 / -7 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P01`、`/opt/hyperrelay/review-tests/P01/mixed-`、`/opt/hyperrelay/review-tests/P01/p01_mixed_load.py`。 |
| F420 | `scripts/tests/forwarding_review/verify_p01_options.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P01`、`/opt/hyperrelay/review-tests/P01/billing_fixture.py`。 |
| F421 | `scripts/tests/forwarding_review/verify_p02_mtu.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/mtu-`。 |
| F422 | `scripts/tests/forwarding_review/verify_p02_mtu_pilot.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/mtu-pilot-`。 |
| F423 | `scripts/tests/forwarding_review/verify_p02_resources.js` | 修改 | +6 / -6 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02`、`/opt/hyperrelay/review-tests/P02/p02_resource_load.py`、`/opt/hyperrelay/review-tests/P02/perf_sampler.py`。 |
| F424 | `scripts/tests/forwarding_review/verify_p02_soak.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F425 | `scripts/tests/forwarding_review/verify_p02_weak.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F426 | `scripts/tests/forwarding_review/verify_p04_soak.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/P02/`。 |
| F427 | `scripts/tests/forwarding_review/verify_p07_faults.js` | 修改 | +5 / -5 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/node/data/state`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F428 | `scripts/tests/forwarding_review/verify_s01.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F429 | `scripts/tests/forwarding_review/verify_s02.js` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/S02`、`/opt/hyperrelay/review-tests/S02/s02-probe`、`/opt/hyperrelay/review-tests/S02/s02_hold_client.py`。 |
| F430 | `scripts/tests/forwarding_review/verify_s02_control.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/S02`、`/opt/hyperrelay/review-tests/S02/s02-control-probe`。 |
| F431 | `scripts/tests/forwarding_review/verify_udp_payload.js` | 修改 | +8 / -8 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests`、`/opt/hyperrelay/review-tests/`。 |
| F432 | `scripts/tests/full_system_suite/clean_slate_production_lifecycle_regression.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F433 | `scripts/tests/full_system_suite/linux-fixture.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F434 | `scripts/tests/full_system_suite/run-linux.sh` | 修改 | +10 / -124 | 更新非商业 Station 编排及原生构建/部署入口，旧商业 Station 不作为当前默认全量验证。 |
| F435 | `scripts/tests/full_system_suite/station10_admin_users_flow.js` | 修改 | +5 / -5 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F436 | `scripts/tests/full_system_suite/station11_admin_user_groups_flow.js` | 修改 | +8 / -8 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F437 | `scripts/tests/full_system_suite/station12_admin_orders_flow.js` | 修改 | +13 / -13 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F438 | `scripts/tests/full_system_suite/station13_admin_plans_flow.js` | 修改 | +9 / -9 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F439 | `scripts/tests/full_system_suite/station14_admin_redeem_flow.js` | 修改 | +14 / -14 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F440 | `scripts/tests/full_system_suite/station15_admin_device_group_flow.js` | 修改 | +21 / -69 | 删除仅监控节点创建/转发禁用流程，改测后端拒绝旧节点类型，并更新运行/数据库位置。 |
| F441 | `scripts/tests/full_system_suite/station16_admin_afflog_flow.js` | 修改 | +5 / -5 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F442 | `scripts/tests/full_system_suite/station17_user_info_flow.js` | 修改 | +11 / -11 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F443 | `scripts/tests/full_system_suite/station18_dashboard_flow.js` | 修改 | +2 / -2 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F444 | `scripts/tests/full_system_suite/station19_outbound_proxy_and_docs_flow.js` | 修改 | +7 / -9 | 删除链式跳数支持场景，改为旧类型拒绝断言，保留普通出口/备用相关旧验证内容与路径调整。 |
| F445 | `scripts/tests/full_system_suite/station2_profile_flow.js` | 修改 | +4 / -4 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F446 | `scripts/tests/full_system_suite/station4_shop_orders_flow.js` | 修改 | +2 / -2 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F447 | `scripts/tests/full_system_suite/station6_forward_rules_flow.js` | 修改 | +4 / -4 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F448 | `scripts/tests/full_system_suite/station7_admin_main_flow.js` | 修改 | +5 / -5 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F449 | `scripts/tests/full_system_suite/station8_admin_settings_flow.js` | 修改 | +2 / -2 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F450 | `scripts/tests/full_system_suite/station9_admin_push_settings_flow.js` | 修改 | +2 / -2 | 旧版 Station 保留历史用例，更新运行路径至 `/opt/hyperrelay/master/data/data.db`。 |
| F451 | `scripts/tests/refactor/baseline_probe.py` | 修改 | +4 / -4 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F452 | `scripts/tests/refactor/external_cleanup.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests`。 |
| F453 | `scripts/tests/refactor/external_relays_benchmark.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/HP06/`。 |
| F454 | `scripts/tests/refactor/hp01_quality.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/`。 |
| F455 | `scripts/tests/refactor/hp06_load.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/HP06/`、`/opt/hyperrelay/review-tests/HP06/`。 |
| F456 | `scripts/tests/refactor/hp06_profile_build.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/HP06/`。 |
| F457 | `scripts/tests/refactor/hp06_profile_run.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/HP06/`。 |
| F458 | `scripts/tests/refactor/hp_master_release.js` | 修改 | +5 / -5 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/master/public/`。 |
| F459 | `scripts/tests/refactor/native_contracts.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`。 |
| F460 | `scripts/tests/refactor/pre_refactor_once.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/HP06/`、`/opt/hyperrelay/review-tests/HP06/`。 |
| F461 | `scripts/tests/refactor/release_node.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/`、`/opt/hyperrelay/review-tests/`。 |
| F462 | `scripts/tests/refactor/rf02c_master_release.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-backups/RF02/`。 |
| F463 | `scripts/tests/refactor/rf03_finish_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF03/`。 |
| F464 | `scripts/tests/refactor/rf03b_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF03/`。 |
| F465 | `scripts/tests/refactor/rf03c3_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF03/`。 |
| F466 | `scripts/tests/refactor/rf04_packet_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF04/`。 |
| F467 | `scripts/tests/refactor/rf04_shards_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF04/`。 |
| F468 | `scripts/tests/refactor/rf05_eof_validate.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF05/`。 |
| F469 | `scripts/tests/refactor/rf05_master_release.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-backups/RF05/`。 |
| F470 | `scripts/tests/refactor/rf05_native_validate.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF05/`。 |
| F471 | `scripts/tests/refactor/rf06_compatibility.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/RF06/`、`/opt/hyperrelay/review-tests/RF06/`。 |
| F472 | `scripts/tests/refactor/rf06_deployed_gate.js` | 删除 | +0 / -40 | 删除已退役链式出口的专用实机链路修改/逐跳验证脚本。 |
| F473 | `scripts/tests/refactor/rf06_master_release.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-backups/RF06/`。 |
| F474 | `scripts/tests/refactor/rf07_build_legacy_reader.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF07/`。 |
| F475 | `scripts/tests/refactor/rf07_compatibility.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/RF07/`。 |
| F476 | `scripts/tests/refactor/rf07_ledger_probe.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/data/state`。 |
| F477 | `scripts/tests/refactor/rf07_master_release.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-backups/RF07/`。 |
| F478 | `scripts/tests/refactor/rf07_migration_gate.py` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/RF07`。 |
| F479 | `scripts/tests/refactor/rf07_storage_validate.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF07/`。 |
| F480 | `scripts/tests/refactor/rf07_validate.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF07/`。 |
| F481 | `scripts/tests/refactor/rf08_cost.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-tests/RF08/`。 |
| F482 | `scripts/tests/refactor/rf08_cost_restore.py` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF08/`。 |
| F483 | `scripts/tests/refactor/rf08_fixture_probe.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF08/`。 |
| F484 | `scripts/tests/refactor/rf08_master_release.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/review-backups/RF08/`。 |
| F485 | `scripts/tests/refactor/rf08_micro_cost.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF08/`。 |
| F486 | `scripts/tests/refactor/rf09_clock_probe.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/RF09/`。 |
| F487 | `scripts/tests/refactor/rf09_compare.js` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/data/data.db`、`/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/RF09/`。 |
| F488 | `scripts/tests/refactor/rf10_compatibility.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/RF10/`、`/opt/hyperrelay/review-tests/RF10/`。 |
| F489 | `scripts/tests/refactor/rf10_peak.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`。 |
| F490 | `scripts/tests/refactor/single_physical_once.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-tests/HP06/`。 |
| F491 | `scripts/tests/refactor/support.js` | 修改 | +1 / -1 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/review-tests/`。 |
| F492 | `scripts/tests/refactor/switch_master.py` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/review-backups/RF02`、`/opt/hyperrelay/review-tests/RF02/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F493 | `scripts/tests/refactor/switch_master_hp.py` | 修改 | +11 / -11 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/master/public`、`/opt/hyperrelay/master/public/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F494 | `scripts/tests/refactor/switch_master_rf05.py` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/review-backups/RF05`、`/opt/hyperrelay/review-tests/RF05/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F495 | `scripts/tests/refactor/switch_master_rf06.py` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/review-backups/RF06`、`/opt/hyperrelay/review-tests/RF06/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F496 | `scripts/tests/refactor/switch_master_rf07.py` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/review-backups/RF07`、`/opt/hyperrelay/review-tests/RF07/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F497 | `scripts/tests/refactor/switch_master_rf08.py` | 修改 | +9 / -9 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/master/bin/master`、`/opt/hyperrelay/review-backups/RF08`、`/opt/hyperrelay/review-tests/RF08/`；将容器生命周期/检查改为原生 systemd 或进程检查。 |
| F498 | `scripts/tests/refactor/switch_node.py` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups`、`/opt/hyperrelay/review-tests`。 |
| F499 | `scripts/tests/refactor/switch_pool_size.py` | 修改 | +3 / -3 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/HP06`、`/opt/hyperrelay/review-tests`。 |
| F500 | `scripts/tests/refactor/tc_profile_run.js` | 修改 | +2 / -2 | 验证/采集脚本更新运行路径至 `/opt/hyperrelay/node/bin/node`、`/opt/hyperrelay/review-backups/HP06/`。 |
| F501 | `scripts/tests/release_installer_e2e.py` | 修改 | +18 / -19 | 更新安装器端到端夹具的组件路径与原生包结构，保留签名、架构和持久状态相关检查。 |

## 13. 构建、部署与敏感数据的记录边界

下列文件属于构建输出、本机运行数据或临时执行材料，不属于上述 Git 提交的 501 个文件；路径/摘要用于追踪交付，秘密内容不写入计划。Git 删除文件、迁移工具删除表列、用户授权的本机数据销毁是三个不同层面的动作。

| 路径/对象 | 记录方式 |
| --- | --- |
| `release/bin/master_linux_arm64`、`master_linux_amd64`、`node_linux_arm64`、`node_linux_amd64`、`maintenance_linux_arm64` | 忽略的构建二进制；构建/部署校验值见第 11.3 节及本机记录 |
| `release/bin/master_linux`、`node_linux` | 保留的 amd64 构建别名，不是本机 arm64 安装文件 |
| `release/bin/build-manifest.json`、`SHA256SUMS` | 忽略的构建完整性记录，记录各二进制、最后主控更新和前端发布 |
| `frontend/dist/index.html`、`frontend/dist/assets/index-DhS3c46t.js`、`index-CRJllf7L.css` | 忽略的生产前端输出，已发布并通过 HTTPS 内容校验 |
| `/opt/hyperrelay/master/bin/`、`config/`、`data/`、`keys/`、`certs/`、`logs/`、`backups/`、`systemd/`、`public/` | 本机主控实际部署；配置/数据库/私钥不纳入 Git，旧数据销毁后重新初始化 |
| `/opt/hyperrelay/node/bin/`、`config/`、`data/state/`、`keys/`、`logs/`、`systemd/` | 本机节点实际安装，在线安装器自动获取可信公钥与签名；新 journal 与令牌保存在组件目录 |
| `/etc/systemd/system/hyperrelay-*`、`/usr/local/bin/hyperrelay` | 操作系统注册链接，目标分别位于 master/node 组件目录 |
| `/opt/hyperrelay/master/deployment-status.json` | 本机部署及后续更新的实际运行/HTTPS/文件摘要；未放入源码提交 |
| `/tmp/hyperrelay-*` 的构建与部署执行材料 | 临时工具/日志/候选文件；成功后的含新凭据安装暂存目录已清除，不作为项目源码记录 |

前一阶段仅补记计划文档，未重新编译、执行应用/浏览器测试、修改部署或重复删除业务数据。本次项目更名另见第 14 节。完整 Go/浏览器回归、SQLite 数据库恢复、其他环境上线及外部资金处置的未完成边界继续保留。

## 14. 项目更名为 happyrelay（不保留旧版兼容）

按用户要求，将产品名、Go 模块、前端包、命令、环境变量、默认目录、服务、发布文件和下载入口统一为 happyrelay。用户随后明确要求不保留旧版兼容，并已提供远端 `https://github.com/bryet/happyrelay.git`；此要求覆盖本阶段早先提出的兼容设计。第 12 节对应 `8bf9069` 的原始 501 文件清单与更名前部署事实仍保留，不改写历史证据。

| 对象 | 当前实现 |
| --- | --- |
| 模块/界面 | `module happyrelay`、`happyrelay/internal/...`、`happyrelay/pkg/...`、`happyrelay-console`；界面和手册使用 happyrelay |
| 命令、目录、服务 | `happyrelay`、`/opt/happyrelay/{master,node}`、`happyrelay-{master,node}.service` |
| 安装与元数据 | 仅 `happyrelay-install.sh`、`happyrelay_config.json`、`happyrelay_update.json`，旧别名删除 |
| 发布文件 | 仅带架构的主控/节点文件和 happyrelay 发布包；离线节点成员为 `node`、`node.sig` |
| 环境/浏览器存储 | 仅读取 `HAPPYRELAY_*`、`happyrelay.*`，删除旧名称回退和自动迁移 |
| 网络协议 | Go/Rust/browser 都使用 `happyrelay-*` ALPN/WebSocket 标识，签名域使用 happyrelay；不接受原名称作为协议别名 |
| 旧安装与状态目录 | 删除旧根目录/服务/CA 自动采用、平铺迁移和旧 journal 自动查找；正常 happyrelay 升级的持久状态与失败恢复保留 |
| 远端 | 安装/更新默认使用 `bryet/happyrelay`，`HAPPYRELAY_REPO` 可覆盖；本地发布包不依赖远端，Git 远端已由用户设置 |
| 文档边界 | 当前说明同步新名称，历史提交清单、运行哈希、原始验收数据与版权归属保持原文 |

本机尚未部署这一更名版本，仍使用更名前目录与服务。取消旧兼容后的源码应采用匹配的主控、节点和前端一起部署；本阶段不自动清空或更新本机数据。详细说明见 [项目更名](PROJECT_RENAME.md)。

本阶段验证：Linux arm64 主控/节点编译、前端 TypeScript 检查、节点 CLI 旧环境变量拒绝用例、隧道握手防重放/篡改用例及 token 轮换目录稳定性用例均通过。5 个当前安装/CLI 脚本、发布 JavaScript/JSON 语法、此前未配置远端时的拒绝检查、当前入口旧名称扫描以及原始 501 文件历史清单检查通过。仅生成验证产物，未替换本机服务；未执行完整应用/浏览器回归。

## 15. 安装脚本对接正式仓库

2026-12-19，按用户提供的 `https://github.com/bryet/happyrelay.git` 更新安装脚本。`install.sh` 与 `scripts/release/happyrelay.sh` 默认使用 `bryet/happyrelay`，版本 API、发布下载/校验清单与在线升级脚本地址同步生成；仍允许显式 `HAPPYRELAY_REPO` 覆盖。README、安装帮助和更名说明改为实际安装地址，不恢复旧版下载/协议兼容。

升级判断由现有组件配置驱动，仅识别 SQLite 配置，其他数据库连接串会在升级前拒绝；本地数据库存在但配置缺失时明确停止。仅识别 `/opt/happyrelay/master` 的当前布局，不采用旧平铺或旧项目路径。本次只修改代码/文档并验证辅助逻辑，未运行本机安装或更新服务。

## 16. 移除 MySQL，仅保留 SQLite

2026-12-19，用户明确要求项目只使用 SQLite。移除 `gorm.io/driver/mysql`、`go-sql-driver/mysql` 及不再需要的依赖，删除 MySQL 专用迁移测试；数据库入口仅使用 SQLite 驱动，配置与维护工具共享路径/URI 检查。其他数据库连接串会明确拒绝，维护工具检查文件存在后才打开，不创建未识别的新数据库。

删除统计中的 MySQL `VALUES(number)` 分支和多方言文本长度估算，统一使用 SQLite `excluded.number`、BLOB 字节长度和单写者连接池。维护/归档/清理、精确原始计量、文件 URI backing file、备份与数据保护保留。安装器继续使用正式仓库 `bryet/happyrelay`，升级前验证 SQLite 配置，有本地数据库却缺配置或缺少一致性备份工具时停止。

当前 README 和中英文使用手册同步 SQLite-only；历史提交清单及原始验收中涉及 MySQL 的内容保留为历史，不再列为待实现或支持能力。本次仅修改与验证源码，不连接其他数据库、不清除或更新本机数据。

SQLite-only 验证：`pkg/storage`、配置、模型和离线迁移测试通过，原始大整数统计、旧批次原始字节应用及收据去重测试通过；Linux arm64 主控和维护工具编译通过。维护工具已验证拒绝其他数据库连接串，并且不会因缺少 SQLite URI 文件而创建新库。安装脚本在临时目录中通过默认/自定义仓库、版本 API、8 个 SQLite 配置预检和5种安装状态的检查；未执行本机安装或完整应用/浏览器回归。

## 17. 主控提供节点在线下载

按用户最新要求，主控默认分发目录为 `/opt/happyrelay/master/public/download`，静态路由为 `/download/`。主控安装脚本先验证主控包和分发脚本，部署并启动主控，通过健康检查后从同版本 GitHub Release 下载 `node_linux_amd64` 和 `node_linux_arm64`，校验 SHA-256 与 ELF 架构，两份程序验证通过后才使用主控本机私钥生成签名、公钥和双架构离线包并发布。下载或校验失败时保留已有节点分发文件，并明确提示主控已启动但节点分发准备失败。节点在线安装只从 `-u` 指定的主控下载二进制与签名。

GitHub 发布工作流继续发布两种架构的独立节点文件和 SHA-256 清单，主控包不再携带节点程序。本地 `--tarball` 仍需要联网取得该包 `VERSION` 或 `--version` 指定的 Release 文件，缺少版本或版本不一致时拒绝安装。开发用远程部署脚本使用两个架构的本地新程序并重新签名，离线包使用当前 `node`、`node.sig` 成员。节点脚本统一使用主控下载基址，自动获取公钥并校验签名和架构。README、布局文档与中英文使用手册同步此流程。此次不执行本机或远程部署。

节点分发验证：主控下载路由验证原始文件字节与缺失文件 404；开发用远程部署打包辅助函数验证双架构拷贝及缺失/错误架构拒绝。主控安装器的 8 个隔离测试通过，覆盖同版本下载、自定义仓库与代理、清单复用、五类下载/校验失败保留旧文件、实际签名和离线包内容、主控包不携带节点程序、包预检与版本匹配。在线节点下载夹具确认公钥、程序和签名均使用指定主控的 `/download`。完整安装 E2E 夹具改为模拟独立 Release 资产，不再将节点程序装入主控包。未执行本机或远程安装/部署。

## 18. 修复自签 HTTPS 节点首次安装

2026-12-19，用户提供 `/root/cs/test_log`。第一条部署命令在下载安装脚本时触发 curl 60（主控自签证书未被信任），第二条命令指定的节点 CA 文件不存在。失败均发生在执行节点安装脚本前，不能据此判断节点二进制或回连失败。

新增 `frontend/src/NodeDeployment.ts`：控制台通过当前主控读取证书并计算 SHA-256，在线/离线命令先下载证书并核对指纹，再用 `--cacert` 下载脚本和 `--ca-cert` 传入安装器。只在下载证书时临时允许未受信任的 HTTPS，任何脚本执行前均校验指纹。`NodePages.tsx` 等待证书检查完成后提供命令，证书读取失败时显示重试，不生成缺少证书的命令。公开证书 HTTPS 与现有私网 HTTP 流程保留。

`scripts/release/cert.sh` 的自签证书输出改为同样的自动下载/指纹固定命令，删除必须手动复制证书/签名公钥的说明；`install.sh` 成功提示同步。现有安装器继续保存 `node-ca-bundle.crt` 和 `SSL_CERT_FILE`，用于 TLS 下载、WSS 与后续更新。README、中英文手册及运行布局同步。完整安装 E2E 夹具删除预先存在节点 CA 的假设，并修正相关 TLS 检查的证书路径。

新增 `frontend/tests/node_deployment.mjs` 并纳入发布工作流。在临时目录验证实际生成的在线、离线及证书工具命令：正确证书传入安装器、被替换证书在下载脚本前拒绝、临时文件清理、常规 HTTPS/HTTP、海外脚本及浏览器证书读取错误处理均通过。TypeScript 检查通过；未运行浏览器或本机/远程安装，未替换已部署前端。

## 19. 节点在线安装资源仅从主控获取

按用户要求，节点在线安装的安装脚本、主控 CA、签名公钥、二进制及签名统一从指定主控取得。主控安装器从 GitHub Release 获取并保存节点程序的流程保留；节点安装器不访问 GitHub 或软件仓库，依赖缺失时明确报错。

`frontend/src/NodeDeployment.ts` 固定在线脚本地址为主控 `/download/happyrelay-install.sh`，接口不再接收其他脚本 URL，校验主控地址并拒绝凭据、路径、查询和片段。证书和脚本下载使用 `curl --disable` 忽略 curl 配置，设置 `--location --max-redirs 0` 拒绝下载跳转。`NodePages.tsx` 删除分发配置外站脚本覆盖和海外线路入口，分发配置请求拒绝重定向，离线下载链接也只接受当前主控 `/download/`。`happyrelay_config.json` 和英文翻译删除海外线路字段/文案。

`public/download/happyrelay-install.sh` 的下载函数在 curl 调用前验证资源地址属于指定主控下载目录，并同样忽略 curl 配置、拒绝重定向。主控证书工具打印的在线命令同步上述下载限制。`internal/node/agent/control_session.go` 禁止配置请求重定向，避免节点首次接入时把令牌与请求带到其他服务器；远程二进制更新原本已从主控下载且拒绝重定向，无需修改。

隔离验证执行两种架构安装器的实际下载、签名与 ELF 检查，确认公钥、程序和签名请求均指向主控；非主控下载在调用 curl 前被拒绝。页面/证书工具命令验证下载限制、CA 指纹、临时清理和常规 HTTPS/HTTP。配置请求测试验证正常主控响应、外站及同站重定向拒绝，均只有一次主控请求。TypeScript 检查及脚本语法检查通过。第 18 节的海外脚本验收属于当时行为，现已删除该线路。README、中英文使用手册、目录布局及当前计划同步；未构建或替换部署，也未运行浏览器或实际节点安装。

## 20. 主控与节点纯手动部署指南

按用户要求新增 `docs/MANUAL_DEPLOYMENT.md`，以 Debian/Ubuntu、Linux amd64/arm64、SQLite、自签 HTTPS 18888 为示例，提供逐条系统工具命令与手工编辑的 YAML / systemd 文件。不执行安装脚本，不设置环境变量或 Environment/EnvironmentFile；主控首次管理员使用现有 `-admin-pass` 参数初始化，后续常驻命令移除密码参数。

指南覆盖主控 Release 下载与人工 SHA-256 核对、静态资源部署、TLS 证书、手工启动、节点双架构程序从 Release 取得并本机签名发布；节点只从主控下载公开证书、公钥、程序和签名。自签证书先与主控可信终端中的哈希人工核对，再导入节点系统信任库，适配节点二进制没有自定义 CA 命令行参数的现状。按节点类型分别给出启动参数，服务文件直接保存令牌并设为 0600，保持 journal 路径与默认远程维护开关。另含 SQLite 一致备份、手动升级、改密、证书更新及故障检查。

README 增加入口。已按当前启动代码、配置、引导管理员、发布工作流与节点监听实现核对，检查文档命令块语法、两个服务文件和 JSON，无变量赋值、命令替换、脚本调用或服务环境变量。本文为独立文档，未新增在线手册页面；未执行部署、构建、服务操作或数据库修改。

## 21. 转发规则监听端口展示与回环目标

根据用户反馈，新建规则缺少出站监听信息，回环目标无法保存/使用。本次按既有节点架构将“出站监听端口”解释为出口节点共用的隧道监听端口，不新增每条规则的出口监听器。`RuleEditor.tsx` 区分入站/出站端口，出口端口为只读展示，支持多个在线节点的不同端口；直连无出站监听。入口/出口字段统一为节点称呼。`ruleConfig.ts` 与 API 类型处理配置端口和节点上报端口，`DeviceGroupServerItem` 返回现有节点遥测中的 `tunnel_port`。

`forward_rule_service.go` 不再拒绝 localhost；共享网络策略允许 IPv4/IPv6 回环和映射回环，localhost 固定解析到 127.0.0.1/::1，绕过本地网卡的额外端口例外要求。明确阻止列表、受保护主控地址、端口范围、链路本地及组播限制保留。新建和更新均经过相同校验；既有节点可使用回环目标，无需为其另行安装白名单。目标语义为执行拨号的节点本机，隧道转发由出口拨号，直接转发由入口拨号。

增加/更新主控新建编辑回环规则、节点端口遥测、目标解析/拨号/阻止规则、部署目标白名单测试；前端测试覆盖配置/上报/多个节点端口及 IPv6、无效端口和回环目标读取，纳入发布工作流。相关 Go 测试和 TypeScript 检查通过。中英文转发规则手册及纯手动指南同步；未运行浏览器、构建发布产物或替换部署。

## 22. NAT 出口说明与端口展示纠正

用户明确出站监听用于接收入站流量，并询问 NAT 出口。核对现有数据路径：入口通过共享隧道池主动连接出口，出口原本就会启动 QUIC/UDP 和 TLS/TCP 监听，默认 28888；节点到主控的 WSS 是控制通道，不提供业务数据中转。入口可直接访问的内网/VPN路径或 NAT 端口映射可用于当前实现；无可达路径且无映射时，需要尚未实现的反向隧道。

修正上一节以连接地址推断实际监听端口的展示。`ruleConfig.ts` 仅使用在线节点实际报告的 `tunnel_port`；`RuleEditor.tsx` 分别展示实际出站监听端口及出口连接地址，离线时不猜测端口。NAT 公网映射端口与本机监听端口可以不同，不再把映射端口显示成实际监听端口。英文文案和前端测试同步，包含公网 40000 映射到本机 28888 的例子。

中英文转发规则手册及纯手动部署指南说明当前连接方向、NAT 映射、不同协议和未实现的反向能力。本次只纠正展示和文档，不实现新的反向数据通道；类型检查和前端辅助函数测试通过，未部署或运行浏览器。

## 23. 可配置隧道公网/本地端口与节点管理去重

按用户最新要求，规则弹窗选择器统一称为“隧道入口”“隧道出口”；公网连接端口和本地监听端口改为可编辑，存入规则配置 `tunnel_public_port` / `tunnel_listen_port`，支持新建、编辑和复制。端口独立校验并允许清空为默认值，直接转发不使用出口端口。前端会预填 NAT 连接地址端口与节点实际上报的本地端口，预览连接地址。

模型解析和增量合并保留两个端口；主控生成入口连接地址时使用公网端口（未填写公网端口时采用显式本地端口），并在出口的 `TunnelPolicy.listen_ports` 下发实际本地监听端口。出口节点准备并复用所需 QUIC/UDP、TLS/TCP 监听，多个规则共享端口，未使用的自定义端口关闭；节点默认监听保留。准备失败关闭本次暂存监听并保留旧监听和授权，通过受绑定的计划回执返回拒绝。协议新增必要能力和最多 64 个自定义监听端口的形状校验，防止不支持该能力的节点默默忽略配置。

`NodePages.tsx` 的节点管理列表、类型筛选、添加/编辑选项仅保留隧道入口、隧道出口。`NodeTypes.ts` 保留完整类型供左侧单端隧道页面使用，新增管理页类型集合；`DeviceRouteFields.tsx` 使用管理页集合。左侧单端隧道仍使用既有独立页面和 API，不删除其底层数据、路由或功能。

验证覆盖模型持久化/清空、主控保存与更新、公网路由与共享本地端口、计划能力/端口边界、前端端口预填和请求校验，以及节点监听共享、变更、移除和失败恢复。真实回环端口映射下 TCP 与 UDP 业务转发通过；TCP 端口占用时，已准备的 UDP 监听能释放。TypeScript 与相关 Go 测试通过。中英文手册及纯手动指南同步；未构建发布产物、运行浏览器或替换部署。此前只读端口展示由本节可编辑配置取代；NAT 网关映射仍由管理员配置，不新增反向隧道。

## 24. 恢复共享监听，仅增加 NAT 公网映射端口

用户确认恢复原有多规则共用出口监听方式，仅增加 NAT 公网映射端口。移除规则中的本地监听配置和 Node 动态监听管理，恢复原 `Agent` 的 QUIC/TLS 共享监听、控制消息处理、TunnelPolicy 与计划能力/形状校验，不增加新协议要求。规则弹窗保留“隧道入口”“隧道出口”，只提供可选 NAT 公网映射端口，新建/编辑/复制支持，清空或直接转发会移除映射覆盖。

`ForwardRuleConfig` 仅保留 `tunnel_public_port`，主控仅替换下发给入口的 TunnelAddr/TunnelBackends 端口，字段为空时保持原路由。出口的监听、授权、默认 28888 或已有启动参数、连接池和多路复用均保持原有行为。删除动态监听管理及其测试、额外本地端口字段、端口遥测辅助展示和新增能力；模型与主控测试改为 NAT 映射保存、更新、清空、入口端点覆盖及出口计划不变。

保留此前回环目标支持、节点管理仅入口/出口、左侧单端隧道独立管理，以及节点安装资源只从主控获取的调整。中英文手册与纯手动指南同步为公网 40000 映射到共享本地 28888 的示例。类型检查、前端 NAT 字段验证及相关 Go 测试通过；未构建发布产物、运行浏览器或替换部署。第 23 节的可配置本地监听及新协议能力方案已撤回，以本节为准。

## 25. 连接端口命名

按用户要求，将规则弹窗的“NAT 公网映射端口”改称“连接端口”，同步前端校验、英文翻译、后端错误提示、中英文转发规则手册及纯手动部署指南。配置键 `tunnel_public_port`、可选端口覆盖、原共享监听和留空行为不变。此前章节中的名称作为历史记录保留。仅更新文案与现有验证断言，不构建发布产物或替换部署。

## 26. 规则弹窗的节点与端口对齐

按用户要求，规则弹窗由横向并排的入口/出口选择改为上下两行：隧道入口与入站监听端口同一行，隧道出口与连接端口同一行。协议和目标地址随后展示，新建、编辑和复制共用布局，窄屏继续使用已有自适应布局。仅调整控件位置，中英文转发规则手册同步；未构建发布产物、运行浏览器或替换部署。

## 27. 监听端口命名

按用户要求，将规则弹窗的“入站监听端口”改为“监听端口”，沿用现有英文 Listen Port，并同步中英文使用手册。布局继续为隧道入口对应监听端口、隧道出口对应连接端口。仅修改文案，未构建发布产物或替换部署。

## 28. 完整移除备用节点功能

按用户要求，移除所有备用节点业务代码。`DeviceRouteFields.tsx` 和 `NodePages.tsx` 删除备用选项、候选列表与提交字段，中英文文案和使用手册清理对应说明。`DeviceGroup` 不再声明备用字段，创建/更新 DTO、字段合并、验证器以及计划准入与快照 SQL 不再读取或写入该字段。未修改本机部署或数据库文件。

主控只为规则选定的出口生成路由、目标白名单和隧道授权，删除备用出口解析、权限分支和授权扩散。节点上下线与配置变化仍直接触发正常计划刷新，同一出口的多实例加权选路保留；选定出口全部不可用时，规则失败或暂停，不切换到别的出口。节点侧旧规则失败恢复方法改为准确的 canRestorePreviousRule 命名，保留正常恢复与持久状态保护。数据库备份、认证恢复码以及多目标/传输的回退不属于备用节点，继续保留。

备用专用测试删除或改为主出口不可用、其他出口无授权、选定出口恢复、多实例权重等检查。旧浏览器/数据面夹具不再设置备用字段或测试备用接管，旧实验部署与采样辅助脚本改用普通目标节点服务及 targetNode 辅助方法；历史验收和报告生成器中的旧事故原文保留为历史，不作为当前功能。

验证包括主控模型/计划编译、节点管理创建更新、白名单、授权撤销与不可用状态、多实例加权及连接端口原行为；TypeScript、修改过的 Python/JavaScript 语法及相关 Go 测试通过。生成中英文在线手册，未运行浏览器、旧实验夹具、构建发布产物或替换部署。此前章节的备用出口保留描述由本节的删除结果取代。

## 29. 精简源码与必要运行资源

按用户要求，只保留主控前后端、Go/Rust 节点源码、主控维护源码、安装脚本、GitHub 发布工作流及当前 Markdown 指南；删除历史实验/验收数据、测试文件与测试脚本、旧远程部署工具、未使用的前端库、编译产物和依赖缓存。保留 Go/npm/Cargo 构建文件、本地 smux/quic-go 替换依赖、项目/第三方许可证、内嵌地区数据库，以及探针和终端页面所需的静态资源。

工作树删除 3,637 个非必要文件；另清理前端依赖缓存和验证生成的目录。当前源码及必需资源约 1,100 个文件。测试和实验目录删除后，发布工作流移除其执行引用，保留前端、使用手册、Linux amd64/arm64 主控/节点/维护工具构建、打包、校验与 GitHub Release 发布。前端移除 puppeteer 测试依赖；使用手册构建不再依赖浏览器预渲染或旧索引兼容页。

README、目录/交接/构建指南更新到精简后的目录结构，保留手动部署、运行目录、协议/观测/认证和 SQLite 指南。历史验收与性能报告及原始数据从工作树清理，既有改造历史在本计划中保留为记录；其旧文件路径不再作为当前构建或操作入口。

验证：前端构建、14 页中英文使用手册生成、Linux amd64/arm64 的主控/节点/维护工具六份二进制构建通过。实际 Release 打包验证了程序、控制台、手册、安装管理文件与许可证，并核对两份主控归档和两份独立节点资源的 SHA-256。当前指南链接、五份安装/管理脚本语法、前端锁文件和工作流引用检查通过。验证产物放在临时目录，仓库不保留生成输出；未运行浏览器、启动服务或修改本机部署。

## 30. Markdown 文档保留范围

按用户明确范围，Markdown 只保留项目根目录 README.md、商业功能移除计划和手动部署指南。其他目录的 README、使用手册分章、架构和构建指南、依赖说明均清理。根目录 README 修正删除文档的引用，继续提供源码构建和安装说明。

在线使用手册构建器改为从保留的 MANUAL_DEPLOYMENT.md 生成站点，保留中文和英文入口，GitHub 工作流不再依赖被删除的 Markdown。地区数据库版权与授权信息保留为 NOTICE，项目与第三方 LICENSE 不删除。验证文档生成、工作流命令语法和剩余 Markdown 链接；不启动服务或修改部署。

## 31. 当前工作区逐文件变更记录

记录时间：2026-12-19 21:37:03 UTC。比较基线为当前提交 `98ea303a10fbdc7cf5fb210b365a800f80b07be1`（`98ea303 fix：nat机器不可用`）。本节记录未提交工作区相对该基线的最终差异，不与第 12 节原始 501 文件清单混合。

### 31.1 统计与保留范围

| 类型 | 数量 |
| --- | ---: |
| 修改的跟踪文件 | 8 |
| 删除的跟踪文件 | 3644 |
| 新增文件（尚未跟踪） | 1 |
| 合计 | 3653 |

Markdown 最终仅保留根目录 `README.md`、`docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md` 和 `docs/MANUAL_DEPLOYMENT.md`。其余核心保留项为主控前后端、Go/Rust 节点与维护工具源码、安装脚本、GitHub 工作流、构建/依赖文件、必要静态资源、内嵌地区数据库和许可证。

本轮清理还移除了忽略的依赖缓存与编译产物；这些文件不属于 Git 跟踪差异，不计入下方 3,644 个删除文件。历史文件仍可存在于 Git 提交中，工作区删除不代表重写 Git 历史。本轮未修改运行中的部署、服务或业务数据库。

### 31.2 修改与新增文件

| 编号 | 文件 | 状态 | 行数变化 | 修改说明 |
| --- | --- | --- | --- | --- |
| C0001 | `.github/workflows/release.yml` | 修改 | +2 / -9 | 清理已删除测试入口；保留前端、部署指南和双架构构建打包，发布包包含许可证。 |
| C0002 | `.gitignore` | 修改 | +29 / -52 | 更新依赖缓存、生成站点、编译产物及本地数据/密钥的忽略规则。 |
| C0003 | `README.md` | 修改 | +30 / -300 | 精简为当前功能、安装/构建步骤，文档入口仅指向移除计划和手动部署指南。 |
| C0004 | `docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md` | 修改 | 自记录，不固定 | 保留历史改造记录，新增本轮完整文件变化和统计；本文件行数随自记录变化。 |
| C0005 | `docs/manual/build_site.mjs` | 修改 | +5 / -210 | 从保留的手动部署指南生成中英文入口；移除浏览器预渲染和已删除分章依赖。 |
| C0006 | `frontend/package-lock.json` | 修改 | +0 / -331 | 随前端测试依赖移除更新锁文件，清理 puppeteer-core 的依赖条目。 |
| C0007 | `frontend/package.json` | 修改 | +4 / -4 | 移除浏览器测试命令和 puppeteer-core，保留开发、类型检查与构建命令。 |
| C0008 | `go.mod` | 修改 | +2 / -2 | 整理直接/间接依赖声明；版本及本地 smux/quic-go 替换保留。 |
| C0009 | `internal/master/geoip/NOTICE` | 新增（未跟踪） | +8 / -0 | 新增地区数据库的来源、许可证及 SHA-256 信息，替代已删除的 GeoIP README。 |

### 31.3 删除文件分组

| 目录 | 删除数量 | 清理原因 |
| --- | ---: | --- |
| cmd | 2 | 程序入口旁的测试文件删除，主控、节点和维护工具生产源码保留。 |
| docs | 2896 | 历史实验/验收数据、报告、生成站点和额外 Markdown 清理；仅保留本计划、手动部署指南及必要的站点构建源码。 |
| frontend | 23 | 旧测试脚本和前端目录 README 清理，React/TypeScript 源码及构建输入保留。 |
| internal | 89 | 主控/节点测试文件及 GeoIP README 清理；生产源码和内嵌数据库保留，版权信息移到 NOTICE。 |
| node-rs | 11 | Rust benchmark 脚本、报告和 README 清理，Rust 源码及 Cargo 构建文件保留。 |
| pkg | 117 | 转发、隧道、资源等组件的测试文件删除，生产实现保留。 |
| public | 129 | 未被当前探针/终端引用的静态库、资源及对应许可副本删除；运行依赖保留。 |
| release | 4 | 旧本地构建/打包/远程发布脚本删除，原生发布由 GitHub 工作流负责。 |
| scripts | 345 | 旧实验、验收、远程部署与诊断辅助脚本删除；必要安装管理脚本保留。 |
| third_party | 27 | 本地协议库测试、说明文档及旧哈希清单删除，生产源码、模块文件和许可证保留。 |
| 根目录 | 1 | 旧远程工具兼容入口 remote.js 删除。 |

### 31.4 完整删除文件清单

以下逐项列出 Git 跟踪文件的删除路径；生成目录与依赖缓存的清理见第 29、30 节。编号与修改/新增清单连续。

#### 31.4.1 cmd（2 个文件）

程序入口旁的测试文件删除，主控、节点和维护工具生产源码保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C0010 | `cmd/node/cli_flags_test.go` | +0 / -117 |
| C0011 | `cmd/node/traffic_migration_test.go` | +0 / -33 |

#### 31.4.2 docs（2896 个文件）

历史实验/验收数据、报告、生成站点和额外 Markdown 清理；仅保留本计划、手动部署指南及必要的站点构建源码。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C0012 | `docs/BACKEND_ARCHITECTURE_REVIEW_2026-11-11.md` | +0 / -43 |
| C0013 | `docs/BENCHMARK_EVIDENCE_INDEX.md` | +0 / -9 |
| C0014 | `docs/COMMERCIAL_FEATURE_REMOVAL_REPORT.md` | +0 / -107 |
| C0015 | `docs/DAE_ANALYSIS_AND_REPLACEMENT_PLAN.md` | +0 / -287 |
| C0016 | `docs/DIRECTORY_STRUCTURE.md` | +0 / -38 |
| C0017 | `docs/FORWARDING_ARCHITECTURE_AND_CODE_LOGIC.md` | +0 / -245 |
| C0018 | `docs/FORWARDING_DOCUMENTATION_CORRECTIONS.md` | +0 / -44 |
| C0019 | `docs/FORWARDING_HIGH_PERFORMANCE_RELIABILITY_OPTIMIZATION_PLAN.md` | +0 / -194 |
| C0020 | `docs/FORWARDING_HIGH_PERFORMANCE_RELIABILITY_REFACTOR_PLAN.md` | +0 / -647 |
| C0021 | `docs/FORWARDING_OBSERVABILITY.md` | +0 / -104 |
| C0022 | `docs/FORWARDING_REVIEW_AND_IMPROVEMENT_ROADMAP.md` | +0 / -552 |
| C0023 | `docs/FORWARDING_REVIEW_EXECUTION_LOG.md` | +0 / -867 |
| C0024 | `docs/L08_QUIC_CLOSE_RECOVERY_RESULTS.md` | +0 / -116 |
| C0025 | `docs/LEGACY_FRONTEND_ACCEPTANCE.md` | +0 / -895 |
| C0026 | `docs/LEGACY_FRONTEND_FUNCTIONAL_SPEC.md` | +0 / -239 |
| C0027 | `docs/LEGACY_FRONTEND_TEST_COVERAGE.md` | +0 / -172 |
| C0028 | `docs/LINUX_CLEAN_INIT_REGRESSION_2026-11-11.md` | +0 / -137 |
| C0029 | `docs/LINUX_TRAFFIC_LIFECYCLE_REGRESSION_2026-11-12.md` | +0 / -48 |
| C0030 | `docs/LINUX_TRANSPORT_PERFORMANCE_2026-11-12.md` | +0 / -80 |
| C0031 | `docs/LINUX_TRANSPORT_PERFORMANCE_2026-11-25.md` | +0 / -68 |
| C0032 | `docs/LINUX_UI_TEST_COVERAGE_2026-11-11.md` | +0 / -131 |
| C0033 | `docs/LOCAL_HTTPS_DEPLOYMENT.md` | +0 / -53 |
| C0034 | `docs/M01_MEMORY_RECLAMATION_PATH.md` | +0 / -40 |
| C0035 | `docs/M01_MEMORY_RECLAMATION_RESULTS.md` | +0 / -139 |
| C0036 | `docs/M02_M03_MEMORY_OPTIMIZATION_PATH.md` | +0 / -41 |
| C0037 | `docs/M02_PIDFD_RESULTS.md` | +0 / -31 |
| C0038 | `docs/M03_TCP_BUFFER_RESULTS.md` | +0 / -94 |
| C0039 | `docs/NEW_FRONTEND_FUNCTION_PARITY_AUDIT.md` | +0 / -81 |
| C0040 | `docs/NODE_ARCHITECTURE_REVIEW_2026-11-11.md` | +0 / -35 |
| C0041 | `docs/NODE_TYPE_REMOVAL.md` | +0 / -17 |
| C0042 | `docs/P01_BENCHMARK_PROTOCOL.md` | +0 / -67 |
| C0043 | `docs/P01_BENCHMARK_RESULTS.md` | +0 / -259 |
| C0044 | `docs/P01_E1000_TX_HANG_INCIDENT.md` | +0 / -59 |
| C0045 | `docs/P01_IPERF3_UDP_REPORTING.md` | +0 / -31 |
| C0046 | `docs/P01_PRODUCER_CPU_PLACEMENT.md` | +0 / -33 |
| C0047 | `docs/P01_RESOURCE_AND_PATH_RESULTS.md` | +0 / -54 |
| C0048 | `docs/P02_MTU_RESULTS.md` | +0 / -103 |
| C0049 | `docs/P02_PACKET_AGE_RESULTS.md` | +0 / -56 |
| C0050 | `docs/P02_QUIC_MTU_RECOVERY_PATH.md` | +0 / -47 |
| C0051 | `docs/P02_RESOURCE_RESULTS.md` | +0 / -48 |
| C0052 | `docs/P02_SOAK_PROTOCOL.md` | +0 / -38 |
| C0053 | `docs/P02_SOAK_RESULTS.md` | +0 / -96 |
| C0054 | `docs/P02_VALIDATION_PROTOCOL.md` | +0 / -73 |
| C0055 | `docs/P02_WEAK_NETWORK_RESULTS.md` | +0 / -147 |
| C0056 | `docs/P03_OPTIMIZATION_PATH.md` | +0 / -48 |
| C0057 | `docs/P03_SMALL_REQUEST_RESULTS.md` | +0 / -177 |
| C0058 | `docs/P03_TCP_WINDOW_FIX_RESULTS.md` | +0 / -54 |
| C0059 | `docs/P03_TCP_WINDOW_RESULTS.md` | +0 / -46 |
| C0060 | `docs/P04_P05_P06_VALIDATION_PATH.md` | +0 / -59 |
| C0061 | `docs/P04_SOAK_RESULTS.md` | +0 / -105 |
| C0062 | `docs/P05_BENCHMARK_RESULTS.md` | +0 / -54 |
| C0063 | `docs/P06_CAPACITY_RESULTS.md` | +0 / -263 |
| C0064 | `docs/P07_RECOVERY_FOLLOWUP_PATH.md` | +0 / -49 |
| C0065 | `docs/P07_REPEATED_FAULT_RESULTS.md` | +0 / -118 |
| C0066 | `docs/P07_REPEATED_FAULT_VALIDATION_PATH.md` | +0 / -36 |
| C0067 | `docs/PROJECT_HANDOVER.md` | +0 / -276 |
| C0068 | `docs/PROJECT_RENAME.md` | +0 / -60 |
| C0069 | `docs/QUIC_FOLLOWUP_2026-11-12.md` | +0 / -61 |
| C0070 | `docs/QUIC_POOL_SIZE_2026-11-19.md` | +0 / -44 |
| C0071 | `docs/QUIC_TCP_UDP_OPTIMIZATION_2026-11-12.md` | +0 / -107 |
| C0072 | `docs/RUNTIME_PATH_LAYOUT.md` | +0 / -33 |
| C0073 | `docs/SECURITY_HARDENING_REVIEW_2026-11-13.md` | +0 / -66 |
| C0074 | `docs/SECURITY_P0_VERIFICATION_2026-11-13.md` | +0 / -23 |
| C0075 | `docs/SECURITY_P1_AUTH_VERIFICATION_2026-11-18.md` | +0 / -24 |
| C0076 | `docs/SQLITE_CONTROL_PLANE_CONCURRENCY.md` | +0 / -31 |
| C0077 | `docs/TCP_TUNNEL_PERFORMANCE_OPTIMIZATION_PLAN.md` | +0 / -200 |
| C0078 | `docs/TESTING_DOCUMENTATION_GUIDE.md` | +0 / -133 |
| C0079 | `docs/TEST_ENVIRONMENT_INFRASTRUCTURE.md` | +0 / -218 |
| C0080 | `docs/TLS_QUIC_OPTIMIZATION_REVIEW_2026-11-12.md` | +0 / -48 |
| C0081 | `docs/TLS_SINGLE_STREAM_AB_2026-11-12.md` | +0 / -57 |
| C0082 | `docs/TUNNEL_AUTHENTICATION_AND_AUTHORIZATION.md` | +0 / -58 |
| C0083 | `docs/UDP_DATA_PATH_BATCHING_OPTIMIZATION_PLAN.md` | +0 / -200 |
| C0084 | `docs/UDP_PACKET_BUCKETS_2026-11-19.md` | +0 / -49 |
| C0085 | `docs/WS_SHARED_UPGRADE_2026-11-19.md` | +0 / -50 |
| C0086 | `docs/WS_TCP_IO_2026-11-20.md` | +0 / -36 |
| C0087 | `docs/acceptance/2026-11-26-completion.txt` | +0 / -316 |
| C0088 | `docs/acceptance/2026-11-26-linux.txt` | +0 / -871 |
| C0089 | `docs/acceptance/2026-11-26-retest.txt` | +0 / -346 |
| C0090 | `docs/acceptance/2026-11-27-clean-rerun.txt` | +0 / -228 |
| C0091 | `docs/acceptance/2026-11-27-release-reaccept.txt` | +0 / -755 |
| C0092 | `docs/acceptance/2026-11-27-traffic-statistics-retest.md` | +0 / -34 |
| C0093 | `docs/acceptance/2026-12-06-release-reaccept.txt` | +0 / -647 |
| C0094 | `docs/acceptance/2026-12-09-p0-p1-p2-reaccept.txt` | +0 / -670 |
| C0095 | `docs/acceptance/2026-12-15-full-linkage-coverage.txt` | +0 / -104 |
| C0096 | `docs/benchmarks/ARTIFACT_INDEX.jsonl` | +0 / -12576 |
| C0097 | `docs/manual/README.md` | +0 / -16 |
| C0098 | `docs/manual/admin/02-device-groups-and-json.md` | +0 / -11 |
| C0099 | `docs/manual/admin/03-node-deployment-and-ops.md` | +0 / -29 |
| C0100 | `docs/manual/admin/04-deployment-config.md` | +0 / -34 |
| C0101 | `docs/manual/admin/README.md` | +0 / -3 |
| C0102 | `docs/manual/en/README.md` | +0 / -16 |
| C0103 | `docs/manual/en/admin/02-device-groups-and-json.md` | +0 / -9 |
| C0104 | `docs/manual/en/admin/03-node-deployment-and-ops.md` | +0 / -29 |
| C0105 | `docs/manual/en/admin/04-deployment-config.md` | +0 / -36 |
| C0106 | `docs/manual/en/admin/README.md` | +0 / -3 |
| C0107 | `docs/manual/en/user/01-account-and-overview.md` | +0 / -7 |
| C0108 | `docs/manual/en/user/02-forward-rules.md` | +0 / -19 |
| C0109 | `docs/manual/en/user/03-single-tunnel-and-tools.md` | +0 / -7 |
| C0110 | `docs/manual/en/user/README.md` | +0 / -3 |
| C0111 | `docs/manual/site/admin/02-device-groups-and-json.html` | +0 / -114 |
| C0112 | `docs/manual/site/admin/03-node-deployment-and-ops.html` | +0 / -123 |
| C0113 | `docs/manual/site/admin/04-deployment-config.html` | +0 / -132 |
| C0114 | `docs/manual/site/admin/index.html` | +0 / -1 |
| C0115 | `docs/manual/site/assets/app.js` | +0 / -155 |
| C0116 | `docs/manual/site/assets/search-data-en.js` | +0 / -1 |
| C0117 | `docs/manual/site/assets/search-data.js` | +0 / -1 |
| C0118 | `docs/manual/site/assets/search-index-en.json` | +0 / -51 |
| C0119 | `docs/manual/site/assets/search-index.json` | +0 / -51 |
| C0120 | `docs/manual/site/assets/style.css` | +0 / -600 |
| C0121 | `docs/manual/site/en/admin/02-device-groups-and-json.html` | +0 / -113 |
| C0122 | `docs/manual/site/en/admin/03-node-deployment-and-ops.html` | +0 / -123 |
| C0123 | `docs/manual/site/en/admin/04-deployment-config.html` | +0 / -133 |
| C0124 | `docs/manual/site/en/admin/index.html` | +0 / -1 |
| C0125 | `docs/manual/site/en/index.html` | +0 / -114 |
| C0126 | `docs/manual/site/en/user/01-account-and-overview.html` | +0 / -112 |
| C0127 | `docs/manual/site/en/user/02-forward-rules.html` | +0 / -118 |
| C0128 | `docs/manual/site/en/user/03-single-tunnel-and-tools.html` | +0 / -112 |
| C0129 | `docs/manual/site/en/user/index.html` | +0 / -1 |
| C0130 | `docs/manual/site/index.html` | +0 / -114 |
| C0131 | `docs/manual/site/user/01-account-and-overview.html` | +0 / -113 |
| C0132 | `docs/manual/site/user/02-forward-rules.html` | +0 / -118 |
| C0133 | `docs/manual/site/user/03-single-tunnel-and-tools.html` | +0 / -112 |
| C0134 | `docs/manual/site/user/index.html` | +0 / -1 |
| C0135 | `docs/manual/user/01-account-and-overview.md` | +0 / -9 |
| C0136 | `docs/manual/user/02-forward-rules.md` | +0 / -19 |
| C0137 | `docs/manual/user/03-single-tunnel-and-tools.md` | +0 / -7 |
| C0138 | `docs/manual/user/README.md` | +0 / -3 |
| C0139 | `docs/noncommercial-scope.json` | +0 / -12 |
| C0140 | `docs/refactor/EXECUTION_LOG.md` | +0 / -357 |
| C0141 | `docs/refactor/HP00/2026-11-04T02-26-48-837Z-92ed73/baseline.json` | +0 / -2431 |
| C0142 | `docs/refactor/HP00/2026-11-04T02-26-48-837Z-92ed73/summary.json` | +0 / -14 |
| C0143 | `docs/refactor/HP00/RESULTS.md` | +0 / -9 |
| C0144 | `docs/refactor/HP00/latest.json` | +0 / -3 |
| C0145 | `docs/refactor/HP01/2026-11-04T02-31-38-235Z-0b9b46/linux-tests.json` | +0 / -12 |
| C0146 | `docs/refactor/HP01/2026-11-04T02-31-38-235Z-0b9b46/manifest.json` | +0 / -2006 |
| C0147 | `docs/refactor/HP01/2026-11-04T02-31-38-235Z-0b9b46/source-snapshot.json` | +0 / -1996 |
| C0148 | `docs/refactor/HP01/2026-11-04T02-31-38-235Z-0b9b46/summary.json` | +0 / -48 |
| C0149 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/active-admission-limits.json` | +0 / -148 |
| C0150 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/cleanup.json` | +0 / -6 |
| C0151 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/deployed-billing.json` | +0 / -10 |
| C0152 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/deployed-halfclose.json` | +0 / -7 |
| C0153 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/deployed-payload.json` | +0 / -7 |
| C0154 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/guard-audit.json` | +0 / -29 |
| C0155 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/ownership.json` | +0 / -33 |
| C0156 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/release.json` | +0 / -2004 |
| C0157 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/runtime-audit.json` | +0 / -195 |
| C0158 | `docs/refactor/HP01/2026-11-04T02-33-50-101Z-284fda/summary.json` | +0 / -20 |
| C0159 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/billing.json` | +0 / -17 |
| C0160 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/cleanup.json` | +0 / -6 |
| C0161 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/criteria.json` | +0 / -15 |
| C0162 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/load-source.json` | +0 / -5 |
| C0163 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/measurement.json` | +0 / -44 |
| C0164 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/ownership.json` | +0 / -6 |
| C0165 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/runtime-audit.json` | +0 / -193 |
| C0166 | `docs/refactor/HP01/2026-11-04T02-37-06-131Z-b83817/summary.json` | +0 / -14 |
| C0167 | `docs/refactor/HP01/2026-11-04T02-38-57-538Z-cca4ee/acceptance.json` | +0 / -196 |
| C0168 | `docs/refactor/HP01/2026-11-04T02-38-57-538Z-cca4ee/ledger-audit.json` | +0 / -68 |
| C0169 | `docs/refactor/HP01/2026-11-04T02-38-57-538Z-cca4ee/summary.json` | +0 / -38 |
| C0170 | `docs/refactor/HP01/PROGRESS.md` | +0 / -9 |
| C0171 | `docs/refactor/HP01/RESULTS.md` | +0 / -49 |
| C0172 | `docs/refactor/HP01/final-latest.json` | +0 / -3 |
| C0173 | `docs/refactor/HP01/latest.json` | +0 / -3 |
| C0174 | `docs/refactor/HP01/quality-latest.json` | +0 / -3 |
| C0175 | `docs/refactor/HP02/2026-11-04T02-47-09-588Z-0c7caa/linux-tests.json` | +0 / -33 |
| C0176 | `docs/refactor/HP02/2026-11-04T02-47-09-588Z-0c7caa/manifest.json` | +0 / -2009 |
| C0177 | `docs/refactor/HP02/2026-11-04T02-47-09-588Z-0c7caa/source-snapshot.json` | +0 / -1996 |
| C0178 | `docs/refactor/HP02/2026-11-04T02-47-09-588Z-0c7caa/summary.json` | +0 / -41 |
| C0179 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/active-admission-limits.json` | +0 / -148 |
| C0180 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/cleanup.json` | +0 / -6 |
| C0181 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/deployed-billing.json` | +0 / -10 |
| C0182 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/deployed-halfclose.json` | +0 / -7 |
| C0183 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/deployed-payload.json` | +0 / -7 |
| C0184 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/guard-audit.json` | +0 / -29 |
| C0185 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/ownership.json` | +0 / -33 |
| C0186 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/release.json` | +0 / -2004 |
| C0187 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/runtime-audit.json` | +0 / -195 |
| C0188 | `docs/refactor/HP02/2026-11-04T02-48-11-951Z-cafd62/summary.json` | +0 / -22 |
| C0189 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/billing.json` | +0 / -17 |
| C0190 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/cleanup.json` | +0 / -6 |
| C0191 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/criteria.json` | +0 / -15 |
| C0192 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/load-source.json` | +0 / -5 |
| C0193 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/measurement.json` | +0 / -44 |
| C0194 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/ownership.json` | +0 / -6 |
| C0195 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/runtime-audit.json` | +0 / -193 |
| C0196 | `docs/refactor/HP02/2026-11-04T02-50-17-590Z-7ca450/summary.json` | +0 / -14 |
| C0197 | `docs/refactor/HP02/2026-11-04T02-51-28-221Z-5cd5d3/acceptance.json` | +0 / -197 |
| C0198 | `docs/refactor/HP02/2026-11-04T02-51-28-221Z-5cd5d3/dependency-audit.json` | +0 / -26 |
| C0199 | `docs/refactor/HP02/2026-11-04T02-51-28-221Z-5cd5d3/ledger-audit.json` | +0 / -68 |
| C0200 | `docs/refactor/HP02/2026-11-04T02-51-28-221Z-5cd5d3/summary.json` | +0 / -38 |
| C0201 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/.gitignore` | +0 / -3 |
| C0202 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/cleanup.json` | +0 / -5 |
| C0203 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/manifest.json` | +0 / -361 |
| C0204 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/measurements.json` | +0 / -119 |
| C0205 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/nic-after.json` | +0 / -123 |
| C0206 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/ownership.json` | +0 / -13 |
| C0207 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/runtime-audit.json` | +0 / -193 |
| C0208 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/summary.json` | +0 / -20 |
| C0209 | `docs/refactor/HP02/2026-11-04T02-55-55-279Z-1dfa13/tools.json` | +0 / -34 |
| C0210 | `docs/refactor/HP02/PROGRESS.md` | +0 / -9 |
| C0211 | `docs/refactor/HP02/RESULTS.md` | +0 / -56 |
| C0212 | `docs/refactor/HP02/UDP_SINGLE_RESULTS.md` | +0 / -22 |
| C0213 | `docs/refactor/HP02/final-latest.json` | +0 / -3 |
| C0214 | `docs/refactor/HP02/latest.json` | +0 / -3 |
| C0215 | `docs/refactor/HP02/peak-udp-once-latest.json` | +0 / -3 |
| C0216 | `docs/refactor/HP02/quality-latest.json` | +0 / -3 |
| C0217 | `docs/refactor/HP03/2026-11-04T03-04-40-845Z-88747d/linux-tests.json` | +0 / -47 |
| C0218 | `docs/refactor/HP03/2026-11-04T03-04-40-845Z-88747d/manifest.json` | +0 / -2030 |
| C0219 | `docs/refactor/HP03/2026-11-04T03-04-40-845Z-88747d/source-snapshot.json` | +0 / -2016 |
| C0220 | `docs/refactor/HP03/2026-11-04T03-04-40-845Z-88747d/summary.json` | +0 / -55 |
| C0221 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/cleanup.json` | +0 / -6 |
| C0222 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/deployed-billing.json` | +0 / -10 |
| C0223 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/deployed-halfclose.json` | +0 / -7 |
| C0224 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/deployed-payload.json` | +0 / -7 |
| C0225 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/guard-audit.json` | +0 / -29 |
| C0226 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/ownership.json` | +0 / -33 |
| C0227 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/release.json` | +0 / -2024 |
| C0228 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/runtime-audit.json` | +0 / -195 |
| C0229 | `docs/refactor/HP03/2026-11-04T03-07-36-492Z-6dcdbc/summary.json` | +0 / -22 |
| C0230 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/active-admission-limits.json` | +0 / -148 |
| C0231 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/cleanup.json` | +0 / -7 |
| C0232 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/deployed-billing.json` | +0 / -10 |
| C0233 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/deployed-halfclose.json` | +0 / -6 |
| C0234 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/deployed-payload.json` | +0 / -6 |
| C0235 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/diagnostic-states.json` | +0 / -29 |
| C0236 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/guard-audit.json` | +0 / -13 |
| C0237 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/native-diagnostics.json` | +0 / -87 |
| C0238 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/ownership.json` | +0 / -10 |
| C0239 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/plan-protocol-status.json` | +0 / -29 |
| C0240 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/release.json` | +0 / -2024 |
| C0241 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/runtime-audit.json` | +0 / -196 |
| C0242 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/summary.json` | +0 / -17 |
| C0243 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/switch.json` | +0 / -6 |
| C0244 | `docs/refactor/HP03/2026-11-04T03-10-59-768Z-d07cda/traffic-storage-health.json` | +0 / -47 |
| C0245 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/billing.json` | +0 / -17 |
| C0246 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/cleanup.json` | +0 / -6 |
| C0247 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/criteria.json` | +0 / -15 |
| C0248 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/load-source.json` | +0 / -5 |
| C0249 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/measurement.json` | +0 / -44 |
| C0250 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/ownership.json` | +0 / -6 |
| C0251 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/runtime-audit.json` | +0 / -193 |
| C0252 | `docs/refactor/HP03/2026-11-04T03-12-53-761Z-2d1031/summary.json` | +0 / -14 |
| C0253 | `docs/refactor/HP03/2026-11-04T03-13-58-920Z-6e8b9b/acceptance.json` | +0 / -197 |
| C0254 | `docs/refactor/HP03/2026-11-04T03-13-58-920Z-6e8b9b/cache-observation.json` | +0 / -12 |
| C0255 | `docs/refactor/HP03/2026-11-04T03-13-58-920Z-6e8b9b/dependency-audit.json` | +0 / -26 |
| C0256 | `docs/refactor/HP03/2026-11-04T03-13-58-920Z-6e8b9b/ledger-audit.json` | +0 / -68 |
| C0257 | `docs/refactor/HP03/2026-11-04T03-13-58-920Z-6e8b9b/summary.json` | +0 / -37 |
| C0258 | `docs/refactor/HP03/RESULTS.md` | +0 / -15 |
| C0259 | `docs/refactor/HP03/final-latest.json` | +0 / -3 |
| C0260 | `docs/refactor/HP03/latest.json` | +0 / -3 |
| C0261 | `docs/refactor/HP03/quality-latest.json` | +0 / -3 |
| C0262 | `docs/refactor/HP04/2026-11-04T03-18-19-460Z-29e40a/failure.json` | +0 / -8 |
| C0263 | `docs/refactor/HP04/2026-11-04T03-18-19-460Z-29e40a/native-tests.json` | +0 / -29 |
| C0264 | `docs/refactor/HP04/2026-11-04T03-18-19-460Z-29e40a/source-snapshot.json` | +0 / -2024 |
| C0265 | `docs/refactor/HP04/2026-11-04T03-19-29-262Z-c54cfc/failure.json` | +0 / -9 |
| C0266 | `docs/refactor/HP04/2026-11-04T03-19-29-262Z-c54cfc/linux-tests.json` | +0 / -12 |
| C0267 | `docs/refactor/HP04/2026-11-04T03-19-29-262Z-c54cfc/native-tests.json` | +0 / -43 |
| C0268 | `docs/refactor/HP04/2026-11-04T03-19-29-262Z-c54cfc/source-snapshot.json` | +0 / -2024 |
| C0269 | `docs/refactor/HP04/2026-11-04T03-22-01-163Z-c9d01e/failure.json` | +0 / -9 |
| C0270 | `docs/refactor/HP04/2026-11-04T03-22-01-163Z-c9d01e/linux-tests.json` | +0 / -12 |
| C0271 | `docs/refactor/HP04/2026-11-04T03-22-01-163Z-c9d01e/native-tests.json` | +0 / -37 |
| C0272 | `docs/refactor/HP04/2026-11-04T03-22-01-163Z-c9d01e/source-snapshot.json` | +0 / -2024 |
| C0273 | `docs/refactor/HP04/2026-11-04T03-25-48-350Z-e298d9/linux-tests.json` | +0 / -12 |
| C0274 | `docs/refactor/HP04/2026-11-04T03-25-48-350Z-e298d9/summary.json` | +0 / -13 |
| C0275 | `docs/refactor/HP04/2026-11-04T03-26-13-276Z-4fafae/linux-tests.json` | +0 / -47 |
| C0276 | `docs/refactor/HP04/2026-11-04T03-26-13-276Z-4fafae/manifest.json` | +0 / -2037 |
| C0277 | `docs/refactor/HP04/2026-11-04T03-26-13-276Z-4fafae/native-tests.json` | +0 / -37 |
| C0278 | `docs/refactor/HP04/2026-11-04T03-26-13-276Z-4fafae/source-snapshot.json` | +0 / -2024 |
| C0279 | `docs/refactor/HP04/2026-11-04T03-26-13-276Z-4fafae/summary.json` | +0 / -87 |
| C0280 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/cleanup.json` | +0 / -6 |
| C0281 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/deployed-billing.json` | +0 / -10 |
| C0282 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/deployed-halfclose.json` | +0 / -7 |
| C0283 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/deployed-payload.json` | +0 / -7 |
| C0284 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/guard-audit.json` | +0 / -29 |
| C0285 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/ownership.json` | +0 / -33 |
| C0286 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/release.json` | +0 / -2032 |
| C0287 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/runtime-audit.json` | +0 / -195 |
| C0288 | `docs/refactor/HP04/2026-11-04T03-27-57-570Z-6cd0b9/summary.json` | +0 / -22 |
| C0289 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/active-admission-limits.json` | +0 / -148 |
| C0290 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/cleanup.json` | +0 / -7 |
| C0291 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/deployed-billing.json` | +0 / -10 |
| C0292 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/deployed-halfclose.json` | +0 / -6 |
| C0293 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/deployed-payload.json` | +0 / -6 |
| C0294 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/diagnostic-states.json` | +0 / -29 |
| C0295 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/guard-audit.json` | +0 / -13 |
| C0296 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/native-diagnostics.json` | +0 / -138 |
| C0297 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/ownership.json` | +0 / -10 |
| C0298 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/plan-protocol-status.json` | +0 / -29 |
| C0299 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/release.json` | +0 / -2032 |
| C0300 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/runtime-audit.json` | +0 / -196 |
| C0301 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/summary.json` | +0 / -17 |
| C0302 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/switch.json` | +0 / -6 |
| C0303 | `docs/refactor/HP04/2026-11-04T03-29-55-027Z-d460c1/traffic-storage-health.json` | +0 / -47 |
| C0304 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/billing.json` | +0 / -17 |
| C0305 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/cleanup.json` | +0 / -6 |
| C0306 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/criteria.json` | +0 / -15 |
| C0307 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/load-source.json` | +0 / -5 |
| C0308 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/measurement.json` | +0 / -44 |
| C0309 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/ownership.json` | +0 / -6 |
| C0310 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/runtime-audit.json` | +0 / -193 |
| C0311 | `docs/refactor/HP04/2026-11-04T03-32-41-280Z-557d4e/summary.json` | +0 / -14 |
| C0312 | `docs/refactor/HP04/2026-11-04T03-33-27-904Z-c4ddd4/acceptance.json` | +0 / -197 |
| C0313 | `docs/refactor/HP04/2026-11-04T03-33-27-904Z-c4ddd4/dependency-audit.json` | +0 / -26 |
| C0314 | `docs/refactor/HP04/2026-11-04T03-33-27-904Z-c4ddd4/ledger-audit.json` | +0 / -68 |
| C0315 | `docs/refactor/HP04/2026-11-04T03-33-27-904Z-c4ddd4/summary.json` | +0 / -39 |
| C0316 | `docs/refactor/HP04/2026-11-04T03-35-19-787Z-71d75a/linux-tests.json` | +0 / -47 |
| C0317 | `docs/refactor/HP04/2026-11-04T03-35-19-787Z-71d75a/manifest.json` | +0 / -2041 |
| C0318 | `docs/refactor/HP04/2026-11-04T03-35-19-787Z-71d75a/native-tests.json` | +0 / -37 |
| C0319 | `docs/refactor/HP04/2026-11-04T03-35-19-787Z-71d75a/source-snapshot.json` | +0 / -2028 |
| C0320 | `docs/refactor/HP04/2026-11-04T03-35-19-787Z-71d75a/summary.json` | +0 / -87 |
| C0321 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/cleanup.json` | +0 / -6 |
| C0322 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/failure.json` | +0 / -4 |
| C0323 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/guard-audit.json` | +0 / -29 |
| C0324 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/ownership.json` | +0 / -33 |
| C0325 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/release.json` | +0 / -2036 |
| C0326 | `docs/refactor/HP04/2026-11-04T06-31-26-124Z-6e8cf2/timeout-fixture-cleanup.json` | +0 / -15 |
| C0327 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/cleanup.json` | +0 / -6 |
| C0328 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/deployed-billing.json` | +0 / -10 |
| C0329 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/deployed-halfclose.json` | +0 / -7 |
| C0330 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/deployed-payload.json` | +0 / -7 |
| C0331 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/guard-audit.json` | +0 / -29 |
| C0332 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/ownership.json` | +0 / -33 |
| C0333 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/release.json` | +0 / -2036 |
| C0334 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/runtime-audit.json` | +0 / -195 |
| C0335 | `docs/refactor/HP04/2026-11-04T06-42-28-088Z-0d5825/summary.json` | +0 / -22 |
| C0336 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/active-admission-limits.json` | +0 / -148 |
| C0337 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/cleanup.json` | +0 / -7 |
| C0338 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/deployed-billing.json` | +0 / -10 |
| C0339 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/deployed-halfclose.json` | +0 / -6 |
| C0340 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/deployed-payload.json` | +0 / -6 |
| C0341 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/diagnostic-states.json` | +0 / -29 |
| C0342 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/guard-audit.json` | +0 / -13 |
| C0343 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/native-diagnostics.json` | +0 / -123 |
| C0344 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/ownership.json` | +0 / -10 |
| C0345 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/plan-protocol-status.json` | +0 / -29 |
| C0346 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/release.json` | +0 / -2036 |
| C0347 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/runtime-audit.json` | +0 / -196 |
| C0348 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/summary.json` | +0 / -17 |
| C0349 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/switch.json` | +0 / -6 |
| C0350 | `docs/refactor/HP04/2026-11-04T06-44-59-308Z-3af960/traffic-storage-health.json` | +0 / -47 |
| C0351 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/billing.json` | +0 / -17 |
| C0352 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/cleanup.json` | +0 / -6 |
| C0353 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/criteria.json` | +0 / -15 |
| C0354 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/load-source.json` | +0 / -5 |
| C0355 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/measurement.json` | +0 / -44 |
| C0356 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/ownership.json` | +0 / -6 |
| C0357 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/runtime-audit.json` | +0 / -193 |
| C0358 | `docs/refactor/HP04/2026-11-04T06-48-08-329Z-7e9ee0/summary.json` | +0 / -14 |
| C0359 | `docs/refactor/HP04/2026-11-04T06-49-57-980Z-32a13c/acceptance.json` | +0 / -197 |
| C0360 | `docs/refactor/HP04/2026-11-04T06-49-57-980Z-32a13c/dependency-audit.json` | +0 / -26 |
| C0361 | `docs/refactor/HP04/2026-11-04T06-49-57-980Z-32a13c/ledger-audit.json` | +0 / -68 |
| C0362 | `docs/refactor/HP04/2026-11-04T06-49-57-980Z-32a13c/summary.json` | +0 / -39 |
| C0363 | `docs/refactor/HP04/A_RESULTS.md` | +0 / -15 |
| C0364 | `docs/refactor/HP04/B_RESULTS.md` | +0 / -15 |
| C0365 | `docs/refactor/HP04/PROGRESS.md` | +0 / -3 |
| C0366 | `docs/refactor/HP04/a-final-latest.json` | +0 / -3 |
| C0367 | `docs/refactor/HP04/a-release-latest.json` | +0 / -3 |
| C0368 | `docs/refactor/HP04/b-final-latest.json` | +0 / -3 |
| C0369 | `docs/refactor/HP04/final-latest.json` | +0 / -3 |
| C0370 | `docs/refactor/HP04/latest.json` | +0 / -3 |
| C0371 | `docs/refactor/HP04/quality-latest.json` | +0 / -3 |
| C0372 | `docs/refactor/HP05/2026-11-04T06-56-34-291Z-1b9778/failure.json` | +0 / -7 |
| C0373 | `docs/refactor/HP05/2026-11-04T06-56-44-698Z-f05acc/failure.json` | +0 / -7 |
| C0374 | `docs/refactor/HP05/2026-11-04T06-56-44-698Z-f05acc/linux-tests.json` | +0 / -12 |
| C0375 | `docs/refactor/HP05/2026-11-04T06-57-03-979Z-be9b37/linux-tests.json` | +0 / -12 |
| C0376 | `docs/refactor/HP05/2026-11-04T06-57-03-979Z-be9b37/summary.json` | +0 / -13 |
| C0377 | `docs/refactor/HP05/2026-11-04T06-58-44-698Z-e7e695/linux-tests.json` | +0 / -58 |
| C0378 | `docs/refactor/HP05/2026-11-04T06-58-44-698Z-e7e695/manifest.json` | +0 / -2045 |
| C0379 | `docs/refactor/HP05/2026-11-04T06-58-44-698Z-e7e695/native-tests.json` | +0 / -45 |
| C0380 | `docs/refactor/HP05/2026-11-04T06-58-44-698Z-e7e695/source-snapshot.json` | +0 / -2032 |
| C0381 | `docs/refactor/HP05/2026-11-04T06-58-44-698Z-e7e695/summary.json` | +0 / -106 |
| C0382 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/active-admission-limits.json` | +0 / -148 |
| C0383 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/cleanup.json` | +0 / -6 |
| C0384 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/deployed-billing.json` | +0 / -10 |
| C0385 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/deployed-halfclose.json` | +0 / -7 |
| C0386 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/deployed-payload.json` | +0 / -7 |
| C0387 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/guard-audit.json` | +0 / -29 |
| C0388 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/ownership.json` | +0 / -33 |
| C0389 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/release.json` | +0 / -2041 |
| C0390 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/runtime-audit.json` | +0 / -195 |
| C0391 | `docs/refactor/HP05/2026-11-04T07-03-21-729Z-e492e2/summary.json` | +0 / -22 |
| C0392 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/billing.json` | +0 / -17 |
| C0393 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/cleanup.json` | +0 / -6 |
| C0394 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/criteria.json` | +0 / -15 |
| C0395 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/load-source.json` | +0 / -5 |
| C0396 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/measurement.json` | +0 / -44 |
| C0397 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/ownership.json` | +0 / -6 |
| C0398 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/runtime-audit.json` | +0 / -193 |
| C0399 | `docs/refactor/HP05/2026-11-04T07-07-08-526Z-97d680/summary.json` | +0 / -14 |
| C0400 | `docs/refactor/HP05/2026-11-04T07-09-45-620Z-b78e7f/acceptance.json` | +0 / -197 |
| C0401 | `docs/refactor/HP05/2026-11-04T07-09-45-620Z-b78e7f/dependency-audit.json` | +0 / -26 |
| C0402 | `docs/refactor/HP05/2026-11-04T07-09-45-620Z-b78e7f/ledger-audit.json` | +0 / -68 |
| C0403 | `docs/refactor/HP05/2026-11-04T07-09-45-620Z-b78e7f/summary.json` | +0 / -39 |
| C0404 | `docs/refactor/HP05/RESULTS.md` | +0 / -13 |
| C0405 | `docs/refactor/HP05/final-latest.json` | +0 / -3 |
| C0406 | `docs/refactor/HP05/latest.json` | +0 / -3 |
| C0407 | `docs/refactor/HP05/quality-latest.json` | +0 / -3 |
| C0408 | `docs/refactor/HP06/2026-11-04T07-12-27-932Z-99ed01/cleanup.json` | +0 / -7 |
| C0409 | `docs/refactor/HP06/2026-11-04T07-12-27-932Z-99ed01/failure.json` | +0 / -8 |
| C0410 | `docs/refactor/HP06/2026-11-04T07-12-27-932Z-99ed01/guard-audit.json` | +0 / -4 |
| C0411 | `docs/refactor/HP06/2026-11-04T07-12-27-932Z-99ed01/manifest.json` | +0 / -384 |
| C0412 | `docs/refactor/HP06/2026-11-04T07-12-27-932Z-99ed01/ownership.json` | +0 / -13 |
| C0413 | `docs/refactor/HP06/2026-11-04T07-16-48-838Z-5b4b24/cleanup.json` | +0 / -7 |
| C0414 | `docs/refactor/HP06/2026-11-04T07-16-48-838Z-5b4b24/failure.json` | +0 / -8 |
| C0415 | `docs/refactor/HP06/2026-11-04T07-16-48-838Z-5b4b24/guard-audit.json` | +0 / -4 |
| C0416 | `docs/refactor/HP06/2026-11-04T07-16-48-838Z-5b4b24/manifest.json` | +0 / -384 |
| C0417 | `docs/refactor/HP06/2026-11-04T07-16-48-838Z-5b4b24/ownership.json` | +0 / -62 |
| C0418 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/before-load.json` | +0 / -2022 |
| C0419 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/cleanup.json` | +0 / -7 |
| C0420 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/client-result.json` | +0 / -1547 |
| C0421 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/guard-audit.json` | +0 / -4 |
| C0422 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/manifest.json` | +0 / -384 |
| C0423 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/metrics.json` | +0 / -56 |
| C0424 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/ownership.json` | +0 / -66 |
| C0425 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/progress.json` | +0 / -12 |
| C0426 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/runtime-audit.json` | +0 / -192 |
| C0427 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/source-archives.json` | +0 / -25 |
| C0428 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/summary.json` | +0 / -69 |
| C0429 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/target-final.json` | +0 / -79 |
| C0430 | `docs/refactor/HP06/2026-11-04T07-19-16-963Z-e41f53/warmup.json` | +0 / -5 |
| C0431 | `docs/refactor/HP06/2026-11-04T07-34-21-104Z-677f1b/manifest.json` | +0 / -79 |
| C0432 | `docs/refactor/HP06/2026-11-04T07-34-21-104Z-677f1b/measurements.json` | +0 / -1588 |
| C0433 | `docs/refactor/HP06/2026-11-04T07-34-21-104Z-677f1b/summary.json` | +0 / -13 |
| C0434 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/.gitignore` | +0 / -3 |
| C0435 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/cleanup.json` | +0 / -5 |
| C0436 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/manifest.json` | +0 / -361 |
| C0437 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/measurements.json` | +0 / -137 |
| C0438 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/nic-after.json` | +0 / -123 |
| C0439 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/ownership.json` | +0 / -5 |
| C0440 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/runtime-audit.json` | +0 / -193 |
| C0441 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/summary.json` | +0 / -20 |
| C0442 | `docs/refactor/HP06/2026-11-04T07-34-21-325Z-daabf4/tools.json` | +0 / -34 |
| C0443 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/.gitignore` | +0 / -3 |
| C0444 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/cleanup.json` | +0 / -5 |
| C0445 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/manifest.json` | +0 / -359 |
| C0446 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/measurements.json` | +0 / -86 |
| C0447 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/nic-after.json` | +0 / -123 |
| C0448 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/ownership.json` | +0 / -13 |
| C0449 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/runtime-audit.json` | +0 / -193 |
| C0450 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/summary.json` | +0 / -20 |
| C0451 | `docs/refactor/HP06/2026-11-04T07-35-13-254Z-6ca88e/tools.json` | +0 / -34 |
| C0452 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/.gitignore` | +0 / -3 |
| C0453 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/cleanup.json` | +0 / -5 |
| C0454 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/manifest.json` | +0 / -359 |
| C0455 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/measurements.json` | +0 / -86 |
| C0456 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/nic-after.json` | +0 / -123 |
| C0457 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/ownership.json` | +0 / -13 |
| C0458 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/runtime-audit.json` | +0 / -193 |
| C0459 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/summary.json` | +0 / -20 |
| C0460 | `docs/refactor/HP06/2026-11-04T07-36-29-995Z-711612/tools.json` | +0 / -34 |
| C0461 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/.gitignore` | +0 / -3 |
| C0462 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/cleanup.json` | +0 / -5 |
| C0463 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/manifest.json` | +0 / -361 |
| C0464 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/measurements.json` | +0 / -106 |
| C0465 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/nic-after.json` | +0 / -123 |
| C0466 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/ownership.json` | +0 / -13 |
| C0467 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/runtime-audit.json` | +0 / -193 |
| C0468 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/summary.json` | +0 / -20 |
| C0469 | `docs/refactor/HP06/2026-11-04T07-37-40-619Z-3a2d06/tools.json` | +0 / -34 |
| C0470 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/.gitignore` | +0 / -3 |
| C0471 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/cleanup.json` | +0 / -5 |
| C0472 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/manifest.json` | +0 / -361 |
| C0473 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/measurements.json` | +0 / -143 |
| C0474 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/nic-after.json` | +0 / -123 |
| C0475 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/ownership.json` | +0 / -13 |
| C0476 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/runtime-audit.json` | +0 / -193 |
| C0477 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/summary.json` | +0 / -20 |
| C0478 | `docs/refactor/HP06/2026-11-04T07-38-58-052Z-4d6430/tools.json` | +0 / -34 |
| C0479 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/.gitignore` | +0 / -3 |
| C0480 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/cleanup.json` | +0 / -5 |
| C0481 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/manifest.json` | +0 / -359 |
| C0482 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/measurements.json` | +0 / -86 |
| C0483 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/nic-after.json` | +0 / -123 |
| C0484 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/ownership.json` | +0 / -13 |
| C0485 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/runtime-audit.json` | +0 / -193 |
| C0486 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/summary.json` | +0 / -20 |
| C0487 | `docs/refactor/HP06/2026-11-04T07-40-10-018Z-82e6e5/tools.json` | +0 / -34 |
| C0488 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/.gitignore` | +0 / -3 |
| C0489 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/cleanup.json` | +0 / -5 |
| C0490 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/manifest.json` | +0 / -359 |
| C0491 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/measurements.json` | +0 / -86 |
| C0492 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/nic-after.json` | +0 / -123 |
| C0493 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/ownership.json` | +0 / -13 |
| C0494 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/runtime-audit.json` | +0 / -193 |
| C0495 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/summary.json` | +0 / -20 |
| C0496 | `docs/refactor/HP06/2026-11-04T07-41-23-956Z-4212d1/tools.json` | +0 / -34 |
| C0497 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/.gitignore` | +0 / -3 |
| C0498 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/cleanup.json` | +0 / -5 |
| C0499 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/manifest.json` | +0 / -361 |
| C0500 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/measurements.json` | +0 / -106 |
| C0501 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/nic-after.json` | +0 / -123 |
| C0502 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/ownership.json` | +0 / -13 |
| C0503 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/runtime-audit.json` | +0 / -193 |
| C0504 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/summary.json` | +0 / -20 |
| C0505 | `docs/refactor/HP06/2026-11-04T07-42-35-541Z-2fedca/tools.json` | +0 / -34 |
| C0506 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/.gitignore` | +0 / -3 |
| C0507 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/cleanup.json` | +0 / -5 |
| C0508 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/manifest.json` | +0 / -361 |
| C0509 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/measurements.json` | +0 / -143 |
| C0510 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/nic-after.json` | +0 / -123 |
| C0511 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/ownership.json` | +0 / -13 |
| C0512 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/runtime-audit.json` | +0 / -193 |
| C0513 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/summary.json` | +0 / -20 |
| C0514 | `docs/refactor/HP06/2026-11-04T07-43-47-670Z-3d612c/tools.json` | +0 / -34 |
| C0515 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/.gitignore` | +0 / -3 |
| C0516 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/cleanup.json` | +0 / -5 |
| C0517 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/manifest.json` | +0 / -359 |
| C0518 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/measurements.json` | +0 / -86 |
| C0519 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/nic-after.json` | +0 / -123 |
| C0520 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/ownership.json` | +0 / -13 |
| C0521 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/runtime-audit.json` | +0 / -193 |
| C0522 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/summary.json` | +0 / -20 |
| C0523 | `docs/refactor/HP06/2026-11-04T07-44-58-916Z-691061/tools.json` | +0 / -34 |
| C0524 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/.gitignore` | +0 / -3 |
| C0525 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/cleanup.json` | +0 / -5 |
| C0526 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/manifest.json` | +0 / -359 |
| C0527 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/measurements.json` | +0 / -86 |
| C0528 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/nic-after.json` | +0 / -123 |
| C0529 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/ownership.json` | +0 / -13 |
| C0530 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/runtime-audit.json` | +0 / -193 |
| C0531 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/summary.json` | +0 / -20 |
| C0532 | `docs/refactor/HP06/2026-11-04T07-46-10-839Z-f6c64f/tools.json` | +0 / -34 |
| C0533 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/.gitignore` | +0 / -3 |
| C0534 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/cleanup.json` | +0 / -5 |
| C0535 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/manifest.json` | +0 / -361 |
| C0536 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/measurements.json` | +0 / -106 |
| C0537 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/nic-after.json` | +0 / -123 |
| C0538 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/ownership.json` | +0 / -13 |
| C0539 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/runtime-audit.json` | +0 / -193 |
| C0540 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/summary.json` | +0 / -20 |
| C0541 | `docs/refactor/HP06/2026-11-04T07-47-28-454Z-d6ef0d/tools.json` | +0 / -34 |
| C0542 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/.gitignore` | +0 / -3 |
| C0543 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/cleanup.json` | +0 / -5 |
| C0544 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/manifest.json` | +0 / -361 |
| C0545 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/measurements.json` | +0 / -143 |
| C0546 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/nic-after.json` | +0 / -123 |
| C0547 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/ownership.json` | +0 / -13 |
| C0548 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/runtime-audit.json` | +0 / -193 |
| C0549 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/summary.json` | +0 / -20 |
| C0550 | `docs/refactor/HP06/2026-11-04T07-48-39-412Z-530468/tools.json` | +0 / -34 |
| C0551 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/.gitignore` | +0 / -3 |
| C0552 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/cleanup.json` | +0 / -5 |
| C0553 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/manifest.json` | +0 / -359 |
| C0554 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/measurements.json` | +0 / -86 |
| C0555 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/nic-after.json` | +0 / -123 |
| C0556 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/ownership.json` | +0 / -13 |
| C0557 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/runtime-audit.json` | +0 / -193 |
| C0558 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/summary.json` | +0 / -20 |
| C0559 | `docs/refactor/HP06/2026-11-04T07-49-48-481Z-d6f0d2/tools.json` | +0 / -34 |
| C0560 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/.gitignore` | +0 / -3 |
| C0561 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/cleanup.json` | +0 / -5 |
| C0562 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/manifest.json` | +0 / -359 |
| C0563 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/measurements.json` | +0 / -86 |
| C0564 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/nic-after.json` | +0 / -123 |
| C0565 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/ownership.json` | +0 / -13 |
| C0566 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/runtime-audit.json` | +0 / -193 |
| C0567 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/summary.json` | +0 / -20 |
| C0568 | `docs/refactor/HP06/2026-11-04T07-51-00-598Z-8b549a/tools.json` | +0 / -34 |
| C0569 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/.gitignore` | +0 / -3 |
| C0570 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/cleanup.json` | +0 / -5 |
| C0571 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/manifest.json` | +0 / -361 |
| C0572 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/measurements.json` | +0 / -106 |
| C0573 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/nic-after.json` | +0 / -123 |
| C0574 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/ownership.json` | +0 / -13 |
| C0575 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/runtime-audit.json` | +0 / -193 |
| C0576 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/summary.json` | +0 / -20 |
| C0577 | `docs/refactor/HP06/2026-11-04T07-52-15-892Z-3c908c/tools.json` | +0 / -34 |
| C0578 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/.gitignore` | +0 / -3 |
| C0579 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/cleanup.json` | +0 / -5 |
| C0580 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/manifest.json` | +0 / -361 |
| C0581 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/measurements.json` | +0 / -143 |
| C0582 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/nic-after.json` | +0 / -123 |
| C0583 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/ownership.json` | +0 / -13 |
| C0584 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/runtime-audit.json` | +0 / -193 |
| C0585 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/summary.json` | +0 / -20 |
| C0586 | `docs/refactor/HP06/2026-11-04T07-53-33-416Z-7976ba/tools.json` | +0 / -34 |
| C0587 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/before-load.json` | +0 / -2022 |
| C0588 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/cleanup.json` | +0 / -7 |
| C0589 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/client-result.json` | +0 / -5531 |
| C0590 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/guard-audit.json` | +0 / -4 |
| C0591 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/loss-localization.json` | +0 / -663 |
| C0592 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/manifest.json` | +0 / -384 |
| C0593 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/metrics.json` | +0 / -57 |
| C0594 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/original-states.json` | +0 / -1149 |
| C0595 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/ownership.json` | +0 / -66 |
| C0596 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/progress.json` | +0 / -12 |
| C0597 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/resource-audit.json` | +0 / -143 |
| C0598 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/runtime-audit.json` | +0 / -192 |
| C0599 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/source-archives.json` | +0 / -25 |
| C0600 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/summary.json` | +0 / -70 |
| C0601 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/target-final.json` | +0 / -79 |
| C0602 | `docs/refactor/HP06/2026-11-04T07-55-30-590Z-00166d/warmup.json` | +0 / -5 |
| C0603 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/before-load.json` | +0 / -2022 |
| C0604 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/cleanup.json` | +0 / -7 |
| C0605 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/client-result.json` | +0 / -1547 |
| C0606 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/events.json` | +0 / -64 |
| C0607 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/failure.json` | +0 / -11 |
| C0608 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/guard-audit.json` | +0 / -13 |
| C0609 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/manifest.json` | +0 / -384 |
| C0610 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/metrics.json` | +0 / -137 |
| C0611 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/original-states.json` | +0 / -1149 |
| C0612 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/ownership.json` | +0 / -71 |
| C0613 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/progress.json` | +0 / -12 |
| C0614 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/resource-audit.json` | +0 / -143 |
| C0615 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/rollback-upgrade-1-restore.json` | +0 / -6 |
| C0616 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/rollback-upgrade-1-upgrade.json` | +0 / -6 |
| C0617 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/rollback-upgrade-2-restore.json` | +0 / -6 |
| C0618 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/rollback-upgrade-2-upgrade.json` | +0 / -6 |
| C0619 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/source-archives.json` | +0 / -25 |
| C0620 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/target-final.json` | +0 / -135 |
| C0621 | `docs/refactor/HP06/2026-11-04T07-59-21-387Z-90bc09/warmup.json` | +0 / -5 |
| C0622 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/before-load.json` | +0 / -2022 |
| C0623 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/cleanup.json` | +0 / -7 |
| C0624 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/client-result.json` | +0 / -1547 |
| C0625 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/events.json` | +0 / -64 |
| C0626 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/guard-audit.json` | +0 / -13 |
| C0627 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/manifest.json` | +0 / -385 |
| C0628 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/metrics.json` | +0 / -137 |
| C0629 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/original-states.json` | +0 / -1149 |
| C0630 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/ownership.json` | +0 / -71 |
| C0631 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/progress.json` | +0 / -12 |
| C0632 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/recovery-details.json` | +0 / -83 |
| C0633 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/resource-audit.json` | +0 / -143 |
| C0634 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rollback-upgrade-1-restore.json` | +0 / -6 |
| C0635 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rollback-upgrade-1-upgrade.json` | +0 / -6 |
| C0636 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rollback-upgrade-2-restore.json` | +0 / -6 |
| C0637 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rollback-upgrade-2-upgrade.json` | +0 / -6 |
| C0638 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rules-1-batch.json` | +0 / -40 |
| C0639 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/rules-2-batch.json` | +0 / -40 |
| C0640 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/runtime-audit.json` | +0 / -192 |
| C0641 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/source-archives.json` | +0 / -25 |
| C0642 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/summary.json` | +0 / -150 |
| C0643 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/target-final.json` | +0 / -135 |
| C0644 | `docs/refactor/HP06/2026-11-04T08-08-46-595Z-967135/warmup.json` | +0 / -5 |
| C0645 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/cleanup.json` | +0 / -7 |
| C0646 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/failure.json` | +0 / -7 |
| C0647 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/guard-audit.json` | +0 / -4 |
| C0648 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/manifest.json` | +0 / -385 |
| C0649 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/original-states.json` | +0 / -1149 |
| C0650 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/ownership.json` | +0 / -20 |
| C0651 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/resource-audit.json` | +0 / -143 |
| C0652 | `docs/refactor/HP06/2026-11-04T08-17-19-988Z-0b3f73/source-archives.json` | +0 / -25 |
| C0653 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/.gitignore` | +0 / -1 |
| C0654 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/before-load.json` | +0 / -2022 |
| C0655 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/cleanup.json` | +0 / -7 |
| C0656 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/failure.json` | +0 / -6 |
| C0657 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/guard-audit.json` | +0 / -4 |
| C0658 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/manifest.json` | +0 / -385 |
| C0659 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/original-states.json` | +0 / -1149 |
| C0660 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/ownership.json` | +0 / -66 |
| C0661 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/progress.json` | +0 / -12 |
| C0662 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/resource-audit.json` | +0 / -143 |
| C0663 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/source-archives.json` | +0 / -25 |
| C0664 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/stop-audit.json` | +0 / -195 |
| C0665 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/summary.json` | +0 / -10 |
| C0666 | `docs/refactor/HP06/2026-11-04T08-18-12-872Z-057f1e/warmup.json` | +0 / -5 |
| C0667 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/.gitignore` | +0 / -3 |
| C0668 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/cleanup.json` | +0 / -5 |
| C0669 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/manifest.json` | +0 / -363 |
| C0670 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/measurements.json` | +0 / -125 |
| C0671 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/nic-after.json` | +0 / -123 |
| C0672 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/ownership.json` | +0 / -5 |
| C0673 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/runtime-audit.json` | +0 / -193 |
| C0674 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/summary.json` | +0 / -22 |
| C0675 | `docs/refactor/HP06/2026-11-04T09-04-41-030Z-e9950a/tools.json` | +0 / -34 |
| C0676 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/.gitignore` | +0 / -3 |
| C0677 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/cleanup.json` | +0 / -5 |
| C0678 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/manifest.json` | +0 / -363 |
| C0679 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/measurements.json` | +0 / -125 |
| C0680 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/nic-after.json` | +0 / -123 |
| C0681 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/ownership.json` | +0 / -13 |
| C0682 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/runtime-audit.json` | +0 / -193 |
| C0683 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/summary.json` | +0 / -22 |
| C0684 | `docs/refactor/HP06/2026-11-04T09-07-45-901Z-7dc085/tools.json` | +0 / -34 |
| C0685 | `docs/refactor/HP06/2026-11-04T09-09-41-285Z-4494f1/baseline-code-identity.json` | +0 / -112 |
| C0686 | `docs/refactor/HP06/2026-11-04T09-09-41-285Z-4494f1/build.json` | +0 / -22 |
| C0687 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/cleanup.json` | +0 / -7 |
| C0688 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/guard-audit.json` | +0 / -21 |
| C0689 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/helper-source-archives.json` | +0 / -36 |
| C0690 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/manifest.json` | +0 / -2371 |
| C0691 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/measurements.json` | +0 / -920 |
| C0692 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/ownership.json` | +0 / -24 |
| C0693 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/profile-analysis-index.json` | +0 / -350 |
| C0694 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/restore-egress.json` | +0 / -6 |
| C0695 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/restore-ingress.json` | +0 / -6 |
| C0696 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/runtime-audit.json` | +0 / -193 |
| C0697 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/summary.json` | +0 / -13 |
| C0698 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/switch-egress.json` | +0 / -6 |
| C0699 | `docs/refactor/HP06/2026-11-04T09-11-11-928Z-7eb8b3/switch-ingress.json` | +0 / -6 |
| C0700 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/.gitignore` | +0 / -3 |
| C0701 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/cleanup.json` | +0 / -5 |
| C0702 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/manifest.json` | +0 / -363 |
| C0703 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/measurements.json` | +0 / -125 |
| C0704 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/nic-after.json` | +0 / -123 |
| C0705 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/ownership.json` | +0 / -13 |
| C0706 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/profiles.json` | +0 / -100 |
| C0707 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/runtime-audit.json` | +0 / -193 |
| C0708 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/summary.json` | +0 / -22 |
| C0709 | `docs/refactor/HP06/2026-11-04T09-11-23-860Z-daa37d/tools.json` | +0 / -34 |
| C0710 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/.gitignore` | +0 / -3 |
| C0711 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/cleanup.json` | +0 / -5 |
| C0712 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/manifest.json` | +0 / -363 |
| C0713 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/measurements.json` | +0 / -125 |
| C0714 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/nic-after.json` | +0 / -123 |
| C0715 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/ownership.json` | +0 / -13 |
| C0716 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/profiles.json` | +0 / -100 |
| C0717 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/runtime-audit.json` | +0 / -193 |
| C0718 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/summary.json` | +0 / -22 |
| C0719 | `docs/refactor/HP06/2026-11-04T09-12-39-293Z-584a10/tools.json` | +0 / -34 |
| C0720 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/.gitignore` | +0 / -3 |
| C0721 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/cleanup.json` | +0 / -5 |
| C0722 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/manifest.json` | +0 / -363 |
| C0723 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/measurements.json` | +0 / -125 |
| C0724 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/nic-after.json` | +0 / -123 |
| C0725 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/ownership.json` | +0 / -13 |
| C0726 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/profiles.json` | +0 / -100 |
| C0727 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/runtime-audit.json` | +0 / -193 |
| C0728 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/summary.json` | +0 / -22 |
| C0729 | `docs/refactor/HP06/2026-11-04T09-13-56-678Z-14a277/tools.json` | +0 / -34 |
| C0730 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/.gitignore` | +0 / -3 |
| C0731 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/cleanup.json` | +0 / -5 |
| C0732 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/manifest.json` | +0 / -363 |
| C0733 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/measurements.json` | +0 / -125 |
| C0734 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/nic-after.json` | +0 / -123 |
| C0735 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/ownership.json` | +0 / -13 |
| C0736 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/profiles.json` | +0 / -100 |
| C0737 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/runtime-audit.json` | +0 / -193 |
| C0738 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/summary.json` | +0 / -22 |
| C0739 | `docs/refactor/HP06/2026-11-04T09-15-15-511Z-fc8813/tools.json` | +0 / -34 |
| C0740 | `docs/refactor/HP06/2026-11-04T09-18-18-018Z-81ab8b/baseline-code-identity.json` | +0 / -112 |
| C0741 | `docs/refactor/HP06/2026-11-04T09-18-18-018Z-81ab8b/build.json` | +0 / -23 |
| C0742 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/cleanup.json` | +0 / -7 |
| C0743 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/clock-cost.json` | +0 / -79 |
| C0744 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/final-audit.json` | +0 / -285 |
| C0745 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/guard-audit.json` | +0 / -21 |
| C0746 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/helper-source-archives.json` | +0 / -36 |
| C0747 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/host-virtualization.json` | +0 / -10 |
| C0748 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/hypervisor-readonly.json` | +0 / -55 |
| C0749 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/manifest.json` | +0 / -2371 |
| C0750 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/measurements.json` | +0 / -462 |
| C0751 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/ownership.json` | +0 / -24 |
| C0752 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/profile-analysis-index.json` | +0 / -5492 |
| C0753 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/rdtsc-cost.json` | +0 / -45 |
| C0754 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/restore-egress.json` | +0 / -6 |
| C0755 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/restore-ingress.json` | +0 / -6 |
| C0756 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/runtime-audit.json` | +0 / -193 |
| C0757 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/summary.json` | +0 / -14 |
| C0758 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/switch-egress.json` | +0 / -6 |
| C0759 | `docs/refactor/HP06/2026-11-04T09-18-31-278Z-f0caee/switch-ingress.json` | +0 / -6 |
| C0760 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/.gitignore` | +0 / -3 |
| C0761 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/cleanup.json` | +0 / -5 |
| C0762 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/manifest.json` | +0 / -363 |
| C0763 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/measurements.json` | +0 / -125 |
| C0764 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/nic-after.json` | +0 / -123 |
| C0765 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/ownership.json` | +0 / -13 |
| C0766 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/profiles.json` | +0 / -100 |
| C0767 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/runtime-audit.json` | +0 / -193 |
| C0768 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/summary.json` | +0 / -22 |
| C0769 | `docs/refactor/HP06/2026-11-04T09-18-42-990Z-184dfc/tools.json` | +0 / -34 |
| C0770 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/.gitignore` | +0 / -3 |
| C0771 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/cleanup.json` | +0 / -5 |
| C0772 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/manifest.json` | +0 / -363 |
| C0773 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/measurements.json` | +0 / -125 |
| C0774 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/nic-after.json` | +0 / -123 |
| C0775 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/ownership.json` | +0 / -13 |
| C0776 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/profiles.json` | +0 / -100 |
| C0777 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/runtime-audit.json` | +0 / -193 |
| C0778 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/summary.json` | +0 / -22 |
| C0779 | `docs/refactor/HP06/2026-11-04T09-20-04-419Z-5c5e1d/tools.json` | +0 / -34 |
| C0780 | `docs/refactor/HP06/2026-11-04T12-06-52-689Z-f80ee3/baseline.json` | +0 / -196 |
| C0781 | `docs/refactor/HP06/2026-11-04T12-07-46-830Z-41526f/linux-tests.json` | +0 / -19 |
| C0782 | `docs/refactor/HP06/2026-11-04T12-07-46-830Z-41526f/manifest.json` | +0 / -2055 |
| C0783 | `docs/refactor/HP06/2026-11-04T12-07-46-830Z-41526f/summary.json` | +0 / -24 |
| C0784 | `docs/refactor/HP06/2026-11-04T12-12-21-665Z-d1a793/linux-tests.json` | +0 / -26 |
| C0785 | `docs/refactor/HP06/2026-11-04T12-12-21-665Z-d1a793/manifest.json` | +0 / -2055 |
| C0786 | `docs/refactor/HP06/2026-11-04T12-12-21-665Z-d1a793/summary.json` | +0 / -31 |
| C0787 | `docs/refactor/HP06/2026-11-04T12-13-31-715Z-dd3857/manifest.json` | +0 / -2063 |
| C0788 | `docs/refactor/HP06/2026-11-04T12-13-44-699Z-ff39fb/manifest.json` | +0 / -2063 |
| C0789 | `docs/refactor/HP06/2026-11-04T12-14-04-009Z-af2fde/linux-tests.json` | +0 / -12 |
| C0790 | `docs/refactor/HP06/2026-11-04T12-14-04-009Z-af2fde/manifest.json` | +0 / -2063 |
| C0791 | `docs/refactor/HP06/2026-11-04T12-14-04-009Z-af2fde/summary.json` | +0 / -17 |
| C0792 | `docs/refactor/HP06/2026-11-04T12-16-37-540Z-7eaf2d/linux-tests.json` | +0 / -19 |
| C0793 | `docs/refactor/HP06/2026-11-04T12-16-37-540Z-7eaf2d/manifest.json` | +0 / -2083 |
| C0794 | `docs/refactor/HP06/2026-11-04T12-18-20-778Z-27f35e/linux-tests.json` | +0 / -12 |
| C0795 | `docs/refactor/HP06/2026-11-04T12-18-20-778Z-27f35e/manifest.json` | +0 / -2087 |
| C0796 | `docs/refactor/HP06/2026-11-04T12-18-20-778Z-27f35e/summary.json` | +0 / -17 |
| C0797 | `docs/refactor/HP06/2026-11-04T12-20-54-913Z-8740ea/linux-tests.json` | +0 / -40 |
| C0798 | `docs/refactor/HP06/2026-11-04T12-20-54-913Z-8740ea/manifest.json` | +0 / -2091 |
| C0799 | `docs/refactor/HP06/2026-11-04T12-22-26-844Z-713ec2/linux-tests.json` | +0 / -19 |
| C0800 | `docs/refactor/HP06/2026-11-04T12-22-26-844Z-713ec2/manifest.json` | +0 / -2099 |
| C0801 | `docs/refactor/HP06/2026-11-04T12-22-26-844Z-713ec2/summary.json` | +0 / -24 |
| C0802 | `docs/refactor/HP06/2026-11-04T12-23-46-101Z-61cf28/linux-tests.json` | +0 / -12 |
| C0803 | `docs/refactor/HP06/2026-11-04T12-23-46-101Z-61cf28/manifest.json` | +0 / -2103 |
| C0804 | `docs/refactor/HP06/2026-11-04T12-23-46-101Z-61cf28/summary.json` | +0 / -17 |
| C0805 | `docs/refactor/HP06/2026-11-04T12-25-02-862Z-84ecf7/linux-tests.json` | +0 / -54 |
| C0806 | `docs/refactor/HP06/2026-11-04T12-25-02-862Z-84ecf7/manifest.json` | +0 / -2107 |
| C0807 | `docs/refactor/HP06/2026-11-04T12-25-02-862Z-84ecf7/summary.json` | +0 / -59 |
| C0808 | `docs/refactor/HP06/2026-11-04T12-27-37-129Z-047a26/linux-tests.json` | +0 / -33 |
| C0809 | `docs/refactor/HP06/2026-11-04T12-27-37-129Z-047a26/manifest.json` | +0 / -2107 |
| C0810 | `docs/refactor/HP06/2026-11-04T12-31-19-568Z-7182cf/linux-tests.json` | +0 / -58 |
| C0811 | `docs/refactor/HP06/2026-11-04T12-31-19-568Z-7182cf/manifest.json` | +0 / -2107 |
| C0812 | `docs/refactor/HP06/2026-11-04T12-31-19-568Z-7182cf/summary.json` | +0 / -63 |
| C0813 | `docs/refactor/HP06/2026-11-04T12-33-38-174Z-7c5bc7/compiler-escape.json` | +0 / -10 |
| C0814 | `docs/refactor/HP06/2026-11-04T12-33-38-174Z-7c5bc7/linux-tests.json` | +0 / -58 |
| C0815 | `docs/refactor/HP06/2026-11-04T12-33-38-174Z-7c5bc7/manifest.json` | +0 / -2107 |
| C0816 | `docs/refactor/HP06/2026-11-04T12-33-38-174Z-7c5bc7/summary.json` | +0 / -63 |
| C0817 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/active-admission-limits.json` | +0 / -148 |
| C0818 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/cleanup.json` | +0 / -6 |
| C0819 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/deployed-billing.json` | +0 / -10 |
| C0820 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/deployed-halfclose.json` | +0 / -7 |
| C0821 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/deployed-payload.json` | +0 / -7 |
| C0822 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/guard-audit.json` | +0 / -29 |
| C0823 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/ownership.json` | +0 / -33 |
| C0824 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/release.json` | +0 / -2105 |
| C0825 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/runtime-audit.json` | +0 / -195 |
| C0826 | `docs/refactor/HP06/2026-11-04T12-35-33-517Z-f68378/summary.json` | +0 / -22 |
| C0827 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/billing.json` | +0 / -17 |
| C0828 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/cleanup.json` | +0 / -6 |
| C0829 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/criteria.json` | +0 / -15 |
| C0830 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/load-source.json` | +0 / -5 |
| C0831 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/measurement.json` | +0 / -44 |
| C0832 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/ownership.json` | +0 / -6 |
| C0833 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/runtime-audit.json` | +0 / -193 |
| C0834 | `docs/refactor/HP06/2026-11-04T12-37-26-086Z-f875e5/summary.json` | +0 / -14 |
| C0835 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/active.json` | +0 / -15 |
| C0836 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/cleanup.json` | +0 / -5 |
| C0837 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/direct-udp1-350m-r1.json` | +0 / -2770 |
| C0838 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/direct-udp4-1g-r1.json` | +0 / -2685 |
| C0839 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/http-udp1-350m-r1.json` | +0 / -2990 |
| C0840 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/http-udp4-1g-r1.json` | +0 / -3023 |
| C0841 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/manifest.json` | +0 / -444 |
| C0842 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/nic-after.json` | +0 / -123 |
| C0843 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/ownership.json` | +0 / -31 |
| C0844 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/progress.json` | +0 / -29183 |
| C0845 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/quic-udp1-350m-r1.json` | +0 / -2824 |
| C0846 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/quic-udp4-1g-r1.json` | +0 / -2857 |
| C0847 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/runtime-audit.json` | +0 / -193 |
| C0848 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/summary.json` | +0 / -22 |
| C0849 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/tls-simple-udp1-350m-r1.json` | +0 / -2990 |
| C0850 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/tls-simple-udp4-1g-r1.json` | +0 / -3023 |
| C0851 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/tools.json` | +0 / -34 |
| C0852 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/ws-udp1-350m-r1.json` | +0 / -2990 |
| C0853 | `docs/refactor/HP06/2026-11-04T12-38-54-950Z-5a42f7/ws-udp4-1g-r1.json` | +0 / -3023 |
| C0854 | `docs/refactor/HP06/2026-11-04T12-49-03-229Z-490386/acceptance.json` | +0 / -197 |
| C0855 | `docs/refactor/HP06/2026-11-04T12-49-03-229Z-490386/dependency-audit.json` | +0 / -26 |
| C0856 | `docs/refactor/HP06/2026-11-04T12-49-03-229Z-490386/ledger-audit.json` | +0 / -68 |
| C0857 | `docs/refactor/HP06/2026-11-04T12-49-03-229Z-490386/summary.json` | +0 / -39 |
| C0858 | `docs/refactor/HP06/2026-11-04T12-49-35-855Z-d2bd43/measurements.json` | +0 / -695 |
| C0859 | `docs/refactor/HP06/2026-11-04T12-49-35-855Z-d2bd43/resource-audit.json` | +0 / -298 |
| C0860 | `docs/refactor/HP06/2026-11-04T12-49-35-855Z-d2bd43/summary.json` | +0 / -34 |
| C0861 | `docs/refactor/HP06/2026-11-04T12-49-36-083Z-efd559/acceptance.json` | +0 / -197 |
| C0862 | `docs/refactor/HP06/2026-11-04T12-49-36-083Z-efd559/dependency-audit.json` | +0 / -26 |
| C0863 | `docs/refactor/HP06/2026-11-04T12-49-36-083Z-efd559/ledger-audit.json` | +0 / -68 |
| C0864 | `docs/refactor/HP06/2026-11-04T12-49-36-083Z-efd559/summary.json` | +0 / -39 |
| C0865 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/cleanup.json` | +0 / -8 |
| C0866 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/failure.json` | +0 / -4 |
| C0867 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/guard-audit.json` | +0 / -29 |
| C0868 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/ledger-before.json` | +0 / -67 |
| C0869 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/legacy-version.json` | +0 / -9 |
| C0870 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/manifest.json` | +0 / -2444 |
| C0871 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/old-billing.json` | +0 / -10 |
| C0872 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/old-payload.json` | +0 / -6 |
| C0873 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/old-ready-ledger.json` | +0 / -67 |
| C0874 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/ownership.json` | +0 / -45 |
| C0875 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/restored-ledger.json` | +0 / -67 |
| C0876 | `docs/refactor/HP06/2026-11-04T12-59-49-377Z-fd80a6/runtime-audit.json` | +0 / -196 |
| C0877 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/active.json` | +0 / -15 |
| C0878 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/cleanup.json` | +0 / -5 |
| C0879 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/direct-udp1-350m-r1.json` | +0 / -1632 |
| C0880 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/direct-udp4-1g-r1.json` | +0 / -1381 |
| C0881 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/http-udp1-350m-r1.json` | +0 / -1586 |
| C0882 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/http-udp4-1g-r1.json` | +0 / -1619 |
| C0883 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/manifest.json` | +0 / -446 |
| C0884 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/nic-after.json` | +0 / -123 |
| C0885 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/ownership.json` | +0 / -31 |
| C0886 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/progress.json` | +0 / -15571 |
| C0887 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/quic-udp1-350m-r1.json` | +0 / -1452 |
| C0888 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/quic-udp4-1g-r1.json` | +0 / -1483 |
| C0889 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/runtime-audit.json` | +0 / -193 |
| C0890 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/summary.json` | +0 / -22 |
| C0891 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/tls-simple-udp1-350m-r1.json` | +0 / -1586 |
| C0892 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/tls-simple-udp4-1g-r1.json` | +0 / -1619 |
| C0893 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/tools.json` | +0 / -34 |
| C0894 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/ws-udp1-350m-r1.json` | +0 / -1586 |
| C0895 | `docs/refactor/HP06/2026-11-04T13-01-04-233Z-aeab6f/ws-udp4-1g-r1.json` | +0 / -1619 |
| C0896 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/cleanup.json` | +0 / -7 |
| C0897 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/guard-audit.json` | +0 / -29 |
| C0898 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/manifest.json` | +0 / -7 |
| C0899 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/old-billing.json` | +0 / -10 |
| C0900 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/old-payload.json` | +0 / -6 |
| C0901 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/performance-comparison.json` | +0 / -1835 |
| C0902 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/resource-audit.json` | +0 / -287 |
| C0903 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/restored-ledger.json` | +0 / -67 |
| C0904 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/runtime-audit.json` | +0 / -196 |
| C0905 | `docs/refactor/HP06/2026-11-04T13-13-24-749Z-d054de/summary.json` | +0 / -21 |
| C0906 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/cleanup.json` | +0 / -10 |
| C0907 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/current-result.json` | +0 / -4 |
| C0908 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/ledger-before.json` | +0 / -67 |
| C0909 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/manifest.json` | +0 / -2443 |
| C0910 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/ownership.json` | +0 / -9 |
| C0911 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/pool-before.json` | +0 / -6 |
| C0912 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/pool-one.json` | +0 / -7 |
| C0913 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/pool-restored.json` | +0 / -7 |
| C0914 | `docs/refactor/HP06/2026-11-04T13-26-23-361Z-7c3ef4/user-stop-audit.json` | +0 / -232 |
| C0915 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/CANCEL` | +0 / -1 |
| C0916 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/active.json` | +0 / -15 |
| C0917 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/cleanup.json` | +0 / -5 |
| C0918 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/direct-udp1-350m-r1.json` | +0 / -2662 |
| C0919 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/direct-udp4-1g-r1.json` | +0 / -2611 |
| C0920 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/http-udp1-350m-r1.json` | +0 / -2846 |
| C0921 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/http-udp4-1g-r1.json` | +0 / -2879 |
| C0922 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/manifest.json` | +0 / -446 |
| C0923 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/nic-after.json` | +0 / -123 |
| C0924 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/ownership.json` | +0 / -31 |
| C0925 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/progress.json` | +0 / -27991 |
| C0926 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/quic-udp1-350m-r1.json` | +0 / -2752 |
| C0927 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/quic-udp4-1g-r1.json` | +0 / -2785 |
| C0928 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/runtime-audit.json` | +0 / -193 |
| C0929 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/summary.json` | +0 / -25 |
| C0930 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/tls-simple-udp1-350m-r1.json` | +0 / -2846 |
| C0931 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/tls-simple-udp4-1g-r1.json` | +0 / -2877 |
| C0932 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/tools.json` | +0 / -34 |
| C0933 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/ws-udp1-350m-r1.json` | +0 / -2846 |
| C0934 | `docs/refactor/HP06/2026-11-04T13-26-30-889Z-5e78ad/ws-udp4-1g-r1.json` | +0 / -2879 |
| C0935 | `docs/refactor/HP06/2026-11-04T13-36-27-256Z-e782c3/cleanup.json` | +0 / -9 |
| C0936 | `docs/refactor/HP06/2026-11-04T13-36-27-256Z-e782c3/ledger-before.json` | +0 / -67 |
| C0937 | `docs/refactor/HP06/2026-11-04T13-36-27-256Z-e782c3/legacy-version.json` | +0 / -9 |
| C0938 | `docs/refactor/HP06/2026-11-04T13-36-27-256Z-e782c3/manifest.json` | +0 / -2445 |
| C0939 | `docs/refactor/HP06/2026-11-04T13-36-27-256Z-e782c3/ownership.json` | +0 / -42 |
| C0940 | `docs/refactor/HP06/2026-11-04T13-47-52-991Z-4dffb6/tools.json` | +0 / -30 |
| C0941 | `docs/refactor/HP06/2026-11-04T13-57-23-778Z-dada87/cleanup.json` | +0 / -8 |
| C0942 | `docs/refactor/HP06/2026-11-04T13-57-23-778Z-dada87/failure.json` | +0 / -6 |
| C0943 | `docs/refactor/HP06/2026-11-04T13-57-23-778Z-dada87/ledger-before.json` | +0 / -67 |
| C0944 | `docs/refactor/HP06/2026-11-04T13-57-23-778Z-dada87/manifest.json` | +0 / -2608 |
| C0945 | `docs/refactor/HP06/2026-11-04T13-57-23-778Z-dada87/tools.json` | +0 / -30 |
| C0946 | `docs/refactor/HP06/2026-11-04T13-57-58-352Z-b31bfb/tools.json` | +0 / -32 |
| C0947 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/active.json` | +0 / -14 |
| C0948 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/cleanup.json` | +0 / -8 |
| C0949 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/failure.json` | +0 / -6 |
| C0950 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/iperf-tools.json` | +0 / -16 |
| C0951 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/ledger-before.json` | +0 / -67 |
| C0952 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/manifest.json` | +0 / -2609 |
| C0953 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/ownership.json` | +0 / -121 |
| C0954 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/progress.json` | +0 / -1146 |
| C0955 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/realm-content.json` | +0 / -7 |
| C0956 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/runtime-tool-versions.json` | +0 / -14 |
| C0957 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-direct-tcp1.json` | +0 / -89 |
| C0958 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-direct-tcp4.json` | +0 / -89 |
| C0959 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-direct-udp1.json` | +0 / -179 |
| C0960 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-direct-udp4.json` | +0 / -212 |
| C0961 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-realm-tcp1.json` | +0 / -89 |
| C0962 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-realm-tcp4.json` | +0 / -89 |
| C0963 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-realm-udp1.json` | +0 / -181 |
| C0964 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/sample-realm-udp4.json` | +0 / -212 |
| C0965 | `docs/refactor/HP06/2026-11-04T13-58-16-825Z-148eca/tools.json` | +0 / -31 |
| C0966 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/active.json` | +0 / -14 |
| C0967 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/api-cleanup.json` | +0 / -7 |
| C0968 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/cleanup.json` | +0 / -8 |
| C0969 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/final-ledger.json` | +0 / -67 |
| C0970 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/gost-content.json` | +0 / -7 |
| C0971 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/guard-audit.json` | +0 / -13 |
| C0972 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/harness-files.json` | +0 / -33 |
| C0973 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/iperf-tools.json` | +0 / -16 |
| C0974 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/ledger-after-traffic.json` | +0 / -67 |
| C0975 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/ledger-before.json` | +0 / -67 |
| C0976 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/manifest.json` | +0 / -2610 |
| C0977 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/measurements.json` | +0 / -1410 |
| C0978 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/nyanpass-native-content.json` | +0 / -7 |
| C0979 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/ownership.json` | +0 / -153 |
| C0980 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/private-cleanup.json` | +0 / -4 |
| C0981 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/progress.json` | +0 / -2300 |
| C0982 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/resume.json` | +0 / -6 |
| C0983 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/runtime-audit.json` | +0 / -195 |
| C0984 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/runtime-tool-versions.json` | +0 / -14 |
| C0985 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-gost-tcp1.json` | +0 / -89 |
| C0986 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-gost-tcp4.json` | +0 / -89 |
| C0987 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-gost-udp1.json` | +0 / -181 |
| C0988 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-gost-udp4.json` | +0 / -214 |
| C0989 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-nyanpass-native-tcp1.json` | +0 / -89 |
| C0990 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-nyanpass-native-tcp4.json` | +0 / -89 |
| C0991 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-nyanpass-native-udp1.json` | +0 / -181 |
| C0992 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/sample-nyanpass-native-udp4.json` | +0 / -214 |
| C0993 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/summary.json` | +0 / -58 |
| C0994 | `docs/refactor/HP06/2026-11-04T14-09-00-027Z-5e96ae/tools.json` | +0 / -31 |
| C0995 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/active.json` | +0 / -13 |
| C0996 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/cleanup.json` | +0 / -5 |
| C0997 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/direct-tcp1-r1.json` | +0 / -3149 |
| C0998 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/direct-tcp4-r1.json` | +0 / -2560 |
| C0999 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/http-tcp1-r1.json` | +0 / -2898 |
| C1000 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/http-tcp4-r1.json` | +0 / -2898 |
| C1001 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/manifest.json` | +0 / -426 |
| C1002 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/nic-after.json` | +0 / -123 |
| C1003 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/ownership.json` | +0 / -31 |
| C1004 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/progress.json` | +0 / -28569 |
| C1005 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/quic-tcp1-r1.json` | +0 / -2732 |
| C1006 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/quic-tcp4-r1.json` | +0 / -2732 |
| C1007 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/runtime-audit.json` | +0 / -193 |
| C1008 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/summary.json` | +0 / -25 |
| C1009 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/tcp-measurements.json` | +0 / -1423 |
| C1010 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/tls-simple-tcp1-r1.json` | +0 / -2898 |
| C1011 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/tls-simple-tcp4-r1.json` | +0 / -2898 |
| C1012 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/tools.json` | +0 / -34 |
| C1013 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/ws-tcp1-r1.json` | +0 / -2898 |
| C1014 | `docs/refactor/HP06/2026-11-04T23-26-07-969Z-529402/ws-tcp4-r1.json` | +0 / -2898 |
| C1015 | `docs/refactor/HP06/2026-11-04T23-58-58-367Z-469d75/linux-tests.json` | +0 / -12 |
| C1016 | `docs/refactor/HP06/2026-11-04T23-58-58-367Z-469d75/manifest.json` | +0 / -2110 |
| C1017 | `docs/refactor/HP06/2026-11-04T23-58-58-367Z-469d75/summary.json` | +0 / -15 |
| C1018 | `docs/refactor/HP06/2026-11-05T00-00-10-983Z-4772af/linux-tests.json` | +0 / -12 |
| C1019 | `docs/refactor/HP06/2026-11-05T00-00-10-983Z-4772af/manifest.json` | +0 / -2118 |
| C1020 | `docs/refactor/HP06/2026-11-05T00-00-10-983Z-4772af/summary.json` | +0 / -15 |
| C1021 | `docs/refactor/HP06/2026-11-05T00-03-44-144Z-08abef/failure.json` | +0 / -5 |
| C1022 | `docs/refactor/HP06/2026-11-05T00-03-44-144Z-08abef/manifest.json` | +0 / -2126 |
| C1023 | `docs/refactor/HP06/2026-11-05T00-04-07-660Z-76c373/failure.json` | +0 / -5 |
| C1024 | `docs/refactor/HP06/2026-11-05T00-04-07-660Z-76c373/manifest.json` | +0 / -2126 |
| C1025 | `docs/refactor/HP06/2026-11-05T00-04-37-599Z-622a8b/linux-tests.json` | +0 / -19 |
| C1026 | `docs/refactor/HP06/2026-11-05T00-04-37-599Z-622a8b/manifest.json` | +0 / -2126 |
| C1027 | `docs/refactor/HP06/2026-11-05T00-04-37-599Z-622a8b/summary.json` | +0 / -22 |
| C1028 | `docs/refactor/HP06/2026-11-05T00-05-33-721Z-141c2c/linux-tests.json` | +0 / -12 |
| C1029 | `docs/refactor/HP06/2026-11-05T00-05-33-721Z-141c2c/manifest.json` | +0 / -2130 |
| C1030 | `docs/refactor/HP06/2026-11-05T00-05-33-721Z-141c2c/summary.json` | +0 / -15 |
| C1031 | `docs/refactor/HP06/2026-11-05T00-07-44-442Z-3eb556/failure.json` | +0 / -5 |
| C1032 | `docs/refactor/HP06/2026-11-05T00-07-44-442Z-3eb556/linux-tests.json` | +0 / -12 |
| C1033 | `docs/refactor/HP06/2026-11-05T00-07-44-442Z-3eb556/manifest.json` | +0 / -2138 |
| C1034 | `docs/refactor/HP06/2026-11-05T00-07-59-425Z-84d540/linux-tests.json` | +0 / -26 |
| C1035 | `docs/refactor/HP06/2026-11-05T00-07-59-425Z-84d540/manifest.json` | +0 / -2138 |
| C1036 | `docs/refactor/HP06/2026-11-05T00-07-59-425Z-84d540/summary.json` | +0 / -29 |
| C1037 | `docs/refactor/HP06/2026-11-05T00-08-47-691Z-323f48/failure.json` | +0 / -5 |
| C1038 | `docs/refactor/HP06/2026-11-05T00-08-47-691Z-323f48/linux-tests.json` | +0 / -12 |
| C1039 | `docs/refactor/HP06/2026-11-05T00-08-47-691Z-323f48/manifest.json` | +0 / -2138 |
| C1040 | `docs/refactor/HP06/2026-11-05T00-11-30-031Z-0ac663/linux-tests.json` | +0 / -63 |
| C1041 | `docs/refactor/HP06/2026-11-05T00-11-30-031Z-0ac663/manifest.json` | +0 / -2138 |
| C1042 | `docs/refactor/HP06/2026-11-05T00-11-30-031Z-0ac663/partial-test-reconciliation.json` | +0 / -98 |
| C1043 | `docs/refactor/HP06/2026-11-05T00-11-30-031Z-0ac663/summary.json` | +0 / -66 |
| C1044 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/cleanup.json` | +0 / -6 |
| C1045 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/deployed-billing.json` | +0 / -10 |
| C1046 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/deployed-halfclose.json` | +0 / -7 |
| C1047 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/deployed-payload.json` | +0 / -7 |
| C1048 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/guard-audit.json` | +0 / -29 |
| C1049 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/ownership.json` | +0 / -33 |
| C1050 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/release.json` | +0 / -2137 |
| C1051 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/runtime-audit.json` | +0 / -195 |
| C1052 | `docs/refactor/HP06/2026-11-05T00-13-49-359Z-ce6b78/summary.json` | +0 / -21 |
| C1053 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/billing.json` | +0 / -17 |
| C1054 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/cleanup.json` | +0 / -6 |
| C1055 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/criteria.json` | +0 / -15 |
| C1056 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/load-source.json` | +0 / -5 |
| C1057 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/measurement.json` | +0 / -44 |
| C1058 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/ownership.json` | +0 / -6 |
| C1059 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/runtime-audit.json` | +0 / -193 |
| C1060 | `docs/refactor/HP06/2026-11-05T00-16-02-801Z-14cb7f/summary.json` | +0 / -14 |
| C1061 | `docs/refactor/HP06/2026-11-05T00-17-55-969Z-17545e/baseline-code-identity.json` | +0 / -112 |
| C1062 | `docs/refactor/HP06/2026-11-05T00-17-55-969Z-17545e/build.json` | +0 / -24 |
| C1063 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/cleanup.json` | +0 / -7 |
| C1064 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/failure.json` | +0 / -4 |
| C1065 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/guard-audit.json` | +0 / -21 |
| C1066 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/manifest.json` | +0 / -2467 |
| C1067 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/ownership.json` | +0 / -24 |
| C1068 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/restore-egress.json` | +0 / -6 |
| C1069 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/restore-ingress.json` | +0 / -6 |
| C1070 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/switch-egress.json` | +0 / -6 |
| C1071 | `docs/refactor/HP06/2026-11-05T00-18-22-187Z-ec315e/switch-ingress.json` | +0 / -6 |
| C1072 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/active.json` | +0 / -13 |
| C1073 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/cleanup.json` | +0 / -5 |
| C1074 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/failure.json` | +0 / -5 |
| C1075 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/manifest.json` | +0 / -363 |
| C1076 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/ownership.json` | +0 / -13 |
| C1077 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/profiles.json` | +0 / -100 |
| C1078 | `docs/refactor/HP06/2026-11-05T00-18-34-316Z-c7d52a/tools.json` | +0 / -34 |
| C1079 | `docs/refactor/HP06/2026-11-05T00-21-31-545Z-ddda98/measurements.json` | +0 / -111 |
| C1080 | `docs/refactor/HP06/2026-11-05T00-21-31-545Z-ddda98/profile-analysis-index.json` | +0 / -2295 |
| C1081 | `docs/refactor/HP06/2026-11-05T00-21-31-545Z-ddda98/runtime-audit.json` | +0 / -194 |
| C1082 | `docs/refactor/HP06/2026-11-05T00-21-31-545Z-ddda98/summary.json` | +0 / -12 |
| C1083 | `docs/refactor/HP06/2026-11-05T00-24-32-433Z-322e45/linux-tests.json` | +0 / -19 |
| C1084 | `docs/refactor/HP06/2026-11-05T00-24-32-433Z-322e45/manifest.json` | +0 / -2142 |
| C1085 | `docs/refactor/HP06/2026-11-05T00-24-32-433Z-322e45/summary.json` | +0 / -22 |
| C1086 | `docs/refactor/HP06/2026-11-05T00-25-45-783Z-f72517/linux-tests.json` | +0 / -74 |
| C1087 | `docs/refactor/HP06/2026-11-05T00-25-45-783Z-f72517/manifest.json` | +0 / -2144 |
| C1088 | `docs/refactor/HP06/2026-11-05T00-25-45-783Z-f72517/summary.json` | +0 / -78 |
| C1089 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/cleanup.json` | +0 / -6 |
| C1090 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/deployed-billing.json` | +0 / -10 |
| C1091 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/deployed-halfclose.json` | +0 / -7 |
| C1092 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/deployed-payload.json` | +0 / -7 |
| C1093 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/guard-audit.json` | +0 / -29 |
| C1094 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/ownership.json` | +0 / -33 |
| C1095 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/release.json` | +0 / -2141 |
| C1096 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/runtime-audit.json` | +0 / -195 |
| C1097 | `docs/refactor/HP06/2026-11-05T00-27-28-891Z-aad650/summary.json` | +0 / -23 |
| C1098 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/billing.json` | +0 / -17 |
| C1099 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/cleanup.json` | +0 / -6 |
| C1100 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/criteria.json` | +0 / -15 |
| C1101 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/load-source.json` | +0 / -5 |
| C1102 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/measurement.json` | +0 / -44 |
| C1103 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/ownership.json` | +0 / -6 |
| C1104 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/runtime-audit.json` | +0 / -193 |
| C1105 | `docs/refactor/HP06/2026-11-05T00-28-59-591Z-3d63bc/summary.json` | +0 / -14 |
| C1106 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/active.json` | +0 / -14 |
| C1107 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/cleanup.json` | +0 / -5 |
| C1108 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/direct-tcp1-r1.json` | +0 / -2864 |
| C1109 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/direct-tcp4-r1.json` | +0 / -2560 |
| C1110 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/direct-udp1-r1.json` | +0 / -2652 |
| C1111 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/direct-udp4-r1.json` | +0 / -2685 |
| C1112 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/http-tcp1-r1.json` | +0 / -2898 |
| C1113 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/http-tcp1-reverse-r1.json` | +0 / -2904 |
| C1114 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/http-tcp4-r1.json` | +0 / -2898 |
| C1115 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/http-udp1-r1.json` | +0 / -2990 |
| C1116 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/http-udp4-r1.json` | +0 / -3023 |
| C1117 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/manifest.json` | +0 / -540 |
| C1118 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/nic-after.json` | +0 / -123 |
| C1119 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ownership.json` | +0 / -31 |
| C1120 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/progress.json` | +0 / -66049 |
| C1121 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/quic-tcp1-r1.json` | +0 / -2732 |
| C1122 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/quic-tcp4-r1.json` | +0 / -2732 |
| C1123 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/quic-udp1-r1.json` | +0 / -2824 |
| C1124 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/quic-udp4-r1.json` | +0 / -2857 |
| C1125 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/runtime-audit.json` | +0 / -193 |
| C1126 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/summary.json` | +0 / -25 |
| C1127 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tc-measurements.json` | +0 / -4420 |
| C1128 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tls-simple-tcp1-r1.json` | +0 / -2898 |
| C1129 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tls-simple-tcp1-reverse-r1.json` | +0 / -2904 |
| C1130 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tls-simple-tcp4-r1.json` | +0 / -2898 |
| C1131 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tls-simple-udp1-r1.json` | +0 / -2990 |
| C1132 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tls-simple-udp4-r1.json` | +0 / -3021 |
| C1133 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/tools.json` | +0 / -34 |
| C1134 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ws-tcp1-r1.json` | +0 / -2898 |
| C1135 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ws-tcp1-reverse-r1.json` | +0 / -2904 |
| C1136 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ws-tcp4-r1.json` | +0 / -2898 |
| C1137 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ws-udp1-r1.json` | +0 / -2990 |
| C1138 | `docs/refactor/HP06/2026-11-05T00-29-47-224Z-41c4b5/ws-udp4-r1.json` | +0 / -3021 |
| C1139 | `docs/refactor/HP06/2026-11-05T04-38-03-520Z-69871b/linux-tests.json` | +0 / -12 |
| C1140 | `docs/refactor/HP06/2026-11-05T04-38-03-520Z-69871b/manifest.json` | +0 / -2147 |
| C1141 | `docs/refactor/HP06/2026-11-05T04-38-03-520Z-69871b/summary.json` | +0 / -22 |
| C1142 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/cleanup.json` | +0 / -6 |
| C1143 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/deployed-billing.json` | +0 / -10 |
| C1144 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/deployed-halfclose.json` | +0 / -7 |
| C1145 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/deployed-payload.json` | +0 / -7 |
| C1146 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/guard-audit.json` | +0 / -29 |
| C1147 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/ownership.json` | +0 / -33 |
| C1148 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/release.json` | +0 / -2145 |
| C1149 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/runtime-audit.json` | +0 / -195 |
| C1150 | `docs/refactor/HP06/2026-11-05T04-38-27-194Z-1d3f06/summary.json` | +0 / -22 |
| C1151 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/active.json` | +0 / -13 |
| C1152 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/cleanup.json` | +0 / -5 |
| C1153 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/manifest.json` | +0 / -363 |
| C1154 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/measurements.json` | +0 / -81 |
| C1155 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/nic-after.json` | +0 / -123 |
| C1156 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/ownership.json` | +0 / -13 |
| C1157 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/progress.json` | +0 / -2786 |
| C1158 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/runtime-audit.json` | +0 / -193 |
| C1159 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/summary.json` | +0 / -25 |
| C1160 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/tools.json` | +0 / -34 |
| C1161 | `docs/refactor/HP06/2026-11-05T04-40-16-974Z-6ba283/ws-tcp1-r1.json` | +0 / -2778 |
| C1162 | `docs/refactor/HP06/2026-11-05T04-42-35-839Z-ec2bbd/failure.json` | +0 / -5 |
| C1163 | `docs/refactor/HP06/2026-11-05T04-42-35-839Z-ec2bbd/linux-tests.json` | +0 / -12 |
| C1164 | `docs/refactor/HP06/2026-11-05T04-42-35-839Z-ec2bbd/manifest.json` | +0 / -2151 |
| C1165 | `docs/refactor/HP06/2026-11-05T04-42-35-839Z-ec2bbd/reproduction.json` | +0 / -21 |
| C1166 | `docs/refactor/HP06/2026-11-05T04-43-52-313Z-d5a057/linux-tests.json` | +0 / -12 |
| C1167 | `docs/refactor/HP06/2026-11-05T04-43-52-313Z-d5a057/manifest.json` | +0 / -2155 |
| C1168 | `docs/refactor/HP06/2026-11-05T04-43-52-313Z-d5a057/summary.json` | +0 / -22 |
| C1169 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/cleanup.json` | +0 / -6 |
| C1170 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/deployed-billing.json` | +0 / -10 |
| C1171 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/deployed-halfclose.json` | +0 / -7 |
| C1172 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/deployed-payload.json` | +0 / -7 |
| C1173 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/guard-audit.json` | +0 / -29 |
| C1174 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/ownership.json` | +0 / -33 |
| C1175 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/release.json` | +0 / -2153 |
| C1176 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/runtime-audit.json` | +0 / -195 |
| C1177 | `docs/refactor/HP06/2026-11-05T04-45-15-966Z-96562a/summary.json` | +0 / -22 |
| C1178 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/active.json` | +0 / -13 |
| C1179 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/cleanup.json` | +0 / -5 |
| C1180 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/http-idle.json` | +0 / -167 |
| C1181 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/http-tcp1-r1.json` | +0 / -2778 |
| C1182 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/manifest.json` | +0 / -363 |
| C1183 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/nic-after.json` | +0 / -123 |
| C1184 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/ownership.json` | +0 / -13 |
| C1185 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/progress.json` | +0 / -2786 |
| C1186 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/runtime-audit.json` | +0 / -193 |
| C1187 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/summary.json` | +0 / -25 |
| C1188 | `docs/refactor/HP06/2026-11-05T04-46-48-230Z-729134/tools.json` | +0 / -34 |
| C1189 | `docs/refactor/HP06/2026-11-05T05-18-37-039Z-cb45d7/linux-tests.json` | +0 / -12 |
| C1190 | `docs/refactor/HP06/2026-11-05T05-18-37-039Z-cb45d7/summary.json` | +0 / -13 |
| C1191 | `docs/refactor/HP06/2026-11-05T05-20-28-921Z-4b975d/linux-tests.json` | +0 / -12 |
| C1192 | `docs/refactor/HP06/2026-11-05T05-20-28-921Z-4b975d/summary.json` | +0 / -31 |
| C1193 | `docs/refactor/HP06/2026-11-05T05-44-15-194Z-2aa5d8/linux-tests.json` | +0 / -12 |
| C1194 | `docs/refactor/HP06/2026-11-05T05-44-15-194Z-2aa5d8/manifest.json` | +0 / -2152 |
| C1195 | `docs/refactor/HP06/2026-11-05T05-44-15-194Z-2aa5d8/summary.json` | +0 / -27 |
| C1196 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/cleanup.json` | +0 / -6 |
| C1197 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/deployed-billing.json` | +0 / -10 |
| C1198 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/deployed-halfclose.json` | +0 / -7 |
| C1199 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/deployed-payload.json` | +0 / -7 |
| C1200 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/guard-audit.json` | +0 / -29 |
| C1201 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/ownership.json` | +0 / -33 |
| C1202 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/release.json` | +0 / -2153 |
| C1203 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/runtime-audit.json` | +0 / -195 |
| C1204 | `docs/refactor/HP06/2026-11-05T05-44-24-854Z-45f994/summary.json` | +0 / -20 |
| C1205 | `docs/refactor/HP06/2026-11-05T05-50-48-124Z-c9ba23/page-security.json` | +0 / -16 |
| C1206 | `docs/refactor/HP06/2026-11-05T05-55-43-262Z-e746e3/cleanup.json` | +0 / -4 |
| C1207 | `docs/refactor/HP06/2026-11-05T05-55-43-262Z-e746e3/ownership.json` | +0 / -25 |
| C1208 | `docs/refactor/HP06/2026-11-05T05-55-43-262Z-e746e3/pages.json` | +0 / -351 |
| C1209 | `docs/refactor/HP06/2026-11-05T05-55-43-262Z-e746e3/runtime-audit.json` | +0 / -5 |
| C1210 | `docs/refactor/HP06/2026-11-05T05-55-43-262Z-e746e3/summary.json` | +0 / -61 |
| C1211 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/cleanup.json` | +0 / -4 |
| C1212 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/final-fixture-audit.json` | +0 / -19 |
| C1213 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/ownership.json` | +0 / -27 |
| C1214 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/pages.json` | +0 / -357 |
| C1215 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/runtime-audit.json` | +0 / -5 |
| C1216 | `docs/refactor/HP06/2026-11-05T05-57-50-841Z-78216a/summary.json` | +0 / -60 |
| C1217 | `docs/refactor/HP06/2026-11-05T05-58-43-457Z-ab949c/supplement.json` | +0 / -18 |
| C1218 | `docs/refactor/HP06/2026-11-05T06-00-28-465Z-06a88b/supplement.json` | +0 / -47 |
| C1219 | `docs/refactor/HP06/2026-11-05T06-01-36-155Z-c57229/probe-retest.json` | +0 / -34 |
| C1220 | `docs/refactor/HP06/2026-11-05T06-02-45-815Z-8d950f/probe-retest.json` | +0 / -41 |
| C1221 | `docs/refactor/HP06/2026-11-05T06-04-11-860Z-a07dfa/probe-metrics.json` | +0 / -10 |
| C1222 | `docs/refactor/HP06/2026-11-05T06-04-36-244Z-aa7c8a/probe-metrics.json` | +0 / -17 |
| C1223 | `docs/refactor/HP06/2026-11-05T06-57-48-838Z-d8d127/linux-tests.json` | +0 / -19 |
| C1224 | `docs/refactor/HP06/2026-11-05T06-57-48-838Z-d8d127/manifest.json` | +0 / -5053 |
| C1225 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/cleanup.json` | +0 / -6 |
| C1226 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/deployed-halfclose.json` | +0 / -7 |
| C1227 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/deployed-payload.json` | +0 / -7 |
| C1228 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/guard-audit.json` | +0 / -29 |
| C1229 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/ownership.json` | +0 / -33 |
| C1230 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/release.json` | +0 / -5057 |
| C1231 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/runtime-audit.json` | +0 / -195 |
| C1232 | `docs/refactor/HP06/2026-11-05T06-57-58-739Z-245d6a/summary.json` | +0 / -19 |
| C1233 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/cleanup.json` | +0 / -7 |
| C1234 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/failure.json` | +0 / -4 |
| C1235 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/guard-audit.json` | +0 / -13 |
| C1236 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/ownership.json` | +0 / -10 |
| C1237 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/public-release.json` | +0 / -10 |
| C1238 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/release.json` | +0 / -5056 |
| C1239 | `docs/refactor/HP06/2026-11-05T06-59-17-002Z-622e89/switch.json` | +0 / -6 |
| C1240 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/cleanup.json` | +0 / -7 |
| C1241 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/failure.json` | +0 / -4 |
| C1242 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/guard-audit.json` | +0 / -13 |
| C1243 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/ownership.json` | +0 / -10 |
| C1244 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/public-release.json` | +0 / -10 |
| C1245 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/release.json` | +0 / -5056 |
| C1246 | `docs/refactor/HP06/2026-11-05T07-01-05-937Z-14bbf3/switch.json` | +0 / -6 |
| C1247 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/cleanup.json` | +0 / -7 |
| C1248 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/deployed-billing.json` | +0 / -10 |
| C1249 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/deployed-halfclose.json` | +0 / -6 |
| C1250 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/deployed-payload.json` | +0 / -6 |
| C1251 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/diagnostic-states.json` | +0 / -29 |
| C1252 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/guard-audit.json` | +0 / -13 |
| C1253 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/native-diagnostics.json` | +0 / -138 |
| C1254 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/ownership.json` | +0 / -10 |
| C1255 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/plan-protocol-status.json` | +0 / -29 |
| C1256 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/public-release.json` | +0 / -11 |
| C1257 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/release.json` | +0 / -5056 |
| C1258 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/runtime-audit.json` | +0 / -196 |
| C1259 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/schema-migration.json` | +0 / -9 |
| C1260 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/schema-original-audit.json` | +0 / -10 |
| C1261 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/summary.json` | +0 / -17 |
| C1262 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/switch.json` | +0 / -6 |
| C1263 | `docs/refactor/HP06/2026-11-05T07-03-02-248Z-e228ab/traffic-storage-health.json` | +0 / -47 |
| C1264 | `docs/refactor/HP06/2026-11-05T07-05-17-031Z-bc9cf1/summary.json` | +0 / -7 |
| C1265 | `docs/refactor/HP06/2026-11-05T07-05-19-291Z-c97461/cleanup.json` | +0 / -4 |
| C1266 | `docs/refactor/HP06/2026-11-05T07-05-19-291Z-c97461/ownership.json` | +0 / -27 |
| C1267 | `docs/refactor/HP06/2026-11-05T07-05-19-291Z-c97461/pages.json` | +0 / -407 |
| C1268 | `docs/refactor/HP06/2026-11-05T07-05-19-291Z-c97461/runtime-audit.json` | +0 / -5 |
| C1269 | `docs/refactor/HP06/2026-11-05T07-05-19-291Z-c97461/summary.json` | +0 / -12 |
| C1270 | `docs/refactor/HP06/2026-11-05T07-07-05-104Z-3d88f4/cleanup.json` | +0 / -4 |
| C1271 | `docs/refactor/HP06/2026-11-05T07-07-05-104Z-3d88f4/ownership.json` | +0 / -27 |
| C1272 | `docs/refactor/HP06/2026-11-05T07-07-05-104Z-3d88f4/pages.json` | +0 / -410 |
| C1273 | `docs/refactor/HP06/2026-11-05T07-07-05-104Z-3d88f4/runtime-audit.json` | +0 / -5 |
| C1274 | `docs/refactor/HP06/2026-11-05T07-07-05-104Z-3d88f4/summary.json` | +0 / -10 |
| C1275 | `docs/refactor/HP06/2026-11-05T07-08-14-295Z-499315/summary.json` | +0 / -6 |
| C1276 | `docs/refactor/HP06/2026-11-05T09-24-49-835Z-79de3e/auth-controls.json` | +0 / -61 |
| C1277 | `docs/refactor/HP06/2026-11-05T09-24-49-835Z-79de3e/summary.json` | +0 / -13 |
| C1278 | `docs/refactor/HP06/2026-11-05T09-27-08-645Z-c30ce9/auth-controls.json` | +0 / -74 |
| C1279 | `docs/refactor/HP06/2026-11-05T09-27-08-645Z-c30ce9/summary.json` | +0 / -14 |
| C1280 | `docs/refactor/HP06/2026-11-05T09-37-44-674Z-3d0f64/auth-controls.json` | +0 / -13 |
| C1281 | `docs/refactor/HP06/2026-11-05T09-37-44-674Z-3d0f64/summary.json` | +0 / -8 |
| C1282 | `docs/refactor/HP06/2026-11-05T09-38-40-440Z-64adbf/auth-controls.json` | +0 / -22 |
| C1283 | `docs/refactor/HP06/2026-11-05T09-41-57-753Z-552d7b/auth-controls.json` | +0 / -72 |
| C1284 | `docs/refactor/HP06/2026-11-05T09-41-57-753Z-552d7b/ownership.json` | +0 / -4 |
| C1285 | `docs/refactor/HP06/2026-11-05T09-41-57-753Z-552d7b/summary.json` | +0 / -20 |
| C1286 | `docs/refactor/HP06/2026-11-05T09-44-11-015Z-547bfc/auth-controls.json` | +0 / -69 |
| C1287 | `docs/refactor/HP06/2026-11-05T09-44-11-015Z-547bfc/ownership.json` | +0 / -4 |
| C1288 | `docs/refactor/HP06/2026-11-05T09-44-11-015Z-547bfc/summary.json` | +0 / -13 |
| C1289 | `docs/refactor/HP06/2026-11-05T09-45-40-695Z-a2217e/auth-controls.json` | +0 / -13 |
| C1290 | `docs/refactor/HP06/2026-11-05T09-45-40-695Z-a2217e/ownership.json` | +0 / -4 |
| C1291 | `docs/refactor/HP06/2026-11-05T09-45-40-695Z-a2217e/summary.json` | +0 / -8 |
| C1292 | `docs/refactor/HP06/2026-11-05T09-46-10-680Z-defcd2/auth-controls.json` | +0 / -19 |
| C1293 | `docs/refactor/HP06/2026-11-05T09-46-10-680Z-defcd2/ownership.json` | +0 / -4 |
| C1294 | `docs/refactor/HP06/2026-11-05T09-46-10-680Z-defcd2/summary.json` | +0 / -11 |
| C1295 | `docs/refactor/HP06/2026-11-05T09-46-51-919Z-aebff9/auth-controls.json` | +0 / -9 |
| C1296 | `docs/refactor/HP06/2026-11-05T09-46-51-919Z-aebff9/ownership.json` | +0 / -4 |
| C1297 | `docs/refactor/HP06/2026-11-05T09-46-51-919Z-aebff9/summary.json` | +0 / -8 |
| C1298 | `docs/refactor/HP06/2026-11-05T09-47-01-469Z-b25030/home-controls.json` | +0 / -46 |
| C1299 | `docs/refactor/HP06/2026-11-05T09-47-01-469Z-b25030/summary.json` | +0 / -11 |
| C1300 | `docs/refactor/HP06/2026-11-05T09-48-45-027Z-ed8195/home-controls.json` | +0 / -45 |
| C1301 | `docs/refactor/HP06/2026-11-05T09-48-45-027Z-ed8195/summary.json` | +0 / -10 |
| C1302 | `docs/refactor/HP06/2026-11-05T09-49-48-621Z-c8096c/home-controls.json` | +0 / -17 |
| C1303 | `docs/refactor/HP06/2026-11-05T09-49-48-621Z-c8096c/summary.json` | +0 / -7 |
| C1304 | `docs/refactor/HP06/2026-11-05T10-45-51-036Z-6d571a/linux-tests.json` | +0 / -19 |
| C1305 | `docs/refactor/HP06/2026-11-05T10-45-51-036Z-6d571a/manifest.json` | +0 / -2176 |
| C1306 | `docs/refactor/HP06/2026-11-05T10-45-51-036Z-6d571a/stored-credential-formats.json` | +0 / -5 |
| C1307 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/auth-captcha.json` | +0 / -8 |
| C1308 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/auth-forms.json` | +0 / -8 |
| C1309 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/cleanup.json` | +0 / -7 |
| C1310 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/deployed-billing.json` | +0 / -10 |
| C1311 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/deployed-halfclose.json` | +0 / -6 |
| C1312 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/deployed-payload.json` | +0 / -6 |
| C1313 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/diagnostic-states.json` | +0 / -29 |
| C1314 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/guard-audit.json` | +0 / -13 |
| C1315 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/native-diagnostics.json` | +0 / -95 |
| C1316 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/ownership.json` | +0 / -10 |
| C1317 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/plan-protocol-status.json` | +0 / -29 |
| C1318 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/public-release.json` | +0 / -13 |
| C1319 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/release.json` | +0 / -2180 |
| C1320 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/runtime-audit.json` | +0 / -196 |
| C1321 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/summary.json` | +0 / -17 |
| C1322 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/switch.json` | +0 / -6 |
| C1323 | `docs/refactor/HP06/2026-11-05T10-46-02-615Z-b2648a/traffic-storage-health.json` | +0 / -47 |
| C1324 | `docs/refactor/HP06/2026-11-05T10-48-17-139Z-976496/auth-controls.json` | +0 / -69 |
| C1325 | `docs/refactor/HP06/2026-11-05T10-48-17-139Z-976496/ownership.json` | +0 / -4 |
| C1326 | `docs/refactor/HP06/2026-11-05T10-48-17-139Z-976496/summary.json` | +0 / -8 |
| C1327 | `docs/refactor/HP06/2026-11-05T10-49-58-844Z-6219d1/auth-controls.json` | +0 / -17 |
| C1328 | `docs/refactor/HP06/2026-11-05T10-49-58-844Z-6219d1/ownership.json` | +0 / -4 |
| C1329 | `docs/refactor/HP06/2026-11-05T10-49-58-844Z-6219d1/summary.json` | +0 / -8 |
| C1330 | `docs/refactor/HP06/2026-11-05T11-01-23-140Z-d15daa/fixture-audit.json` | +0 / -9 |
| C1331 | `docs/refactor/HP06/2026-11-05T11-01-23-140Z-d15daa/ownership.json` | +0 / -13 |
| C1332 | `docs/refactor/HP06/2026-11-05T11-01-23-140Z-d15daa/profile-controls.json` | +0 / -4 |
| C1333 | `docs/refactor/HP06/2026-11-05T11-01-23-140Z-d15daa/summary.json` | +0 / -7 |
| C1334 | `docs/refactor/HP06/2026-11-05T11-02-19-202Z-3f5e92/fixture-audit.json` | +0 / -9 |
| C1335 | `docs/refactor/HP06/2026-11-05T11-02-19-202Z-3f5e92/ownership.json` | +0 / -14 |
| C1336 | `docs/refactor/HP06/2026-11-05T11-02-19-202Z-3f5e92/profile-controls.json` | +0 / -84 |
| C1337 | `docs/refactor/HP06/2026-11-05T11-02-19-202Z-3f5e92/summary.json` | +0 / -18 |
| C1339 | `docs/refactor/HP06/2026-11-05T11-02-19-202Z-3f5e92/zero-affiliate-amount.json` | +0 / -6 |
| C1340 | `docs/refactor/HP06/2026-11-05T11-05-26-396Z-ee019c/fixture-audit.json` | +0 / -9 |
| C1341 | `docs/refactor/HP06/2026-11-05T11-05-26-396Z-ee019c/ownership.json` | +0 / -13 |
| C1342 | `docs/refactor/HP06/2026-11-05T11-05-26-396Z-ee019c/profile-controls.json` | +0 / -71 |
| C1343 | `docs/refactor/HP06/2026-11-05T11-05-26-396Z-ee019c/summary.json` | +0 / -14 |
| C1344 | `docs/refactor/HP06/2026-11-05T11-08-06-630Z-f7b76a/fixture-audit.json` | +0 / -9 |
| C1345 | `docs/refactor/HP06/2026-11-05T11-08-06-630Z-f7b76a/ownership.json` | +0 / -14 |
| C1346 | `docs/refactor/HP06/2026-11-05T11-08-06-630Z-f7b76a/profile-controls.json` | +0 / -48 |
| C1347 | `docs/refactor/HP06/2026-11-05T11-08-06-630Z-f7b76a/summary.json` | +0 / -9 |
| C1348 | `docs/refactor/HP06/2026-11-05T11-10-11-690Z-2eebb2/fixture-audit.json` | +0 / -9 |
| C1349 | `docs/refactor/HP06/2026-11-05T11-10-11-690Z-2eebb2/ownership.json` | +0 / -13 |
| C1350 | `docs/refactor/HP06/2026-11-05T11-10-11-690Z-2eebb2/profile-controls.json` | +0 / -20 |
| C1351 | `docs/refactor/HP06/2026-11-05T11-10-11-690Z-2eebb2/summary.json` | +0 / -9 |
| C1352 | `docs/refactor/HP06/2026-11-05T11-11-45-847Z-0b8519/fixture-audit.json` | +0 / -9 |
| C1353 | `docs/refactor/HP06/2026-11-05T11-11-45-847Z-0b8519/ownership.json` | +0 / -13 |
| C1354 | `docs/refactor/HP06/2026-11-05T11-11-45-847Z-0b8519/profile-controls.json` | +0 / -21 |
| C1355 | `docs/refactor/HP06/2026-11-05T11-11-45-847Z-0b8519/summary.json` | +0 / -7 |
| C1356 | `docs/refactor/HP06/2026-11-05T11-34-37-272Z-0ab3e7/linux-tests.json` | +0 / -12 |
| C1357 | `docs/refactor/HP06/2026-11-05T11-36-39-595Z-ed737b/existing-opt-ins.json` | +0 / -3 |
| C1358 | `docs/refactor/HP06/2026-11-05T11-37-23-565Z-772041/existing-opt-ins.json` | +0 / -5 |
| C1359 | `docs/refactor/HP06/2026-11-05T11-37-23-565Z-772041/linux-tests.json` | +0 / -19 |
| C1360 | `docs/refactor/HP06/2026-11-05T11-37-23-565Z-772041/manifest.json` | +0 / -2188 |
| C1361 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/cleanup.json` | +0 / -7 |
| C1362 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/deployed-billing.json` | +0 / -10 |
| C1363 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/deployed-halfclose.json` | +0 / -6 |
| C1364 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/deployed-payload.json` | +0 / -6 |
| C1365 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/diagnostic-states.json` | +0 / -29 |
| C1366 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/failure.json` | +0 / -4 |
| C1367 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/guard-audit.json` | +0 / -13 |
| C1368 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/native-diagnostics.json` | +0 / -95 |
| C1369 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/ownership.json` | +0 / -10 |
| C1370 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/plan-protocol-status.json` | +0 / -29 |
| C1371 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/public-release.json` | +0 / -13 |
| C1372 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/release.json` | +0 / -2192 |
| C1373 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/switch.json` | +0 / -6 |
| C1374 | `docs/refactor/HP06/2026-11-05T11-37-38-791Z-f69934/traffic-storage-health.json` | +0 / -47 |
| C1375 | `docs/refactor/HP06/2026-11-05T11-39-31-933Z-2ab755/fixture-audit.json` | +0 / -9 |
| C1376 | `docs/refactor/HP06/2026-11-05T11-39-31-933Z-2ab755/ownership.json` | +0 / -15 |
| C1377 | `docs/refactor/HP06/2026-11-05T11-39-31-933Z-2ab755/profile-controls.json` | +0 / -101 |
| C1378 | `docs/refactor/HP06/2026-11-05T11-39-31-933Z-2ab755/summary.json` | +0 / -9 |
| C1379 | `docs/refactor/HP06/2026-11-05T11-42-35-730Z-72e554/manifest.json` | +0 / -2189 |
| C1380 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/cleanup.json` | +0 / -7 |
| C1381 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/deployed-billing.json` | +0 / -10 |
| C1382 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/deployed-halfclose.json` | +0 / -6 |
| C1383 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/deployed-payload.json` | +0 / -6 |
| C1384 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/diagnostic-states.json` | +0 / -29 |
| C1385 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/guard-audit.json` | +0 / -13 |
| C1386 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/native-diagnostics.json` | +0 / -95 |
| C1387 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/ownership.json` | +0 / -10 |
| C1388 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/plan-protocol-status.json` | +0 / -29 |
| C1389 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/profile-controls.json` | +0 / -7 |
| C1390 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/public-release.json` | +0 / -13 |
| C1391 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/release.json` | +0 / -2192 |
| C1392 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/runtime-audit.json` | +0 / -196 |
| C1393 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/summary.json` | +0 / -17 |
| C1394 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/switch.json` | +0 / -6 |
| C1395 | `docs/refactor/HP06/2026-11-05T11-42-35-899Z-9e6a9d/traffic-storage-health.json` | +0 / -47 |
| C1397 | `docs/refactor/HP06/2026-11-05T11-44-37-646Z-84a6b8/fixture-audit.json` | +0 / -9 |
| C1398 | `docs/refactor/HP06/2026-11-05T11-44-37-646Z-84a6b8/ownership.json` | +0 / -14 |
| C1399 | `docs/refactor/HP06/2026-11-05T11-44-37-646Z-84a6b8/profile-controls.json` | +0 / -66 |
| C1400 | `docs/refactor/HP06/2026-11-05T11-44-37-646Z-84a6b8/summary.json` | +0 / -7 |
| C1401 | `docs/refactor/HP06/2026-11-05T11-46-45-942Z-8b05b3/fixture-audit.json` | +0 / -9 |
| C1402 | `docs/refactor/HP06/2026-11-05T11-46-45-942Z-8b05b3/ownership.json` | +0 / -13 |
| C1403 | `docs/refactor/HP06/2026-11-05T11-46-45-942Z-8b05b3/profile-controls.json` | +0 / -9 |
| C1404 | `docs/refactor/HP06/2026-11-05T11-46-45-942Z-8b05b3/summary.json` | +0 / -7 |
| C1405 | `docs/refactor/HP06/2026-11-05T11-47-24-369Z-aa0d64/post-release-audit.json` | +0 / -8 |
| C1406 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/creation-boundaries.json` | +0 / -5 |
| C1407 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/fixture-audit.json` | +0 / -5 |
| C1408 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/forward-controls.json` | +0 / -122 |
| C1409 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/ownership-policy.json` | +0 / -6 |
| C1410 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/ownership.json` | +0 / -43 |
| C1411 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/statistics-boundary.json` | +0 / -6 |
| C1412 | `docs/refactor/HP06/2026-11-05T12-10-33-891Z-cf5847/summary.json` | +0 / -18 |
| C1413 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/creation-boundaries.json` | +0 / -5 |
| C1414 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/fixture-audit.json` | +0 / -5 |
| C1415 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/forward-controls.json` | +0 / -115 |
| C1416 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/ownership-policy.json` | +0 / -6 |
| C1417 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/ownership.json` | +0 / -43 |
| C1418 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/search-boundary.json` | +0 / -5 |
| C1419 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/statistics-boundary.json` | +0 / -6 |
| C1420 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/summary.json` | +0 / -17 |
| C1421 | `docs/refactor/HP06/2026-11-05T12-13-27-650Z-3441a5/table-boundaries.json` | +0 / -5 |
| C1422 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/fixture-audit.json` | +0 / -5 |
| C1423 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/forward-controls.json` | +0 / -61 |
| C1424 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/ownership-policy.json` | +0 / -7 |
| C1425 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/ownership.json` | +0 / -43 |
| C1426 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/summary.json` | +0 / -11 |
| C1427 | `docs/refactor/HP06/2026-11-05T12-17-25-172Z-c2710c/tls-form-boundary.json` | +0 / -4 |
| C1428 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/fixture-audit.json` | +0 / -5 |
| C1429 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/forward-controls.json` | +0 / -35 |
| C1430 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/ownership.json` | +0 / -40 |
| C1431 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/summary.json` | +0 / -11 |
| C1432 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/table-boundaries.json` | +0 / -17 |
| C1433 | `docs/refactor/HP06/2026-11-05T12-19-43-290Z-0e0c52/tls-form-boundary.json` | +0 / -5 |
| C1434 | `docs/refactor/HP06/2026-11-05T12-21-02-096Z-d54333/fixture-audit.json` | +0 / -5 |
| C1435 | `docs/refactor/HP06/2026-11-05T12-21-02-096Z-d54333/folder-ui-boundary.json` | +0 / -5 |
| C1436 | `docs/refactor/HP06/2026-11-05T12-21-02-096Z-d54333/forward-controls.json` | +0 / -9 |
| C1437 | `docs/refactor/HP06/2026-11-05T12-21-02-096Z-d54333/ownership.json` | +0 / -40 |
| C1438 | `docs/refactor/HP06/2026-11-05T12-21-02-096Z-d54333/summary.json` | +0 / -7 |
| C1439 | `docs/refactor/HP06/2026-11-05T12-23-16-913Z-d34901/fixture-audit.json` | +0 / -5 |
| C1440 | `docs/refactor/HP06/2026-11-05T12-23-16-913Z-d34901/forward-controls.json` | +0 / -16 |
| C1441 | `docs/refactor/HP06/2026-11-05T12-23-16-913Z-d34901/ownership.json` | +0 / -43 |
| C1442 | `docs/refactor/HP06/2026-11-05T12-23-16-913Z-d34901/summary.json` | +0 / -9 |
| C1443 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/fixture-audit.json` | +0 / -5 |
| C1444 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/forward-controls.json` | +0 / -15 |
| C1445 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/ownership.json` | +0 / -43 |
| C1446 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/proxy-accept-clear.json` | +0 / -4 |
| C1447 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/proxy-send-clear.json` | +0 / -4 |
| C1448 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/proxy-wire.json` | +0 / -11 |
| C1449 | `docs/refactor/HP06/2026-11-05T12-24-52-636Z-d1283a/summary.json` | +0 / -9 |
| C1450 | `docs/refactor/HP06/2026-11-05T14-46-26-701Z-5c5c89/fixture-audit.json` | +0 / -5 |
| C1451 | `docs/refactor/HP06/2026-11-05T14-46-26-701Z-5c5c89/forward-controls.json` | +0 / -15 |
| C1452 | `docs/refactor/HP06/2026-11-05T14-46-26-701Z-5c5c89/ownership.json` | +0 / -43 |
| C1453 | `docs/refactor/HP06/2026-11-05T14-46-26-701Z-5c5c89/proxy-udp-wire.json` | +0 / -6 |
| C1454 | `docs/refactor/HP06/2026-11-05T14-46-26-701Z-5c5c89/summary.json` | +0 / -9 |
| C1455 | `docs/refactor/HP06/2026-11-05T14-59-06-738Z-1bcd17/linux-tests.json` | +0 / -12 |
| C1456 | `docs/refactor/HP06/2026-11-05T14-59-06-738Z-1bcd17/manifest.json` | +0 / -2209 |
| C1457 | `docs/refactor/HP06/2026-11-05T14-59-06-738Z-1bcd17/preflight.json` | +0 / -28 |
| C1458 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/cleanup.json` | +0 / -6 |
| C1459 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/deployed-billing.json` | +0 / -10 |
| C1460 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/deployed-halfclose.json` | +0 / -7 |
| C1461 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/deployed-payload.json` | +0 / -7 |
| C1462 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/guard-audit.json` | +0 / -29 |
| C1463 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/ownership.json` | +0 / -33 |
| C1464 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/release.json` | +0 / -2209 |
| C1465 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/runtime-audit.json` | +0 / -195 |
| C1466 | `docs/refactor/HP06/2026-11-05T15-00-08-523Z-3ff79e/summary.json` | +0 / -21 |
| C1467 | `docs/refactor/HP06/2026-11-05T15-02-38-219Z-440380/linux-tests.json` | +0 / -47 |
| C1468 | `docs/refactor/HP06/2026-11-05T15-02-38-219Z-440380/manifest.json` | +0 / -2210 |
| C1469 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/cleanup.json` | +0 / -7 |
| C1470 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/deployed-billing.json` | +0 / -10 |
| C1471 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/deployed-halfclose.json` | +0 / -6 |
| C1472 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/deployed-payload.json` | +0 / -6 |
| C1473 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/diagnostic-states.json` | +0 / -29 |
| C1474 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/failure.json` | +0 / -4 |
| C1475 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/guard-audit.json` | +0 / -13 |
| C1476 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/native-diagnostics.json` | +0 / -95 |
| C1477 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/ownership.json` | +0 / -10 |
| C1478 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/plan-protocol-status.json` | +0 / -29 |
| C1479 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/public-release.json` | +0 / -13 |
| C1480 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/release.json` | +0 / -2208 |
| C1481 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/switch.json` | +0 / -6 |
| C1482 | `docs/refactor/HP06/2026-11-05T15-02-50-184Z-b29477/traffic-storage-health.json` | +0 / -47 |
| C1483 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/creation-boundaries.json` | +0 / -5 |
| C1484 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/fixture-audit.json` | +0 / -5 |
| C1485 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/folder-ui-boundary.json` | +0 / -5 |
| C1486 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/forward-controls.json` | +0 / -97 |
| C1487 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/ownership-policy.json` | +0 / -7 |
| C1488 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/ownership.json` | +0 / -43 |
| C1489 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/proxy-accept-clear.json` | +0 / -4 |
| C1490 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/proxy-send-clear.json` | +0 / -4 |
| C1491 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/proxy-wire.json` | +0 / -11 |
| C1492 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/search-boundary.json` | +0 / -5 |
| C1493 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/statistics-boundary.json` | +0 / -6 |
| C1494 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/summary.json` | +0 / -9 |
| C1495 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/table-boundaries.json` | +0 / -18 |
| C1496 | `docs/refactor/HP06/2026-11-05T15-04-50-143Z-de00ae/tls-form-boundary.json` | +0 / -5 |
| C1497 | `docs/refactor/HP06/2026-11-05T15-12-00-189Z-b2eaf6/linux-tests.json` | +0 / -47 |
| C1498 | `docs/refactor/HP06/2026-11-05T15-12-00-189Z-b2eaf6/manifest.json` | +0 / -2211 |
| C1499 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/cleanup.json` | +0 / -7 |
| C1500 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/deployed-billing.json` | +0 / -10 |
| C1501 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/deployed-halfclose.json` | +0 / -6 |
| C1502 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/deployed-payload.json` | +0 / -6 |
| C1503 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/diagnostic-states.json` | +0 / -29 |
| C1504 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/forward-controls.json` | +0 / -7 |
| C1505 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/guard-audit.json` | +0 / -13 |
| C1506 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/native-diagnostics.json` | +0 / -95 |
| C1507 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/ownership.json` | +0 / -10 |
| C1508 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/plan-protocol-status.json` | +0 / -29 |
| C1509 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/public-release.json` | +0 / -13 |
| C1510 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/release.json` | +0 / -2208 |
| C1511 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/runtime-audit.json` | +0 / -196 |
| C1512 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/summary.json` | +0 / -17 |
| C1513 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/switch.json` | +0 / -6 |
| C1514 | `docs/refactor/HP06/2026-11-05T15-12-05-604Z-1d962f/traffic-storage-health.json` | +0 / -47 |
| C1515 | `docs/refactor/HP06/2026-11-05T15-13-37-115Z-066d5c/linux-tests.json` | +0 / -47 |
| C1516 | `docs/refactor/HP06/2026-11-05T15-13-37-115Z-066d5c/manifest.json` | +0 / -2212 |
| C1517 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/creation-boundaries.json` | +0 / -5 |
| C1518 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/fixture-audit.json` | +0 / -5 |
| C1519 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/folder-ui-boundary.json` | +0 / -5 |
| C1520 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/forward-controls.json` | +0 / -95 |
| C1521 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/ownership-policy.json` | +0 / -7 |
| C1522 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/ownership.json` | +0 / -43 |
| C1523 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/proxy-accept-clear.json` | +0 / -4 |
| C1524 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/proxy-send-clear.json` | +0 / -4 |
| C1525 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/proxy-wire.json` | +0 / -11 |
| C1526 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/search-boundary.json` | +0 / -5 |
| C1527 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/statistics-boundary.json` | +0 / -6 |
| C1528 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/summary.json` | +0 / -7 |
| C1529 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/table-boundaries.json` | +0 / -18 |
| C1530 | `docs/refactor/HP06/2026-11-05T15-14-06-544Z-2f733e/tls-form-boundary.json` | +0 / -5 |
| C1531 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/cleanup.json` | +0 / -6 |
| C1532 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/deployed-billing.json` | +0 / -10 |
| C1533 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/deployed-halfclose.json` | +0 / -7 |
| C1534 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/deployed-payload.json` | +0 / -7 |
| C1535 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/guard-audit.json` | +0 / -29 |
| C1536 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/ownership.json` | +0 / -33 |
| C1537 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/release.json` | +0 / -2209 |
| C1538 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/runtime-audit.json` | +0 / -195 |
| C1539 | `docs/refactor/HP06/2026-11-05T15-17-38-082Z-ef99ce/summary.json` | +0 / -21 |
| C1540 | `docs/refactor/HP06/2026-11-05T15-19-09-835Z-6ec5e4/summary.json` | +0 / -27 |
| C1541 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/fixture-audit.json` | +0 / -5 |
| C1542 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/forward-controls.json` | +0 / -33 |
| C1543 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/ownership.json` | +0 / -43 |
| C1544 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/proxy-accept-clear.json` | +0 / -4 |
| C1545 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/proxy-send-clear.json` | +0 / -4 |
| C1546 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/proxy-wire.json` | +0 / -11 |
| C1547 | `docs/refactor/HP06/2026-11-05T15-19-10-356Z-b0c398/summary.json` | +0 / -7 |
| C1548 | `docs/refactor/HP06/2026-11-05T15-26-51-542Z-ff2c80/ownership.json` | +0 / -9 |
| C1549 | `docs/refactor/HP06/2026-11-05T15-26-51-542Z-ff2c80/single-tunnel-controls.json` | +0 / -73 |
| C1550 | `docs/refactor/HP06/2026-11-05T15-26-51-542Z-ff2c80/summary.json` | +0 / -19 |
| C1551 | `docs/refactor/HP06/2026-11-05T15-27-28-105Z-44b775/ownership.json` | +0 / -9 |
| C1552 | `docs/refactor/HP06/2026-11-05T15-27-28-105Z-44b775/single-tunnel-controls.json` | +0 / -80 |
| C1553 | `docs/refactor/HP06/2026-11-05T15-27-28-105Z-44b775/summary.json` | +0 / -18 |
| C1554 | `docs/refactor/HP06/2026-11-05T15-28-18-663Z-4f05fb/ownership.json` | +0 / -9 |
| C1555 | `docs/refactor/HP06/2026-11-05T15-28-18-663Z-4f05fb/single-tunnel-controls.json` | +0 / -104 |
| C1556 | `docs/refactor/HP06/2026-11-05T15-28-18-663Z-4f05fb/summary.json` | +0 / -19 |
| C1557 | `docs/refactor/HP06/2026-11-05T15-29-09-571Z-6ff96d/ownership.json` | +0 / -26 |
| C1558 | `docs/refactor/HP06/2026-11-05T15-29-09-571Z-6ff96d/single-tunnel-controls.json` | +0 / -136 |
| C1559 | `docs/refactor/HP06/2026-11-05T15-29-09-571Z-6ff96d/summary.json` | +0 / -12 |
| C1560 | `docs/refactor/HP06/2026-11-05T15-29-47-400Z-2d5078/deployment-artifacts.json` | +0 / -17 |
| C1561 | `docs/refactor/HP06/LOAD_MEASUREMENTS.json` | +0 / -833 |
| C1562 | `docs/refactor/HP06/LOAD_RESULTS.md` | +0 / -11 |
| C1563 | `docs/refactor/HP06/PAGE_BUSINESS_ACCEPTANCE.md` | +0 / -64 |
| C1564 | `docs/refactor/HP06/PAGE_CONTROL_ACCEPTANCE.md` | +0 / -170 |
| C1565 | `docs/refactor/HP06/PEAK_RESULTS.md` | +0 / -33 |
| C1566 | `docs/refactor/HP06/PRE_REFACTOR_UDP_RESULTS.md` | +0 / -60 |
| C1567 | `docs/refactor/HP06/PROGRESS.md` | +0 / -19 |
| C1568 | `docs/refactor/HP06/QUIC_TRANSPORT.json` | +0 / -39 |
| C1569 | `docs/refactor/HP06/REALM_GOST_NATIVE_RESULTS.md` | +0 / -66 |
| C1570 | `docs/refactor/HP06/TCP_OPTIMIZATION_RESULTS.md` | +0 / -41 |
| C1571 | `docs/refactor/HP06/TCP_PHYSICAL_TUNNEL_RESULTS.md` | +0 / -47 |
| C1572 | `docs/refactor/HP06/TCP_SOURCE_REVIEW.json` | +0 / -223 |
| C1573 | `docs/refactor/HP06/TCP_UDP_OPTIMIZED_PERFORMANCE.md` | +0 / -73 |
| C1574 | `docs/refactor/HP06/UDP350_DIAGNOSIS.json` | +0 / -554 |
| C1575 | `docs/refactor/HP06/UDP350_DIAGNOSIS.md` | +0 / -74 |
| C1576 | `docs/refactor/HP06/UDP_BATCHING_RESULTS.md` | +0 / -79 |
| C1577 | `docs/refactor/HP06/WS_BUFFER_AND_HTTP_READY_RESULTS.md` | +0 / -25 |
| C1578 | `docs/refactor/HP06/capacity-latest.json` | +0 / -3 |
| C1579 | `docs/refactor/HP06/external-relays-latest.json` | +0 / -3 |
| C1580 | `docs/refactor/HP06/fault-latest.json` | +0 / -3 |
| C1581 | `docs/refactor/HP06/final-latest.json` | +0 / -3 |
| C1582 | `docs/refactor/HP06/http-ready-tests-latest.json` | +0 / -3 |
| C1583 | `docs/refactor/HP06/latest.json` | +0 / -3 |
| C1584 | `docs/refactor/HP06/peak-current-latest.json` | +0 / -3 |
| C1585 | `docs/refactor/HP06/peak-current-pool1-latest.json` | +0 / -3 |
| C1586 | `docs/refactor/HP06/peak-final-latest.json` | +0 / -3 |
| C1587 | `docs/refactor/HP06/peak-pre-refactor-latest.json` | +0 / -3 |
| C1588 | `docs/refactor/HP06/peak-tc-transport-latest.json` | +0 / -3 |
| C1589 | `docs/refactor/HP06/peak-tcp-current-latest.json` | +0 / -3 |
| C1590 | `docs/refactor/HP06/pre-refactor-once-latest.json` | +0 / -3 |
| C1591 | `docs/refactor/HP06/profile-build-latest.json` | +0 / -3 |
| C1592 | `docs/refactor/HP06/quality-latest.json` | +0 / -3 |
| C1593 | `docs/refactor/HP06/tc-full-tests-latest.json` | +0 / -3 |
| C1594 | `docs/refactor/HP06/tc-profile-build-latest.json` | +0 / -3 |
| C1595 | `docs/refactor/HP06/tc-quic-profile-latest.json` | +0 / -3 |
| C1596 | `docs/refactor/HP06/tc-tc01-tests-latest.json` | +0 / -3 |
| C1597 | `docs/refactor/HP06/tc-tc02-tests-latest.json` | +0 / -3 |
| C1598 | `docs/refactor/HP06/tc-tc03-tests-latest.json` | +0 / -3 |
| C1599 | `docs/refactor/HP06/tc-tc04-tests-latest.json` | +0 / -3 |
| C1600 | `docs/refactor/HP06/tc-tc05-tests-latest.json` | +0 / -3 |
| C1601 | `docs/refactor/HP06/tc-tc06-tests-latest.json` | +0 / -3 |
| C1602 | `docs/refactor/HP06/tc-transport-final-latest.json` | +0 / -4 |
| C1603 | `docs/refactor/HP06/ub-baseline-latest.json` | +0 / -3 |
| C1604 | `docs/refactor/HP06/ub-final-latest.json` | +0 / -3 |
| C1605 | `docs/refactor/HP06/ub01-tests-latest.json` | +0 / -3 |
| C1606 | `docs/refactor/HP06/ub02-tests-latest.json` | +0 / -3 |
| C1607 | `docs/refactor/HP06/ub03-tests-latest.json` | +0 / -3 |
| C1608 | `docs/refactor/HP06/ub04-tests-latest.json` | +0 / -3 |
| C1609 | `docs/refactor/HP06/ub06-tests-latest.json` | +0 / -3 |
| C1610 | `docs/refactor/HP06/udp350-cpu-only-latest.json` | +0 / -3 |
| C1611 | `docs/refactor/HP06/udp350-profile-latest.json` | +0 / -3 |
| C1612 | `docs/refactor/HP06/ws-buffer-tests-latest.json` | +0 / -3 |
| C1613 | `docs/refactor/RF00/2026-11-02T03-07-15-288Z-9df6a5/baseline.json` | +0 / -1902 |
| C1614 | `docs/refactor/RF00/2026-11-02T03-07-15-288Z-9df6a5/summary.json` | +0 / -14 |
| C1615 | `docs/refactor/RF00/RESULTS.md` | +0 / -26 |
| C1616 | `docs/refactor/RF00/latest.json` | +0 / -3 |
| C1617 | `docs/refactor/RF01/2026-11-02T03-14-58-568Z-cb4dac/windows-tests.json` | +0 / -5 |
| C1618 | `docs/refactor/RF01/2026-11-02T03-17-08-390Z-55ec63/linux-tests.json` | +0 / -26 |
| C1619 | `docs/refactor/RF01/2026-11-02T03-17-08-390Z-55ec63/manifest.json` | +0 / -15 |
| C1620 | `docs/refactor/RF01/2026-11-02T03-17-08-390Z-55ec63/windows-tests.json` | +0 / -5 |
| C1621 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/cleanup.json` | +0 / -6 |
| C1622 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/deployed-halfclose.json` | +0 / -7 |
| C1623 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/deployed-payload.json` | +0 / -7 |
| C1624 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/final-audit.json` | +0 / -191 |
| C1625 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/guard-audit.json` | +0 / -29 |
| C1626 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/ownership.json` | +0 / -33 |
| C1627 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/release.json` | +0 / -20 |
| C1628 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/runtime-audit.json` | +0 / -195 |
| C1629 | `docs/refactor/RF01/2026-11-02T03-20-05-514Z-f7c689/summary.json` | +0 / -13 |
| C1630 | `docs/refactor/RF01/RESULTS.md` | +0 / -44 |
| C1631 | `docs/refactor/RF01/latest.json` | +0 / -3 |
| C1632 | `docs/refactor/RF02/2026-11-02T03-37-02-695Z-ce3d28/before-tests.json` | +0 / -11 |
| C1633 | `docs/refactor/RF02/2026-11-02T03-39-00-484Z-4f55a1/counterexamples.json` | +0 / -4 |
| C1634 | `docs/refactor/RF02/2026-11-02T03-40-27-059Z-654664/manifest.json` | +0 / -27 |
| C1635 | `docs/refactor/RF02/2026-11-02T03-41-12-886Z-08e5df/old-bind-fixture.json` | +0 / -5 |
| C1636 | `docs/refactor/RF02/2026-11-02T03-41-25-442Z-521dbe/manifest.json` | +0 / -31 |
| C1637 | `docs/refactor/RF02/2026-11-02T03-42-10-030Z-ea3e77/linux-tests.json` | +0 / -19 |
| C1638 | `docs/refactor/RF02/2026-11-02T03-42-10-030Z-ea3e77/manifest.json` | +0 / -35 |
| C1639 | `docs/refactor/RF02/2026-11-02T03-42-10-030Z-ea3e77/windows-tests.json` | +0 / -5 |
| C1640 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/cleanup.json` | +0 / -6 |
| C1641 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/counterexample-audit.json` | +0 / -5 |
| C1642 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/deployed-halfclose.json` | +0 / -7 |
| C1643 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/deployed-payload.json` | +0 / -7 |
| C1644 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/final-audit.json` | +0 / -191 |
| C1645 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/guard-audit.json` | +0 / -29 |
| C1646 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/ownership.json` | +0 / -33 |
| C1647 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/release.json` | +0 / -40 |
| C1648 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/runtime-audit.json` | +0 / -195 |
| C1649 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/summary.json` | +0 / -16 |
| C1650 | `docs/refactor/RF02/2026-11-02T03-46-33-921Z-275900/toolchain.json` | +0 / -11 |
| C1651 | `docs/refactor/RF02/2026-11-02T03-55-45-801Z-b42fc8/linux-tests.json` | +0 / -12 |
| C1652 | `docs/refactor/RF02/2026-11-02T03-55-45-801Z-b42fc8/supplement.json` | +0 / -11 |
| C1653 | `docs/refactor/RF02/2026-11-02T04-12-08-021Z-38724e/before-control.json` | +0 / -6 |
| C1654 | `docs/refactor/RF02/2026-11-02T04-12-38-977Z-2e80c5/counterexample.json` | +0 / -3 |
| C1655 | `docs/refactor/RF02/2026-11-02T04-15-58-531Z-3a658b/control-tests.json` | +0 / -4 |
| C1656 | `docs/refactor/RF02/2026-11-02T04-17-45-221Z-e00bac/linux-tests.json` | +0 / -19 |
| C1657 | `docs/refactor/RF02/2026-11-02T04-17-45-221Z-e00bac/manifest.json` | +0 / -27 |
| C1658 | `docs/refactor/RF02/2026-11-02T04-17-45-221Z-e00bac/windows-tests.json` | +0 / -5 |
| C1659 | `docs/refactor/RF02/2026-11-02T04-20-05-353Z-d12887/linux-tests.json` | +0 / -19 |
| C1660 | `docs/refactor/RF02/2026-11-02T04-20-05-353Z-d12887/manifest.json` | +0 / -27 |
| C1661 | `docs/refactor/RF02/2026-11-02T04-20-05-353Z-d12887/windows-tests.json` | +0 / -5 |
| C1662 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/cleanup.json` | +0 / -6 |
| C1663 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/deployed-halfclose.json` | +0 / -7 |
| C1664 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/deployed-payload.json` | +0 / -7 |
| C1665 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/final-audit.json` | +0 / -191 |
| C1666 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/guard-audit.json` | +0 / -29 |
| C1667 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/ownership.json` | +0 / -33 |
| C1668 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/release.json` | +0 / -32 |
| C1669 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/runtime-audit.json` | +0 / -195 |
| C1670 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/summary.json` | +0 / -15 |
| C1671 | `docs/refactor/RF02/2026-11-02T04-21-04-686Z-26e82b/toolchain.json` | +0 / -11 |
| C1672 | `docs/refactor/RF02/2026-11-02T04-54-19-067Z-5601fc/before-cross-batch.json` | +0 / -6 |
| C1673 | `docs/refactor/RF02/2026-11-02T04-57-44-152Z-a1a055/cross-batch.json` | +0 / -3 |
| C1674 | `docs/refactor/RF02/2026-11-02T04-59-44-431Z-f8f8cd/windows-agent.json` | +0 / -3 |
| C1675 | `docs/refactor/RF02/2026-11-02T05-03-17-778Z-e655c2/windows-tests.json` | +0 / -4 |
| C1676 | `docs/refactor/RF02/2026-11-02T05-07-19-917Z-59a2e4/windows-tests.json` | +0 / -4 |
| C1677 | `docs/refactor/RF02/2026-11-02T05-10-16-610Z-dd7a63/linux-tests.json` | +0 / -19 |
| C1678 | `docs/refactor/RF02/2026-11-02T05-10-16-610Z-dd7a63/manifest.json` | +0 / -40 |
| C1679 | `docs/refactor/RF02/2026-11-02T05-10-16-610Z-dd7a63/windows-tests.json` | +0 / -5 |
| C1680 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/cleanup.json` | +0 / -6 |
| C1681 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/deployed-billing.json` | +0 / -10 |
| C1682 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/deployed-halfclose.json` | +0 / -7 |
| C1683 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/deployed-payload.json` | +0 / -7 |
| C1684 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/development-checks.json` | +0 / -17 |
| C1685 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/final-audit.json` | +0 / -191 |
| C1686 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/guard-audit.json` | +0 / -29 |
| C1687 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/ownership.json` | +0 / -33 |
| C1688 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/release.json` | +0 / -44 |
| C1689 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/runtime-audit.json` | +0 / -195 |
| C1690 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/summary.json` | +0 / -15 |
| C1691 | `docs/refactor/RF02/2026-11-02T05-10-37-506Z-111ce8/toolchain.json` | +0 / -11 |
| C1692 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/development-checks.json` | +0 / -21 |
| C1693 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/linux-tests.json` | +0 / -47 |
| C1694 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/manifest.json` | +0 / -418 |
| C1695 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/summary.json` | +0 / -7 |
| C1696 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/windows-platform-baseline.json` | +0 / -7 |
| C1697 | `docs/refactor/RF02/2026-11-02T05-38-05-115Z-7f424e/windows-tests.json` | +0 / -9 |
| C1698 | `docs/refactor/RF02/2026-11-02T06-35-19-896Z-30fcc9/linux-tests.json` | +0 / -19 |
| C1699 | `docs/refactor/RF02/2026-11-02T06-35-19-896Z-30fcc9/manifest.json` | +0 / -251 |
| C1700 | `docs/refactor/RF02/2026-11-02T06-35-19-896Z-30fcc9/race-toolchain.json` | +0 / -8 |
| C1701 | `docs/refactor/RF02/2026-11-02T06-35-19-896Z-30fcc9/summary.json` | +0 / -21 |
| C1702 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/cleanup.json` | +0 / -6 |
| C1703 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/deployed-billing.json` | +0 / -10 |
| C1704 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/deployed-halfclose.json` | +0 / -7 |
| C1705 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/deployed-payload.json` | +0 / -7 |
| C1706 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/guard-audit.json` | +0 / -29 |
| C1707 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/ownership.json` | +0 / -33 |
| C1708 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/release.json` | +0 / -420 |
| C1709 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/runtime-audit.json` | +0 / -195 |
| C1710 | `docs/refactor/RF02/2026-11-02T06-37-26-352Z-bfaa3b/summary.json` | +0 / -16 |
| C1711 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/cleanup.json` | +0 / -7 |
| C1712 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/deployed-billing.json` | +0 / -10 |
| C1713 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/diagnostic-states.json` | +0 / -29 |
| C1714 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/guard-audit.json` | +0 / -13 |
| C1715 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/ownership.json` | +0 / -10 |
| C1716 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/release.json` | +0 / -256 |
| C1717 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/runtime-audit.json` | +0 / -196 |
| C1718 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/summary.json` | +0 / -11 |
| C1719 | `docs/refactor/RF02/2026-11-02T06-39-36-564Z-79f1ea/switch.json` | +0 / -6 |
| C1720 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/development-checks.json` | +0 / -21 |
| C1721 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/linux-tests.json` | +0 / -47 |
| C1722 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/manifest.json` | +0 / -418 |
| C1723 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/summary.json` | +0 / -7 |
| C1724 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/windows-platform-baseline.json` | +0 / -7 |
| C1725 | `docs/refactor/RF02/2026-11-02T06-47-32-520Z-d12706/windows-tests.json` | +0 / -9 |
| C1726 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/cleanup.json` | +0 / -6 |
| C1727 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/deployed-billing.json` | +0 / -10 |
| C1728 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/deployed-halfclose.json` | +0 / -7 |
| C1729 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/deployed-payload.json` | +0 / -7 |
| C1730 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/final-audit.json` | +0 / -247 |
| C1731 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/guard-audit.json` | +0 / -29 |
| C1732 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/ownership.json` | +0 / -33 |
| C1733 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/release.json` | +0 / -420 |
| C1734 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/runtime-audit.json` | +0 / -195 |
| C1735 | `docs/refactor/RF02/2026-11-02T06-49-18-207Z-fc7d97/summary.json` | +0 / -16 |
| C1736 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/development-checks.json` | +0 / -21 |
| C1737 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/linux-tests.json` | +0 / -47 |
| C1738 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/manifest.json` | +0 / -418 |
| C1739 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/summary.json` | +0 / -7 |
| C1740 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/windows-platform-baseline.json` | +0 / -7 |
| C1741 | `docs/refactor/RF02/2026-11-02T06-54-51-622Z-aa0d42/windows-tests.json` | +0 / -9 |
| C1742 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/cleanup.json` | +0 / -6 |
| C1743 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/deployed-billing.json` | +0 / -10 |
| C1744 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/deployed-halfclose.json` | +0 / -7 |
| C1745 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/deployed-payload.json` | +0 / -7 |
| C1746 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/guard-audit.json` | +0 / -29 |
| C1747 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/ownership.json` | +0 / -33 |
| C1748 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/release.json` | +0 / -420 |
| C1749 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/runtime-audit.json` | +0 / -195 |
| C1750 | `docs/refactor/RF02/2026-11-02T06-56-27-041Z-80fae4/summary.json` | +0 / -16 |
| C1751 | `docs/refactor/RF02/2026-11-02T07-00-41-119Z-9b9063/linux-tests.json` | +0 / -48 |
| C1752 | `docs/refactor/RF02/2026-11-02T07-00-41-119Z-9b9063/manifest.json` | +0 / -418 |
| C1753 | `docs/refactor/RF02/2026-11-02T07-00-41-119Z-9b9063/reused-checks.json` | +0 / -35 |
| C1754 | `docs/refactor/RF02/2026-11-02T07-00-41-119Z-9b9063/summary.json` | +0 / -7 |
| C1755 | `docs/refactor/RF02/2026-11-02T07-01-33-631Z-e83817/summary.json` | +0 / -5 |
| C1756 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/cleanup.json` | +0 / -6 |
| C1757 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/deployed-billing.json` | +0 / -10 |
| C1758 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/deployed-halfclose.json` | +0 / -7 |
| C1759 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/deployed-payload.json` | +0 / -7 |
| C1760 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/final-audit.json` | +0 / -247 |
| C1761 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/guard-audit.json` | +0 / -29 |
| C1762 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/ownership.json` | +0 / -33 |
| C1763 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/release.json` | +0 / -420 |
| C1764 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/runtime-audit.json` | +0 / -195 |
| C1765 | `docs/refactor/RF02/2026-11-02T07-02-51-581Z-cd6221/summary.json` | +0 / -16 |
| C1766 | `docs/refactor/RF02/CONTROL_RECEIVE_RESULTS.md` | +0 / -68 |
| C1767 | `docs/refactor/RF02/CROSS_BATCH_RESULTS.md` | +0 / -81 |
| C1768 | `docs/refactor/RF02/LISTENER_AND_CLOSE_RESULTS.md` | +0 / -87 |
| C1769 | `docs/refactor/RF02/PROGRESS.md` | +0 / -72 |
| C1770 | `docs/refactor/RF02/completion.json` | +0 / -60 |
| C1771 | `docs/refactor/RF02/latest.json` | +0 / -3 |
| C1772 | `docs/refactor/RF02/master-latest.json` | +0 / -3 |
| C1773 | `docs/refactor/RF03/2026-11-02T09-25-50-230Z-5ea379/before-counterexample.json` | +0 / -8 |
| C1774 | `docs/refactor/RF03/2026-11-02T09-25-50-230Z-5ea379/linux-tests.json` | +0 / -26 |
| C1775 | `docs/refactor/RF03/2026-11-02T09-25-50-230Z-5ea379/manifest.json` | +0 / -454 |
| C1776 | `docs/refactor/RF03/2026-11-02T09-25-50-230Z-5ea379/summary.json` | +0 / -10 |
| C1777 | `docs/refactor/RF03/2026-11-02T09-25-50-230Z-5ea379/windows-tests.json` | +0 / -9 |
| C1778 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/cleanup.json` | +0 / -6 |
| C1779 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/deployed-billing.json` | +0 / -10 |
| C1780 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/deployed-halfclose.json` | +0 / -7 |
| C1781 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/deployed-payload.json` | +0 / -7 |
| C1782 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/guard-audit.json` | +0 / -29 |
| C1783 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/ownership.json` | +0 / -33 |
| C1784 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/release.json` | +0 / -456 |
| C1785 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/runtime-audit.json` | +0 / -195 |
| C1786 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/summary.json` | +0 / -16 |
| C1787 | `docs/refactor/RF03/2026-11-02T09-29-21-864Z-8c7ad3/toolchain.json` | +0 / -13 |
| C1788 | `docs/refactor/RF03/2026-11-02T10-09-00-050Z-7cedab/linux-tests.json` | +0 / -33 |
| C1789 | `docs/refactor/RF03/2026-11-02T10-09-00-050Z-7cedab/manifest.json` | +0 / -471 |
| C1790 | `docs/refactor/RF03/2026-11-02T10-09-00-050Z-7cedab/packet-benchmark.json` | +0 / -303 |
| C1791 | `docs/refactor/RF03/2026-11-02T10-09-00-050Z-7cedab/summary.json` | +0 / -10 |
| C1792 | `docs/refactor/RF03/2026-11-02T10-09-00-050Z-7cedab/windows-tests.json` | +0 / -10 |
| C1793 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/cleanup.json` | +0 / -6 |
| C1794 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/deployed-billing.json` | +0 / -10 |
| C1795 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/deployed-halfclose.json` | +0 / -7 |
| C1796 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/deployed-payload.json` | +0 / -7 |
| C1797 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/guard-audit.json` | +0 / -29 |
| C1798 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/ownership.json` | +0 / -33 |
| C1799 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/post-cleanup-resources.json` | +0 / -24 |
| C1800 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/release.json` | +0 / -472 |
| C1801 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/runtime-audit.json` | +0 / -195 |
| C1802 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/summary.json` | +0 / -16 |
| C1803 | `docs/refactor/RF03/2026-11-02T10-13-30-315Z-510d9f/toolchain.json` | +0 / -13 |
| C1804 | `docs/refactor/RF03/2026-11-02T10-51-39-742Z-46763c/manifest.json` | +0 / -490 |
| C1805 | `docs/refactor/RF03/2026-11-02T10-53-05-802Z-608534/development-checks.json` | +0 / -6 |
| C1806 | `docs/refactor/RF03/2026-11-02T10-53-05-802Z-608534/manifest.json` | +0 / -490 |
| C1807 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/cli-validation.json` | +0 / -24 |
| C1808 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/development-checks.json` | +0 / -14 |
| C1809 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/linux-tests.json` | +0 / -33 |
| C1810 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/manifest.json` | +0 / -490 |
| C1811 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/summary.json` | +0 / -11 |
| C1812 | `docs/refactor/RF03/2026-11-02T10-54-27-173Z-4c562c/windows-tests.json` | +0 / -10 |
| C1813 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/active-tcp-limits.json` | +0 / -24 |
| C1814 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/cleanup.json` | +0 / -6 |
| C1815 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/deployed-billing.json` | +0 / -10 |
| C1816 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/deployed-halfclose.json` | +0 / -7 |
| C1817 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/deployed-payload.json` | +0 / -7 |
| C1818 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/guard-audit.json` | +0 / -29 |
| C1819 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/ownership.json` | +0 / -33 |
| C1820 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/release.json` | +0 / -492 |
| C1821 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/runtime-audit.json` | +0 / -195 |
| C1822 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/summary.json` | +0 / -16 |
| C1823 | `docs/refactor/RF03/2026-11-02T10-57-17-687Z-dfcd02/toolchain.json` | +0 / -13 |
| C1824 | `docs/refactor/RF03/2026-11-02T11-31-20-539Z-155aa5/cli-validation.json` | +0 / -66 |
| C1825 | `docs/refactor/RF03/2026-11-02T11-31-20-539Z-155aa5/linux-tests.json` | +0 / -33 |
| C1826 | `docs/refactor/RF03/2026-11-02T11-31-20-539Z-155aa5/manifest.json` | +0 / -510 |
| C1827 | `docs/refactor/RF03/2026-11-02T11-31-20-539Z-155aa5/summary.json` | +0 / -15 |
| C1828 | `docs/refactor/RF03/2026-11-02T11-31-20-539Z-155aa5/windows-tests.json` | +0 / -10 |
| C1829 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/active-admission-limits.json` | +0 / -64 |
| C1830 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/cleanup.json` | +0 / -6 |
| C1831 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/deployed-billing.json` | +0 / -10 |
| C1832 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/deployed-halfclose.json` | +0 / -7 |
| C1833 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/deployed-payload.json` | +0 / -7 |
| C1834 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/guard-audit.json` | +0 / -29 |
| C1835 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/ownership.json` | +0 / -33 |
| C1836 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/release.json` | +0 / -512 |
| C1837 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/runtime-audit.json` | +0 / -195 |
| C1838 | `docs/refactor/RF03/2026-11-02T11-32-29-456Z-4b2ed2/summary.json` | +0 / -16 |
| C1839 | `docs/refactor/RF03/2026-11-02T11-53-05-049Z-d21fe8/failure.json` | +0 / -9 |
| C1840 | `docs/refactor/RF03/2026-11-02T11-53-05-049Z-d21fe8/manifest.json` | +0 / -518 |
| C1841 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/cli-validation.json` | +0 / -48 |
| C1842 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/development-checks.json` | +0 / -6 |
| C1843 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/linux-tests.json` | +0 / -26 |
| C1844 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/manifest.json` | +0 / -518 |
| C1845 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/summary.json` | +0 / -12 |
| C1846 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/user-buffer-benchmark.json` | +0 / -59 |
| C1847 | `docs/refactor/RF03/2026-11-02T11-53-39-483Z-318ced/windows-tests.json` | +0 / -9 |
| C1848 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/active-admission-limits.json` | +0 / -76 |
| C1849 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/cleanup.json` | +0 / -6 |
| C1850 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/deployed-billing.json` | +0 / -10 |
| C1851 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/deployed-halfclose.json` | +0 / -7 |
| C1852 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/deployed-payload.json` | +0 / -7 |
| C1853 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/guard-audit.json` | +0 / -29 |
| C1854 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/ownership.json` | +0 / -33 |
| C1855 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/release.json` | +0 / -520 |
| C1856 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/runtime-audit.json` | +0 / -195 |
| C1857 | `docs/refactor/RF03/2026-11-02T11-54-26-081Z-bede84/summary.json` | +0 / -16 |
| C1858 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/cli-validation.json` | +0 / -90 |
| C1859 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/development-checks.json` | +0 / -4 |
| C1860 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/linux-tests.json` | +0 / -26 |
| C1861 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/manifest.json` | +0 / -534 |
| C1862 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/summary.json` | +0 / -15 |
| C1863 | `docs/refactor/RF03/2026-11-02T12-16-30-664Z-fc1909/windows-tests.json` | +0 / -9 |
| C1864 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/active-admission-limits.json` | +0 / -100 |
| C1865 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/cleanup.json` | +0 / -6 |
| C1866 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/deployed-billing.json` | +0 / -10 |
| C1867 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/deployed-halfclose.json` | +0 / -7 |
| C1868 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/deployed-payload.json` | +0 / -7 |
| C1869 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/guard-audit.json` | +0 / -29 |
| C1870 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/ownership.json` | +0 / -33 |
| C1871 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/release.json` | +0 / -536 |
| C1872 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/runtime-audit.json` | +0 / -195 |
| C1873 | `docs/refactor/RF03/2026-11-02T12-17-46-581Z-dc88cc/summary.json` | +0 / -16 |
| C1874 | `docs/refactor/RF03/2026-11-02T12-32-33-012Z-10dc0c/cli-validation.json` | +0 / -48 |
| C1875 | `docs/refactor/RF03/2026-11-02T12-32-33-012Z-10dc0c/linux-tests.json` | +0 / -26 |
| C1876 | `docs/refactor/RF03/2026-11-02T12-32-33-012Z-10dc0c/manifest.json` | +0 / -546 |
| C1877 | `docs/refactor/RF03/2026-11-02T12-32-33-012Z-10dc0c/summary.json` | +0 / -15 |
| C1878 | `docs/refactor/RF03/2026-11-02T12-32-33-012Z-10dc0c/windows-tests.json` | +0 / -9 |
| C1879 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/active-admission-limits.json` | +0 / -112 |
| C1880 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/cleanup.json` | +0 / -6 |
| C1881 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/deployed-billing.json` | +0 / -10 |
| C1882 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/deployed-halfclose.json` | +0 / -7 |
| C1883 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/deployed-payload.json` | +0 / -7 |
| C1884 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/guard-audit.json` | +0 / -29 |
| C1885 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/ownership.json` | +0 / -33 |
| C1886 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/release.json` | +0 / -548 |
| C1887 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/runtime-audit.json` | +0 / -195 |
| C1888 | `docs/refactor/RF03/2026-11-02T12-33-29-788Z-16b062/summary.json` | +0 / -16 |
| C1889 | `docs/refactor/RF03/2026-11-02T12-39-57-107Z-97c312/cli-validation.json` | +0 / -90 |
| C1890 | `docs/refactor/RF03/2026-11-02T12-39-57-107Z-97c312/linux-tests.json` | +0 / -26 |
| C1891 | `docs/refactor/RF03/2026-11-02T12-39-57-107Z-97c312/manifest.json` | +0 / -558 |
| C1892 | `docs/refactor/RF03/2026-11-02T12-39-57-107Z-97c312/summary.json` | +0 / -15 |
| C1893 | `docs/refactor/RF03/2026-11-02T12-39-57-107Z-97c312/windows-tests.json` | +0 / -9 |
| C1894 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/active-admission-limits.json` | +0 / -136 |
| C1895 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/cleanup.json` | +0 / -6 |
| C1896 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/deployed-billing.json` | +0 / -10 |
| C1897 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/deployed-halfclose.json` | +0 / -7 |
| C1898 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/deployed-payload.json` | +0 / -7 |
| C1899 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/guard-audit.json` | +0 / -29 |
| C1900 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/ownership.json` | +0 / -33 |
| C1901 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/release.json` | +0 / -560 |
| C1902 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/runtime-audit.json` | +0 / -195 |
| C1903 | `docs/refactor/RF03/2026-11-02T12-41-07-852Z-ef4560/summary.json` | +0 / -16 |
| C1904 | `docs/refactor/RF03/2026-11-02T12-55-32-377Z-8b57c2/cli-validation.json` | +0 / -426 |
| C1905 | `docs/refactor/RF03/2026-11-02T12-55-32-377Z-8b57c2/linux-tests.json` | +0 / -33 |
| C1906 | `docs/refactor/RF03/2026-11-02T12-55-32-377Z-8b57c2/manifest.json` | +0 / -611 |
| C1907 | `docs/refactor/RF03/2026-11-02T12-55-32-377Z-8b57c2/windows-tests.json` | +0 / -9 |
| C1908 | `docs/refactor/RF03/2026-11-02T12-58-06-412Z-ace1fa/linux-tests.json` | +0 / -12 |
| C1909 | `docs/refactor/RF03/2026-11-02T12-58-06-412Z-ace1fa/manifest.json` | +0 / -5 |
| C1910 | `docs/refactor/RF03/2026-11-02T13-00-34-874Z-3e5cd4/linux-tests.json` | +0 / -12 |
| C1911 | `docs/refactor/RF03/2026-11-02T13-00-34-874Z-3e5cd4/manifest.json` | +0 / -5 |
| C1912 | `docs/refactor/RF03/2026-11-02T13-04-04-501Z-ed55cd/linux-tests.json` | +0 / -12 |
| C1913 | `docs/refactor/RF03/2026-11-02T13-04-04-501Z-ed55cd/manifest.json` | +0 / -5 |
| C1914 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/cli-validation.json` | +0 / -426 |
| C1915 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/development-checks.json` | +0 / -34 |
| C1916 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/final-native-cycles.json` | +0 / -78 |
| C1917 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/linux-tests.json` | +0 / -68 |
| C1918 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/manifest.json` | +0 / -611 |
| C1919 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/memory-map.json` | +0 / -84 |
| C1920 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/summary.json` | +0 / -15 |
| C1921 | `docs/refactor/RF03/2026-11-02T13-07-51-358Z-9cc82c/windows-tests.json` | +0 / -11 |
| C1922 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/active-admission-limits.json` | +0 / -148 |
| C1923 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/cleanup.json` | +0 / -6 |
| C1924 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/deployed-billing.json` | +0 / -10 |
| C1925 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/deployed-halfclose.json` | +0 / -7 |
| C1926 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/deployed-payload.json` | +0 / -7 |
| C1927 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/guard-audit.json` | +0 / -29 |
| C1928 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/ownership.json` | +0 / -33 |
| C1929 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/release.json` | +0 / -612 |
| C1930 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/runtime-audit.json` | +0 / -195 |
| C1931 | `docs/refactor/RF03/2026-11-02T13-10-10-418Z-b77142/summary.json` | +0 / -16 |
| C1932 | `docs/refactor/RF03/ADMISSION_LEASE_RESULTS.md` | +0 / -68 |
| C1933 | `docs/refactor/RF03/AUTHORIZED_UDP_RESULTS.md` | +0 / -11 |
| C1934 | `docs/refactor/RF03/FINAL_RESULTS.md` | +0 / -51 |
| C1935 | `docs/refactor/RF03/INBOUND_ADMISSION_RESULTS.md` | +0 / -71 |
| C1936 | `docs/refactor/RF03/MEMORY_ACCOUNTING_AND_HANDOFF.md` | +0 / -74 |
| C1937 | `docs/refactor/RF03/OUTBOUND_SLOT_RESULTS.md` | +0 / -13 |
| C1938 | `docs/refactor/RF03/PACKET_OWNERSHIP_RESULTS.md` | +0 / -85 |
| C1939 | `docs/refactor/RF03/PENDING_ADMISSION_RESULTS.md` | +0 / -69 |
| C1940 | `docs/refactor/RF03/PROGRESS.md` | +0 / -23 |
| C1941 | `docs/refactor/RF03/RESOURCE_BUDGET_MAP.md` | +0 / -29 |
| C1942 | `docs/refactor/RF03/TCP_PROCESS_BUDGET_RESULTS.md` | +0 / -55 |
| C1943 | `docs/refactor/RF03/USER_UDP_BUFFER_RESULTS.md` | +0 / -68 |
| C1944 | `docs/refactor/RF03/latest.json` | +0 / -3 |
| C1945 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/extraction-review.json` | +0 / -9 |
| C1946 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/linux-tests.json` | +0 / -54 |
| C1947 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/manifest.json` | +0 / -586 |
| C1948 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/native-cycles.json` | +0 / -79 |
| C1949 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/summary.json` | +0 / -15 |
| C1950 | `docs/refactor/RF04/2026-11-02T13-38-27-802Z-a24aa5/windows-tests.json` | +0 / -9 |
| C1951 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/active-admission-limits.json` | +0 / -148 |
| C1952 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/cleanup.json` | +0 / -6 |
| C1953 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/deployed-billing.json` | +0 / -10 |
| C1954 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/deployed-halfclose.json` | +0 / -7 |
| C1955 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/deployed-payload.json` | +0 / -7 |
| C1956 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/guard-audit.json` | +0 / -29 |
| C1957 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/ownership.json` | +0 / -33 |
| C1958 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/release.json` | +0 / -588 |
| C1959 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/runtime-audit.json` | +0 / -195 |
| C1960 | `docs/refactor/RF04/2026-11-02T13-39-25-892Z-98a5b3/summary.json` | +0 / -16 |
| C1961 | `docs/refactor/RF04/2026-11-02T13-46-55-845Z-542f58/benchmark-plan.json` | +0 / -18 |
| C1962 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/engine-layout.json` | +0 / -21 |
| C1963 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/linux-tests.json` | +0 / -54 |
| C1964 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/manifest.json` | +0 / -595 |
| C1965 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/native-cycles.json` | +0 / -79 |
| C1966 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/queue-benchmark.json` | +0 / -134 |
| C1967 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/summary.json` | +0 / -15 |
| C1968 | `docs/refactor/RF04/2026-11-02T13-53-08-337Z-3e3f50/windows-tests.json` | +0 / -9 |
| C1969 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/active-admission-limits.json` | +0 / -148 |
| C1970 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/cleanup.json` | +0 / -6 |
| C1971 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/deployed-billing.json` | +0 / -10 |
| C1972 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/deployed-halfclose.json` | +0 / -7 |
| C1973 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/deployed-payload.json` | +0 / -7 |
| C1974 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/guard-audit.json` | +0 / -29 |
| C1975 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/ownership.json` | +0 / -33 |
| C1976 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/release.json` | +0 / -596 |
| C1977 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/runtime-audit.json` | +0 / -195 |
| C1978 | `docs/refactor/RF04/2026-11-02T13-54-33-322Z-0800ff/summary.json` | +0 / -16 |
| C1979 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/baseline-directed-cycles.json` | +0 / -10 |
| C1980 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/directed-cycles.json` | +0 / -8 |
| C1981 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/known-quic-exit.json` | +0 / -26 |
| C1982 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/linux-tests.json` | +0 / -19 |
| C1983 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/manifest.json` | +0 / -595 |
| C1984 | `docs/refactor/RF04/2026-11-02T13-59-06-448Z-752924/windows-tests.json` | +0 / -9 |
| C1985 | `docs/refactor/RF04/2026-11-02T14-07-14-372Z-a8549c/known-tls-eof.json` | +0 / -21 |
| C1986 | `docs/refactor/RF04/2026-11-02T14-07-14-372Z-a8549c/linux-tests.json` | +0 / -12 |
| C1987 | `docs/refactor/RF04/2026-11-02T14-07-14-372Z-a8549c/manifest.json` | +0 / -603 |
| C1988 | `docs/refactor/RF04/2026-11-02T14-07-14-372Z-a8549c/windows-tests.json` | +0 / -9 |
| C1989 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/development-checks.json` | +0 / -11 |
| C1990 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/engine-layout.json` | +0 / -21 |
| C1991 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/extraction-review.json` | +0 / -18 |
| C1992 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/linux-tests.json` | +0 / -22 |
| C1993 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/manifest.json` | +0 / -611 |
| C1994 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/native-cycles.json` | +0 / -8 |
| C1995 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/native-transport-followup.json` | +0 / -8 |
| C1996 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/queue-benchmark.json` | +0 / -134 |
| C1997 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/summary.json` | +0 / -34 |
| C1998 | `docs/refactor/RF04/2026-11-02T14-11-21-687Z-fd2794/windows-tests.json` | +0 / -9 |
| C1999 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/active-admission-limits.json` | +0 / -148 |
| C2000 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/cleanup.json` | +0 / -6 |
| C2001 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/deployed-billing.json` | +0 / -10 |
| C2002 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/deployed-halfclose.json` | +0 / -7 |
| C2003 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/deployed-payload.json` | +0 / -7 |
| C2004 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/guard-audit.json` | +0 / -29 |
| C2005 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/ownership.json` | +0 / -33 |
| C2006 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/release.json` | +0 / -596 |
| C2007 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/runtime-audit.json` | +0 / -195 |
| C2008 | `docs/refactor/RF04/2026-11-02T14-12-38-143Z-fbaa1f/summary.json` | +0 / -32 |
| C2009 | `docs/refactor/RF04/2026-11-03T00-46-09-577Z-62ef54/benchmark-plan.json` | +0 / -23 |
| C2010 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/benchmarks.json` | +0 / -564 |
| C2011 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/carried-gates.json` | +0 / -21 |
| C2012 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/engine-layout.json` | +0 / -26 |
| C2013 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/linux-tests.json` | +0 / -34 |
| C2014 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/manifest.json` | +0 / -624 |
| C2015 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/source-review.json` | +0 / -10 |
| C2016 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/summary.json` | +0 / -29 |
| C2017 | `docs/refactor/RF04/2026-11-03T00-52-39-196Z-07987c/windows-tests.json` | +0 / -11 |
| C2018 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/active-admission-limits.json` | +0 / -148 |
| C2019 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/cleanup.json` | +0 / -6 |
| C2020 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/deployed-billing.json` | +0 / -10 |
| C2021 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/deployed-halfclose.json` | +0 / -7 |
| C2022 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/deployed-payload.json` | +0 / -7 |
| C2023 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/guard-audit.json` | +0 / -29 |
| C2024 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/ownership.json` | +0 / -33 |
| C2025 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/release.json` | +0 / -608 |
| C2026 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/runtime-audit.json` | +0 / -195 |
| C2027 | `docs/refactor/RF04/2026-11-03T00-53-54-881Z-899d67/summary.json` | +0 / -32 |
| C2028 | `docs/refactor/RF04/FINAL_RESULTS.md` | +0 / -17 |
| C2029 | `docs/refactor/RF04/PACKET_ENGINE_RESULTS.md` | +0 / -49 |
| C2030 | `docs/refactor/RF04/PROGRESS.md` | +0 / -15 |
| C2031 | `docs/refactor/RF04/SESSION_SHARDS_RESULTS.md` | +0 / -57 |
| C2032 | `docs/refactor/RF04/STREAM_ENGINE_RESULTS.md` | +0 / -37 |
| C2033 | `docs/refactor/RF04/latest.json` | +0 / -3 |
| C2034 | `docs/refactor/RF05/2026-11-03T01-12-09-929Z-093594/manifest.json` | +0 / -7 |
| C2035 | `docs/refactor/RF05/2026-11-03T01-12-09-929Z-093594/smux-tests.json` | +0 / -9 |
| C2036 | `docs/refactor/RF05/2026-11-03T01-12-09-929Z-093594/summary.json` | +0 / -6 |
| C2037 | `docs/refactor/RF05/2026-11-03T01-15-13-755Z-fbe837/development-checks.json` | +0 / -10 |
| C2038 | `docs/refactor/RF05/2026-11-03T01-15-13-755Z-fbe837/linux-tests.json` | +0 / -12 |
| C2039 | `docs/refactor/RF05/2026-11-03T01-15-13-755Z-fbe837/manifest.json` | +0 / -704 |
| C2040 | `docs/refactor/RF05/2026-11-03T01-15-13-755Z-fbe837/smux-tests.json` | +0 / -9 |
| C2041 | `docs/refactor/RF05/2026-11-03T01-15-13-755Z-fbe837/windows-checks.json` | +0 / -14 |
| C2042 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/eof-repeat.json` | +0 / -12 |
| C2043 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/linux-tests.json` | +0 / -51 |
| C2044 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/manifest.json` | +0 / -700 |
| C2045 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/smux-tests.json` | +0 / -9 |
| C2046 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/summary.json` | +0 / -33 |
| C2047 | `docs/refactor/RF05/2026-11-03T01-17-18-591Z-aff3c1/windows-checks.json` | +0 / -10 |
| C2048 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/development-checks.json` | +0 / -11 |
| C2049 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/eof-repeat.json` | +0 / -12 |
| C2050 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/linux-tests.json` | +0 / -51 |
| C2051 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/manifest.json` | +0 / -700 |
| C2052 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/smux-tests.json` | +0 / -9 |
| C2053 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/source-review.json` | +0 / -11 |
| C2054 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/summary.json` | +0 / -33 |
| C2055 | `docs/refactor/RF05/2026-11-03T01-18-50-002Z-cd123b/windows-checks.json` | +0 / -10 |
| C2056 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/active-admission-limits.json` | +0 / -148 |
| C2057 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/cleanup.json` | +0 / -6 |
| C2058 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/deployed-billing.json` | +0 / -10 |
| C2059 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/deployed-halfclose.json` | +0 / -7 |
| C2060 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/deployed-payload.json` | +0 / -7 |
| C2061 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/guard-audit.json` | +0 / -29 |
| C2062 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/ownership.json` | +0 / -33 |
| C2063 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/release.json` | +0 / -680 |
| C2064 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/runtime-audit.json` | +0 / -195 |
| C2065 | `docs/refactor/RF05/2026-11-03T01-20-45-599Z-ef4292/summary.json` | +0 / -38 |
| C2066 | `docs/refactor/RF05/2026-11-03T01-52-37-846Z-bd5465/manifest.json` | +0 / -5 |
| C2067 | `docs/refactor/RF05/2026-11-03T01-52-57-600Z-dc27a6/linux-tests.json` | +0 / -12 |
| C2068 | `docs/refactor/RF05/2026-11-03T01-52-57-600Z-dc27a6/manifest.json` | +0 / -5 |
| C2069 | `docs/refactor/RF05/2026-11-03T01-53-12-466Z-034b04/linux-tests.json` | +0 / -12 |
| C2070 | `docs/refactor/RF05/2026-11-03T01-53-12-466Z-034b04/quic-exit-check.json` | +0 / -20 |
| C2071 | `docs/refactor/RF05/2026-11-03T01-56-21-483Z-dc930e/exit-repeat.json` | +0 / -20 |
| C2072 | `docs/refactor/RF05/2026-11-03T01-56-21-483Z-dc930e/linux-tests.json` | +0 / -19 |
| C2073 | `docs/refactor/RF05/2026-11-03T01-56-21-483Z-dc930e/manifest.json` | +0 / -689 |
| C2074 | `docs/refactor/RF05/2026-11-03T01-56-21-483Z-dc930e/summary.json` | +0 / -8 |
| C2075 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/cleanup.json` | +0 / -6 |
| C2076 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/deployed-billing.json` | +0 / -10 |
| C2077 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/deployed-halfclose.json` | +0 / -7 |
| C2078 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/deployed-payload.json` | +0 / -7 |
| C2079 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/guard-audit.json` | +0 / -29 |
| C2080 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/ownership.json` | +0 / -33 |
| C2081 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/release.json` | +0 / -688 |
| C2082 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/runtime-audit.json` | +0 / -195 |
| C2083 | `docs/refactor/RF05/2026-11-03T01-57-18-160Z-2f10b0/summary.json` | +0 / -19 |
| C2084 | `docs/refactor/RF05/2026-11-03T02-18-07-830Z-fa3200/linux-tests.json` | +0 / -12 |
| C2085 | `docs/refactor/RF05/2026-11-03T02-19-26-940Z-230573/linux-tests.json` | +0 / -26 |
| C2086 | `docs/refactor/RF05/2026-11-03T02-20-22-959Z-50a1fa/linux-tests.json` | +0 / -12 |
| C2087 | `docs/refactor/RF05/2026-11-03T02-21-12-043Z-fd2590/linux-tests.json` | +0 / -12 |
| C2088 | `docs/refactor/RF05/2026-11-03T02-21-12-043Z-fd2590/manifest.json` | +0 / -1481 |
| C2089 | `docs/refactor/RF05/2026-11-03T02-21-12-043Z-fd2590/summary.json` | +0 / -35 |
| C2090 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/cleanup.json` | +0 / -6 |
| C2091 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/deployed-billing.json` | +0 / -10 |
| C2092 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/deployed-halfclose.json` | +0 / -7 |
| C2093 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/deployed-payload.json` | +0 / -7 |
| C2094 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/guard-audit.json` | +0 / -29 |
| C2095 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/ownership.json` | +0 / -33 |
| C2096 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/release.json` | +0 / -1480 |
| C2097 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/runtime-audit.json` | +0 / -195 |
| C2098 | `docs/refactor/RF05/2026-11-03T02-21-22-548Z-8c636d/summary.json` | +0 / -20 |
| C2099 | `docs/refactor/RF05/2026-11-03T02-38-07-538Z-dbc48b/linux-tests.json` | +0 / -12 |
| C2100 | `docs/refactor/RF05/2026-11-03T02-38-33-514Z-0826c5/linux-tests.json` | +0 / -12 |
| C2101 | `docs/refactor/RF05/2026-11-03T02-39-42-679Z-3656d5/linux-tests.json` | +0 / -12 |
| C2102 | `docs/refactor/RF05/2026-11-03T02-40-43-151Z-807dba/linux-tests.json` | +0 / -12 |
| C2103 | `docs/refactor/RF05/2026-11-03T02-49-37-354Z-a55061/native-tests.json` | +0 / -23 |
| C2104 | `docs/refactor/RF05/2026-11-03T02-52-35-283Z-eee309/linux-tests.json` | +0 / -12 |
| C2105 | `docs/refactor/RF05/2026-11-03T02-55-29-070Z-8f2c90/linux-tests.json` | +0 / -12 |
| C2106 | `docs/refactor/RF05/2026-11-03T02-58-04-230Z-8ed747/linux-tests.json` | +0 / -12 |
| C2107 | `docs/refactor/RF05/2026-11-03T03-07-20-764Z-faae31/linux-tests.json` | +0 / -75 |
| C2108 | `docs/refactor/RF05/2026-11-03T03-07-20-764Z-faae31/native-tests.json` | +0 / -37 |
| C2109 | `docs/refactor/RF05/2026-11-03T06-25-32-820Z-d0f2e0/linux-tests.json` | +0 / -15 |
| C2110 | `docs/refactor/RF05/2026-11-03T06-25-32-820Z-d0f2e0/native-tests.json` | +0 / -43 |
| C2111 | `docs/refactor/RF05/2026-11-03T06-25-32-820Z-d0f2e0/source-snapshot.json` | +0 / -1741 |
| C2112 | `docs/refactor/RF05/2026-11-03T06-27-43-656Z-1fb136/linux-tests.json` | +0 / -12 |
| C2113 | `docs/refactor/RF05/2026-11-03T06-27-43-656Z-1fb136/native-tests.json` | +0 / -43 |
| C2114 | `docs/refactor/RF05/2026-11-03T06-27-43-656Z-1fb136/source-snapshot.json` | +0 / -1741 |
| C2115 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/allocator-benchmark.json` | +0 / -24 |
| C2116 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/linux-tests.json` | +0 / -93 |
| C2117 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/manifest.json` | +0 / -1753 |
| C2118 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/native-tests.json` | +0 / -43 |
| C2119 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/source-snapshot.json` | +0 / -1745 |
| C2120 | `docs/refactor/RF05/2026-11-03T06-33-20-666Z-5b1069/summary.json` | +0 / -141 |
| C2121 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/active-admission-limits.json` | +0 / -148 |
| C2122 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/cleanup.json` | +0 / -6 |
| C2123 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/deployed-billing.json` | +0 / -10 |
| C2124 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/deployed-halfclose.json` | +0 / -7 |
| C2125 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/deployed-payload.json` | +0 / -7 |
| C2126 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/guard-audit.json` | +0 / -29 |
| C2127 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/ownership.json` | +0 / -33 |
| C2128 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/release.json` | +0 / -1752 |
| C2129 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/runtime-audit.json` | +0 / -195 |
| C2130 | `docs/refactor/RF05/2026-11-03T06-37-55-111Z-3c5ee8/summary.json` | +0 / -20 |
| C2131 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/cleanup.json` | +0 / -7 |
| C2132 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/deployed-billing.json` | +0 / -10 |
| C2133 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/diagnostic-states.json` | +0 / -29 |
| C2134 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/guard-audit.json` | +0 / -13 |
| C2135 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/native-diagnostics.json` | +0 / -124 |
| C2136 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/ownership.json` | +0 / -10 |
| C2137 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/release.json` | +0 / -1752 |
| C2138 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/runtime-audit.json` | +0 / -196 |
| C2139 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/summary.json` | +0 / -13 |
| C2140 | `docs/refactor/RF05/2026-11-03T06-40-31-470Z-031ef8/switch.json` | +0 / -6 |
| C2141 | `docs/refactor/RF05/2026-11-03T06-51-42-626Z-0b94be/guard-audit.json` | +0 / -37 |
| C2142 | `docs/refactor/RF05/2026-11-03T06-51-42-626Z-0b94be/nic-audit.json` | +0 / -124 |
| C2143 | `docs/refactor/RF05/2026-11-03T06-51-42-626Z-0b94be/runtime-audit.json` | +0 / -194 |
| C2144 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/artifacts.json` | +0 / -6 |
| C2145 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/guard-audit.json` | +0 / -37 |
| C2146 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/native-diagnostics.json` | +0 / -78 |
| C2147 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/nic-audit.json` | +0 / -124 |
| C2148 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/runtime-audit.json` | +0 / -194 |
| C2149 | `docs/refactor/RF05/2026-11-03T06-52-11-830Z-74c8ac/summary.json` | +0 / -39 |
| C2150 | `docs/refactor/RF05/DEVELOPMENT_FAILURES.md` | +0 / -18 |
| C2151 | `docs/refactor/RF05/FINAL_RESULTS.md` | +0 / -51 |
| C2152 | `docs/refactor/RF05/NATIVE_MEMORY_RESULTS.md` | +0 / -45 |
| C2153 | `docs/refactor/RF05/POOL_AND_TRANSPORT_RESULTS.md` | +0 / -13 |
| C2154 | `docs/refactor/RF05/PROGRESS.md` | +0 / -19 |
| C2155 | `docs/refactor/RF05/QUIC_EXIT_RESULTS.md` | +0 / -7 |
| C2156 | `docs/refactor/RF05/TLS_EOF_RESULTS.md` | +0 / -40 |
| C2157 | `docs/refactor/RF05/latest.json` | +0 / -3 |
| C2158 | `docs/refactor/RF05/master-latest.json` | +0 / -3 |
| C2159 | `docs/refactor/RF06/2026-11-03T08-21-05-680Z-e92fd9/failure.json` | +0 / -3 |
| C2160 | `docs/refactor/RF06/2026-11-03T08-21-05-680Z-e92fd9/linux-tests.json` | +0 / -12 |
| C2161 | `docs/refactor/RF06/2026-11-03T08-21-31-234Z-a799f1/failure.json` | +0 / -3 |
| C2162 | `docs/refactor/RF06/2026-11-03T08-21-31-234Z-a799f1/linux-tests.json` | +0 / -12 |
| C2163 | `docs/refactor/RF06/2026-11-03T08-22-25-744Z-407ed5/linux-tests.json` | +0 / -12 |
| C2164 | `docs/refactor/RF06/2026-11-03T08-22-25-744Z-407ed5/summary.json` | +0 / -14 |
| C2165 | `docs/refactor/RF06/2026-11-03T08-23-37-953Z-fccfb8/linux-tests.json` | +0 / -15 |
| C2166 | `docs/refactor/RF06/2026-11-03T08-23-37-953Z-fccfb8/manifest.json` | +0 / -1798 |
| C2167 | `docs/refactor/RF06/2026-11-03T08-23-37-953Z-fccfb8/source-snapshot.json` | +0 / -1789 |
| C2168 | `docs/refactor/RF06/2026-11-03T08-23-37-953Z-fccfb8/summary.json` | +0 / -19 |
| C2169 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/cleanup.json` | +0 / -7 |
| C2170 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/deployed-billing.json` | +0 / -10 |
| C2171 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/deployed-halfclose.json` | +0 / -6 |
| C2172 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/deployed-payload.json` | +0 / -6 |
| C2173 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/diagnostic-states.json` | +0 / -29 |
| C2174 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/final-integrity.json` | +0 / -11 |
| C2175 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/guard-audit.json` | +0 / -13 |
| C2176 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/native-diagnostics.json` | +0 / -87 |
| C2177 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/ownership.json` | +0 / -10 |
| C2178 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/release.json` | +0 / -1796 |
| C2179 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/runtime-audit.json` | +0 / -196 |
| C2180 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/summary.json` | +0 / -17 |
| C2181 | `docs/refactor/RF06/2026-11-03T08-24-05-861Z-76b1c9/switch.json` | +0 / -6 |
| C2182 | `docs/refactor/RF06/2026-11-03T08-34-03-921Z-dd9a05/failure.json` | +0 / -3 |
| C2183 | `docs/refactor/RF06/2026-11-03T08-34-03-921Z-dd9a05/linux-tests.json` | +0 / -19 |
| C2184 | `docs/refactor/RF06/2026-11-03T08-35-33-133Z-f352b6/failure.json` | +0 / -3 |
| C2185 | `docs/refactor/RF06/2026-11-03T08-35-33-133Z-f352b6/linux-tests.json` | +0 / -26 |
| C2186 | `docs/refactor/RF06/2026-11-03T08-37-17-727Z-a23879/linux-tests.json` | +0 / -26 |
| C2187 | `docs/refactor/RF06/2026-11-03T08-37-17-727Z-a23879/summary.json` | +0 / -28 |
| C2188 | `docs/refactor/RF06/2026-11-03T08-38-51-057Z-0da122/linux-tests.json` | +0 / -35 |
| C2189 | `docs/refactor/RF06/2026-11-03T08-38-51-057Z-0da122/manifest.json` | +0 / -1826 |
| C2190 | `docs/refactor/RF06/2026-11-03T08-38-51-057Z-0da122/source-snapshot.json` | +0 / -1813 |
| C2191 | `docs/refactor/RF06/2026-11-03T08-38-51-057Z-0da122/summary.json` | +0 / -39 |
| C2192 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/cleanup.json` | +0 / -6 |
| C2193 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/deployed-billing.json` | +0 / -10 |
| C2194 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/deployed-halfclose.json` | +0 / -7 |
| C2195 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/deployed-payload.json` | +0 / -7 |
| C2196 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/guard-audit.json` | +0 / -29 |
| C2197 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/ownership.json` | +0 / -33 |
| C2198 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/release.json` | +0 / -1820 |
| C2199 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/runtime-audit.json` | +0 / -195 |
| C2200 | `docs/refactor/RF06/2026-11-03T08-39-07-598Z-27ca3c/summary.json` | +0 / -20 |
| C2201 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/cleanup.json` | +0 / -7 |
| C2202 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/deployed-billing.json` | +0 / -10 |
| C2203 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/deployed-halfclose.json` | +0 / -6 |
| C2204 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/deployed-payload.json` | +0 / -6 |
| C2205 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/diagnostic-states.json` | +0 / -29 |
| C2206 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/guard-audit.json` | +0 / -13 |
| C2207 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/native-diagnostics.json` | +0 / -87 |
| C2208 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/ownership.json` | +0 / -10 |
| C2209 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/plan-protocol-status.json` | +0 / -29 |
| C2210 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/release.json` | +0 / -1820 |
| C2211 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/runtime-audit.json` | +0 / -196 |
| C2212 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/summary.json` | +0 / -17 |
| C2213 | `docs/refactor/RF06/2026-11-03T08-41-26-324Z-e6fba2/switch.json` | +0 / -6 |
| C2214 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/cleanup.json` | +0 / -6 |
| C2215 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/guard-audit.json` | +0 / -29 |
| C2216 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/legacy-billing.json` | +0 / -10 |
| C2217 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/legacy-halfclose.json` | +0 / -6 |
| C2218 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/legacy-node-status.json` | +0 / -27 |
| C2219 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/legacy-payload.json` | +0 / -6 |
| C2220 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/modern-node-status.json` | +0 / -27 |
| C2221 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/ownership.json` | +0 / -34 |
| C2222 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/runtime-audit.json` | +0 / -193 |
| C2223 | `docs/refactor/RF06/2026-11-03T08-44-15-124Z-7090da/summary.json` | +0 / -14 |
| C2224 | `docs/refactor/RF06/2026-11-03T08-53-14-247Z-5b4c3d/linux-tests.json` | +0 / -40 |
| C2225 | `docs/refactor/RF06/2026-11-03T08-53-14-247Z-5b4c3d/manifest.json` | +0 / -1838 |
| C2226 | `docs/refactor/RF06/2026-11-03T08-53-14-247Z-5b4c3d/source-snapshot.json` | +0 / -1825 |
| C2227 | `docs/refactor/RF06/2026-11-03T08-53-14-247Z-5b4c3d/summary.json` | +0 / -44 |
| C2228 | `docs/refactor/RF06/2026-11-03T08-55-47-613Z-655dc1/linux-tests.json` | +0 / -19 |
| C2229 | `docs/refactor/RF06/2026-11-03T08-55-47-613Z-655dc1/summary.json` | +0 / -21 |
| C2230 | `docs/refactor/RF06/2026-11-03T08-59-30-992Z-90347e/linux-tests.json` | +0 / -33 |
| C2231 | `docs/refactor/RF06/2026-11-03T08-59-30-992Z-90347e/summary.json` | +0 / -35 |
| C2232 | `docs/refactor/RF06/2026-11-03T09-03-58-517Z-09bbbc/linux-tests.json` | +0 / -53 |
| C2233 | `docs/refactor/RF06/2026-11-03T09-03-58-517Z-09bbbc/manifest.json` | +0 / -1854 |
| C2234 | `docs/refactor/RF06/2026-11-03T09-03-58-517Z-09bbbc/source-snapshot.json` | +0 / -1841 |
| C2235 | `docs/refactor/RF06/2026-11-03T09-03-58-517Z-09bbbc/summary.json` | +0 / -57 |
| C2236 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/cleanup.json` | +0 / -6 |
| C2237 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/deployed-billing.json` | +0 / -10 |
| C2238 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/deployed-halfclose.json` | +0 / -7 |
| C2239 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/deployed-payload.json` | +0 / -7 |
| C2240 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/guard-audit.json` | +0 / -29 |
| C2241 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/ownership.json` | +0 / -33 |
| C2242 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/release.json` | +0 / -1848 |
| C2243 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/runtime-audit.json` | +0 / -195 |
| C2244 | `docs/refactor/RF06/2026-11-03T09-04-30-107Z-ba68c6/summary.json` | +0 / -20 |
| C2245 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/billing.json` | +0 / -5 |
| C2246 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/cleanup.json` | +0 / -5 |
| C2247 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/guard-audit.json` | +0 / -13 |
| C2248 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/halfclose.json` | +0 / -5 |
| C2249 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/legacy-switch.json` | +0 / -6 |
| C2250 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/ownership.json` | +0 / -9 |
| C2251 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/payload.json` | +0 / -5 |
| C2252 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/runtime-audit.json` | +0 / -191 |
| C2253 | `docs/refactor/RF06/2026-11-03T09-08-05-728Z-9748b2/summary.json` | +0 / -10 |
| C2254 | `docs/refactor/RF06/2026-11-03T09-09-50-901Z-53e860/linux-tests.json` | +0 / -59 |
| C2255 | `docs/refactor/RF06/2026-11-03T09-09-50-901Z-53e860/manifest.json` | +0 / -1854 |
| C2256 | `docs/refactor/RF06/2026-11-03T09-09-50-901Z-53e860/source-snapshot.json` | +0 / -1841 |
| C2257 | `docs/refactor/RF06/2026-11-03T09-09-50-901Z-53e860/summary.json` | +0 / -63 |
| C2258 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/cleanup.json` | +0 / -7 |
| C2259 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/deployed-billing.json` | +0 / -10 |
| C2260 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/deployed-halfclose.json` | +0 / -6 |
| C2261 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/deployed-payload.json` | +0 / -6 |
| C2262 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/diagnostic-states.json` | +0 / -29 |
| C2263 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/guard-audit.json` | +0 / -13 |
| C2264 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/native-diagnostics.json` | +0 / -87 |
| C2265 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/ownership.json` | +0 / -10 |
| C2266 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/plan-protocol-status.json` | +0 / -29 |
| C2267 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/release.json` | +0 / -1848 |
| C2268 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/runtime-audit.json` | +0 / -196 |
| C2269 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/summary.json` | +0 / -17 |
| C2270 | `docs/refactor/RF06/2026-11-03T09-10-25-377Z-ad33dc/switch.json` | +0 / -6 |
| C2271 | `docs/refactor/RF06/2026-11-03T09-14-34-956Z-4cef14/cleanup.json` | +0 / -5 |
| C2272 | `docs/refactor/RF06/2026-11-03T09-14-34-956Z-4cef14/failure.json` | +0 / -4 |
| C2273 | `docs/refactor/RF06/2026-11-03T09-14-34-956Z-4cef14/live-topology-change.json` | +0 / -17 |
| C2274 | `docs/refactor/RF06/2026-11-03T09-14-34-956Z-4cef14/negative-admission.json` | +0 / -31 |
| C2275 | `docs/refactor/RF06/2026-11-03T09-14-34-956Z-4cef14/ownership.json` | +0 / -7 |
| C2276 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/cleanup.json` | +0 / -5 |
| C2277 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/live-delete-revocation.json` | +0 / -7 |
| C2278 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/live-topology-change.json` | +0 / -17 |
| C2279 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/negative-admission.json` | +0 / -31 |
| C2280 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/ownership.json` | +0 / -7 |
| C2281 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/runtime-audit.json` | +0 / -191 |
| C2282 | `docs/refactor/RF06/2026-11-03T09-17-05-925Z-a51773/summary.json` | +0 / -12 |
| C2283 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/cleanup.json` | +0 / -6 |
| C2284 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/guard-audit.json` | +0 / -29 |
| C2285 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/legacy-billing.json` | +0 / -10 |
| C2286 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/legacy-halfclose.json` | +0 / -6 |
| C2287 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/legacy-node-status.json` | +0 / -28 |
| C2288 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/legacy-payload.json` | +0 / -6 |
| C2289 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/legacy-source.json` | +0 / -5 |
| C2290 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/modern-node-status.json` | +0 / -28 |
| C2291 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/ownership.json` | +0 / -34 |
| C2292 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/runtime-audit.json` | +0 / -193 |
| C2293 | `docs/refactor/RF06/2026-11-03T09-18-07-892Z-9fa7df/summary.json` | +0 / -14 |
| C2294 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/artifacts.json` | +0 / -7 |
| C2295 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/final-plan-status.json` | +0 / -49 |
| C2296 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/guard-audit.json` | +0 / -133 |
| C2297 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/nic-audit.json` | +0 / -123 |
| C2298 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/runtime-audit.json` | +0 / -194 |
| C2299 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/summary.json` | +0 / -37 |
| C2300 | `docs/refactor/RF06/2026-11-03T09-20-51-842Z-cf6388/test-integrity.json` | +0 / -62 |
| C2301 | `docs/refactor/RF06/CONFIG_ADMISSION_RESULTS.md` | +0 / -37 |
| C2302 | `docs/refactor/RF06/FINAL_RESULTS.md` | +0 / -49 |
| C2303 | `docs/refactor/RF06/PROGRESS.md` | +0 / -14 |
| C2304 | `docs/refactor/RF06/SNAPSHOT_AND_COMPILER_RESULTS.md` | +0 / -63 |
| C2305 | `docs/refactor/RF06/VERSION_AND_RECEIPTS_RESULTS.md` | +0 / -26 |
| C2306 | `docs/refactor/RF06/compatibility-latest.json` | +0 / -3 |
| C2307 | `docs/refactor/RF06/gate-latest.json` | +0 / -3 |
| C2308 | `docs/refactor/RF06/latest.json` | +0 / -3 |
| C2309 | `docs/refactor/RF06/legacy-master-latest.json` | +0 / -3 |
| C2310 | `docs/refactor/RF07/2026-11-03T10-27-16-233Z-998958/linux-tests.json` | +0 / -12 |
| C2311 | `docs/refactor/RF07/2026-11-03T10-27-16-233Z-998958/summary.json` | +0 / -14 |
| C2312 | `docs/refactor/RF07/2026-11-03T10-29-41-861Z-b11914/linux-tests.json` | +0 / -12 |
| C2313 | `docs/refactor/RF07/2026-11-03T10-29-41-861Z-b11914/summary.json` | +0 / -14 |
| C2314 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/fixture-cleanup.json` | +0 / -5 |
| C2315 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/linux-tests.json` | +0 / -33 |
| C2316 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/manifest.json` | +0 / -1869 |
| C2317 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/ownership.json` | +0 / -5 |
| C2318 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/real-enospc.json` | +0 / -9 |
| C2319 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/source-snapshot.json` | +0 / -1861 |
| C2320 | `docs/refactor/RF07/2026-11-03T10-31-19-162Z-2dc211/summary.json` | +0 / -41 |
| C2321 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/active-admission-limits.json` | +0 / -148 |
| C2322 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/cleanup.json` | +0 / -6 |
| C2323 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/deployed-billing.json` | +0 / -10 |
| C2324 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/deployed-halfclose.json` | +0 / -7 |
| C2325 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/deployed-payload.json` | +0 / -7 |
| C2326 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/guard-audit.json` | +0 / -29 |
| C2327 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/ownership.json` | +0 / -33 |
| C2328 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/release.json` | +0 / -1868 |
| C2329 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/runtime-audit.json` | +0 / -195 |
| C2330 | `docs/refactor/RF07/2026-11-03T10-34-22-943Z-a2013b/summary.json` | +0 / -20 |
| C2331 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/cleanup.json` | +0 / -7 |
| C2332 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/deployed-billing.json` | +0 / -10 |
| C2333 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/deployed-halfclose.json` | +0 / -6 |
| C2334 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/deployed-payload.json` | +0 / -6 |
| C2335 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/diagnostic-states.json` | +0 / -29 |
| C2336 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/guard-audit.json` | +0 / -13 |
| C2337 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/native-diagnostics.json` | +0 / -87 |
| C2338 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/ownership.json` | +0 / -10 |
| C2339 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/plan-protocol-status.json` | +0 / -29 |
| C2340 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/release.json` | +0 / -1868 |
| C2341 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/runtime-audit.json` | +0 / -196 |
| C2342 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/summary.json` | +0 / -17 |
| C2343 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/switch.json` | +0 / -6 |
| C2344 | `docs/refactor/RF07/2026-11-03T10-36-10-092Z-4893e5/traffic-storage-health.json` | +0 / -47 |
| C2345 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/artifacts.json` | +0 / -7 |
| C2346 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/guard-audit.json` | +0 / -37 |
| C2347 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/nic-audit.json` | +0 / -123 |
| C2348 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/runtime-audit.json` | +0 / -193 |
| C2349 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/storage-health.json` | +0 / -47 |
| C2350 | `docs/refactor/RF07/2026-11-03T10-39-44-230Z-68e777/summary.json` | +0 / -23 |
| C2351 | `docs/refactor/RF07/2026-11-03T11-38-26-901Z-e31aaf/failure.json` | +0 / -3 |
| C2352 | `docs/refactor/RF07/2026-11-03T11-38-26-901Z-e31aaf/linux-tests.json` | +0 / -12 |
| C2353 | `docs/refactor/RF07/2026-11-03T11-38-54-450Z-d532b3/linux-tests.json` | +0 / -19 |
| C2354 | `docs/refactor/RF07/2026-11-03T11-38-54-450Z-d532b3/summary.json` | +0 / -21 |
| C2355 | `docs/refactor/RF07/2026-11-03T11-43-18-004Z-92fcbe/linux-tests.json` | +0 / -26 |
| C2356 | `docs/refactor/RF07/2026-11-03T11-43-18-004Z-92fcbe/summary.json` | +0 / -28 |
| C2357 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/fixture-cleanup.json` | +0 / -5 |
| C2358 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/linux-tests.json` | +0 / -68 |
| C2359 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/manifest.json` | +0 / -1901 |
| C2360 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/ownership.json` | +0 / -5 |
| C2361 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/real-enospc.json` | +0 / -9 |
| C2362 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/source-snapshot.json` | +0 / -1893 |
| C2363 | `docs/refactor/RF07/2026-11-03T11-49-35-969Z-106580/summary.json` | +0 / -76 |
| C2364 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/cleanup.json` | +0 / -6 |
| C2365 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/deployed-billing.json` | +0 / -10 |
| C2366 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/deployed-halfclose.json` | +0 / -7 |
| C2367 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/deployed-payload.json` | +0 / -7 |
| C2368 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/guard-audit.json` | +0 / -29 |
| C2369 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/ownership.json` | +0 / -33 |
| C2370 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/release.json` | +0 / -1900 |
| C2371 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/runtime-audit.json` | +0 / -195 |
| C2372 | `docs/refactor/RF07/2026-11-03T11-50-37-718Z-5aea6a/summary.json` | +0 / -20 |
| C2373 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/cleanup.json` | +0 / -7 |
| C2374 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/deployed-billing.json` | +0 / -10 |
| C2375 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/deployed-halfclose.json` | +0 / -6 |
| C2376 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/deployed-payload.json` | +0 / -6 |
| C2377 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/diagnostic-states.json` | +0 / -29 |
| C2378 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/guard-audit.json` | +0 / -13 |
| C2379 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/native-diagnostics.json` | +0 / -87 |
| C2380 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/ownership.json` | +0 / -10 |
| C2381 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/plan-protocol-status.json` | +0 / -29 |
| C2382 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/release.json` | +0 / -1900 |
| C2383 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/runtime-audit.json` | +0 / -196 |
| C2384 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/summary.json` | +0 / -17 |
| C2385 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/switch.json` | +0 / -6 |
| C2386 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/traffic-admission-status.json` | +0 / -71 |
| C2387 | `docs/refactor/RF07/2026-11-03T11-52-36-338Z-8dcaa2/traffic-storage-health.json` | +0 / -47 |
| C2388 | `docs/refactor/RF07/2026-11-03T11-53-26-071Z-fb973c/manifest.json` | +0 / -28 |
| C2389 | `docs/refactor/RF07/2026-11-03T11-59-01-308Z-33b978/linux-tests.json` | +0 / -19 |
| C2390 | `docs/refactor/RF07/2026-11-03T11-59-01-308Z-33b978/summary.json` | +0 / -21 |
| C2391 | `docs/refactor/RF07/2026-11-03T12-01-43-619Z-b1627c/linux-tests.json` | +0 / -26 |
| C2392 | `docs/refactor/RF07/2026-11-03T12-01-43-619Z-b1627c/summary.json` | +0 / -28 |
| C2393 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/fixture-cleanup.json` | +0 / -5 |
| C2394 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/linux-tests.json` | +0 / -75 |
| C2395 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/manifest.json` | +0 / -1933 |
| C2396 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/ownership.json` | +0 / -5 |
| C2397 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/previous-journal-takeover.json` | +0 / -36 |
| C2398 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/real-enospc.json` | +0 / -9 |
| C2399 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/source-snapshot.json` | +0 / -1925 |
| C2400 | `docs/refactor/RF07/2026-11-03T12-05-37-057Z-01ff40/summary.json` | +0 / -84 |
| C2401 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/cleanup.json` | +0 / -6 |
| C2402 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/deployed-billing.json` | +0 / -10 |
| C2403 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/deployed-halfclose.json` | +0 / -7 |
| C2404 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/deployed-payload.json` | +0 / -7 |
| C2405 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/guard-audit.json` | +0 / -29 |
| C2406 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/ownership.json` | +0 / -33 |
| C2407 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/release.json` | +0 / -1932 |
| C2408 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/runtime-audit.json` | +0 / -195 |
| C2409 | `docs/refactor/RF07/2026-11-03T12-07-05-122Z-48d668/summary.json` | +0 / -20 |
| C2410 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/active-admission-limits.json` | +0 / -148 |
| C2411 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/cleanup.json` | +0 / -7 |
| C2412 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/deployed-billing.json` | +0 / -10 |
| C2413 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/deployed-halfclose.json` | +0 / -6 |
| C2414 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/deployed-payload.json` | +0 / -6 |
| C2415 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/diagnostic-states.json` | +0 / -29 |
| C2416 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/guard-audit.json` | +0 / -13 |
| C2417 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/native-diagnostics.json` | +0 / -99 |
| C2418 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/ownership.json` | +0 / -10 |
| C2419 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/plan-protocol-status.json` | +0 / -29 |
| C2420 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/release.json` | +0 / -1932 |
| C2421 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/runtime-audit.json` | +0 / -196 |
| C2422 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/summary.json` | +0 / -17 |
| C2423 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/switch.json` | +0 / -6 |
| C2424 | `docs/refactor/RF07/2026-11-03T12-08-45-707Z-aac44d/traffic-storage-health.json` | +0 / -47 |
| C2425 | `docs/refactor/RF07/2026-11-03T12-11-02-317Z-ea7d21/cleanup.json` | +0 / -7 |
| C2426 | `docs/refactor/RF07/2026-11-03T12-11-02-317Z-ea7d21/failure.json` | +0 / -4 |
| C2427 | `docs/refactor/RF07/2026-11-03T12-11-02-317Z-ea7d21/guard-audit.json` | +0 / -4 |
| C2428 | `docs/refactor/RF07/2026-11-03T12-11-02-317Z-ea7d21/ledger-before.json` | +0 / -67 |
| C2429 | `docs/refactor/RF07/2026-11-03T12-11-32-335Z-e1481e/cleanup.json` | +0 / -7 |
| C2430 | `docs/refactor/RF07/2026-11-03T12-11-32-335Z-e1481e/failure.json` | +0 / -4 |
| C2431 | `docs/refactor/RF07/2026-11-03T12-11-32-335Z-e1481e/guard-audit.json` | +0 / -4 |
| C2432 | `docs/refactor/RF07/2026-11-03T12-11-32-335Z-e1481e/ledger-before.json` | +0 / -67 |
| C2433 | `docs/refactor/RF07/2026-11-03T12-11-32-335Z-e1481e/remote-failure.json` | +0 / -5 |
| C2434 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/cleanup.json` | +0 / -7 |
| C2435 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/current-node-current-master-billing.json` | +0 / -10 |
| C2436 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/current-node-current-master-halfclose.json` | +0 / -6 |
| C2437 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/current-node-current-master-payload.json` | +0 / -6 |
| C2438 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/guard-audit.json` | +0 / -29 |
| C2439 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/ledger-after.json` | +0 / -67 |
| C2440 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/ledger-before.json` | +0 / -67 |
| C2441 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/migration-and-empty-namespace.json` | +0 / -10 |
| C2442 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/ownership.json` | +0 / -17 |
| C2443 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/previous-node-current-master-billing.json` | +0 / -10 |
| C2444 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/previous-node-current-master-halfclose.json` | +0 / -6 |
| C2445 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/previous-node-current-master-payload.json` | +0 / -6 |
| C2446 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/previous-runtime.json` | +0 / -191 |
| C2447 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/runtime-audit.json` | +0 / -193 |
| C2448 | `docs/refactor/RF07/2026-11-03T12-11-55-359Z-2635f9/summary.json` | +0 / -15 |
| C2449 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/cleanup.json` | +0 / -7 |
| C2450 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/current-master-return-billing.json` | +0 / -10 |
| C2451 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/guard-audit.json` | +0 / -13 |
| C2452 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/ledger-after.json` | +0 / -67 |
| C2453 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/ledger-before.json` | +0 / -67 |
| C2454 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/ownership.json` | +0 / -9 |
| C2455 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/previous-master-bound-current-node-billing.json` | +0 / -10 |
| C2456 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/previous-master-bound-current-node-halfclose.json` | +0 / -6 |
| C2457 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/previous-master-bound-current-node-payload.json` | +0 / -6 |
| C2458 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/previous-runtime.json` | +0 / -191 |
| C2459 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/runtime-audit.json` | +0 / -195 |
| C2460 | `docs/refactor/RF07/2026-11-03T12-14-57-418Z-655bb3/summary.json` | +0 / -16 |
| C2461 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/artifacts.json` | +0 / -7 |
| C2462 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/final-storage-plan-status.json` | +0 / -122 |
| C2463 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/fixture-cleanup.json` | +0 / -5 |
| C2464 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/guard-audit.json` | +0 / -133 |
| C2465 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/ledger-ownership.json` | +0 / -67 |
| C2466 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/nic-audit.json` | +0 / -123 |
| C2467 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/runtime-audit.json` | +0 / -194 |
| C2468 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/summary.json` | +0 / -35 |
| C2469 | `docs/refactor/RF07/2026-11-03T12-17-38-914Z-795415/test-integrity.json` | +0 / -134 |
| C2470 | `docs/refactor/RF07/FINAL_RESULTS.md` | +0 / -50 |
| C2471 | `docs/refactor/RF07/MIGRATION_AND_ROLLBACK_RESULTS.md` | +0 / -37 |
| C2472 | `docs/refactor/RF07/PROGRESS.md` | +0 / -14 |
| C2473 | `docs/refactor/RF07/RECEPTION_AND_INDEX_RESULTS.md` | +0 / -19 |
| C2474 | `docs/refactor/RF07/STORAGE_HEALTH_RESULTS.md` | +0 / -47 |
| C2475 | `docs/refactor/RF07/compatibility-latest.json` | +0 / -3 |
| C2476 | `docs/refactor/RF07/latest.json` | +0 / -3 |
| C2477 | `docs/refactor/RF07/legacy-master-latest.json` | +0 / -3 |
| C2478 | `docs/refactor/RF08/2026-11-03T12-27-53-644Z-09cfdf/linux-tests.json` | +0 / -26 |
| C2479 | `docs/refactor/RF08/2026-11-03T12-27-53-644Z-09cfdf/summary.json` | +0 / -28 |
| C2480 | `docs/refactor/RF08/2026-11-03T12-29-30-932Z-a649b2/linux-tests.json` | +0 / -61 |
| C2481 | `docs/refactor/RF08/2026-11-03T12-29-30-932Z-a649b2/manifest.json` | +0 / -1949 |
| C2482 | `docs/refactor/RF08/2026-11-03T12-29-30-932Z-a649b2/source-snapshot.json` | +0 / -1941 |
| C2483 | `docs/refactor/RF08/2026-11-03T12-29-30-932Z-a649b2/summary.json` | +0 / -68 |
| C2484 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/cleanup.json` | +0 / -6 |
| C2485 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/deployed-billing.json` | +0 / -10 |
| C2486 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/deployed-halfclose.json` | +0 / -7 |
| C2487 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/deployed-payload.json` | +0 / -7 |
| C2488 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/guard-audit.json` | +0 / -29 |
| C2489 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/ownership.json` | +0 / -33 |
| C2490 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/release.json` | +0 / -1948 |
| C2491 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/runtime-audit.json` | +0 / -195 |
| C2492 | `docs/refactor/RF08/2026-11-03T12-30-47-550Z-be1d90/summary.json` | +0 / -20 |
| C2493 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/active-admission-limits.json` | +0 / -148 |
| C2494 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/cleanup.json` | +0 / -7 |
| C2495 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/deployed-billing.json` | +0 / -10 |
| C2496 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/deployed-halfclose.json` | +0 / -6 |
| C2497 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/deployed-payload.json` | +0 / -6 |
| C2498 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/diagnostic-states.json` | +0 / -29 |
| C2499 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/guard-audit.json` | +0 / -13 |
| C2500 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/native-diagnostics.json` | +0 / -111 |
| C2501 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/ownership.json` | +0 / -10 |
| C2502 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/plan-protocol-status.json` | +0 / -29 |
| C2503 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/release.json` | +0 / -1948 |
| C2504 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/runtime-audit.json` | +0 / -196 |
| C2505 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/summary.json` | +0 / -17 |
| C2506 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/switch.json` | +0 / -6 |
| C2507 | `docs/refactor/RF08/2026-11-03T12-32-30-604Z-4a007c/traffic-storage-health.json` | +0 / -47 |
| C2508 | `docs/refactor/RF08/2026-11-03T12-36-28-882Z-3d86ad/failure.json` | +0 / -6 |
| C2509 | `docs/refactor/RF08/2026-11-03T12-36-28-882Z-3d86ad/test-integrity.json` | +0 / -69 |
| C2510 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/access-control.json` | +0 / -7 |
| C2511 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/artifacts.json` | +0 / -7 |
| C2512 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/guard-audit.json` | +0 / -37 |
| C2513 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/ledger-ownership.json` | +0 / -67 |
| C2514 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/nic-audit.json` | +0 / -123 |
| C2515 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/published-sampling.json` | +0 / -83 |
| C2516 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/runtime-audit.json` | +0 / -194 |
| C2517 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/summary.json` | +0 / -24 |
| C2518 | `docs/refactor/RF08/2026-11-03T12-36-53-584Z-0ba72a/test-integrity.json` | +0 / -69 |
| C2519 | `docs/refactor/RF08/2026-11-03T12-39-53-944Z-e96e8a/linux-tests.json` | +0 / -61 |
| C2520 | `docs/refactor/RF08/2026-11-03T12-39-53-944Z-e96e8a/manifest.json` | +0 / -1949 |
| C2521 | `docs/refactor/RF08/2026-11-03T12-39-53-944Z-e96e8a/source-snapshot.json` | +0 / -1941 |
| C2522 | `docs/refactor/RF08/2026-11-03T12-39-53-944Z-e96e8a/summary.json` | +0 / -68 |
| C2523 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/cleanup.json` | +0 / -6 |
| C2524 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/deployed-billing.json` | +0 / -10 |
| C2525 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/deployed-halfclose.json` | +0 / -7 |
| C2526 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/deployed-payload.json` | +0 / -7 |
| C2527 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/guard-audit.json` | +0 / -29 |
| C2528 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/ownership.json` | +0 / -33 |
| C2529 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/release.json` | +0 / -1948 |
| C2530 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/runtime-audit.json` | +0 / -195 |
| C2531 | `docs/refactor/RF08/2026-11-03T12-41-31-751Z-4aa2d5/summary.json` | +0 / -20 |
| C2532 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/active-admission-limits.json` | +0 / -148 |
| C2533 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/cleanup.json` | +0 / -7 |
| C2534 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/deployed-billing.json` | +0 / -10 |
| C2535 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/deployed-halfclose.json` | +0 / -6 |
| C2536 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/deployed-payload.json` | +0 / -6 |
| C2537 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/diagnostic-states.json` | +0 / -29 |
| C2538 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/guard-audit.json` | +0 / -13 |
| C2539 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/native-diagnostics.json` | +0 / -124 |
| C2540 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/ownership.json` | +0 / -10 |
| C2541 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/plan-protocol-status.json` | +0 / -29 |
| C2542 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/release.json` | +0 / -1948 |
| C2543 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/runtime-audit.json` | +0 / -196 |
| C2544 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/summary.json` | +0 / -17 |
| C2545 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/switch.json` | +0 / -6 |
| C2546 | `docs/refactor/RF08/2026-11-03T12-43-35-064Z-59000d/traffic-storage-health.json` | +0 / -47 |
| C2547 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/access-control.json` | +0 / -7 |
| C2548 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/artifacts.json` | +0 / -7 |
| C2549 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/guard-audit.json` | +0 / -69 |
| C2550 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/ledger-ownership.json` | +0 / -67 |
| C2551 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/nic-audit.json` | +0 / -123 |
| C2552 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/published-sampling.json` | +0 / -83 |
| C2553 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/runtime-audit.json` | +0 / -194 |
| C2554 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/summary.json` | +0 / -24 |
| C2555 | `docs/refactor/RF08/2026-11-03T12-46-20-370Z-140cd9/test-integrity.json` | +0 / -69 |
| C2556 | `docs/refactor/RF08/2026-11-03T13-16-16-438Z-c9ce30/linux-tests.json` | +0 / -33 |
| C2557 | `docs/refactor/RF08/2026-11-03T13-16-16-438Z-c9ce30/summary.json` | +0 / -35 |
| C2558 | `docs/refactor/RF08/2026-11-03T13-21-13-018Z-3e056b/linux-tests.json` | +0 / -82 |
| C2559 | `docs/refactor/RF08/2026-11-03T13-21-13-018Z-3e056b/manifest.json` | +0 / -1985 |
| C2560 | `docs/refactor/RF08/2026-11-03T13-21-13-018Z-3e056b/source-snapshot.json` | +0 / -1977 |
| C2561 | `docs/refactor/RF08/2026-11-03T13-21-13-018Z-3e056b/summary.json` | +0 / -89 |
| C2562 | `docs/refactor/RF08/2026-11-03T13-27-42-919Z-d13e75/linux-tests.json` | +0 / -100 |
| C2563 | `docs/refactor/RF08/2026-11-03T13-27-42-919Z-d13e75/manifest.json` | +0 / -1985 |
| C2564 | `docs/refactor/RF08/2026-11-03T13-27-42-919Z-d13e75/source-snapshot.json` | +0 / -1977 |
| C2565 | `docs/refactor/RF08/2026-11-03T13-27-42-919Z-d13e75/summary.json` | +0 / -107 |
| C2566 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/cleanup.json` | +0 / -6 |
| C2567 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/deployed-billing.json` | +0 / -10 |
| C2568 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/deployed-halfclose.json` | +0 / -7 |
| C2569 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/deployed-payload.json` | +0 / -7 |
| C2570 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/guard-audit.json` | +0 / -29 |
| C2571 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/ownership.json` | +0 / -33 |
| C2572 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/release.json` | +0 / -1984 |
| C2573 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/runtime-audit.json` | +0 / -195 |
| C2574 | `docs/refactor/RF08/2026-11-03T13-28-08-197Z-35514e/summary.json` | +0 / -20 |
| C2575 | `docs/refactor/RF08/2026-11-03T13-29-07-629Z-540ec1/summary.json` | +0 / -68 |
| C2576 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/active-admission-limits.json` | +0 / -148 |
| C2577 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/cleanup.json` | +0 / -7 |
| C2578 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/deployed-billing.json` | +0 / -10 |
| C2579 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/deployed-halfclose.json` | +0 / -6 |
| C2580 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/deployed-payload.json` | +0 / -6 |
| C2581 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/diagnostic-states.json` | +0 / -29 |
| C2582 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/guard-audit.json` | +0 / -13 |
| C2583 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/native-diagnostics.json` | +0 / -87 |
| C2584 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/ownership.json` | +0 / -10 |
| C2585 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/plan-protocol-status.json` | +0 / -29 |
| C2586 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/release.json` | +0 / -1984 |
| C2587 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/runtime-audit.json` | +0 / -196 |
| C2588 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/summary.json` | +0 / -17 |
| C2589 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/switch.json` | +0 / -6 |
| C2590 | `docs/refactor/RF08/2026-11-03T13-31-09-312Z-1ecda1/traffic-storage-health.json` | +0 / -47 |
| C2591 | `docs/refactor/RF08/2026-11-03T13-33-46-666Z-ada32b/failure.json` | +0 / -4 |
| C2592 | `docs/refactor/RF08/2026-11-03T13-33-46-666Z-ada32b/published-sampling.json` | +0 / -86 |
| C2593 | `docs/refactor/RF08/2026-11-03T13-33-46-666Z-ada32b/test-integrity.json` | +0 / -111 |
| C2594 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/access-control.json` | +0 / -7 |
| C2595 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/artifacts.json` | +0 / -7 |
| C2596 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/guard-audit.json` | +0 / -101 |
| C2597 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/ledger-ownership.json` | +0 / -67 |
| C2598 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/nic-audit.json` | +0 / -123 |
| C2599 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/published-sampling.json` | +0 / -86 |
| C2600 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/resource-stage-cache.json` | +0 / -800 |
| C2601 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/runtime-audit.json` | +0 / -194 |
| C2602 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/summary.json` | +0 / -22 |
| C2603 | `docs/refactor/RF08/2026-11-03T13-35-01-497Z-840ea2/test-integrity.json` | +0 / -111 |
| C2604 | `docs/refactor/RF08/2026-11-03T13-38-09-340Z-f05a0a/summary.json` | +0 / -68 |
| C2605 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/cleanup.json` | +0 / -8 |
| C2606 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/config-before.json` | +0 / -3 |
| C2607 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/criteria.json` | +0 / -23 |
| C2608 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/failure.json` | +0 / -5 |
| C2609 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/guard-audit.json` | +0 / -13 |
| C2610 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/load-source.json` | +0 / -6 |
| C2611 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/ordinary-user-access.json` | +0 / -4 |
| C2612 | `docs/refactor/RF08/2026-11-03T13-38-20-134Z-703fa2/ownership.json` | +0 / -12 |
| C2613 | `docs/refactor/RF08/2026-11-03T13-43-48-050Z-a7d8f1/probe-progress.json` | +0 / -62 |
| C2614 | `docs/refactor/RF08/2026-11-03T13-43-48-050Z-a7d8f1/summary.json` | +0 / -65 |
| C2615 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/cleanup.json` | +0 / -8 |
| C2616 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/config-before.json` | +0 / -3 |
| C2617 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/cost-progress.json` | +0 / -358 |
| C2618 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/criteria.json` | +0 / -23 |
| C2619 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/failure.json` | +0 / -360 |
| C2620 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/guard-audit.json` | +0 / -13 |
| C2621 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-0.json` | +0 / -38 |
| C2622 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-1.json` | +0 / -38 |
| C2623 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-2.json` | +0 / -38 |
| C2624 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-3.json` | +0 / -38 |
| C2625 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-4.json` | +0 / -38 |
| C2626 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-sample-5.json` | +0 / -38 |
| C2627 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/load-source.json` | +0 / -6 |
| C2628 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/ordinary-user-access.json` | +0 / -4 |
| C2629 | `docs/refactor/RF08/2026-11-03T13-44-08-454Z-27243f/ownership.json` | +0 / -12 |
| C2630 | `docs/refactor/RF08/2026-11-03T13-51-43-642Z-8db486/linux-tests.json` | +0 / -94 |
| C2631 | `docs/refactor/RF08/2026-11-03T13-51-43-642Z-8db486/manifest.json` | +0 / -1989 |
| C2632 | `docs/refactor/RF08/2026-11-03T13-51-43-642Z-8db486/source-snapshot.json` | +0 / -1981 |
| C2633 | `docs/refactor/RF08/2026-11-03T13-51-43-642Z-8db486/summary.json` | +0 / -101 |
| C2634 | `docs/refactor/RF08/2026-11-03T13-55-33-481Z-3f582d/summary.json` | +0 / -68 |
| C2635 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/cleanup.json` | +0 / -6 |
| C2636 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/deployed-billing.json` | +0 / -10 |
| C2637 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/deployed-halfclose.json` | +0 / -7 |
| C2638 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/deployed-payload.json` | +0 / -7 |
| C2639 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/guard-audit.json` | +0 / -29 |
| C2640 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/ownership.json` | +0 / -33 |
| C2641 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/release.json` | +0 / -1988 |
| C2642 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/runtime-audit.json` | +0 / -195 |
| C2643 | `docs/refactor/RF08/2026-11-03T13-55-44-845Z-e99d21/summary.json` | +0 / -20 |
| C2644 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/active-admission-limits.json` | +0 / -148 |
| C2645 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/cleanup.json` | +0 / -7 |
| C2646 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/deployed-billing.json` | +0 / -10 |
| C2647 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/deployed-halfclose.json` | +0 / -6 |
| C2648 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/deployed-payload.json` | +0 / -6 |
| C2649 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/diagnostic-states.json` | +0 / -29 |
| C2650 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/guard-audit.json` | +0 / -13 |
| C2651 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/native-diagnostics.json` | +0 / -99 |
| C2652 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/ownership.json` | +0 / -10 |
| C2653 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/plan-protocol-status.json` | +0 / -29 |
| C2654 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/release.json` | +0 / -1988 |
| C2655 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/runtime-audit.json` | +0 / -196 |
| C2656 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/summary.json` | +0 / -17 |
| C2657 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/switch.json` | +0 / -6 |
| C2658 | `docs/refactor/RF08/2026-11-03T13-59-17-047Z-47be86/traffic-storage-health.json` | +0 / -47 |
| C2659 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/access-control.json` | +0 / -7 |
| C2660 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/artifacts.json` | +0 / -7 |
| C2661 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/guard-audit.json` | +0 / -149 |
| C2662 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/ledger-ownership.json` | +0 / -67 |
| C2663 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/nic-audit.json` | +0 / -123 |
| C2664 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/published-sampling.json` | +0 / -86 |
| C2665 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/resource-stage-cache.json` | +0 / -800 |
| C2666 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/runtime-audit.json` | +0 / -194 |
| C2667 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/summary.json` | +0 / -22 |
| C2668 | `docs/refactor/RF08/2026-11-03T14-01-35-187Z-7a76f9/test-integrity.json` | +0 / -105 |
| C2669 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/cleanup.json` | +0 / -8 |
| C2670 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/config-before.json` | +0 / -3 |
| C2671 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/cost-progress.json` | +0 / -358 |
| C2672 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/criteria.json` | +0 / -23 |
| C2673 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/failure.json` | +0 / -360 |
| C2674 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/guard-audit.json` | +0 / -13 |
| C2675 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-0.json` | +0 / -38 |
| C2676 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-1.json` | +0 / -38 |
| C2677 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-2.json` | +0 / -38 |
| C2678 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-3.json` | +0 / -38 |
| C2679 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-4.json` | +0 / -38 |
| C2680 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-sample-5.json` | +0 / -38 |
| C2681 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/load-source.json` | +0 / -6 |
| C2682 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/ordinary-user-access.json` | +0 / -4 |
| C2683 | `docs/refactor/RF08/2026-11-03T14-01-42-882Z-1f56a1/ownership.json` | +0 / -12 |
| C2684 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/cleanup.json` | +0 / -8 |
| C2685 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/config-before.json` | +0 / -3 |
| C2686 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/cost-billing.json` | +0 / -22 |
| C2687 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/cost-progress.json` | +0 / -388 |
| C2688 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/criteria.json` | +0 / -24 |
| C2689 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/guard-audit.json` | +0 / -13 |
| C2690 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-0.json` | +0 / -42 |
| C2691 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-1.json` | +0 / -42 |
| C2692 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-2.json` | +0 / -42 |
| C2693 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-3.json` | +0 / -42 |
| C2694 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-4.json` | +0 / -42 |
| C2695 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-sample-5.json` | +0 / -42 |
| C2696 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/load-source.json` | +0 / -9 |
| C2697 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/ordinary-user-access.json` | +0 / -4 |
| C2698 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/ownership.json` | +0 / -12 |
| C2699 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/runtime-audit.json` | +0 / -193 |
| C2700 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/runtime-cost.json` | +0 / -411 |
| C2701 | `docs/refactor/RF08/2026-11-03T14-13-55-059Z-7eaa59/summary.json` | +0 / -12 |
| C2702 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/access-control.json` | +0 / -6 |
| C2703 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/artifacts.json` | +0 / -7 |
| C2704 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/config-restoration.json` | +0 / -4 |
| C2705 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/cost-acceptance.json` | +0 / -25 |
| C2706 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/final-observation-status.json` | +0 / -869 |
| C2707 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/guard-audit.json` | +0 / -165 |
| C2708 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/ledger-ownership.json` | +0 / -67 |
| C2709 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/nic-audit.json` | +0 / -123 |
| C2710 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/offered-input.json` | +0 / -6 |
| C2711 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/runtime-audit.json` | +0 / -194 |
| C2712 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/summary.json` | +0 / -33 |
| C2713 | `docs/refactor/RF08/2026-11-03T14-18-39-583Z-4f2680/test-integrity.json` | +0 / -106 |
| C2714 | `docs/refactor/RF08/BUDGET_AND_STAGE_RESULTS.md` | +0 / -41 |
| C2715 | `docs/refactor/RF08/COST_AND_FINAL_ACCEPTANCE.md` | +0 / -59 |
| C2716 | `docs/refactor/RF08/FINAL_RESULTS.md` | +0 / -21 |
| C2717 | `docs/refactor/RF08/PROGRESS.md` | +0 / -15 |
| C2718 | `docs/refactor/RF08/SAMPLING_RESULTS.md` | +0 / -48 |
| C2719 | `docs/refactor/RF08/cost-latest.json` | +0 / -3 |
| C2720 | `docs/refactor/RF08/fixture-latest.json` | +0 / -3 |
| C2721 | `docs/refactor/RF08/latest.json` | +0 / -3 |
| C2722 | `docs/refactor/RF08/micro-latest.json` | +0 / -3 |
| C2723 | `docs/refactor/RF09/2026-11-03T22-35-38-496Z-bf9cd0/runtime-before.json` | +0 / -190 |
| C2724 | `docs/refactor/RF09/2026-11-03T22-35-38-496Z-bf9cd0/summary.json` | +0 / -31 |
| C2725 | `docs/refactor/RF09/2026-11-03T22-38-26-036Z-d550a9/runtime-before.json` | +0 / -190 |
| C2726 | `docs/refactor/RF09/2026-11-03T22-38-26-036Z-d550a9/summary.json` | +0 / -31 |
| C2727 | `docs/refactor/RF09/2026-11-03T22-38-53-896Z-ff3ea7/linux-tests.json` | +0 / -94 |
| C2728 | `docs/refactor/RF09/2026-11-03T22-38-53-896Z-ff3ea7/manifest.json` | +0 / -1998 |
| C2729 | `docs/refactor/RF09/2026-11-03T22-38-53-896Z-ff3ea7/source-snapshot.json` | +0 / -1989 |
| C2730 | `docs/refactor/RF09/2026-11-03T22-38-53-896Z-ff3ea7/summary.json` | +0 / -101 |
| C2731 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/billing.json` | +0 / -20 |
| C2732 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/cleanup.json` | +0 / -8 |
| C2733 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/comparison.json` | +0 / -314 |
| C2734 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/criteria.json` | +0 / -22 |
| C2735 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/guard-audit.json` | +0 / -13 |
| C2736 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/load-source.json` | +0 / -5 |
| C2737 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/offered-input.json` | +0 / -5 |
| C2738 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/ownership.json` | +0 / -13 |
| C2739 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/progress.json` | +0 / -298 |
| C2740 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/runtime-audit.json` | +0 / -193 |
| C2741 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-0.json` | +0 / -42 |
| C2742 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-1.json` | +0 / -42 |
| C2743 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-2.json` | +0 / -42 |
| C2744 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-3.json` | +0 / -42 |
| C2745 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-4.json` | +0 / -42 |
| C2746 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/sample-5.json` | +0 / -42 |
| C2747 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/summary.json` | +0 / -12 |
| C2748 | `docs/refactor/RF09/2026-11-03T22-41-11-511Z-6dfe71/versions.json` | +0 / -7 |
| C2749 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/active-admission-limits.json` | +0 / -148 |
| C2750 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/cleanup.json` | +0 / -6 |
| C2751 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/deployed-billing.json` | +0 / -10 |
| C2752 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/deployed-halfclose.json` | +0 / -7 |
| C2753 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/deployed-payload.json` | +0 / -7 |
| C2754 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/guard-audit.json` | +0 / -29 |
| C2755 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/ownership.json` | +0 / -33 |
| C2756 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/release.json` | +0 / -1996 |
| C2757 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/runtime-audit.json` | +0 / -195 |
| C2758 | `docs/refactor/RF09/2026-11-03T22-48-20-283Z-bc7fa0/summary.json` | +0 / -20 |
| C2759 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/artifacts.json` | +0 / -7 |
| C2760 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/component-acceptance.json` | +0 / -23 |
| C2761 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/guard-audit.json` | +0 / -37 |
| C2762 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/ledger-ownership.json` | +0 / -67 |
| C2763 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/runtime-acceptance.json` | +0 / -27 |
| C2764 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/runtime-audit.json` | +0 / -194 |
| C2765 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/summary.json` | +0 / -28 |
| C2766 | `docs/refactor/RF09/2026-11-03T22-50-24-569Z-4bbbf4/test-integrity.json` | +0 / -105 |
| C2767 | `docs/refactor/RF09/FINAL_RESULTS.md` | +0 / -22 |
| C2768 | `docs/refactor/RF09/PROGRESS.md` | +0 / -13 |
| C2769 | `docs/refactor/RF09/TIMESTAMP_REUSE_RESULTS.md` | +0 / -48 |
| C2770 | `docs/refactor/RF09/comparison-latest.json` | +0 / -3 |
| C2771 | `docs/refactor/RF09/latest.json` | +0 / -3 |
| C2772 | `docs/refactor/RF09/probe-latest.json` | +0 / -3 |
| C2773 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/acceptance.json` | +0 / -12 |
| C2774 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/active-admission-limits.json` | +0 / -148 |
| C2775 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/all-previous-node-billing.json` | +0 / -10 |
| C2776 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/all-previous-node-halfclose.json` | +0 / -6 |
| C2777 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/all-previous-node-ledger.json` | +0 / -67 |
| C2778 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/all-previous-node-payload.json` | +0 / -6 |
| C2779 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/cleanup.json` | +0 / -7 |
| C2780 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-in-previous-out-billing.json` | +0 / -10 |
| C2781 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-in-previous-out-halfclose.json` | +0 / -6 |
| C2782 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-in-previous-out-ledger.json` | +0 / -67 |
| C2783 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-in-previous-out-payload.json` | +0 / -6 |
| C2784 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-return-billing.json` | +0 / -10 |
| C2785 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/current-return-ledger.json` | +0 / -67 |
| C2786 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/freeze.json` | +0 / -2330 |
| C2787 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/guard-audit.json` | +0 / -37 |
| C2788 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/ledger-before.json` | +0 / -67 |
| C2789 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/ownership.json` | +0 / -38 |
| C2790 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-in-current-out-billing.json` | +0 / -10 |
| C2791 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-in-current-out-halfclose.json` | +0 / -6 |
| C2792 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-in-current-out-ledger.json` | +0 / -67 |
| C2793 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-in-current-out-payload.json` | +0 / -6 |
| C2794 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-master-current-node-billing.json` | +0 / -10 |
| C2795 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-master-current-node-halfclose.json` | +0 / -6 |
| C2796 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-master-current-node-ledger.json` | +0 / -67 |
| C2797 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/previous-master-current-node-payload.json` | +0 / -6 |
| C2798 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/runtime-audit.json` | +0 / -195 |
| C2799 | `docs/refactor/RF10/2026-11-03T23-18-08-163Z-3bf02e/summary.json` | +0 / -27 |
| C2800 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/active.json` | +0 / -15 |
| C2801 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/cleanup.json` | +0 / -5 |
| C2802 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/direct-tcp1-r1.json` | +0 / -2380 |
| C2803 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/direct-tcp4-r1.json` | +0 / -2380 |
| C2804 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/direct-udp1-unlimited-r1.json` | +0 / -2435 |
| C2805 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/failure-runtime-audit.json` | +0 / -311 |
| C2806 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/failure.json` | +0 / -5 |
| C2807 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/manifest.json` | +0 / -384 |
| C2808 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/ownership.json` | +0 / -5 |
| C2809 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/progress.json` | +0 / -7203 |
| C2810 | `docs/refactor/RF10/2026-11-03T23-48-46-124Z-cce874/tools.json` | +0 / -34 |
| C2811 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/active.json` | +0 / -15 |
| C2812 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/cleanup.json` | +0 / -5 |
| C2813 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-tcp1-r2.json` | +0 / -2380 |
| C2814 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-tcp1-r3.json` | +0 / -2380 |
| C2815 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-tcp4-r2.json` | +0 / -2380 |
| C2816 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-tcp4-r3.json` | +0 / -2380 |
| C2817 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-udp1-unlimited-r2.json` | +0 / -2435 |
| C2818 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-udp1-unlimited-r3.json` | +0 / -2435 |
| C2819 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-udp4-1g-r1.json` | +0 / -2505 |
| C2820 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-udp4-1g-r2.json` | +0 / -2503 |
| C2821 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/direct-udp4-1g-r3.json` | +0 / -2505 |
| C2822 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/endpoint-observation.json` | +0 / -108 |
| C2823 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/manifest.json` | +0 / -384 |
| C2824 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/measurement-integrity.json` | +0 / -72 |
| C2825 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/measurements.json` | +0 / -1300 |
| C2826 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/nic-after.json` | +0 / -123 |
| C2827 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/ownership.json` | +0 / -5 |
| C2828 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/progress.json` | +0 / -29109 |
| C2829 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/resume.json` | +0 / -6 |
| C2830 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/runtime-audit.json` | +0 / -193 |
| C2831 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/summary.json` | +0 / -19 |
| C2832 | `docs/refactor/RF10/2026-11-03T23-52-52-938Z-0c2224/tools.json` | +0 / -34 |
| C2833 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/active.json` | +0 / -13 |
| C2834 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/cleanup.json` | +0 / -5 |
| C2835 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/failure-runtime-audit.json` | +0 / -311 |
| C2836 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/failure.json` | +0 / -5 |
| C2837 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/manifest.json` | +0 / -493 |
| C2838 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/ownership.json` | +0 / -31 |
| C2839 | `docs/refactor/RF10/2026-11-04T00-00-42-148Z-6ef545/tools.json` | +0 / -34 |
| C2840 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/acceptance.json` | +0 / -10 |
| C2841 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/active.json` | +0 / -15 |
| C2842 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/cleanup.json` | +0 / -5 |
| C2843 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/ledger-ownership.json` | +0 / -67 |
| C2844 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/manifest.json` | +0 / -493 |
| C2845 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/measurement-integrity.json` | +0 / -192 |
| C2846 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/measurements.json` | +0 / -3569 |
| C2847 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/nic-after.json` | +0 / -123 |
| C2848 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/ownership.json` | +0 / -31 |
| C2849 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/runtime-audit.json` | +0 / -193 |
| C2850 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/summary.json` | +0 / -68 |
| C2851 | `docs/refactor/RF10/2026-11-04T00-03-04-153Z-e75dab/tools.json` | +0 / -34 |
| C2852 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/acceptance.json` | +0 / -14 |
| C2853 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/active.json` | +0 / -14 |
| C2854 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/cleanup.json` | +0 / -5 |
| C2855 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/ledger-ownership.json` | +0 / -67 |
| C2856 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/manifest.json` | +0 / -432 |
| C2857 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/measurement-integrity.json` | +0 / -162 |
| C2858 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/measurements.json` | +0 / -2827 |
| C2859 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/nic-after.json` | +0 / -123 |
| C2860 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/ownership.json` | +0 / -31 |
| C2861 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/runtime-audit.json` | +0 / -193 |
| C2862 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/summary.json` | +0 / -20 |
| C2863 | `docs/refactor/RF10/2026-11-04T00-50-59-166Z-fda429/tools.json` | +0 / -34 |
| C2864 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/acceptance.json` | +0 / -14 |
| C2865 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/active.json` | +0 / -15 |
| C2866 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/cleanup.json` | +0 / -5 |
| C2867 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/ledger-ownership.json` | +0 / -67 |
| C2868 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/manifest.json` | +0 / -397 |
| C2869 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/measurement-integrity.json` | +0 / -87 |
| C2870 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/measurements.json` | +0 / -2167 |
| C2871 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/nic-after.json` | +0 / -123 |
| C2872 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/ownership.json` | +0 / -5 |
| C2873 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/runtime-audit.json` | +0 / -193 |
| C2874 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/summary.json` | +0 / -20 |
| C2875 | `docs/refactor/RF10/2026-11-04T01-21-28-269Z-b1697d/tools.json` | +0 / -34 |
| C2876 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/acceptance.json` | +0 / -14 |
| C2877 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/active.json` | +0 / -15 |
| C2878 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/cleanup.json` | +0 / -5 |
| C2879 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/ledger-ownership.json` | +0 / -67 |
| C2880 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/manifest.json` | +0 / -401 |
| C2881 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/measured-runner-version.json` | +0 / -7 |
| C2882 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/measurement-integrity.json` | +0 / -72 |
| C2883 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/measurements.json` | +0 / -1964 |
| C2884 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/nic-after.json` | +0 / -123 |
| C2885 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/ownership.json` | +0 / -13 |
| C2886 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/runtime-audit.json` | +0 / -193 |
| C2887 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/summary.json` | +0 / -33 |
| C2888 | `docs/refactor/RF10/2026-11-04T01-33-16-041Z-6c372e/tools.json` | +0 / -34 |
| C2889 | `docs/refactor/RF10/DIRECTION_RESULTS.md` | +0 / -18 |
| C2890 | `docs/refactor/RF10/PACKET_CALIBRATION_RESULTS.md` | +0 / -11 |
| C2891 | `docs/refactor/RF10/PACKET_RESULTS.md` | +0 / -24 |
| C2892 | `docs/refactor/RF10/PEAK_BASIC_RESULTS.md` | +0 / -39 |
| C2893 | `docs/refactor/RF10/PEAK_CALIBRATION_RESULTS.md` | +0 / -17 |
| C2894 | `docs/refactor/RF10/PEAK_EXTENDED_PROTOCOL.md` | +0 / -19 |
| C2895 | `docs/refactor/RF10/PEAK_EXTENDED_RESULTS.md` | +0 / -81 |
| C2896 | `docs/refactor/RF10/PEAK_PROTOCOL.md` | +0 / -13 |
| C2897 | `docs/refactor/RF10/PEAK_RESULTS.md` | +0 / -71 |
| C2898 | `docs/refactor/RF10/PROGRESS.md` | +0 / -21 |
| C2899 | `docs/refactor/RF10/RELEASE_COMPATIBILITY_RESULTS.md` | +0 / -48 |
| C2900 | `docs/refactor/RF10/latest.json` | +0 / -3 |
| C2901 | `docs/refactor/RF10/peak-calibration-latest.json` | +0 / -3 |
| C2902 | `docs/refactor/RF10/peak-core-latest.json` | +0 / -3 |
| C2903 | `docs/refactor/RF10/peak-directions-latest.json` | +0 / -3 |
| C2904 | `docs/refactor/RF10/peak-packet-calibration-latest.json` | +0 / -3 |
| C2905 | `docs/refactor/RF10/peak-packets-latest.json` | +0 / -3 |
| C2906 | `docs/udp_quic_datagram_and_async_performance_analysis.md` | +0 / -46 |
| C2907 | `docs/udp_vs_tcp_tunnel_performance_analysis.md` | +0 / -44 |

#### 31.4.3 frontend（23 个文件）

旧测试脚本和前端目录 README 清理，React/TypeScript 源码及构建输入保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C2908 | `frontend/README.md` | +0 / -9 |
| C2909 | `frontend/tests/RESULTS.md` | +0 / -392 |
| C2910 | `frontend/tests/acceptance_edits_live.py` | +0 / -2998 |
| C2911 | `frontend/tests/admin_live.py` | +0 / -800 |
| C2912 | `frontend/tests/audit_fixes_live.py` | +0 / -278 |
| C2913 | `frontend/tests/captcha_fixture_browser.py` | +0 / -70 |
| C2914 | `frontend/tests/client_live.py` | +0 / -968 |
| C2915 | `frontend/tests/coverage_fixture.py` | +0 / -171 |
| C2916 | `frontend/tests/coverage_live.py` | +0 / -4 |
| C2917 | `frontend/tests/installer_namespace.sh` | +0 / -51 |
| C2918 | `frontend/tests/legacy_suite.py` | +0 / -4 |
| C2919 | `frontend/tests/list_parity_live.py` | +0 / -344 |
| C2920 | `frontend/tests/maintenance_live.py` | +0 / -233 |
| C2921 | `frontend/tests/manual_parity_e2e.mjs` | +0 / -2 |
| C2922 | `frontend/tests/node_deployment.mjs` | +0 / -227 |
| C2923 | `frontend/tests/noncommercial_static.mjs` | +0 / -20 |
| C2924 | `frontend/tests/parity_fixes_live.py` | +0 / -346 |
| C2925 | `frontend/tests/pending_live.py` | +0 / -281 |
| C2926 | `frontend/tests/probe_metrics_live.py` | +0 / -273 |
| C2927 | `frontend/tests/regression.mjs` | +0 / -41 |
| C2928 | `frontend/tests/rule_editor.mjs` | +0 / -35 |
| C2929 | `frontend/tests/run-linux.sh` | +0 / -73 |
| C2930 | `frontend/tests/spec_repairs_live.py` | +0 / -312 |

#### 31.4.4 internal（89 个文件）

主控/节点测试文件及 GeoIP README 清理；生产源码和内嵌数据库保留，版权信息移到 NOTICE。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C2931 | `internal/master/api/captcha_registration_test.go` | +0 / -164 |
| C2932 | `internal/master/api/deployment_test.go` | +0 / -39 |
| C2933 | `internal/master/api/manual_gaps_api_test.go` | +0 / -221 |
| C2934 | `internal/master/api/ops_features_test.go` | +0 / -376 |
| C2935 | `internal/master/api/plan_admission_test.go` | +0 / -52 |
| C2936 | `internal/master/config/sqlite_only_test.go` | +0 / -27 |
| C2937 | `internal/master/geoip/README.md` | +0 / -8 |
| C2938 | `internal/master/geoip/country_test.go` | +0 / -21 |
| C2939 | `internal/master/middleware/auth_test.go` | +0 / -179 |
| C2940 | `internal/master/middleware/config_body_test.go` | +0 / -30 |
| C2941 | `internal/master/middleware/safe_logging_test.go` | +0 / -31 |
| C2942 | `internal/master/migration/commercial_test.go` | +0 / -105 |
| C2943 | `internal/master/model/bootstrap_test.go` | +0 / -49 |
| C2944 | `internal/master/model/config_test.go` | +0 / -118 |
| C2945 | `internal/master/model/credential_safe_logger_test.go` | +0 / -39 |
| C2946 | `internal/master/model/database_error_test.go` | +0 / -25 |
| C2947 | `internal/master/model/plan_admission_test.go` | +0 / -179 |
| C2948 | `internal/master/model/sqlite_concurrency_test.go` | +0 / -132 |
| C2949 | `internal/master/model/sqlite_only_test.go` | +0 / -41 |
| C2950 | `internal/master/model/tunnel_ports_test.go` | +0 / -20 |
| C2951 | `internal/master/router/node_download_test.go` | +0 / -46 |
| C2952 | `internal/master/router/retired_test.go` | +0 / -45 |
| C2953 | `internal/master/router/router_docs_test.go` | +0 / -77 |
| C2954 | `internal/master/service/allow_targets_test.go` | +0 / -123 |
| C2955 | `internal/master/service/config_service_test.go` | +0 / -35 |
| C2956 | `internal/master/service/control_lifecycle_test.go` | +0 / -120 |
| C2957 | `internal/master/service/deployment_test.go` | +0 / -42 |
| C2958 | `internal/master/service/device_group_folder_service_test.go` | +0 / -72 |
| C2959 | `internal/master/service/device_group_service_test.go` | +0 / -323 |
| C2960 | `internal/master/service/diagnostics_test.go` | +0 / -59 |
| C2961 | `internal/master/service/folder_service_test.go` | +0 / -164 |
| C2962 | `internal/master/service/forward_rule_batch_test.go` | +0 / -229 |
| C2963 | `internal/master/service/forward_rule_service_test.go` | +0 / -193 |
| C2964 | `internal/master/service/linkage_gaps_test.go` | +0 / -120 |
| C2965 | `internal/master/service/loopback_rule_test.go` | +0 / -56 |
| C2966 | `internal/master/service/maintenance_ops_test.go` | +0 / -203 |
| C2967 | `internal/master/service/manual_gaps_service_test.go` | +0 / -69 |
| C2968 | `internal/master/service/multi_node_test.go` | +0 / -410 |
| C2969 | `internal/master/service/noncommercial_test.go` | +0 / -120 |
| C2971 | `internal/master/service/observation_test.go` | +0 / -98 |
| C2972 | `internal/master/service/outbound_policy_test.go` | +0 / -79 |
| C2973 | `internal/master/service/p0_p1_security_test.go` | +0 / -203 |
| C2974 | `internal/master/service/plan_compile_test.go` | +0 / -343 |
| C2975 | `internal/master/service/plan_lifecycle_test.go` | +0 / -109 |
| C2976 | `internal/master/service/plan_negotiation_test.go` | +0 / -93 |
| C2977 | `internal/master/service/policy_compatibility_test.go` | +0 / -21 |
| C2978 | `internal/master/service/probe_location_test.go` | +0 / -69 |
| C2979 | `internal/master/service/query_builder_test.go` | +0 / -93 |
| C2980 | `internal/master/service/rule_status_test.go` | +0 / -41 |
| C2981 | `internal/master/service/sqlite_concurrency_test.go` | +0 / -72 |
| C2983 | `internal/master/service/telemetry_service_test.go` | +0 / -134 |
| C2984 | `internal/master/service/traffic_admission_test.go` | +0 / -127 |
| C2985 | `internal/master/service/traffic_aggregator_test.go` | +0 / -37 |
| C2986 | `internal/master/service/traffic_inbox_test.go` | +0 / -135 |
| C2987 | `internal/master/service/traffic_producer_test.go` | +0 / -98 |
| C2988 | `internal/master/service/tunnel_ports_test.go` | +0 / -98 |
| C2989 | `internal/master/service/tunnel_security_test.go` | +0 / -53 |
| C2990 | `internal/master/service/user_service_test.go` | +0 / -139 |
| C2991 | `internal/node/agent/billing_test.go` | +0 / -48 |
| C2992 | `internal/node/agent/control_lifecycle_test.go` | +0 / -57 |
| C2993 | `internal/node/agent/control_trust_test.go` | +0 / -14 |
| C2994 | `internal/node/agent/destination_cache_test.go` | +0 / -146 |
| C2995 | `internal/node/agent/diagnostics_test.go` | +0 / -38 |
| C2996 | `internal/node/agent/hp01_meter_test.go` | +0 / -57 |
| C2997 | `internal/node/agent/master_resources_test.go` | +0 / -55 |
| C2998 | `internal/node/agent/observation_test.go` | +0 / -219 |
| C2999 | `internal/node/agent/outbound_cleanup_test.go` | +0 / -78 |
| C3000 | `internal/node/agent/outbound_policy_test.go` | +0 / -69 |
| C3001 | `internal/node/agent/plan_control_test.go` | +0 / -204 |
| C3002 | `internal/node/agent/port_manager_test.go` | +0 / -128 |
| C3003 | `internal/node/agent/remote_ops_test.go` | +0 / -163 |
| C3004 | `internal/node/agent/resource_observation_test.go` | +0 / -65 |
| C3005 | `internal/node/agent/rf03_final_cycles_test.go` | +0 / -282 |
| C3006 | `internal/node/agent/rule_control_test.go` | +0 / -339 |
| C3007 | `internal/node/agent/rule_cross_batch_test.go` | +0 / -284 |
| C3008 | `internal/node/agent/rule_isolation_test.go` | +0 / -196 |
| C3009 | `internal/node/agent/rule_listener_test.go` | +0 / -242 |
| C3010 | `internal/node/agent/rule_update_isolation_test.go` | +0 / -34 |
| C3011 | `internal/node/agent/traffic_journal_test.go` | +0 / -164 |
| C3012 | `internal/node/agent/traffic_migration_test.go` | +0 / -241 |
| C3013 | `internal/node/agent/traffic_receipt_test.go` | +0 / -32 |
| C3014 | `internal/node/agent/traffic_storage_linux_test.go` | +0 / -95 |
| C3015 | `internal/node/agent/traffic_storage_test.go` | +0 / -260 |
| C3016 | `internal/node/agent/user_policy_test.go` | +0 / -133 |
| C3017 | `internal/node/agent/user_udp_budget_test.go` | +0 / -191 |
| C3018 | `internal/node/agent/weighted_tunnel_test.go` | +0 / -267 |
| C3019 | `internal/node/agent/zz_rf05_native_final_test.go` | +0 / -19 |

#### 31.4.5 node-rs（11 个文件）

Rust benchmark 脚本、报告和 README 清理，Rust 源码及 Cargo 构建文件保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3020 | `node-rs/README.md` | +0 / -130 |
| C3021 | `node-rs/bench/MASTER_QUIC_2026-11-19.md` | +0 / -50 |
| C3022 | `node-rs/bench/RESULTS_2026-11-19.md` | +0 / -54 |
| C3023 | `node-rs/bench/SENDER_AB_2026-11-19.md` | +0 / -45 |
| C3024 | `node-rs/bench/TUNING_2026-11-19.md` | +0 / -78 |
| C3025 | `node-rs/bench/UDP_STAGE2_2026-11-19.md` | +0 / -48 |
| C3026 | `node-rs/bench/master-quic.cjs` | +0 / -447 |
| C3027 | `node-rs/bench/rtt-window.sh` | +0 / -118 |
| C3028 | `node-rs/bench/sender-trace.py` | +0 / -51 |
| C3029 | `node-rs/bench/tcp-matrix.js` | +0 / -434 |
| C3030 | `node-rs/bench/udp-echo.py` | +0 / -111 |

#### 31.4.6 pkg（117 个文件）

转发、隧道、资源等组件的测试文件删除，生产实现保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3031 | `pkg/diagnostics/process_linux_test.go` | +0 / -45 |
| C3032 | `pkg/diagnostics/process_test.go` | +0 / -56 |
| C3033 | `pkg/diagnostics/timing_test.go` | +0 / -50 |
| C3034 | `pkg/forwarder/billing_test.go` | +0 / -194 |
| C3035 | `pkg/forwarder/destination_test.go` | +0 / -150 |
| C3036 | `pkg/forwarder/diagnostic_clock_test.go` | +0 / -28 |
| C3037 | `pkg/forwarder/diagnostic_snapshot_test.go` | +0 / -45 |
| C3038 | `pkg/forwarder/diagnostics_test.go` | +0 / -76 |
| C3039 | `pkg/forwarder/hp02_worker_test.go` | +0 / -156 |
| C3040 | `pkg/forwarder/hp05_dispatch_test.go` | +0 / -115 |
| C3041 | `pkg/forwarder/listener_budget_test.go` | +0 / -80 |
| C3042 | `pkg/forwarder/outbound_protocols_test.go` | +0 / -655 |
| C3043 | `pkg/forwarder/outbound_test.go` | +0 / -138 |
| C3044 | `pkg/forwarder/p0_p1_proxy_test.go` | +0 / -268 |
| C3045 | `pkg/forwarder/packet_engine_test.go` | +0 / -273 |
| C3046 | `pkg/forwarder/packet_ownership_test.go` | +0 / -49 |
| C3047 | `pkg/forwarder/pending_test.go` | +0 / -213 |
| C3048 | `pkg/forwarder/rate_cancel_test.go` | +0 / -32 |
| C3049 | `pkg/forwarder/resource_lease_test.go` | +0 / -190 |
| C3050 | `pkg/forwarder/rf05_provider_test.go` | +0 / -91 |
| C3051 | `pkg/forwarder/rf09_activity_test.go` | +0 / -43 |
| C3052 | `pkg/forwarder/rf09_clock_benchmark_test.go` | +0 / -28 |
| C3053 | `pkg/forwarder/stream_engine_test.go` | +0 / -240 |
| C3054 | `pkg/forwarder/tc01_stream_test.go` | +0 / -51 |
| C3055 | `pkg/forwarder/tcp_budget_test.go` | +0 / -112 |
| C3056 | `pkg/forwarder/tcp_close_test.go` | +0 / -45 |
| C3057 | `pkg/forwarder/tcp_halfclose_test.go` | +0 / -93 |
| C3058 | `pkg/forwarder/ub01_queue_test.go` | +0 / -41 |
| C3059 | `pkg/forwarder/ub02_clock_test.go` | +0 / -39 |
| C3060 | `pkg/forwarder/ub04_sender_test.go` | +0 / -86 |
| C3061 | `pkg/forwarder/udp_close_test.go` | +0 / -94 |
| C3062 | `pkg/forwarder/udp_dial_test.go` | +0 / -53 |
| C3063 | `pkg/forwarder/udp_lifecycle_test.go` | +0 / -112 |
| C3064 | `pkg/forwarder/udp_packet_age_test.go` | +0 / -154 |
| C3065 | `pkg/forwarder/udp_payload_test.go` | +0 / -72 |
| C3066 | `pkg/forwarder/udp_policy_test.go` | +0 / -259 |
| C3067 | `pkg/forwarder/udp_proxy_test.go` | +0 / -25 |
| C3068 | `pkg/forwarder/udp_session_benchmark_test.go` | +0 / -46 |
| C3069 | `pkg/forwarder/udp_session_table_test.go` | +0 / -317 |
| C3070 | `pkg/forwarder/udp_source_linux_test.go` | +0 / -50 |
| C3071 | `pkg/forwarder/udp_test.go` | +0 / -93 |
| C3072 | `pkg/forwarder/udp_user_budget_test.go` | +0 / -231 |
| C3073 | `pkg/lifecycle/close_queue_test.go` | +0 / -55 |
| C3074 | `pkg/limiter/bandwidth_test.go` | +0 / -30 |
| C3075 | `pkg/meter/counters_test.go` | +0 / -72 |
| C3076 | `pkg/meter/producer_test.go` | +0 / -144 |
| C3077 | `pkg/pool/budget_test.go` | +0 / -29 |
| C3078 | `pkg/pool/packet_arena_test.go` | +0 / -162 |
| C3079 | `pkg/pool/packet_test.go` | +0 / -219 |
| C3080 | `pkg/pool/pool_test.go` | +0 / -19 |
| C3081 | `pkg/pool/ub01_queue_test.go` | +0 / -31 |
| C3082 | `pkg/probe/sockets_linux_test.go` | +0 / -18 |
| C3083 | `pkg/protocol/plan_test.go` | +0 / -75 |
| C3084 | `pkg/relay/halfclose_timeout_test.go` | +0 / -73 |
| C3085 | `pkg/relay/packet_batch_linux_mmsg_test.go` | +0 / -23 |
| C3086 | `pkg/relay/relay_test.go` | +0 / -54 |
| C3087 | `pkg/relay/stream_content_test.go` | +0 / -150 |
| C3088 | `pkg/relay/ub03_batch_test.go` | +0 / -149 |
| C3089 | `pkg/resource/authorized_udp_test.go` | +0 / -32 |
| C3090 | `pkg/resource/diagnostics_test.go` | +0 / -60 |
| C3091 | `pkg/resource/inbound_test.go` | +0 / -102 |
| C3092 | `pkg/resource/lease_test.go` | +0 / -81 |
| C3093 | `pkg/resource/listeners_test.go` | +0 / -23 |
| C3094 | `pkg/resource/outbound_test.go` | +0 / -83 |
| C3095 | `pkg/resource/pending_test.go` | +0 / -199 |
| C3096 | `pkg/resource/tcp_budget_test.go` | +0 / -67 |
| C3097 | `pkg/storage/sqlite_test.go` | +0 / -47 |
| C3098 | `pkg/tunnel/all_protocols_test.go` | +0 / -148 |
| C3099 | `pkg/tunnel/authorized_udp_budget_test.go` | +0 / -115 |
| C3100 | `pkg/tunnel/client_options_test.go` | +0 / -62 |
| C3101 | `pkg/tunnel/datagram_budget_test.go` | +0 / -37 |
| C3102 | `pkg/tunnel/datagram_ownership_test.go` | +0 / -119 |
| C3103 | `pkg/tunnel/datagram_send_cancel_test.go` | +0 / -273 |
| C3104 | `pkg/tunnel/diagnostic_snapshot_test.go` | +0 / -32 |
| C3105 | `pkg/tunnel/diagnostics_test.go` | +0 / -194 |
| C3106 | `pkg/tunnel/epoch_test.go` | +0 / -30 |
| C3107 | `pkg/tunnel/establishment_test.go` | +0 / -233 |
| C3108 | `pkg/tunnel/fast_auth_and_ipv6_test.go` | +0 / -248 |
| C3109 | `pkg/tunnel/framed_packet_test.go` | +0 / -49 |
| C3110 | `pkg/tunnel/hp02_worker_test.go` | +0 / -258 |
| C3111 | `pkg/tunnel/http_ready_test.go` | +0 / -77 |
| C3112 | `pkg/tunnel/inbound_admission_test.go` | +0 / -358 |
| C3113 | `pkg/tunnel/memory_layout_test.go` | +0 / -16 |
| C3114 | `pkg/tunnel/outbound_budget_test.go` | +0 / -172 |
| C3115 | `pkg/tunnel/p0_p1_tunnel_test.go` | +0 / -175 |
| C3116 | `pkg/tunnel/pending_test.go` | +0 / -119 |
| C3117 | `pkg/tunnel/pool_lifecycle_test.go` | +0 / -184 |
| C3118 | `pkg/tunnel/pool_rotation_test.go` | +0 / -149 |
| C3119 | `pkg/tunnel/quic_close_test.go` | +0 / -50 |
| C3120 | `pkg/tunnel/quic_datagram_test.go` | +0 / -99 |
| C3121 | `pkg/tunnel/quic_udp_writers_linux_test.go` | +0 / -61 |
| C3122 | `pkg/tunnel/retirement_test.go` | +0 / -158 |
| C3123 | `pkg/tunnel/rf05_eof_test.go` | +0 / -107 |
| C3124 | `pkg/tunnel/rf05_native_cycles_test.go` | +0 / -63 |
| C3125 | `pkg/tunnel/rf05_pool_contract_test.go` | +0 / -242 |
| C3126 | `pkg/tunnel/rf05_quic_exit_test.go` | +0 / -143 |
| C3127 | `pkg/tunnel/rust_agent_bridge_test.go` | +0 / -152 |
| C3128 | `pkg/tunnel/rust_bench_role_test.go` | +0 / -194 |
| C3129 | `pkg/tunnel/rust_interop_test.go` | +0 / -181 |
| C3130 | `pkg/tunnel/rust_udp_interop_test.go` | +0 / -171 |
| C3131 | `pkg/tunnel/security_cleanup_test.go` | +0 / -190 |
| C3132 | `pkg/tunnel/security_fixture_test.go` | +0 / -123 |
| C3133 | `pkg/tunnel/security_test.go` | +0 / -394 |
| C3134 | `pkg/tunnel/shared_manager_test.go` | +0 / -101 |
| C3135 | `pkg/tunnel/socket_lowat_linux_test.go` | +0 / -93 |
| C3136 | `pkg/tunnel/tc02_vector_test.go` | +0 / -64 |
| C3137 | `pkg/tunnel/tc04_ws_test.go` | +0 / -57 |
| C3138 | `pkg/tunnel/tc05_source_test.go` | +0 / -95 |
| C3139 | `pkg/tunnel/tcp_budget_test.go` | +0 / -91 |
| C3140 | `pkg/tunnel/tcp_halfclose_test.go` | +0 / -72 |
| C3141 | `pkg/tunnel/tls_smux_alpn_test.go` | +0 / -179 |
| C3142 | `pkg/tunnel/transport_contract_test.go` | +0 / -224 |
| C3143 | `pkg/tunnel/ub04_batch_test.go` | +0 / -155 |
| C3144 | `pkg/tunnel/udp_tunnel_test.go` | +0 / -172 |
| C3145 | `pkg/tunnel/ws_server_test.go` | +0 / -75 |
| C3146 | `pkg/tunnel/zz_rf05_native_final_test.go` | +0 / -8 |
| C3147 | `pkg/wsutil/dial_test.go` | +0 / -115 |

#### 31.4.7 public（129 个文件）

未被当前探针/终端引用的静态库、资源及对应许可副本删除；运行依赖保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3148 | `public/assets/vendor/.gitattributes` | +0 / -1 |
| C3149 | `public/assets/vendor/antd-5.12.8/LICENSE` | +0 / -22 |
| C3150 | `public/assets/vendor/antd-5.12.8/dist/antd.min.js` | +0 / -365 |
| C3151 | `public/assets/vendor/charts-2.0.3/dist/charts.min.js` | +0 / -3 |
| C3152 | `public/assets/vendor/charts-2.0.3/dist/charts.min.js.LICENSE.txt` | +0 / -1 |
| C3153 | `public/assets/vendor/dayjs-1.11.10/LICENSE` | +0 / -21 |
| C3154 | `public/assets/vendor/dayjs-1.11.10/dayjs.min.js` | +0 / -1 |
| C3155 | `public/assets/vendor/lodash-4.17.21/LICENSE` | +0 / -47 |
| C3156 | `public/assets/vendor/lodash-4.17.21/lodash.min.js` | +0 / -140 |
| C3157 | `public/assets/vendor/manifest.json` | +0 / -3010 |
| C3158 | `public/assets/vendor/mdui-1.0.2/dist/fonts/roboto/LICENSE.txt` | +0 / -201 |
| C3159 | `public/assets/vendor/monaco-editor-0.45.0/LICENSE` | +0 / -21 |
| C3160 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/browser/ui/codicons/codicon/codicon.ttf` | 二进制文件 |
| C3161 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.de.js` | +0 / -8 |
| C3162 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.es.js` | +0 / -8 |
| C3163 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.fr.js` | +0 / -8 |
| C3164 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.it.js` | +0 / -8 |
| C3165 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.ja.js` | +0 / -8 |
| C3166 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.js` | +0 / -8 |
| C3167 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.ko.js` | +0 / -8 |
| C3168 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.ru.js` | +0 / -8 |
| C3169 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.zh-cn.js` | +0 / -8 |
| C3170 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/common/worker/simpleWorker.nls.zh-tw.js` | +0 / -8 |
| C3171 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/base/worker/workerMain.js` | +0 / -27 |
| C3172 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/abap/abap.js` | +0 / -10 |
| C3173 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/apex/apex.js` | +0 / -10 |
| C3174 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/azcli/azcli.js` | +0 / -10 |
| C3175 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/bat/bat.js` | +0 / -10 |
| C3176 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/bicep/bicep.js` | +0 / -11 |
| C3177 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/cameligo/cameligo.js` | +0 / -10 |
| C3178 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/clojure/clojure.js` | +0 / -10 |
| C3179 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/coffee/coffee.js` | +0 / -10 |
| C3180 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/cpp/cpp.js` | +0 / -10 |
| C3181 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/csharp/csharp.js` | +0 / -10 |
| C3182 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/csp/csp.js` | +0 / -10 |
| C3183 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/css/css.js` | +0 / -12 |
| C3184 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/cypher/cypher.js` | +0 / -10 |
| C3185 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/dart/dart.js` | +0 / -10 |
| C3186 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/dockerfile/dockerfile.js` | +0 / -10 |
| C3187 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/ecl/ecl.js` | +0 / -10 |
| C3188 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/elixir/elixir.js` | +0 / -10 |
| C3189 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/flow9/flow9.js` | +0 / -10 |
| C3190 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/freemarker2/freemarker2.js` | +0 / -12 |
| C3191 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/fsharp/fsharp.js` | +0 / -10 |
| C3192 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/go/go.js` | +0 / -10 |
| C3193 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/graphql/graphql.js` | +0 / -10 |
| C3194 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/handlebars/handlebars.js` | +0 / -10 |
| C3195 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/hcl/hcl.js` | +0 / -10 |
| C3196 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/html/html.js` | +0 / -10 |
| C3197 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/ini/ini.js` | +0 / -10 |
| C3198 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/java/java.js` | +0 / -10 |
| C3199 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/javascript/javascript.js` | +0 / -10 |
| C3200 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/julia/julia.js` | +0 / -10 |
| C3201 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/kotlin/kotlin.js` | +0 / -10 |
| C3202 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/less/less.js` | +0 / -11 |
| C3203 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/lexon/lexon.js` | +0 / -10 |
| C3204 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/liquid/liquid.js` | +0 / -10 |
| C3205 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/lua/lua.js` | +0 / -10 |
| C3206 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/m3/m3.js` | +0 / -10 |
| C3207 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/markdown/markdown.js` | +0 / -10 |
| C3208 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/mdx/mdx.js` | +0 / -10 |
| C3209 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/mips/mips.js` | +0 / -10 |
| C3210 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/msdax/msdax.js` | +0 / -10 |
| C3211 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/mysql/mysql.js` | +0 / -10 |
| C3212 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/objective-c/objective-c.js` | +0 / -10 |
| C3213 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/pascal/pascal.js` | +0 / -10 |
| C3214 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/pascaligo/pascaligo.js` | +0 / -10 |
| C3215 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/perl/perl.js` | +0 / -10 |
| C3216 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/pgsql/pgsql.js` | +0 / -10 |
| C3217 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/php/php.js` | +0 / -10 |
| C3218 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/pla/pla.js` | +0 / -10 |
| C3219 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/postiats/postiats.js` | +0 / -10 |
| C3220 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/powerquery/powerquery.js` | +0 / -10 |
| C3221 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/powershell/powershell.js` | +0 / -10 |
| C3222 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/protobuf/protobuf.js` | +0 / -11 |
| C3223 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/pug/pug.js` | +0 / -10 |
| C3224 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/python/python.js` | +0 / -10 |
| C3225 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/qsharp/qsharp.js` | +0 / -10 |
| C3226 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/r/r.js` | +0 / -10 |
| C3227 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/razor/razor.js` | +0 / -10 |
| C3228 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/redis/redis.js` | +0 / -10 |
| C3229 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/redshift/redshift.js` | +0 / -10 |
| C3230 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/restructuredtext/restructuredtext.js` | +0 / -10 |
| C3231 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/ruby/ruby.js` | +0 / -10 |
| C3232 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/rust/rust.js` | +0 / -10 |
| C3233 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/sb/sb.js` | +0 / -10 |
| C3234 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/scala/scala.js` | +0 / -10 |
| C3235 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/scheme/scheme.js` | +0 / -10 |
| C3236 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/scss/scss.js` | +0 / -12 |
| C3237 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/shell/shell.js` | +0 / -10 |
| C3238 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/solidity/solidity.js` | +0 / -10 |
| C3239 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/sophia/sophia.js` | +0 / -10 |
| C3240 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/sparql/sparql.js` | +0 / -10 |
| C3241 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/sql/sql.js` | +0 / -10 |
| C3242 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/st/st.js` | +0 / -10 |
| C3243 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/swift/swift.js` | +0 / -13 |
| C3244 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/systemverilog/systemverilog.js` | +0 / -10 |
| C3245 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/tcl/tcl.js` | +0 / -10 |
| C3246 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/twig/twig.js` | +0 / -10 |
| C3247 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/typescript/typescript.js` | +0 / -10 |
| C3248 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/vb/vb.js` | +0 / -10 |
| C3249 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/wgsl/wgsl.js` | +0 / -307 |
| C3250 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/xml/xml.js` | +0 / -10 |
| C3251 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/basic-languages/yaml/yaml.js` | +0 / -10 |
| C3252 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.css` | +0 / -6 |
| C3253 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.js` | +0 / -745 |
| C3254 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.de.js` | +0 / -31 |
| C3255 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.es.js` | +0 / -31 |
| C3256 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.fr.js` | +0 / -29 |
| C3257 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.it.js` | +0 / -29 |
| C3258 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.ja.js` | +0 / -31 |
| C3259 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.js` | +0 / -29 |
| C3260 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.ko.js` | +0 / -29 |
| C3261 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.ru.js` | +0 / -31 |
| C3262 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.zh-cn.js` | +0 / -31 |
| C3263 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/editor/editor.main.nls.zh-tw.js` | +0 / -29 |
| C3264 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/css/cssMode.js` | +0 / -13 |
| C3265 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/css/cssWorker.js` | +0 / -81 |
| C3266 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/html/htmlMode.js` | +0 / -13 |
| C3267 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/html/htmlWorker.js` | +0 / -453 |
| C3268 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/json/jsonMode.js` | +0 / -15 |
| C3269 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/json/jsonWorker.js` | +0 / -36 |
| C3270 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/typescript/tsMode.js` | +0 / -20 |
| C3271 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/language/typescript/tsWorker.js` | +0 / -37016 |
| C3272 | `public/assets/vendor/monaco-editor-0.45.0/min/vs/loader.js` | +0 / -11 |
| C3273 | `public/assets/vendor/react-18.2.0/LICENSE` | +0 / -21 |
| C3274 | `public/assets/vendor/react-18.2.0/umd/react.production.min.js` | +0 / -31 |
| C3275 | `public/assets/vendor/react-dom-18.2.0/LICENSE` | +0 / -21 |
| C3276 | `public/assets/vendor/react-dom-18.2.0/umd/react-dom.production.min.js` | +0 / -267 |

#### 31.4.8 release（4 个文件）

旧本地构建/打包/远程发布脚本删除，原生发布由 GitHub 工作流负责。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3277 | `release/scripts/build_master.js` | +0 / -17 |
| C3278 | `release/scripts/build_node.js` | +0 / -20 |
| C3279 | `release/scripts/deploy_remote_master.js` | +0 / -3 |
| C3280 | `release/scripts/package_offline.js` | +0 / -74 |

#### 31.4.9 scripts（345 个文件）

旧实验、验收、远程部署与诊断辅助脚本删除；必要安装管理脚本保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3281 | `scripts/check_vm_state.js` | +0 / -12 |
| C3282 | `scripts/deploy_master_live.js` | +0 / -131 |
| C3283 | `scripts/deploy_nodes_fixed.js` | +0 / -29 |
| C3284 | `scripts/diagnose_rule.js` | +0 / -43 |
| C3285 | `scripts/remote.js` | +0 / -147 |
| C3286 | `scripts/tests/forwarding_review/analyze_p01_hosts.js` | +0 / -24 |
| C3287 | `scripts/tests/forwarding_review/api.js` | +0 / -22 |
| C3288 | `scripts/tests/forwarding_review/apply_m03_after_baseline.js` | +0 / -24 |
| C3289 | `scripts/tests/forwarding_review/audit_l08_multicore.js` | +0 / -58 |
| C3290 | `scripts/tests/forwarding_review/audit_p02_mtu.js` | +0 / -21 |
| C3291 | `scripts/tests/forwarding_review/audit_p02_soak.js` | +0 / -23 |
| C3292 | `scripts/tests/forwarding_review/audit_p02_weak.js` | +0 / -29 |
| C3293 | `scripts/tests/forwarding_review/audit_p03_tcp.js` | +0 / -15 |
| C3294 | `scripts/tests/forwarding_review/audit_p04_soak.js` | +0 / -23 |
| C3295 | `scripts/tests/forwarding_review/audit_p06.js` | +0 / -14 |
| C3296 | `scripts/tests/forwarding_review/audit_review.js` | +0 / -58 |
| C3297 | `scripts/tests/forwarding_review/b02_db_fault.py` | +0 / -13 |
| C3298 | `scripts/tests/forwarding_review/b03_db_lock.py` | +0 / -30 |
| C3299 | `scripts/tests/forwarding_review/billing_fixture.py` | +0 / -41 |
| C3300 | `scripts/tests/forwarding_review/build_l08_diagnostic.js` | +0 / -47 |
| C3301 | `scripts/tests/forwarding_review/build_p03_stage_trace.js` | +0 / -60 |
| C3302 | `scripts/tests/forwarding_review/calibrate_l08_paths.js` | +0 / -21 |
| C3303 | `scripts/tests/forwarding_review/calibrate_p02_netem_tcp.js` | +0 / -54 |
| C3304 | `scripts/tests/forwarding_review/capacity_probe/main_linux.go` | +0 / -474 |
| C3305 | `scripts/tests/forwarding_review/capture_hosts.js` | +0 / -15 |
| C3306 | `scripts/tests/forwarding_review/capture_m03_runtime.js` | +0 / -3 |
| C3307 | `scripts/tests/forwarding_review/capture_p06_memory.js` | +0 / -22 |
| C3308 | `scripts/tests/forwarding_review/check_p02_soak_cpu.js` | +0 / -16 |
| C3309 | `scripts/tests/forwarding_review/collect_l08_traces.js` | +0 / -9 |
| C3310 | `scripts/tests/forwarding_review/compare_m03_tcp.js` | +0 / -4 |
| C3311 | `scripts/tests/forwarding_review/complete_m02_init.js` | +0 / -14 |
| C3312 | `scripts/tests/forwarding_review/configure_l08_perf.js` | +0 / -32 |
| C3313 | `scripts/tests/forwarding_review/configure_m03_tcp.js` | +0 / -32 |
| C3314 | `scripts/tests/forwarding_review/configure_o01_lab.js` | +0 / -38 |
| C3315 | `scripts/tests/forwarding_review/configure_p01.js` | +0 / -32 |
| C3316 | `scripts/tests/forwarding_review/configure_p05.js` | +0 / -32 |
| C3317 | `scripts/tests/forwarding_review/configure_s02_lab.js` | +0 / -12 |
| C3318 | `scripts/tests/forwarding_review/continue_l08.js` | +0 / -15 |
| C3319 | `scripts/tests/forwarding_review/control_drop.py` | +0 / -34 |
| C3320 | `scripts/tests/forwarding_review/control_recovery_client.py` | +0 / -31 |
| C3321 | `scripts/tests/forwarding_review/correct_d01_history.js` | +0 / -35 |
| C3322 | `scripts/tests/forwarding_review/deploy.js` | +0 / -97 |
| C3323 | `scripts/tests/forwarding_review/diagnostic_load.py` | +0 / -61 |
| C3324 | `scripts/tests/forwarding_review/f03_targets.py` | +0 / -33 |
| C3325 | `scripts/tests/forwarding_review/finalize_l08.js` | +0 / -22 |
| C3326 | `scripts/tests/forwarding_review/finalize_release_validation.js` | +0 / -18 |
| C3327 | `scripts/tests/forwarding_review/finish_m02_start_m03.js` | +0 / -14 |
| C3328 | `scripts/tests/forwarding_review/finish_p04_buffer_validation.js` | +0 / -17 |
| C3329 | `scripts/tests/forwarding_review/finish_release_validation.js` | +0 / -45 |
| C3330 | `scripts/tests/forwarding_review/host_snapshot.py` | +0 / -35 |
| C3331 | `scripts/tests/forwarding_review/http_proxy_fixture.py` | +0 / -61 |
| C3332 | `scripts/tests/forwarding_review/infra.js` | +0 / -76 |
| C3333 | `scripts/tests/forwarding_review/inspect_l08_traces.js` | +0 / -3 |
| C3334 | `scripts/tests/forwarding_review/l08_fixture.py` | +0 / -9 |
| C3335 | `scripts/tests/forwarding_review/l08_multicore_client.py` | +0 / -24 |
| C3336 | `scripts/tests/forwarding_review/l08_pair_switch.py` | +0 / -13 |
| C3337 | `scripts/tests/forwarding_review/l08_safety.py` | +0 / -50 |
| C3338 | `scripts/tests/forwarding_review/m01_memory_sampler.py` | +0 / -89 |
| C3339 | `scripts/tests/forwarding_review/m03_keep_awake.ps1` | +0 / -22 |
| C3340 | `scripts/tests/forwarding_review/migrate_p01_nic.js` | +0 / -53 |
| C3341 | `scripts/tests/forwarding_review/nic_health.js` | +0 / -53 |
| C3342 | `scripts/tests/forwarding_review/normalize_p01_results.js` | +0 / -44 |
| C3343 | `scripts/tests/forwarding_review/p01_mixed_load.py` | +0 / -93 |
| C3344 | `scripts/tests/forwarding_review/p01_report_format.js` | +0 / -16 |
| C3345 | `scripts/tests/forwarding_review/p02_fixture_node.py` | +0 / -15 |
| C3346 | `scripts/tests/forwarding_review/p02_mtu.py` | +0 / -241 |
| C3347 | `scripts/tests/forwarding_review/p02_mtu_client.py` | +0 / -64 |
| C3348 | `scripts/tests/forwarding_review/p02_netem.py` | +0 / -147 |
| C3349 | `scripts/tests/forwarding_review/p02_resource_load.py` | +0 / -100 |
| C3350 | `scripts/tests/forwarding_review/p02_soak_client.py` | +0 / -307 |
| C3351 | `scripts/tests/forwarding_review/p02_soak_target.py` | +0 / -97 |
| C3352 | `scripts/tests/forwarding_review/p02_weak_client.py` | +0 / -184 |
| C3353 | `scripts/tests/forwarding_review/p02_weak_targets.py` | +0 / -54 |
| C3354 | `scripts/tests/forwarding_review/p02_windows_sampler.ps1` | +0 / -14 |
| C3355 | `scripts/tests/forwarding_review/p03_cpu_snapshot.py` | +0 / -50 |
| C3356 | `scripts/tests/forwarding_review/p03_network_state.js` | +0 / -12 |
| C3357 | `scripts/tests/forwarding_review/p03_stage_client.py` | +0 / -187 |
| C3358 | `scripts/tests/forwarding_review/p03_stage_session.js` | +0 / -47 |
| C3359 | `scripts/tests/forwarding_review/p03_tcp_snapshot.py` | +0 / -32 |
| C3360 | `scripts/tests/forwarding_review/p04_soak_target.py` | +0 / -108 |
| C3361 | `scripts/tests/forwarding_review/p07_fixture.py` | +0 / -9 |
| C3362 | `scripts/tests/forwarding_review/p07_ledger.py` | +0 / -23 |
| C3363 | `scripts/tests/forwarding_review/p07_memory_sampler.py` | +0 / -33 |
| C3364 | `scripts/tests/forwarding_review/p07_meter_probe.py` | +0 / -14 |
| C3365 | `scripts/tests/forwarding_review/p07_resource_checks.js` | +0 / -30 |
| C3366 | `scripts/tests/forwarding_review/p07_safety.py` | +0 / -50 |
| C3367 | `scripts/tests/forwarding_review/p07_setup.fragment` | +0 / -29 |
| C3368 | `scripts/tests/forwarding_review/p07_target.py` | +0 / -108 |
| C3369 | `scripts/tests/forwarding_review/perf_sampler.py` | +0 / -106 |
| C3370 | `scripts/tests/forwarding_review/pidfd_probe/main_linux.go` | +0 / -85 |
| C3371 | `scripts/tests/forwarding_review/policy_client.py` | +0 / -100 |
| C3372 | `scripts/tests/forwarding_review/prepare_l08_harness.js` | +0 / -31 |
| C3373 | `scripts/tests/forwarding_review/prepare_l08_perf.js` | +0 / -11 |
| C3374 | `scripts/tests/forwarding_review/quota_client.py` | +0 / -53 |
| C3375 | `scripts/tests/forwarding_review/record.js` | +0 / -21 |
| C3376 | `scripts/tests/forwarding_review/recover_m03_sleep.js` | +0 / -6 |
| C3377 | `scripts/tests/forwarding_review/release_l08.js` | +0 / -29 |
| C3378 | `scripts/tests/forwarding_review/release_memory_stage.js` | +0 / -20 |
| C3379 | `scripts/tests/forwarding_review/release_p03_lowat.js` | +0 / -32 |
| C3380 | `scripts/tests/forwarding_review/render_p02_soak.js` | +0 / -66 |
| C3381 | `scripts/tests/forwarding_review/render_p03_lowat_report.js` | +0 / -60 |
| C3382 | `scripts/tests/forwarding_review/render_p03_window_fix.js` | +0 / -62 |
| C3383 | `scripts/tests/forwarding_review/render_p04_soak.js` | +0 / -72 |
| C3384 | `scripts/tests/forwarding_review/report_l08_progress.js` | +0 / -61 |
| C3385 | `scripts/tests/forwarding_review/reset_m03_nodes.js` | +0 / -8 |
| C3386 | `scripts/tests/forwarding_review/reset_p06_nodes.js` | +0 / -8 |
| C3387 | `scripts/tests/forwarding_review/resume_m03_after_sleep.js` | +0 / -6 |
| C3388 | `scripts/tests/forwarding_review/resume_m03_candidate_memory.js` | +0 / -2 |
| C3389 | `scripts/tests/forwarding_review/rule_lifecycle_client.py` | +0 / -100 |
| C3390 | `scripts/tests/forwarding_review/run_go_tests.js` | +0 / -30 |
| C3391 | `scripts/tests/forwarding_review/run_l08_multicore_batch.js` | +0 / -42 |
| C3392 | `scripts/tests/forwarding_review/run_l08_multicore_comparison.js` | +0 / -24 |
| C3393 | `scripts/tests/forwarding_review/run_l08_paired_comparison.js` | +0 / -24 |
| C3394 | `scripts/tests/forwarding_review/run_l08_paired_perf.js` | +0 / -205 |
| C3395 | `scripts/tests/forwarding_review/run_l08_perf.js` | +0 / -205 |
| C3396 | `scripts/tests/forwarding_review/run_m01.js` | +0 / -92 |
| C3397 | `scripts/tests/forwarding_review/run_m01_campaign.js` | +0 / -19 |
| C3398 | `scripts/tests/forwarding_review/run_m03_candidate_campaign.js` | +0 / -9 |
| C3399 | `scripts/tests/forwarding_review/run_m03_memory.js` | +0 / -92 |
| C3400 | `scripts/tests/forwarding_review/run_m03_tcp.js` | +0 / -195 |
| C3401 | `scripts/tests/forwarding_review/run_p01.js` | +0 / -200 |
| C3402 | `scripts/tests/forwarding_review/run_p05.js` | +0 / -206 |
| C3403 | `scripts/tests/forwarding_review/run_p06.js` | +0 / -114 |
| C3404 | `scripts/tests/forwarding_review/run_p07_full.js` | +0 / -1 |
| C3405 | `scripts/tests/forwarding_review/s02_control_probe.go` | +0 / -107 |
| C3406 | `scripts/tests/forwarding_review/s02_hold_client.py` | +0 / -28 |
| C3407 | `scripts/tests/forwarding_review/s02_probe.go` | +0 / -57 |
| C3408 | `scripts/tests/forwarding_review/s02_target_fixture.py` | +0 / -35 |
| C3409 | `scripts/tests/forwarding_review/settle_traffic.js` | +0 / -16 |
| C3410 | `scripts/tests/forwarding_review/status_m03.js` | +0 / -2 |
| C3411 | `scripts/tests/forwarding_review/status_p01.js` | +0 / -13 |
| C3412 | `scripts/tests/forwarding_review/summarize_m01.js` | +0 / -48 |
| C3413 | `scripts/tests/forwarding_review/summarize_m03.js` | +0 / -14 |
| C3414 | `scripts/tests/forwarding_review/summarize_p01.js` | +0 / -97 |
| C3415 | `scripts/tests/forwarding_review/summarize_p01_resources.js` | +0 / -72 |
| C3416 | `scripts/tests/forwarding_review/summarize_p02_mtu.js` | +0 / -92 |
| C3417 | `scripts/tests/forwarding_review/summarize_p02_packet_age.js` | +0 / -65 |
| C3418 | `scripts/tests/forwarding_review/summarize_p02_resources.js` | +0 / -53 |
| C3419 | `scripts/tests/forwarding_review/summarize_p02_soak.js` | +0 / -105 |
| C3420 | `scripts/tests/forwarding_review/summarize_p02_weak.js` | +0 / -102 |
| C3421 | `scripts/tests/forwarding_review/summarize_p03_lowat_trials.js` | +0 / -17 |
| C3422 | `scripts/tests/forwarding_review/summarize_p03_stages.js` | +0 / -24 |
| C3423 | `scripts/tests/forwarding_review/summarize_p03_tcp.js` | +0 / -37 |
| C3424 | `scripts/tests/forwarding_review/summarize_p04_soak.js` | +0 / -113 |
| C3425 | `scripts/tests/forwarding_review/summarize_p05.js` | +0 / -45 |
| C3426 | `scripts/tests/forwarding_review/summarize_p06.js` | +0 / -61 |
| C3427 | `scripts/tests/forwarding_review/summarize_p07_faults.js` | +0 / -2 |
| C3428 | `scripts/tests/forwarding_review/tcp_control_survival_client.py` | +0 / -30 |
| C3429 | `scripts/tests/forwarding_review/tcp_echo_server.py` | +0 / -29 |
| C3430 | `scripts/tests/forwarding_review/tcp_eof_server.py` | +0 / -37 |
| C3431 | `scripts/tests/forwarding_review/udp_echo.py` | +0 / -20 |
| C3432 | `scripts/tests/forwarding_review/udp_payload_client.py` | +0 / -111 |
| C3433 | `scripts/tests/forwarding_review/udp_route_echo.py` | +0 / -8 |
| C3434 | `scripts/tests/forwarding_review/update_m02_m03_docs.js` | +0 / -7 |
| C3435 | `scripts/tests/forwarding_review/validate_d01_docs.js` | +0 / -27 |
| C3436 | `scripts/tests/forwarding_review/validate_l08_faults.js` | +0 / -11 |
| C3437 | `scripts/tests/forwarding_review/validate_m01.js` | +0 / -21 |
| C3438 | `scripts/tests/forwarding_review/validate_m01_report.js` | +0 / -14 |
| C3439 | `scripts/tests/forwarding_review/validate_m03_fairness.js` | +0 / -7 |
| C3440 | `scripts/tests/forwarding_review/validate_m03_final.js` | +0 / -7 |
| C3441 | `scripts/tests/forwarding_review/validate_m03_memory.js` | +0 / -21 |
| C3442 | `scripts/tests/forwarding_review/validate_m03_tcp.js` | +0 / -13 |
| C3443 | `scripts/tests/forwarding_review/validate_p02_soak_report.js` | +0 / -22 |
| C3444 | `scripts/tests/forwarding_review/validate_p03_stage_tools.js` | +0 / -23 |
| C3445 | `scripts/tests/forwarding_review/validate_p04_soak_artifacts.js` | +0 / -25 |
| C3446 | `scripts/tests/forwarding_review/validate_p06_measurements.js` | +0 / -31 |
| C3447 | `scripts/tests/forwarding_review/validate_p07_faults.js` | +0 / -11 |
| C3448 | `scripts/tests/forwarding_review/validate_release_reports.js` | +0 / -30 |
| C3449 | `scripts/tests/forwarding_review/verify_b01.js` | +0 / -47 |
| C3450 | `scripts/tests/forwarding_review/verify_b01_failover.js` | +0 / -42 |
| C3451 | `scripts/tests/forwarding_review/verify_b02.js` | +0 / -61 |
| C3452 | `scripts/tests/forwarding_review/verify_b03.js` | +0 / -77 |
| C3453 | `scripts/tests/forwarding_review/verify_f01.js` | +0 / -89 |
| C3454 | `scripts/tests/forwarding_review/verify_f02.js` | +0 / -79 |
| C3455 | `scripts/tests/forwarding_review/verify_f02_before.js` | +0 / -46 |
| C3456 | `scripts/tests/forwarding_review/verify_l05.js` | +0 / -41 |
| C3457 | `scripts/tests/forwarding_review/verify_l07.js` | +0 / -54 |
| C3458 | `scripts/tests/forwarding_review/verify_l08_faults.js` | +0 / -96 |
| C3459 | `scripts/tests/forwarding_review/verify_m01_pidfd_probe.js` | +0 / -17 |
| C3460 | `scripts/tests/forwarding_review/verify_m02_live.js` | +0 / -13 |
| C3461 | `scripts/tests/forwarding_review/verify_m03_fairness.js` | +0 / -140 |
| C3462 | `scripts/tests/forwarding_review/verify_m03_limits.js` | +0 / -15 |
| C3463 | `scripts/tests/forwarding_review/verify_master_restart.js` | +0 / -35 |
| C3464 | `scripts/tests/forwarding_review/verify_o01.js` | +0 / -170 |
| C3465 | `scripts/tests/forwarding_review/verify_o01_cost.js` | +0 / -70 |
| C3466 | `scripts/tests/forwarding_review/verify_p01_cold.js` | +0 / -67 |
| C3467 | `scripts/tests/forwarding_review/verify_p01_mixed.js` | +0 / -75 |
| C3468 | `scripts/tests/forwarding_review/verify_p01_options.js` | +0 / -59 |
| C3469 | `scripts/tests/forwarding_review/verify_p02_mtu.js` | +0 / -146 |
| C3470 | `scripts/tests/forwarding_review/verify_p02_mtu_pilot.js` | +0 / -31 |
| C3471 | `scripts/tests/forwarding_review/verify_p02_resources.js` | +0 / -89 |
| C3472 | `scripts/tests/forwarding_review/verify_p02_soak.js` | +0 / -120 |
| C3473 | `scripts/tests/forwarding_review/verify_p02_weak.js` | +0 / -140 |
| C3474 | `scripts/tests/forwarding_review/verify_p03_cpu.js` | +0 / -45 |
| C3475 | `scripts/tests/forwarding_review/verify_p04_soak.js` | +0 / -121 |
| C3476 | `scripts/tests/forwarding_review/verify_p07_faults.js` | +0 / -95 |
| C3477 | `scripts/tests/forwarding_review/verify_s01.py` | +0 / -90 |
| C3478 | `scripts/tests/forwarding_review/verify_s02.js` | +0 / -60 |
| C3479 | `scripts/tests/forwarding_review/verify_s02_control.js` | +0 / -19 |
| C3480 | `scripts/tests/forwarding_review/verify_udp_payload.js` | +0 / -84 |
| C3481 | `scripts/tests/full_system_suite/clean_slate_audit_results.json` | +0 / -385 |
| C3482 | `scripts/tests/full_system_suite/clean_slate_production_lifecycle_regression.js` | +0 / -737 |
| C3483 | `scripts/tests/full_system_suite/linkage_dataplane_e2e.py` | +0 / -853 |
| C3484 | `scripts/tests/full_system_suite/linux-fixture.js` | +0 / -50 |
| C3485 | `scripts/tests/full_system_suite/mock-integrations.js` | +0 / -55 |
| C3486 | `scripts/tests/full_system_suite/run-isolated-station.js` | +0 / -33 |
| C3487 | `scripts/tests/full_system_suite/run-linux.sh` | +0 / -14 |
| C3488 | `scripts/tests/full_system_suite/run_all_stations.js` | +0 / -19 |
| C3489 | `scripts/tests/full_system_suite/station10_admin_users_flow.js` | +0 / -405 |
| C3490 | `scripts/tests/full_system_suite/station11_admin_user_groups_flow.js` | +0 / -325 |
| C3491 | `scripts/tests/full_system_suite/station12_admin_orders_flow.js` | +0 / -331 |
| C3492 | `scripts/tests/full_system_suite/station13_admin_plans_flow.js` | +0 / -413 |
| C3493 | `scripts/tests/full_system_suite/station14_admin_redeem_flow.js` | +0 / -399 |
| C3494 | `scripts/tests/full_system_suite/station15_admin_device_group_flow.js` | +0 / -651 |
| C3495 | `scripts/tests/full_system_suite/station16_admin_afflog_flow.js` | +0 / -558 |
| C3496 | `scripts/tests/full_system_suite/station17_user_info_flow.js` | +0 / -558 |
| C3497 | `scripts/tests/full_system_suite/station18_dashboard_flow.js` | +0 / -428 |
| C3498 | `scripts/tests/full_system_suite/station19_outbound_proxy_and_docs_flow.js` | +0 / -141 |
| C3499 | `scripts/tests/full_system_suite/station1_auth_flow.js` | +0 / -243 |
| C3500 | `scripts/tests/full_system_suite/station2_profile_flow.js` | +0 / -209 |
| C3501 | `scripts/tests/full_system_suite/station3_dashboard_flow.js` | +0 / -135 |
| C3502 | `scripts/tests/full_system_suite/station4_shop_orders_flow.js` | +0 / -213 |
| C3503 | `scripts/tests/full_system_suite/station5_device_group_flow.js` | +0 / -228 |
| C3504 | `scripts/tests/full_system_suite/station6_forward_rules_flow.js` | +0 / -223 |
| C3505 | `scripts/tests/full_system_suite/station7_admin_main_flow.js` | +0 / -140 |
| C3506 | `scripts/tests/full_system_suite/station8_admin_settings_flow.js` | +0 / -352 |
| C3507 | `scripts/tests/full_system_suite/station9_admin_push_settings_flow.js` | +0 / -212 |
| C3508 | `scripts/tests/master_node_release_test.py` | +0 / -215 |
| C3509 | `scripts/tests/node_distribution_test.js` | +0 / -40 |
| C3510 | `scripts/tests/refactor/audit_admission_limits.js` | +0 / -45 |
| C3511 | `scripts/tests/refactor/baseline_probe.py` | +0 / -39 |
| C3512 | `scripts/tests/refactor/external_cleanup.py` | +0 / -31 |
| C3513 | `scripts/tests/refactor/external_echo.py` | +0 / -17 |
| C3514 | `scripts/tests/refactor/external_relays_benchmark.js` | +0 / -97 |
| C3515 | `scripts/tests/refactor/external_relays_report.js` | +0 / -26 |
| C3516 | `scripts/tests/refactor/hp00.js` | +0 / -13 |
| C3517 | `scripts/tests/refactor/hp01_finalize.js` | +0 / -46 |
| C3518 | `scripts/tests/refactor/hp01_quality.js` | +0 / -60 |
| C3519 | `scripts/tests/refactor/hp01_validate.js` | +0 / -14 |
| C3520 | `scripts/tests/refactor/hp02_validate.js` | +0 / -17 |
| C3521 | `scripts/tests/refactor/hp03_validate.js` | +0 / -17 |
| C3522 | `scripts/tests/refactor/hp04_validate.js` | +0 / -20 |
| C3523 | `scripts/tests/refactor/hp05_validate.js` | +0 / -22 |
| C3524 | `scripts/tests/refactor/hp06_elf_identity.js` | +0 / -8 |
| C3525 | `scripts/tests/refactor/hp06_elf_identity.test.js` | +0 / -9 |
| C3526 | `scripts/tests/refactor/hp06_finalize.js` | +0 / -32 |
| C3527 | `scripts/tests/refactor/hp06_load.js` | +0 / -91 |
| C3528 | `scripts/tests/refactor/hp06_load_metrics.js` | +0 / -28 |
| C3529 | `scripts/tests/refactor/hp06_load_metrics.test.js` | +0 / -13 |
| C3530 | `scripts/tests/refactor/hp06_peak.js` | +0 / -25 |
| C3531 | `scripts/tests/refactor/hp06_profile_analyze.js` | +0 / -12 |
| C3532 | `scripts/tests/refactor/hp06_profile_build.js` | +0 / -16 |
| C3533 | `scripts/tests/refactor/hp06_profile_hook.js` | +0 / -7 |
| C3534 | `scripts/tests/refactor/hp06_profile_probe.go.txt` | +0 / -59 |
| C3535 | `scripts/tests/refactor/hp06_profile_run.js` | +0 / -32 |
| C3536 | `scripts/tests/refactor/hp06_report.js` | +0 / -42 |
| C3537 | `scripts/tests/refactor/hp_finalize.js` | +0 / -49 |
| C3538 | `scripts/tests/refactor/hp_master_release.js` | +0 / -102 |
| C3539 | `scripts/tests/refactor/native_contracts.js` | +0 / -12 |
| C3540 | `scripts/tests/refactor/pre_refactor_once.js` | +0 / -71 |
| C3541 | `scripts/tests/refactor/pre_refactor_reconcile.js` | +0 / -35 |
| C3542 | `scripts/tests/refactor/pre_refactor_report.js` | +0 / -34 |
| C3543 | `scripts/tests/refactor/release_node.js` | +0 / -49 |
| C3544 | `scripts/tests/refactor/rf00.js` | +0 / -27 |
| C3545 | `scripts/tests/refactor/rf01_release.js` | +0 / -1 |
| C3546 | `scripts/tests/refactor/rf02_release.js` | +0 / -1 |
| C3547 | `scripts/tests/refactor/rf02c_finalize.js` | +0 / -23 |
| C3548 | `scripts/tests/refactor/rf02c_master_release.js` | +0 / -42 |
| C3549 | `scripts/tests/refactor/rf02c_master_validate.js` | +0 / -18 |
| C3550 | `scripts/tests/refactor/rf02c_validate.js` | +0 / -46 |
| C3551 | `scripts/tests/refactor/rf03_finish_validate.js` | +0 / -46 |
| C3552 | `scripts/tests/refactor/rf03_validate.js` | +0 / -23 |
| C3553 | `scripts/tests/refactor/rf03b_validate.js` | +0 / -27 |
| C3554 | `scripts/tests/refactor/rf03c1_validate.js` | +0 / -22 |
| C3555 | `scripts/tests/refactor/rf03c2_validate.js` | +0 / -29 |
| C3556 | `scripts/tests/refactor/rf03c3_validate.js` | +0 / -36 |
| C3557 | `scripts/tests/refactor/rf03c4_validate.js` | +0 / -29 |
| C3558 | `scripts/tests/refactor/rf04_packet_validate.js` | +0 / -52 |
| C3559 | `scripts/tests/refactor/rf04_shards_validate.js` | +0 / -50 |
| C3560 | `scripts/tests/refactor/rf04_stream_validate.js` | +0 / -23 |
| C3561 | `scripts/tests/refactor/rf05_eof_validate.js` | +0 / -47 |
| C3562 | `scripts/tests/refactor/rf05_finalize.js` | +0 / -22 |
| C3563 | `scripts/tests/refactor/rf05_master_release.js` | +0 / -42 |
| C3564 | `scripts/tests/refactor/rf05_native_validate.js` | +0 / -38 |
| C3565 | `scripts/tests/refactor/rf06_compatibility.js` | +0 / -54 |
| C3566 | `scripts/tests/refactor/rf06_finalize.js` | +0 / -25 |
| C3567 | `scripts/tests/refactor/rf06_legacy_master.js` | +0 / -28 |
| C3568 | `scripts/tests/refactor/rf06_master_release.js` | +0 / -47 |
| C3569 | `scripts/tests/refactor/rf06_validate.js` | +0 / -25 |
| C3570 | `scripts/tests/refactor/rf07_build_legacy_reader.js` | +0 / -24 |
| C3571 | `scripts/tests/refactor/rf07_compatibility.js` | +0 / -37 |
| C3572 | `scripts/tests/refactor/rf07_finalize.js` | +0 / -28 |
| C3573 | `scripts/tests/refactor/rf07_ledger_probe.py` | +0 / -18 |
| C3574 | `scripts/tests/refactor/rf07_master_compatibility.js` | +0 / -25 |
| C3575 | `scripts/tests/refactor/rf07_master_release.js` | +0 / -48 |
| C3576 | `scripts/tests/refactor/rf07_migration_gate.py` | +0 / -49 |
| C3577 | `scripts/tests/refactor/rf07_storage_finalize.js` | +0 / -20 |
| C3578 | `scripts/tests/refactor/rf07_storage_validate.js` | +0 / -22 |
| C3579 | `scripts/tests/refactor/rf07_validate.js` | +0 / -32 |
| C3580 | `scripts/tests/refactor/rf08_budget_accept.js` | +0 / -28 |
| C3581 | `scripts/tests/refactor/rf08_budget_validate.js` | +0 / -16 |
| C3582 | `scripts/tests/refactor/rf08_cost.js` | +0 / -43 |
| C3583 | `scripts/tests/refactor/rf08_cost_restore.py` | +0 / -13 |
| C3584 | `scripts/tests/refactor/rf08_final_accept.js` | +0 / -28 |
| C3585 | `scripts/tests/refactor/rf08_final_validate.js` | +0 / -16 |
| C3586 | `scripts/tests/refactor/rf08_finalize.js` | +0 / -20 |
| C3587 | `scripts/tests/refactor/rf08_fixture_probe.js` | +0 / -8 |
| C3588 | `scripts/tests/refactor/rf08_master_release.js` | +0 / -48 |
| C3589 | `scripts/tests/refactor/rf08_micro_cost.js` | +0 / -11 |
| C3590 | `scripts/tests/refactor/rf08_process_probe.py` | +0 / -14 |
| C3591 | `scripts/tests/refactor/rf08_snapshot_accept.js` | +0 / -27 |
| C3592 | `scripts/tests/refactor/rf08_snapshot_validate.js` | +0 / -14 |
| C3593 | `scripts/tests/refactor/rf09_clock_probe.js` | +0 / -4 |
| C3594 | `scripts/tests/refactor/rf09_compare.js` | +0 / -35 |
| C3595 | `scripts/tests/refactor/rf09_finalize.js` | +0 / -22 |
| C3596 | `scripts/tests/refactor/rf09_validate.js` | +0 / -16 |
| C3597 | `scripts/tests/refactor/rf10_compatibility.js` | +0 / -68 |
| C3598 | `scripts/tests/refactor/rf10_peak.js` | +0 / -158 |
| C3599 | `scripts/tests/refactor/rf10_peak_accept.js` | +0 / -15 |
| C3600 | `scripts/tests/refactor/rf10_peak_compact.js` | +0 / -18 |
| C3601 | `scripts/tests/refactor/rf10_peak_extended_report.js` | +0 / -15 |
| C3602 | `scripts/tests/refactor/rf10_peak_metrics.js` | +0 / -32 |
| C3603 | `scripts/tests/refactor/rf10_peak_metrics.test.js` | +0 / -9 |
| C3604 | `scripts/tests/refactor/rf10_peak_report.js` | +0 / -25 |
| C3605 | `scripts/tests/refactor/single_physical_once.js` | +0 / -52 |
| C3606 | `scripts/tests/refactor/single_physical_report.js` | +0 / -57 |
| C3607 | `scripts/tests/refactor/support.js` | +0 / -71 |
| C3608 | `scripts/tests/refactor/support.test.js` | +0 / -14 |
| C3609 | `scripts/tests/refactor/switch_master.py` | +0 / -32 |
| C3610 | `scripts/tests/refactor/switch_master_hp.py` | +0 / -46 |
| C3611 | `scripts/tests/refactor/switch_master_rf05.py` | +0 / -32 |
| C3612 | `scripts/tests/refactor/switch_master_rf06.py` | +0 / -32 |
| C3613 | `scripts/tests/refactor/switch_master_rf07.py` | +0 / -32 |
| C3614 | `scripts/tests/refactor/switch_master_rf08.py` | +0 / -32 |
| C3615 | `scripts/tests/refactor/switch_node.py` | +0 / -23 |
| C3616 | `scripts/tests/refactor/switch_pool_size.py` | +0 / -64 |
| C3617 | `scripts/tests/refactor/tc_followup_validate.js` | +0 / -28 |
| C3618 | `scripts/tests/refactor/tc_profile_reconcile.js` | +0 / -23 |
| C3619 | `scripts/tests/refactor/tc_profile_run.js` | +0 / -32 |
| C3620 | `scripts/tests/refactor/tc_transport_report.js` | +0 / -40 |
| C3621 | `scripts/tests/refactor/tc_validate.js` | +0 / -39 |
| C3622 | `scripts/tests/refactor/tcp_tunnel_report.js` | +0 / -36 |
| C3623 | `scripts/tests/refactor/ub_finalize.js` | +0 / -36 |
| C3624 | `scripts/tests/refactor/ub_validate.js` | +0 / -3 |
| C3625 | `scripts/tests/release_installer_e2e.py` | +0 / -298 |

#### 31.4.10 third_party（27 个文件）

本地协议库测试、说明文档及旧哈希清单删除，生产源码、模块文件和许可证保留。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3626 | `third_party/quic-go/NYANPASS_PATCH.md` | +0 / -37 |
| C3627 | `third_party/quic-go/NYANPASS_UPSTREAM.json` | +0 / -202 |
| C3628 | `third_party/quic-go/README.md` | +0 / -77 |
| C3629 | `third_party/quic-go/datagram_context_test.go` | +0 / -151 |
| C3630 | `third_party/quic-go/internal/ackhandler/native_memory_test.go` | +0 / -58 |
| C3631 | `third_party/quic-go/native_memory_test.go` | +0 / -151 |
| C3632 | `third_party/quic-go/native_network_test.go` | +0 / -85 |
| C3633 | `third_party/quic-go/nativebudget/budget_test.go` | +0 / -61 |
| C3634 | `third_party/quic-go/nativebudget/class_test.go` | +0 / -46 |
| C3635 | `third_party/quic-go/nativebudget/credit_test.go` | +0 / -142 |
| C3636 | `third_party/quic-go/send_conn_linux_test.go` | +0 / -69 |
| C3637 | `third_party/quic-go/tc06_batch_clock_test.go` | +0 / -71 |
| C3638 | `third_party/smux/UPSTREAM.md` | +0 / -79 |
| C3639 | `third_party/smux/alloc_test.go` | +0 / -161 |
| C3640 | `third_party/smux/context_test.go` | +0 / -28 |
| C3641 | `third_party/smux/fin_cleanup_wakeup_test.go` | +0 / -94 |
| C3642 | `third_party/smux/halfclose_buffer_test.go` | +0 / -69 |
| C3643 | `third_party/smux/mux_test.go` | +0 / -143 |
| C3644 | `third_party/smux/native_memory_test.go` | +0 / -113 |
| C3645 | `third_party/smux/prime_test.go` | +0 / -29 |
| C3646 | `third_party/smux/session_test.go` | +0 / -1485 |
| C3647 | `third_party/smux/shaper_test.go` | +0 / -442 |
| C3648 | `third_party/smux/stream_internal_test.go` | +0 / -204 |
| C3649 | `third_party/smux/stream_test.go` | +0 / -435 |
| C3650 | `third_party/smux/tc03_batch_test.go` | +0 / -82 |
| C3651 | `third_party/smux/v2_batch_test.go` | +0 / -102 |
| C3652 | `third_party/smux/write_context_test.go` | +0 / -133 |

#### 31.4.11 根目录（1 个文件）

旧远程工具兼容入口 remote.js 删除。

| 编号 | 删除文件 | 行数变化 |
| --- | --- | --- |
| C3653 | `remote.js` | +0 / -2 |

### 31.5 验证与边界

精简阶段完成 Linux amd64/arm64 主控、节点、维护工具六份二进制构建、前端构建、实际 Release 打包及 SHA-256 校验。随后 Markdown 范围调整，验证从手动部署指南生成两个在线入口、工作流 shell 语法、剩余文档链接及地区数据库摘要。安装/管理脚本语法、前端依赖锁文件和源码保留清单也已检查。上述验证发生的阶段分别见第 29、30 节，本次仅补充文件记录，未重复执行构建、浏览器或部署。

本节记录的是 2026-12-19 当时相对 `98ea303` 的未提交工作区状态。之后这些改动已进入 happyrelay 后续提交。文件清单以该记录时点为准，本计划自身的行数随清单生成变化，因此不固定其增删行数。第 12 节及本节保留当时路径和事实，不能单独作为当前文件仍存在或当前功能仍受支持的依据。当前两仓库逐文件对照见第 32 节。

## 32. HyperRelay 原版与 happyrelay 当前源码对照

核对日期为 2026-12-21。对照对象为 HyperRelay `a936f1817515509f2e24859326cb638fb225eb1a`（`v1.0.9`）和 happyrelay `e52a86ebcfd605e978cf19c945de929b0a2eac0f`（`main`）。两个仓库 Git 历史独立，本节按仓库内已跟踪文件的相对路径和文件内容摘要比对，不把不同历史中的提交差异误作共同提交区间。下列路径均相对于各自仓库根目录。

### 32.1 对照统计与口径

| 项目 | HyperRelay 原版 | happyrelay 当前版 |
| --- | ---: | ---: |
| 已跟踪文件 | 4,829 | 1,054 |
| 两边都存在的相同路径 | 837 | 837 |
| 相同路径但内容有变化 | 168 | 168 |
| 相同路径且内容相同 | 669 | 669 |
| 仅原版存在的路径 | 3,992 | — |
| 仅修改版存在的路径 | — | 217 |

仅一侧存在的文件数包括文档、测试、性能报告、生成资源、依赖内容和发布布局变化。它们不能直接解读为生产源码删除或新增数量。第 32.3 节列出全部 168 个同路径内容变化文件，第 32.4 节列出主要生产源码的新增、删除和迁移。

### 32.2 关键行为变化

| 范围 | HyperRelay 原版行为 | happyrelay 当前行为 | 主要文件 |
| --- | --- | --- | --- |
| 商业页面与接口 | 提供套餐、商城、订单、支付、充值、返佣、兑换码、用户组和管理统计页面及 API | 这些页面、路由、服务和数据模型已退役。遗留 API 由 `router/retired.go` 返回 HTTP 410。登录、密码修改、2FA、节点运维和原始流量统计保留 | `frontend/src/routes.tsx`、`UserPages.tsx`、`AdminPages.tsx`、`internal/master/router/router.go`、`internal/master/router/retired.go`、`internal/master/model/models.go`、`internal/master/service/user_service.go` |
| 用户与节点访问控制 | 节点组访问可引用会员组 ID，用户模型含套餐、余额、到期和流量额度字段 | 主控只支持一个登录账号，初始化拒绝已有多个账号或更换账号名创建第二个账号。节点访问不使用账号 UID 白名单，UID 仅作为当前账号数据关联字段 | `internal/master/model/bootstrap.go`、`internal/master/model/models.go`、`internal/master/service/policy.go`、`internal/master/service/device_visibility.go` |
| 旧库处理 | 商业模型随常规启动迁移，启动流程带默认商业数据 | 不提供旧商业库迁移、旧角色或多账号 ACL 兼容入口。启动只创建当前版本结构并初始化唯一面板账号 | `internal/master/model/db.go`、`internal/master/model/bootstrap.go`、`internal/master/router/router.go` |
| 流量处理 | 设备倍率、套餐额度和计费状态参与用量处理 | 删除商业计费及其额度停用路径，保留收据去重、重试、原始字节统计和节点计量。规则、设备组的技术资源限制仍可直接生效 | `internal/master/service/traffic_apply.go`、`traffic_inbox.go`、`traffic_aggregator.go`、`traffic_admission.go`、`internal/node/agent/traffic_journal.go` |
| 节点路由 | 节点组数据含链式出口和备用出口配置，计划编译包含跳板及备用出口分支 | 删除链式出口与备用出口字段和路由分支。只按规则选定出口编译路由。选定出口不可用时规则失败或暂停，多实例加权选路保留 | `internal/master/model/models.go`、`internal/master/service/plan_compile.go`、`internal/master/service/plan_snapshot.go`、`internal/master/service/outbound_policy.go`、`internal/node/agent/weighted_tunnel.go` |
| 节点管理界面 | 初始化默认创建入口、出口和单端隧道三条节点记录，页面含备用节点、组访问和文件夹操作 | 初始化默认节点改为入口和出口两条记录，默认单端隧道节点移除。单端隧道独立页面和功能保留。管理页类型限于隧道入口和隧道出口，移除备用节点和部分表单字段。规则保留公网连接端口覆盖与回环目标支持 | `internal/master/model/bootstrap.go`、`frontend/src/NodePages.tsx`、`frontend/src/NodeTypes.ts`、`frontend/src/DeviceRouteFields.tsx`、`frontend/src/RuleEditor.tsx`、`frontend/src/ruleConfig.ts`、`internal/master/service/forward_rule_service.go` |
| 数据库 | Go 模块包含 MySQL 驱动，数据库入口接受 MySQL 和 SQLite | 只支持 SQLite，主控配置检查和数据库初始化共用 `pkg/storage` 中的 DSN 解析逻辑。拒绝其他数据库连接串 | `go.mod`、`go.sum`、`internal/master/model/db.go`、`pkg/storage/sqlite.go`、`install.sh` |
| 项目与节点实现 | 模块、服务、环境变量、目录和协议标识使用 HyperRelay 名称，仓库包含 `node-rs` Rust 节点实现 | 命名统一为 happyrelay。当前节点发布由 Go 的 `cmd/node` 构建，Rust 节点源码及 Cargo 清单已移除 | `go.mod`、`cmd/node/main.go`、`internal/node/agent/`、`pkg/protocol/`、`node-rs/` |
| 发布与安装 | 部署材料包含旧平铺布局、Docker 资源和多套安装配置下载资源 | GitHub Release 发布主控和节点压缩包。主控包自带在线安装脚本和两个架构的节点压缩包，解压后目录可直接落在 `/opt`。主控 `/download/` 仅由工作流放入两个节点压缩包和在线安装脚本 | `.github/workflows/release.yml`、`install.sh`、`public/download/happyrelay-install.sh`、`scripts/release/happyrelay.sh`、`scripts/release/start-master.sh`、`scripts/release/start-node.sh` |

当前节点在线安装命令由 `frontend/src/NodeDeployment.ts` 生成，形如 `bash <(curl -fsSL https://主控/download/happyrelay-install.sh) ... -u https://主控`。安装脚本从指定主控下载与架构匹配的节点压缩包，读取 `happyrelay/node/bin/node` 后安装服务。发布和在线安装不读取发布签名公钥、不要求节点 `.sig` 文件、不读取 `SHA256SUMS` 清单，也不运行 ELF 架构检查。旧环境清理代码仍会删除旧签名文件，节点环境迁移也会滤掉旧 `HAPPYRELAY_RELEASE_PUBLIC_KEY` 设置，这些代码不会加载公钥或校验发布文件。主控远程节点更新仍在应用协议中使用发布二进制 SHA-256 识别更新版本，见 `internal/master/service/node_update.go` 和 `internal/node/agent/node_update.go`。这与安装包清单校验属于不同路径。`pkg/tunnel/security_exchange.go` 中的传输身份签名继续用于协议安全，属于另一套机制。

节点控制通道当前支持 HTTP/WS 明文连接，不要求 `--trust-private-network`；HTTPS/WSS 连接由系统 CA 信任链验证，安装器可通过 `--ca-cert` 显式提供 CA bundle。在线安装脚本允许从 HTTP 主控下载节点包，因此公网 HTTP 下安装脚本、节点包和令牌都缺少传输加密。`--trust-private-network` 仍用于控制私网 HTTP/WS 隧道协议。`scripts/release/cert.sh` 保留面向自签 HTTPS 的证书指纹确认命令。这些证书信任行为与已移除的节点签名、公钥、发布校验清单和 ELF 检查分开记录。手动部署现状见 `docs/MANUAL_DEPLOYMENT.md`，即将相应主控或节点压缩包解压到 `/opt`，修改预置配置后启动。

### 32.3 同路径内容变化的完整文件清单

以下是 168 个相同相对路径但内容变化的已跟踪文件，按职责分组。路径清单用于定位源码变化，行为概述见第 32.2 节。

#### 32.3.1 仓库配置、构建和安装入口（14 个文件）

项目身份、依赖、安装发布流程和可执行入口：

`.gitattributes`、`.gitignore`、`README.md`、`config.example.yml`、`go.mod`、`go.sum`、`install.sh`、`.github/workflows/release.yml`、`cmd/master/main.go`、`cmd/node/main.go`、`cmd/node/traffic_migration.go`、`docs/manual/build_site.mjs`、`scripts/release/cert.sh`、`scripts/release/offline.sh`。

#### 32.3.2 前端页面和请求层（19 个文件）

`frontend/src/` 下的 `AdminPages.tsx`、`App.tsx`、`DeviceRouteFields.tsx`、`ListQuery.tsx`、`NodePages.tsx`、`ProbePreferences.tsx`、`RuleEditor.tsx`、`Rules.tsx`、`UserPages.tsx`、`api.ts`、`i18n.tsx`、`i18n_en.ts`、`routes.tsx`、`ruleConfig.ts`、`styles.css`、`theme.tsx`，以及 `frontend/index.html`、`frontend/package.json`、`frontend/package-lock.json`。

前端改动覆盖导航和商业页面移除、节点类型及规则表单收敛、节点在线安装命令、语言文本、请求类型和构建依赖。以上共 19 个不同路径。

#### 32.3.3 主控 API、配置、模型和路由（28 个文件）

API：

`internal/master/api/` 下的 `admin.go`、`audit.go`、`auth.go`、`backup.go`、`client.go`、`device_group.go`、`folder.go`、`forward_rule.go`、`forward_rule_batch.go`、`kv.go`、`probe.go`、`response.go`、`status_websocket.go`、`totp.go`。

配置、地理数据和中间件：

`internal/master/config/config.go`、`internal/master/geoip/country.go`、`internal/master/middleware/auth.go`、`internal/master/middleware/config_body.go`。

模型和路由：

`internal/master/model/` 下的 `bootstrap.go`、`bootstrap_test.go`、`config_device_group.go`、`config_forward.go`、`db.go`、`models.go`、`plan_admission.go`，以及 `internal/master/router/router.go`。

#### 32.3.4 主控服务（38 个文件）

`internal/master/service/` 下的 `allow_targets.go`、`audit_service.go`、`backup_service.go`、`config_service.go`、`control_lifecycle.go`、`device_group_folder_service.go`、`device_group_service.go`、`device_visibility.go`、`diagnostics.go`、`forward_batch_service.go`、`forward_folder_service.go`、`forward_rule_service.go`、`node_manager.go`、`node_terminal.go`、`node_update.go`、`observation.go`、`offline_notification.go`、`outbound_policy.go`、`plan_compile.go`、`plan_negotiation.go`、`plan_snapshot.go`、`policy.go`、`policy_compatibility.go`、`port_allocator.go`、`probe_location.go`、`probe_websocket.go`、`rule_status.go`、`telemetry_service.go`、`totp_service.go`、`traffic_admission.go`、`traffic_aggregator.go`、`traffic_apply.go`、`traffic_inbox.go`、`traffic_producer.go`、`tunnel_security.go`、`user_service.go`。

#### 32.3.5 节点 agent（25 个文件）

`internal/node/agent/` 下的 `agent.go`、`control_messages.go`、`control_session.go`、`control_trust.go`、`destination.go`、`diagnostics.go`、`node_update.go`、`observation.go`、`outbound_policy.go`、`plan_control.go`、`port_manager.go`、`route_validation.go`、`rule_control.go`、`rule_coordinator.go`、`rule_reconcile.go`、`rule_runtime.go`、`stage_observations.go`、`terminal_control.go`、`traffic_checkpoint.go`、`traffic_journal.go`、`traffic_migration.go`、`traffic_owner.go`、`traffic_storage.go`、`user_policy.go`、`weighted_tunnel.go`。

#### 32.3.6 共享协议和转发数据面（39 个文件）

诊断、转发和探针：

`pkg/diagnostics/diagnostics.go`、`pkg/forwarder/` 下的 `counter.go`、`destination.go`、`http_proxy.go`、`listeners.go`、`loadbalancer.go`、`outbound.go`、`packet_engine.go`、`packet_return_batch.go`、`packet_sender.go`、`pending.go`、`policy.go`、`provider_owner.go`、`stream_engine.go`、`tcp.go`、`udp.go`，以及 `pkg/probe/probe.go`。

协议、relay 和隧道：

`pkg/protocol/` 下的 `maintenance.go`、`message.go`、`tunnel_security.go`，`pkg/relay/` 下的 `packet_batch.go`、`packet_batch_linux_mmsg.go`、`packet_reader.go`，以及 `pkg/tunnel/` 下的 `diagnostics.go`、`establishment_error.go`、`framed_batch_relay.go`、`identity.go`、`native_memory.go`、`pool.go`、`pool_channel.go`、`quic.go`、`quic_datagram.go`、`quic_diagnostics.go`、`security_exchange.go`、`security_policy.go`、`shared_manager.go`、`tls.go`、`transport_contract.go`、`ws_server.go`。

#### 32.3.7 公共页面和静态资源（5 个文件）

`public/index.html`、`public/terminal.html`、`public/tz.html`、`public/tz2.html`、`public/assets/tz2-Bq8IiKgL.js`。

按相对路径去重后的同路径内容变化文件总数为 168。分组数量为仓库配置、构建和安装入口 14 个，前端 19 个，主控 API/配置/模型/路由 28 个，主控服务 38 个，节点 agent 25 个，共享协议和数据面 39 个，公共页面和静态资源 5 个。

### 32.4 仅一侧存在的主要生产源码

happyrelay 新增的关键实现：

- `pkg/apppath/paths.go`、`pkg/storage/sqlite.go` 集中目录与 SQLite 路径处理。
- `frontend/src/NodeDeployment.ts`、`frontend/src/NodeTypes.ts` 承载节点在线安装命令和管理页节点类型集合。
- `public/download/happyrelay-install.sh`、`scripts/release/happyrelay.sh`、`happyrelay-master.service`、`happyrelay-node.service`、`node.env`、`start-master.sh`、`start-node.sh` 支持当前安装和服务布局。
- `internal/master/geoip/NOTICE` 保留地区数据库来源及许可信息。`docs/MANUAL_DEPLOYMENT.md` 提供解压到 `/opt` 后修改预置配置的手动部署说明。

HyperRelay 中有、happyrelay 当前树中已删除的生产功能文件包括：

- 商业 API：`internal/master/api/admin_aff.go`、`admin_order.go`、`admin_plan.go`、`admin_redeem.go`、`admin_statistic.go`、`admin_user.go`、`admin_usergroup.go`、`affiliate.go`、`order_helper.go`、`payment.go`、`shop.go`、`subscription.go`。
- 商业服务：`internal/master/service/affiliate_service.go`、`billing.go`、`money.go`、`order_service.go`、`payment_service.go`、`plan_service.go`、`redeem_service.go`、`statistic_service.go`、`subscription_service.go`、`traffic_billing.go`、`usergroup_service.go`。
- 前端商业或辅助入口：`frontend/src/LedgerLists.ts` 和 `ManagementSettings.tsx` 的商业页面已删除，旧文件夹操作组件 `frontend/src/FolderActions.tsx` 已删除。文件夹相关后端服务和兼容数据仍保留。拨测专用 API `internal/master/api/looking_glass.go` 也已删除。
- Rust 节点实现：`node-rs/src/agent_bridge.rs`、`auth.rs`、`endpoint.rs`、`forwarding.rs`、`identity.rs`、`main.rs`、`session_pool.rs`、`udp.rs`、`udp_receive.rs` 及整个 Cargo 清单和基准目录。当前 Go 节点构建使用 `cmd/node`，没有对这些 Rust 文件的构建引用。
- 旧安装和 Docker 发布入口：`public/download/hyperrelay-install.sh`、`hyperrelay_config.json`、`hyperrelay_update.json`、`nyanpass-install.sh`、`nyanpass_config.json`、`nyanpass_update.json`、`scripts/release/hyperrelay.sh`、`scripts/release/docker-entrypoint.sh` 及 `release/docker`、`release/scripts` 下旧打包工具。

原 `third_party/quic-go` 和 `third_party/smux` 的本地依赖实现移至 `deps/quic-go` 和 `deps/smux`。`go.mod` 的本地 replace 路径同步调整。该变更保留运行所需源码和许可文件，清理旧路径下的测试、上游说明和历史补丁记录。前端文档、旧面板静态副本、性能实验、旧手工部署和测试夹具占了绝大多数仅原版存在的文件数量。

### 32.5 与早期安装章节的关系及核对边界

第 17 至 20 节按当时的改造阶段记录了发布分发、证书引导和手动部署方案。它们属于历史过程描述，内有签名文件、发布 SHA-256 清单、ELF 检查、主控部署后下载 Release 节点文件和手工安装步骤等中间版本信息。当前 happyrelay 已按本节描述改为自包含压缩包和简化部署指南。引用当前行为时请以第 32 节、`docs/MANUAL_DEPLOYMENT.md`、当前安装脚本及发布工作流为准。

本次只改动 `docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md`。未更改 HyperRelay 或 happyrelay 业务源码，未执行测试、构建、安装、服务重启或数据库操作。

### 32.6 单账号实现更新

项目按个人自用的单账号模式运行。主控初始化事务会检查账号数量，已有多个账号时拒绝启动。认证路由不提供注册入口。

`install.sh` 与 `internal/master/model/bootstrap.go` 首次创建账号时默认使用 `admin`。安装脚本只在初始化时传递账号和密码，不再写入或加载 `panel.env`。已有账号时直接使用数据库中的用户名，重启和命令行重置密码均保留个人资料中修改过的名称。

`frontend/src/UserPages.tsx` 的个人资料页支持修改用户名和密码。此前改名会保留所有会话，改密码会保留当前会话。现在 `internal/master/api/auth.go` 与 `internal/master/service/user_service.go` 在验证当前密码后，将账号修改和注销全部面板会话放在同一事务中。`internal/master/model/bootstrap.go` 通过命令行重置密码时也会注销全部面板会话。账号 UID、节点和规则归属保持不变。

`frontend/src/App.tsx` 在修改成功后清除本地会话并显示登录页。自动生成的新密码仅在当前页面弹窗中显示一次。

节点配置不再包含 `access_mode` 或 `allowed_user_ids`，也不执行跨账号节点 ACL。规则和节点记录中的 UID 继续用于当前面板账号的数据关联、节点协议与流量统计。设备文件夹属于单账号面板的组织数据，不额外划分账号归属。

转发规则、批量操作和规则文件夹的控制台服务不再接收目标账号 UID 参数，统一从当前登录会话确定唯一账号。UID 仅用于内部数据关联，不提供跨账号切换入口。

没有为旧商业数据库、多个旧账号或旧 ACL 字段添加迁移和兼容代码。启动保留 GORM 对当前版本表结构的创建流程。历史章节里的 UID ACL、管理员角色迁移与维护工具是改造过程记录，不代表当前实现。

### 32.7 离线维护工具移除

- 已删除 `cmd/maintenance/main.go`、`internal/master/migration/commercial.go`、`internal/master/model/technical_acl.go` 和 `internal/master/router/retired.go`。发布工作流只编译主控和节点两个 Go 程序。
- `internal/master/service/user_service.go` 只读取当前计量流程写入的 `user_raw_traffic`，移除旧计费统计和离线迁移标记的兼容分支。此改动不修改数据库记录。
- `pkg/storage/sqlite.go` 继续供主控初始化、磁盘检查和备份使用。主控的账号模型、密码校验和会话管理仍在使用。
- `pkg/protocol/maintenance.go` 定义网页终端与节点更新消息，主控和节点仍共用该文件。

### 32.8 面板 JSON 备份恢复

- `frontend/src/App.tsx` 和 `frontend/src/routes.tsx` 在右上角头像左侧增加齿轮菜单和 `#/backup` 页面。`BackupPage.tsx` 和 `api.ts` 负责下载带时间的 JSON 文件、在浏览器内预览并在确认后上传原文件，避免大整数流量值在浏览器中重新编码时丢失精度。
- `internal/master/router/router.go` 和 `internal/master/api/backup.go` 在原有 SQLite 热备份之外增加登录后使用的 JSON 下载和恢复接口。`middleware/config_body.go` 仅对恢复请求采用 64 MiB 上限。`api/audit.go` 跳过备份正文，避免把节点令牌写入审计日志。
- `internal/master/service/panel_backup.go` 和 `traffic_aggregator.go` 在导出前计入已接收的流量，并在恢复时校验数据、事务覆盖节点和规则等关联记录、保留当前账号与登录状态。`plan_schedule.go` 在重新下发规则前清理身份已变化的连接。
- `internal/master/model/bootstrap.go` 仅在创建账号时初始化两个默认节点，恢复空节点列表后重启仍保留空列表。`internal/master/router/backup_test.go` 和 `internal/master/service/panel_backup_test.go` 覆盖恢复回滚、新主控导入和计量进度恢复。
