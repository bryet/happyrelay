# HappyRelay API 接口说明

本文档按当前主控源码中的路由注册整理。除监控指标接口外，HTTP API 前缀为 `/api/v1`。网页中的哈希路由（例如 `#/nodemg`）属于前端页面地址，不是 API 地址。

## 通用约定

### 登录与权限

需要登录的接口可在请求头中传入会话令牌：

```http
Authorization: Bearer <session-token>
```

也兼容 `Token: <session-token>`。管理员接口需要当前账号具有管理员权限。公开接口不需要登录。

| 标记 | 含义 |
| --- | --- |
| 公开 | 无需登录，个别接口仍有自身密钥校验 |
| 登录 | 需要有效用户会话 |
| 管理员 | 需要有效会话及管理员权限 |
| 节点通道 | 节点程序使用的 WebSocket 或调试配置接口 |

### 响应

多数 JSON 接口成功时返回 `code: 0`、`msg`，可选 `data`。分页列表还可能包含 `count`。业务错误常以 HTTP 200 搭配非零 `code` 返回，部分错误会使用对应 HTTP 状态码。调用方应同时检查 HTTP 状态和 JSON 的 `code`。

### WebSocket 认证

浏览器状态 WebSocket 使用两个子协议，例如 `happyrelay-status, session.<session-token>`。终端 WebSocket 使用 `happyrelay-terminal, session.<session-token>`。会话令牌不会作为服务端选中的子协议返回。

## 认证与公开接口

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/guest/kv/:key` | 公开 | 获取允许公开读取的站点配置，目前用于 `site_info`。 |
| GET | `/guest/telegram/webhook` | 公开 | 检查 Telegram Webhook 是否可用。 |
| POST | `/guest/telegram/webhook` | Webhook 密钥 | 接收 Telegram Bot 更新，用于处理绑定等交互。需要 Telegram 的 `X-Telegram-Bot-Api-Secret-Token` 请求头。 |
| POST | `/auth/login` | 公开 | 用户名和密码登录。启用两步验证时还需提交 `totp_code`。成功返回会话令牌。 |
| POST | `/auth/register` | 公开 | 注册账号。请求包含 `username`、`password`，以及站点启用验证码时需要的 `captcha_key`。 |
| POST | `/auth/logout` | 登录令牌 | 注销当前会话。令牌从 `Authorization` 或 `Token` 请求头读取。 |
| POST | `/auth/password/reset-request` | 公开 | 请求向账号已绑定的 Telegram 发送密码重置验证码。 |
| POST | `/auth/password/reset-confirm` | 公开 | 使用用户名、Telegram 验证码和新密码完成重置。 |
| GET、POST | `/auth/captcha/get` | 公开 | 生成行为点选验证码，返回验证码图片及 `captcha_key`。 |
| POST | `/auth/captcha/check` | 公开 | 校验验证码点选结果。 |

## 系统信息与节点状态

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/system/info` | 公开 | 获取前端展示所需的主控系统信息。 |
| GET | `/system/info/queue` | 管理员 | 查看系统队列信息。 |
| GET | `/system/node/status` | 登录 | 获取当前用户可见的节点在线状态列表。 |
| GET（WebSocket） | `/system/node/status_ws` | 登录，WebSocket 子协议 | 建立节点状态实时推送连接。 |
| GET（WebSocket） | `/system/node/status_ws_pull` | 登录，WebSocket 子协议 | 建立按需拉取的状态连接。客户端发送文本 `pull` 后接收状态快照。 |
| POST | `/system/node/terminal` | 管理员 | 根据请求体中的节点 `handle` 创建终端会话。 |
| POST | `/system/node/terminal/:handle` | 管理员 | 为指定节点创建终端会话，返回会话 ID。 |
| GET（WebSocket） | `/system/node/terminal_ws/:sessionId` | 管理员，终端 WebSocket 子协议 | 连接指定终端会话并转发交互数据。 |
| PUT | `/system/node/weight/:gid/:handle` | 管理员 | 设置设备组内指定节点的权重，请求体字段为 `value`。 |
| POST | `/system/node/kick/:handle` | 管理员 | 断开或清理指定节点。 |
| POST | `/system/node/kick/offline` | 管理员 | 清理所有离线节点。 |
| POST | `/system/node/update` | 管理员 | 向请求体 `target` 列出的节点下发更新任务。 |
| GET | `/system/node/update/:id` | 管理员 | 查询节点更新任务状态。 |

## 节点连接与调试配置

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET（WebSocket） | `/client/ws` | 节点通道 | 节点与主控建立控制连接。由节点协议完成节点身份认证及消息交互，不使用普通用户会话。供节点程序调用。 |
| GET | `/client/config_v2?token=...` | 节点令牌 | 获取指定设备组/节点令牌对应的调试配置。也接受查询参数 `t`。 |
| GET | `/client/config?token=...` | 节点令牌 | `/client/config_v2` 的兼容别名。 |

## 用户账号与设置

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/user/info` | 登录 | 获取当前账号信息。 |
| POST | `/user/reset_password` | 登录 | 修改当前账号密码。请求包含当前密码（`old_password` 或 `current_password`）和 `new_password`。 |
| GET | `/user/statistic` | 登录 | 获取当前账号统计数据。 |
| GET | `/user/kv/:key` | 登录 | 获取用户可读配置，例如站点公告和 Telegram Bot 展示信息。 |
| GET | `/user/notification/settings` | 登录 | 获取通知设置。 |
| PUT | `/user/notification/settings` | 登录 | 更新通知设置。 |
| POST | `/user/telegram/bind` | 登录 | 生成 Telegram 绑定指令；查询参数 `unbind=1` 用于发起解绑。 |
| POST | `/user/2fa/setup` | 登录 | 创建两步验证配置并返回设置所需信息。 |
| POST | `/user/2fa/enable` | 登录 | 使用动态验证码启用两步验证，并返回恢复码。 |
| POST | `/user/2fa/disable` | 登录 | 使用密码及动态验证码或恢复码关闭两步验证。 |

## 转发规则

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/user/forward` | 登录 | 查询当前用户的转发规则，支持列表筛选和分页参数。 |
| PUT、POST | `/user/forward` | 登录 | 创建一条转发规则。两个方法当前都注册为创建操作。 |
| POST | `/user/forward/:id` | 登录 | 更新指定转发规则。 |
| DELETE | `/user/forward` | 登录 | 按请求参数或请求体删除规则。 |
| DELETE | `/user/forward/:id` | 登录 | 删除指定转发规则。 |
| POST | `/user/forward/batch_create` | 登录 | 批量创建或导入转发规则。 |
| POST | `/user/forward/batch_change` | 登录 | 批量修改转发规则。 |
| POST | `/user/forward/reset_traffic` | 登录 | 重置转发规则流量统计。 |
| POST | `/user/forward/search_rules` | 登录 | 按条件搜索转发规则。 |
| GET、POST | `/user/forward/:id/diagnose` | 登录 | 查询或执行指定规则的连通性诊断。 |
| GET | `/user/forward/folder` | 登录 | 获取转发规则文件夹。 |
| PUT | `/user/forward/folder` | 登录 | 创建或保存转发规则文件夹。 |
| DELETE | `/user/forward/folder` | 登录 | 删除转发规则文件夹。 |
| POST | `/user/forward/folder/bind` | 登录 | 将转发规则绑定到文件夹或调整归属。 |

## 用户设备组与单端隧道

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/user/devicegroup` | 登录 | 获取当前用户的设备组和隧道节点信息。 |
| PUT | `/user/devicegroup` | 登录 | 创建设备组或单端隧道。 |
| POST | `/user/devicegroup/:id` | 登录 | 更新指定设备组。 |
| DELETE | `/user/devicegroup` | 登录 | 删除设备组。 |
| POST | `/user/devicegroup/:id/reset_token` | 登录 | 重置指定设备组的节点连接令牌。 |
| POST | `/user/devicegroup/reset_traffic` | 登录 | 重置设备组流量统计。 |
| POST | `/user/devicegroup/reorder` | 登录 | 调整设备组显示顺序。 |

## 管理员接口

### 审计与备份

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/admin/audit_logs` | 查询管理员审计日志。 |
| GET | `/admin/backup/list` | 查看数据库备份配置和已有备份。 |
| POST | `/admin/backup/now` | 立即创建一次数据库热备份。 |

以上接口均需管理员权限。

### 管理设备组

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/admin/devicegroup` | 查询设备组列表。 |
| GET | `/admin/devicegroup/:id/rule_status` | 查询指定设备组节点的转发规则下发和遥测状态。 |
| PUT | `/admin/devicegroup` | 创建设备组。 |
| POST | `/admin/devicegroup/:id` | 更新指定设备组。 |
| DELETE | `/admin/devicegroup` | 删除设备组。 |
| POST | `/admin/devicegroup/:id/reset_token` | 重置设备组节点令牌。 |
| POST | `/admin/devicegroup/reset_traffic` | 重置设备组流量统计。 |
| POST | `/admin/devicegroup/reorder` | 调整设备组显示顺序。 |
| GET | `/admin/devicegroup/folder` | 查询设备组文件夹。 |
| PUT | `/admin/devicegroup/folder` | 创建或保存设备组文件夹。 |
| DELETE | `/admin/devicegroup/folder` | 删除设备组文件夹。 |
| POST | `/admin/devicegroup/folder/bind` | 将设备组绑定到文件夹或调整归属。 |

以上接口均需管理员权限。

## Prometheus 指标

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/metrics` | 指标令牌 | 输出 Prometheus 格式的主控指标。需在配置中启用 metrics 并设置令牌。可通过 `Authorization: Bearer <token>` 或查询参数 `token` 传入。 |

## 已停用路径

以下路径由主控统一返回 HTTP 410（Gone），不再提供业务功能：

- `/api/v1/payment` 及其子路径
- `/api/v1/user/shop` 及其子路径
- `/api/v1/user/aff` 及其子路径
- `/api/v1/admin/shop` 及其子路径
- `/api/v1/admin/aff` 及其子路径
- `/api/v1/admin/user` 及其子路径
- `/api/v1/admin/usergroup` 及其子路径
- `/api/v1/admin/kv` 及其子路径
- `/api/v1/user/renew`
- `/api/v1/user/update_column`
- `/api/v1/user/devicegroup/looking_glass`
- `/api/v1/admin/statistic`
- `/api/v1/admin/forward/batch_update`
- `DELETE /api/v1/admin/forward`

## 与前端页面路由的区别

节点管理页面使用前端地址 `#/nodemg`。页面数据仍通过上文列出的 `/api/v1/admin/devicegroup` 等接口读写，前端页面路由本身不是后端 API。
