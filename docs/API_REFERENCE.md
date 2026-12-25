# HappyRelay API 接口说明

本文档按当前主控源码中的路由注册整理，列出内置控制台、节点程序及现有集成功能使用的接口。项目不提供独立的第三方开发者 API。HTTP 接口前缀为 `/api/v1`。网页中的哈希路由（例如 `#/nodemg`）属于前端页面地址，不是 API 地址。

## 通用约定

### 登录与权限

需要登录的接口可在请求头中传入会话令牌：

```http
Authorization: Bearer <session-token>
```

也接受 `Token: <session-token>`。公开接口不需要登录。面板仅支持一个登录账号，不提供注册或多账号功能，也不设置管理员与普通用户角色。

| 标记 | 含义 |
| --- | --- |
| 公开 | 无需登录，个别接口仍有自身密钥校验 |
| 登录 | 需要唯一面板账号的有效会话 |
| 节点通道 | 节点程序使用的 WebSocket 或调试配置接口 |

面板的登录会话自登录起有效 12 小时。控制台在浏览器的 `localStorage` 中保存会话令牌。在同一浏览器中用相同协议、主机和端口重新打开面板时，控制台会向主控确认会话是否有效。关闭页面不会注销，重新打开也不会延长有效期。主动退出后，同一浏览器中该面板的其他标签页也会退出。

修改用户名或密码成功后，主控会注销该账号的所有会话，包括发起修改的会话。旧令牌再访问需登录的接口时返回业务码 `401`。使用命令行重置密码也会注销全部会话。

### 响应

多数 JSON 接口成功时返回 `code: 0`、`msg`，可选 `data`。分页列表还可能包含 `count`。业务错误常以 HTTP 200 搭配非零 `code` 返回，部分错误会使用对应 HTTP 状态码。调用方应同时检查 HTTP 状态和 JSON 的 `code`。

### WebSocket 认证

浏览器状态 WebSocket 使用两个子协议，例如 `happyrelay-status, session.<session-token>`。终端 WebSocket 使用 `happyrelay-terminal, session.<session-token>`。会话令牌不会作为服务端选中的子协议返回。

## 认证与公开接口

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/guest/kv/:key` | 公开 | 获取允许公开读取的站点配置，目前用于 `site_info`。 |
| POST | `/auth/login` | 公开 | 用户名和密码登录。启用两步验证时还需提交 `totp_code`。成功返回会话令牌。 |
| POST | `/auth/logout` | 登录令牌 | 注销当前会话。令牌从 `Authorization` 或 `Token` 请求头读取。 |

## 系统信息与节点状态

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/system/info` | 公开 | 获取前端展示所需的主控系统信息。 |
| GET | `/system/info/queue` | 登录 | 查看系统队列信息。 |
| GET | `/system/node/status` | 登录 | 获取探针中保留的实例及其在线状态。没有记录时返回空数组。 |
| GET（WebSocket） | `/system/node/status_ws` | 登录，WebSocket 子协议 | 建立节点状态实时推送连接。 |
| GET（WebSocket） | `/system/node/status_ws_pull` | 登录，WebSocket 子协议 | 建立按需拉取的状态连接。客户端发送文本 `pull` 后接收状态快照。 |
| POST | `/system/node/terminal` | 登录 | 根据请求体中的节点 `handle` 创建终端会话。 |
| POST | `/system/node/terminal/:handle` | 登录 | 为指定节点创建终端会话，返回会话 ID。 |
| GET（WebSocket） | `/system/node/terminal_ws/:sessionId` | 登录，终端 WebSocket 子协议 | 连接指定终端会话并转发交互数据。 |
| PUT | `/system/node/weight/:gid/:handle` | 登录 | 设置设备组内指定节点的权重，请求体字段为 `value`。 |
| POST | `/system/node/kick/:handle` | 登录 | 断开指定在线实例的控制连接，保留离线记录。实例已离线或不存在时返回 HTTP 409。 |
| POST | `/system/node/kick/offline/:handle` | 登录 | 清理指定实例的离线探针记录。已恢复在线、已清理或已过期时跳过。 |
| POST | `/system/node/kick/offline` | 登录 | 清理探针中所有可见分组的离线实例，范围不受页面筛选影响。 |
| POST | `/system/node/update` | 登录 | 向请求体 `target` 列出的节点下发更新任务。 |
| GET | `/system/node/update/:id` | 登录 | 查询节点更新任务状态。 |

探针只显示实际连接过且仍有记录的实例。HTTP 和 WebSocket 状态列表中的 `servers[].handle` 标识具体实例，同组其他实例上下线时该标识保持不变。未部署的节点仍可在节点管理中查看。

清理时，主控按探针当前使用的离线阈值再次判断状态。两种清理操作都通过 `data.count` 返回实际清理的实例数，重复清理可返回 `0`。节点配置读取失败时返回 HTTP 503，保留原记录。

手动清理只影响本次离线记录。节点配置、接入令牌、转发规则、流量统计和控制连接均保留。节点重连或恢复心跳后自动显示。永久删除节点请在节点管理（`#/nodemg`）中操作。

## 节点连接与调试配置

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET（WebSocket） | `/client/ws` | 节点通道 | 节点与主控建立控制连接。由节点协议完成节点身份认证及消息交互，不使用普通用户会话。供节点程序调用。 |
| GET | `/client/config_v2?token=...` | 节点令牌 | 获取指定设备组/节点令牌对应的调试配置。也接受查询参数 `t`。 |

## 用户账号与设置

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/user/info` | 登录 | 获取当前账号信息。 |
| POST | `/user/change_username` | 登录 | 提交 `new_username` 和 `current_password` 修改当前账号的用户名。去除两端空白后用户名须为 1 到 255 个 UTF-8 字节，不能包含控制字符。成功返回 `data.username`，需使用新用户名和原密码重新登录。 |
| POST | `/user/reset_password` | 登录 | 提交当前密码（`old_password` 或 `current_password`）和 `new_password`。新密码留空时，主控自动生成并通过 `data.password` 返回一次。成功后需使用新密码重新登录。 |
| GET | `/user/statistic` | 登录 | 获取当前账号统计数据。 |
| GET | `/user/kv/:key` | 登录 | 获取用户可读配置，例如站点公告。 |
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

## 节点设备组

| 方法 | 路径 | 权限 | 作用 |
| --- | --- | --- | --- |
| GET | `/panel/devicegroup` | 登录 | 查询节点设备组。 |
| PUT | `/panel/devicegroup` | 登录 | 创建入口或出口节点。 |
| POST | `/panel/devicegroup/:id` | 登录 | 更新指定设备组。 |
| DELETE | `/panel/devicegroup` | 登录 | 删除设备组。 |
| POST | `/panel/devicegroup/:id/reset_token` | 登录 | 重置指定设备组的节点连接令牌。 |
| POST | `/panel/devicegroup/reset_traffic` | 登录 | 重置设备组流量统计。 |
| POST | `/panel/devicegroup/reorder` | 登录 | 调整设备组显示顺序。 |

## 节点与运维接口

### 审计与备份

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/panel/audit_logs` | 查询面板操作审计日志。 |
| GET | `/panel/backup/list` | 查看数据库备份配置和已有备份。 |
| POST | `/panel/backup/now` | 立即创建一次数据库热备份。 |
| POST | `/panel/backup/export` | 下载节点及令牌、转发规则、文件夹、流量统计和上报进度的 JSON 备份。成功时直接返回附件 `happyrelay-backup-YYYYMMDD-HHMMSS.json`。 |
| POST | `/panel/backup/restore` | 以 `application/json` 上传备份文件原文。在同一事务中覆盖面板转发数据，成功时返回 `data.nodes` 和 `data.rules`，并重新下发规则。 |

以上接口均需登录。`#/backup` 页面使用 `export` 和 `restore`，文件上限为 64 MiB。主控会检查格式、版本、节点与规则关联及文件夹关系。恢复保留当前账号、会话、审计日志和服务器配置。审计只记录备份操作，不记录文件内容。

### 管理设备组

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| GET | `/panel/devicegroup` | 查询设备组列表。 |
| GET | `/panel/devicegroup/:id/rule_status` | 查询指定设备组节点的转发规则下发和遥测状态。 |
| PUT | `/panel/devicegroup` | 创建设备组。 |
| POST | `/panel/devicegroup/:id` | 更新指定设备组。 |
| DELETE | `/panel/devicegroup` | 删除设备组。 |
| POST | `/panel/devicegroup/:id/reset_token` | 重置设备组节点令牌。 |
| POST | `/panel/devicegroup/reset_traffic` | 重置设备组流量统计。 |
| POST | `/panel/devicegroup/reorder` | 调整设备组显示顺序。 |
| GET | `/panel/devicegroup/folder` | 查询设备组文件夹。 |
| PUT | `/panel/devicegroup/folder` | 创建或保存设备组文件夹。 |
| DELETE | `/panel/devicegroup/folder` | 删除设备组文件夹。 |
| POST | `/panel/devicegroup/folder/bind` | 将设备组绑定到文件夹或调整归属。 |

以上接口均需登录。

## 与前端页面路由的区别

节点管理页面使用前端地址 `#/nodemg`。页面数据通过 `/api/v1/panel/devicegroup` 等接口读写，前端页面路由本身不是后端 API。

## NAT 与 TLS 字段

以下路径沿用 `/api/v1` 前缀，均使用现有接口。主控安装、面板 HTTPS 和节点证书信任方式保持原样。

| 接口或消息 | 新增或变化的字段 | 使用方式 |
| --- | --- | --- |
| `PUT /panel/devicegroup`、`POST /panel/devicegroup/:id` | `port_range`、`config.tls_inbound_policy` | 入口只接受本机端口和区间，如 `10443,12000-12999`。留空表示不限范围。策略整数 0 关闭、1 允许、2 强制 |
| `PUT /user/forward`、`POST /user/forward`、`POST /user/forward/:id` | `listen_port`、`connect_port`、`tls`、`accept_proxy_protocol` | `listen_port` 指定本机监听端口；可选 `connect_port` 只用于客户端连接地址，留空或设为 0 时回退到 `listen_port`。TLS 项可放在顶层或 `config` 内。顶层优先，省略保留原配置，`false` 或 `[]` 清除，`true` 表示兜底 |
| `GET /user/forward`、`POST /user/forward/search_rules` | `listen_port`、`connect_port` | 返回本机监听端口和可选客户端连接端口；搜索仍按 `listen_port` 筛选 |
| `GET /user/forward/:id/diagnose` | 诊断文本 | 查看 SNI、自定义证书标识与出口公网地址，仍沿用地址显示策略 |
| `GET /system/node/status` | `servers[].public_addr`、`servers[].tunnel_port` | 查看实例上报的公网隧道地址和本机隧道端口 |
| 节点鉴权与规则同步 | `public_addr`、`listen_port`、`tls_inbound` | 所有节点均可上报公网映射地址。入口按 `listen_port` 原值监听。调试配置不返回证书私钥 |

每条规则最多 32 项 TLS，支持单个对象或数组。每项的 `sni` 忽略大小写与末尾的点，支持 `*.example.com` 和 `*`。`alpn` 可用数组或逗号分隔字符串，最多 8 项，每项最多 64 字节。`cert` 和 `key` 必须同时提供并匹配，整条持久化配置仍受 64 KiB 限制。纯 UDP 规则无法启用 TLS，`all` 开启 TLS 后实际使用 TCP。`accept_proxy_protocol` 为 0 或 1，同端口所有 TLS 规则取值须一致。

```json
{
  "name": "业务入口",
  "device_group_in": 1,
  "device_group_out": 2,
  "listen_port": 10443,
  "connect_port": 30443,
  "protocol": "tcp",
  "dest": ["app.internal:8080"],
  "tls": [{"sni": "app.example.com", "alpn": ["http/1.1"]}]
}
```

批量导入可在 JSON 行中指定 `tls`。同一监听端口已被多个 SNI 共享时，`batch_change` 无法仅凭端口定位规则，该行计为拒绝。请使用规则 ID 更新。变更入口、覆盖整条配置或修改 PROXY Protocol 时，主控会校验提交后的同端口规则，冲突时回滚该批量更新事务。
