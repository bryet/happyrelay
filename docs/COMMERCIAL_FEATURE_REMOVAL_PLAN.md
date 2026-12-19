# happyrelay 去商业化执行计划

> 编写日期：2026-12-18\
> 调研基线：`9aee390`（执行时重新记录实际 Git SHA）\
> 参考截图：`/root/cs/QQ_2026-12-18_12-04-11.png`\
> 截图 SHA-256：`00f3374dd10b7e428a3ff06e228299958419e7ae0a0884959560a2813fd9af81`\
> 当前状态：**去商业化阶段源码修改已汇总提交为 `8bf9069bf04b2433852a85fdeb76e63c7a213ffc`，共 501 个文件。用户授权的本机数据清除、18888 端口公网 HTTPS 重装、主控单独更新和最新前端部署已完成。逐文件变化见第 12 节；本次 happyrelay 更名见第 14 节。最终范围及构建/验收边界以本文件为准。浏览器实际检查由用户负责，MySQL 支持已按后续要求删除；SQLite 完整恢复和其他环境验收仍未完成。**

## 1. 目标与执行边界

将项目从带有套餐销售、充值、返佣和会员权益的运营面板，精简为自托管的网络转发、隧道与节点运维系统。

执行范围必须同时满足：

1. **截图红框内的 13 个页面全部移除**，不能只移除名称明显与收费有关的页面。
2. 商业能力从导航、页面、API、业务服务、后台任务、配置、模型、默认数据、测试和发布资源中完整退役，而不是通过隐藏菜单或关闭开关保留整套业务。
3. 未标红的核心功能继续工作；计费移除不等于流量计量、身份鉴权、访问隔离和资源防护移除。
4. 常规安装/升级不自动清库、不批量删除现有账号、规则或节点；用户后续明确要求的本机完全清空重装已执行，例外范围见第 11 节。退款和外部支付平台操作不在此次执行范围。

### 1.1 本计划采用的明确假设

- **页面范围以红框为准**：网络拨测、管理概览、用户管理、用户组、系统设置、推送设置，即使包含非商业功能，也删除整个原页面及其专属入口。
- **保留最小多用户身份体系**：保留登录、基础注册能力、管理员/普通用户角色、封禁状态、会话和资源所有权；个人资料页面按后续要求仅保留修改密码，通过右上角头像菜单进入。
- **非商业运维能力不随设置页面一起误删**：2FA、审计、数据库备份、Prometheus、Telegram 绑定/找回密码及可选节点故障告警保留。配置改由受控部署配置管理，不另建一套替代“系统设置/推送设置”页面。
- **移除付费权益来源，保留技术防护**：套餐期限、流量扣额度及等级门槛删除；规则数、限速、IP/连接数限制只允许作为直接技术策略存在，不依赖套餐、价格、余额或用户组等级。
- 截图未展示但代码存在的紧凑探针、节点终端和审计日志属于辅助运维功能，保留；不恢复任何红框页面的隐藏子页面。

上述保留项指底层能力，不代表仍保留相应页面入口。2FA、Telegram 与通知配置已从个人资料页面移除，登录鉴权及非商业后端能力继续保留。最终界面还包括统一使用手册和侧栏、三种转发节点类型、节点表单/列表精简、探针视角切换移除、规则文件夹控件移除。具体后续要求与实际执行见第 11 节。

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
| 统一侧栏，管理员可见 | 节点管理 `/admin/device_group` | 隧道入口、隧道出口、单端隧道三种类型与分类按钮；部署、令牌、技术路由参数、下发状态；移除链式/仅监控类型及文件夹控件 |
| 统一侧栏 | 使用手册 | 合并用户/管理员手册，保留中英文与主题切换，移除右上角双手册按钮及分区过滤 |
| 头像菜单，辅助页 | 个人资料 `/userinfo` | 仅保留修改密码；头像菜单提供个人资料和退出登录 |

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
| `cmd/master/main.go` | 启动 `StartAutoRenewal`，同时启动备份、Telegram 和计量任务 | 只删除自动续费；其他任务按非商业用途拆分保留 |
| `service/user_service.go` | `GetUserInfo` 查询套餐/用户组并补邀请码；注册、更新、统计与商业字段共用一个服务 | 拆出最小身份服务/DTO；删除商业查询与写入，保留鉴权和改密 |
| `service/subscription_service.go` | `RenewalDue` 被调度和隧道授权调用，不只是自动续费使用 | 先替换运行判断，再删除订阅服务，避免编译失败或错误放行 |
| `service/plan_compile.go`、`plan_snapshot.go` | 用户到期/耗尽暂停、用户组访问校验 | 去掉商业状态，保留封禁、缺失用户拒绝、技术 ACL 和路由校验 |
| `service/tunnel_security.go` | `activeRule` 使用 `RenewalDue`，`TunnelGrant.ExpiresAt` 来源于用户套餐期限 | 去掉套餐期限来源，保留安全租约和授权撤销机制 |
| `service/traffic_inbox.go`、`traffic_apply.go`、`traffic_billing.go` | 原始字节与倍率计费在收据、聚合事务中混合 | 收据/原始计量保留；去掉倍率、余数与用户扣额度 |
| `service/traffic_aggregator.go` | 原始聚合后执行 `enforceQuotas` | 删除商业配额停用，保留 Flush、事务、去重和错误重试 |
| `service/forward_rule_service.go`、`forward_batch_service.go` | `quota_blocked`、套餐规则上限提示、到期用户查询 | 删除商业状态和提示，规则资源限制改为直接技术策略 |
| `service/policy.go`、`device_visibility.go` | `GroupID` / `EnableForGID` 影响设备可见性和转发授权 | 先迁移到技术 ACL；不能直接删校验使资源全开放 |
| `service/backup_service.go` | `/metrics` 调用商业 `DefaultStatisticService`，查询订单、输出收入 | 保留原始流量/节点指标，删除订单和收入依赖后再退役大盘统计 |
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

- `/auth/login`、`logout`、不含邀请码的 `register`、验证码和 Telegram 找回密码接口。
- `/user/info`、自助改密、2FA、非商业通知、Telegram 绑定等底层接口改用不含商业属性的 DTO；个人资料页面只调用自助改密功能。
- `/user/statistic`：仅原始转发统计、规则数量及直接技术策略，不返回计费额度和套餐期限。
- `/user/forward/*`、`/user/devicegroup/*`、`/admin/devicegroup/*`、探针、节点终端/更新与规则状态接口保留；文件夹后端接口/模型为兼容现有数据继续保留，当前规则及节点页面不再提供文件夹操作。
- `/guest/kv/site_info`、`/user/kv/site_notice`、`/user/kv/telegram_bot`：只返回由部署配置生成的必要公开数据，拒绝商业 key，不暴露秘密。
- `/system/info`：删除 `license_expire` 和 `enable_functions` 中的 `shop`，保留版本与技术能力元数据。
- `/metrics`、`/admin/backup/*`、`/admin/audit_logs`：保留原鉴权；不再访问商业表，不另建设置页。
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
| User 的 ID、凭据、Admin/Banned、2FA、TelegramID、AllowDevice、技术限制 | 保留最小身份与技术策略；原技术限制数值迁为直接策略，不再由套餐更新 |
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

- 在现有 `config.yml` 体系中增加非商业配置组：站点/公告、注册与验证码、单端隧道开放策略、技术资源策略、Telegram、节点离线告警、自动备份和 metrics。
- 迁移工具将旧 KV 中的非商业配置导出到受限本地文件；管理员审阅后启用。文件为唯一权威来源，不允许旧 KV 静默覆盖新配置；记录需要重启生效的项。
- Bot Token、Webhook Secret、metrics Token 等使用受限配置文件或明确的环境变量覆盖，权限 `0600`，不写入仓库、迁移报告或公开 DTO。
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
- [x] 抽出非商业原始统计查询，解除 metrics 对订单/收入/原管理大盘服务的依赖。
- [x] 将 Telegram 的商业事件与绑定、改密、节点告警分离。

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
| T14 | 配置和非商业运维 | 无原系统/推送页和 admin KV 旁路；部署配置、秘密脱敏、Telegram/备份/metrics/审计实际可用 |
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
| NC01 依赖与配置拆分 | 代码完成，初期相关后端测试通过 | 身份 DTO、UID ACL、部署配置、本地维护、原始 metrics 和非商业通知已落地 |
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
| 个人资料只保留改密 | 删除资料、技术策略、2FA、Telegram、通知区块及页面相关请求，保留后端身份能力 | `frontend/src/UserPages.tsx`、`i18n_en.ts` |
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
| F089 | `internal/master/service/notify_service.go` | 修改 | +9 / -11 | 移除收入、支付和余额通知事件，保留身份及节点状态相关的非商业事件。 |
| F090 | `internal/master/service/notify_service_test.go` | 修改 | +7 / -3 | 隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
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
| F114 | `internal/master/service/telegram_delivery.go` | 修改 | +1 / -2 | 删除商业支付等消息内容/配置读取，非商业身份和节点消息改用部署配置。 |
| F115 | `internal/master/service/telegram_delivery_test.go` | 修改 | +4 / -7 | 补充节点 AccessMode/UID ACL 夹具，维持原技术回归断言。 |
| F116 | `internal/master/service/telemetry_service.go` | 修改 | +3 / -97 | 移除 license/商城/独立拨测元数据和执行能力，保留版本及技术能力。 |
| F117 | `internal/master/service/telemetry_service_test.go` | 修改 | +7 / -52 | 移除商业字段/模型或用户组夹具；改用共享/受限 UID ACL 夹具；隔离并恢复部署配置全局状态，保留该领域的技术回归内容。 |
| F118 | `internal/master/service/totp_service.go` | 修改 | +6 / -22 | 删除管理员强制重置他人 TOTP 的服务方法，保留自助 TOTP、恢复码、会话安全及 Telegram 找回密码。 |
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
| F157 | `frontend/src/UserPages.tsx` | 修改 | +21 / -390 | 删除概览/注册的商业内容；个人资料只保留改密，移除账号信息、2FA、Telegram、通知及相关请求。 |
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
