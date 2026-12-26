# happyrelay 手动部署

主控和节点发布包都已包含程序、配置文件、所需目录和服务文件。将对应压缩包解压到 `/opt`，修改配置后即可启动。本文按 Debian / Ubuntu 和 systemd 编写。

## 准备

Release 仅提供主控包 `happyrelay-linux-amd64.tar.gz`、`happyrelay-linux-arm64.tar.gz`，以及节点包 `happyrelay-node-linux-amd64.tar.gz`、`happyrelay-node-linux-arm64.tar.gz`。`x86_64` 对应 `amd64`，`aarch64` 对应 `arm64`，主控和节点可以使用不同架构。

主控使用纯 HTTP。本指南默认主控和 Nginx 在同一台服务器，主控监听 `127.0.0.1:18888`，由你自己的 Nginx 对外提供 HTTPS。反代需转发 WebSocket，并把 `/download/` 路径转给主控。节点也可以直接通过 `http://公网IP:18888` 连接主控，需将主控 `listen` 改为可从节点访问的地址（例如 `0.0.0.0:18888`）。这种方式会明文传输节点令牌和控制消息，建议优先使用 HTTPS 反代。

主控也可使用安装脚本从本地压缩包部署。将安装脚本保存为 `/root/install.sh`，并将匹配服务器架构的压缩包放在 `/root`，文件名使用 `happyrelay-linux-amd64.tar.gz` 或 `happyrelay-linux-arm64.tar.gz`，然后以 root 执行 `bash /root/install.sh`。脚本会自动选用本地压缩包，不会从 GitHub 下载主控发布包。若压缩包位于其他路径，可传入 `--tarball <路径>`。离线模式不会通过包管理器补装缺失依赖，运行前需确认系统已具备安装脚本要求的命令和 systemd。

## 部署主控

下载主控对应架构的压缩包，直接解压到 `/opt`。以 amd64 为例：

```bash
tar -xzf happyrelay-linux-amd64.tar.gz -C /opt
```

工作流已在压缩包中创建 `/opt/happyrelay/master` 的目录结构，并放入主控程序、配置、前端、手册和运行目录。主控下载目录只包含两个节点架构压缩包和在线安装脚本。编辑预置配置：

```bash
nano /opt/happyrelay/master/config.yml
```

由本机 Nginx 反代时，保留默认的 `listen: "127.0.0.1:18888"`、空的 `tls-cert` 和 `tls-key`，并保留 `trusted-proxies` 中的 `127.0.0.1`。

首次初始化时设置面板密码，默认用户名为 `admin`。

```bash
cd /opt/happyrelay/master
chmod 0600 config.yml
PANEL_PASS='替换为面板密码' ./start-master.sh -bootstrap-only
```

如需自定义初始用户名，可在上述命令的 `PANEL_PASS` 前加上 `PANEL_USER='自定义用户名'`。使用安装脚本时可传入 `--panel-user 自定义用户名`。

初始化完成后进程会自动退出。启用压缩包内的 systemd 服务。

```bash
install -m 0644 /opt/happyrelay/master/happyrelay-master.service /etc/systemd/system/happyrelay-master.service
systemctl daemon-reload
systemctl enable --now happyrelay-master.service
```

登录后可在右上角的「个人资料」中修改用户名或密码。保存成功后，所有设备都需要重新登录。修改用户名后使用新用户名和原密码登录。修改密码时，若将新密码和确认密码都留空，登录页会显示一次自动生成的新密码，请保存后再关闭弹窗。

安装参数仅在首次创建账号时生效。主控重启及升级均使用数据库中的唯一账号。

主控本机健康检查地址为 `http://127.0.0.1:18888/api/v1/system/info`。推荐外部浏览器和节点使用你的 Nginx HTTPS 域名，证书由节点系统 CA 信任库校验，不需要单独部署主控证书文件。若节点改用 `http://公网IP:18888`，节点会建立明文 WebSocket 控制连接，主控端口必须允许节点访问。

## 部署节点

先在主控页面创建节点并取得令牌。下载节点对应架构的压缩包，直接解压到节点服务器的 `/opt`。以 amd64 为例：

```bash
tar -xzf happyrelay-node-linux-amd64.tar.gz -C /opt
```

打开随包提供的配置文件：

```bash
nano /opt/happyrelay/node/config/node.env
```

工作流已创建 `/opt/happyrelay/node` 的目录结构。填写主控地址和该节点令牌。HTTPS 主控地址使用 `https://域名`，节点会通过 WSS 建立加密控制连接。也可使用 `http://公网IP:18888`，此时控制连接为明文 WS，主控端口必须允许节点访问。隧道入口设 `NODE_OUTBOUND="0"`，隧道出口设 `NODE_OUTBOUND="1"`。默认端口为 `28888`，默认协议为 `quic`。

```bash
NODE_TOKEN="替换为节点令牌"
MASTER_URL="https://替换为主控域名"
NODE_OUTBOUND="0"
HAPPYRELAY_WS_PORT="28888"
HAPPYRELAY_PUBLIC_ADDR=""
HAPPYRELAY_TUNNEL_TYPE="quic"
```

保存后启动随包提供的服务：

```bash
chmod 0600 /opt/happyrelay/node/config/node.env
install -m 0644 /opt/happyrelay/node/happyrelay-node.service /etc/systemd/system/happyrelay-node.service
systemctl daemon-reload
systemctl enable --now happyrelay-node.service
```

查看节点启动和连接结果：

```bash
journalctl -u happyrelay-node.service -n 80 --no-pager
```

节点启动脚本会读取 `config/node.env` 并启动压缩包内对应架构的程序。

### 主控停机期间的转发

入口和出口都已接入主控并同步规则后，主控停机不会中断节点间的已有隧道。只要两个节点进程保持运行、节点间网络和目标服务可用，原连接可以继续传输，原规则也可以接收新会话。出口仍会校验入口身份、规则、协议、目标地址和授权中明确指定的到期时间。

节点会自动重连主控。离线期间入口将流量记录在本地，恢复连接后补报并同步最新规则。若本地账本写入失败或可用空间不足，入口仍会限制新会话。规则和隧道授权只保留在进程内存中，主控停机期间重启节点需要等主控恢复后才能重新同步。

## NAT 与 TLS 入站

请在路由器、云平台或防火墙上设置端口映射。入口规则监听本地端口，入口服务器的公网端口由网关映射决定。节点部署弹窗中的「公网映射地址」仅供出口节点使用。一个 Token 同一时间只允许一台节点服务器在线。旧节点离线后，可在新服务器使用原节点安装命令和原 Token 重新部署，主控会保留该节点的规则、设置和主控中已有的流量记录。新节点不接手旧服务器本地尚未上传的流量日志，也不需要复制旧服务器的状态目录。

| 配置位置 | 示例 | 效果 |
| --- | --- | --- |
| 入口节点的「允许端口范围」 | `10443,12000-12999` | 允许监听本机 `10443` 和 `12000` 至 `12999` |
| 规则的「监听端口」 | `10443` | 入口节点实际监听的本机端口 |
| 规则的「入口连接端口」 | `30443` | 可选公网映射端口，只用于规则列表和复制的客户端连接地址 |
| 出口节点的「监听端口」 | `28888` | 对应 `--ws-port` 或 `HAPPYRELAY_WS_PORT` |
| 出口节点的「公网映射地址」 | `nat.example.com:41000` | 对应 `--public-addr` 或 `HAPPYRELAY_PUBLIC_ADDR`，用于入口节点连接出口隧道 |

入口允许范围可留空，也可用英文逗号分隔单个端口和区间。若网关把公网 `30443` 转到本机 `10443`，规则的「监听端口」填写 `10443`，「入口连接端口」填写 `30443`。面板生成的客户端连接地址会使用 `30443`，节点仍在本机监听 `10443`。连接端口留空时，生成地址沿用监听端口。TLS 卸载只使用 TCP，普通规则可用 TCP、UDP 或两者。

`:41000` 沿用主控探测到的节点地址，仅替换端口。探测地址无法从其他节点或客户端访问时，请填写完整地址，例如 `nat.example.com:41000` 或 `[2001:db8::1]:41000`。安装器会保留现有值。取消映射时给安装命令追加 `--public-addr ''`，或将 `HAPPYRELAY_PUBLIC_ADDR` 设为空字符串后重启节点。部署弹窗留空时不会生成公网映射参数。

旧版按规则填写的出口端口已停用。升级时为出口节点配置 `--ws-port 28888`，出口节点经过 NAT 时再配置 `--public-addr :41000`，然后升级主控。

### 配置 TLS 入站

1. 编辑入口节点，在「TLS 入站策略」中选择允许或强制。默认关闭。切换策略后，不符合策略的已有规则会暂停下发运行，恢复策略后会重新计算。
2. 编辑转发规则，启用 TLS 入站，填写一个或多个用英文逗号分隔的 SNI。完全匹配优先，其次按最长通配后缀匹配，留空或 `*` 作为兜底。未匹配且没有兜底时，握手失败。
3. 如有需要，填写 `h2,http/1.1` 等 ALPN。要在同一端口分到不同目标，请为每组目标分别创建规则并指定相同的本机监听端口。共享端口的规则必须使用不同 SNI 和相同的接收 PROXY Protocol 设置。普通规则独占端口。
4. 入口解密后将明文发送到目标，目标服务应能接收该明文协议。缺省使用节点临时生成的自签证书。需要受信证书时，在「更多操作 → 编辑配置 JSON」中给对应的 `tls` 条目同时填写 PEM 格式的 `cert` 和 `key`，换行在 JSON 中写成 `\n`。请通过受信的加密通道配置和下发私钥。

```json
{
  "protocol": "tcp",
  "dest": ["127.0.0.1:8080"],
  "tls": [{"sni": "app.example.com", "alpn": ["http/1.1"]}]
}
```

### NAT and inbound TLS

Configure port forwarding at the gateway first. Use local ports for the ingress group and its rules. If the gateway forwards public port `30443` to local port `10443`, set `listen_port` to `10443` and the optional rule `connect_port` to `30443`. The node listens on `10443` and the panel generates client addresses using `30443`. If `connect_port` is empty, generated addresses use `listen_port`. An egress node can advertise its public tunnel address with `--public-addr nat.example.com:41000` or `HAPPYRELAY_PUBLIC_ADDR`. Use `:41000` to keep the detected host. For an ingress node, configure gateway forwarding from its public client port to the rule's local `listen_port`. The deployment dialog does not set that client-facing mapped port. Only one node server can be online with a Token at a time. After the old node is offline, reuse its installation command and Token on the new server. The master retains the node rules, settings and traffic records already stored there. The new node does not take over local traffic journal entries that were not uploaded by the old server, so the old state directory does not need to be copied.

Set `tls_inbound_policy` to `0` (off), `1` (optional) or `2` (required). TLS termination forwards plaintext over TCP. Distinct SNI names can share a port if their incoming PROXY protocol settings match. The node generates self-signed certificates unless the rule provides a matching PEM `cert` and `key`. Protect backups and exported rules containing private keys.

## 备份恢复

**备份和导出的规则 JSON 可能包含 TLS 私钥。** 请限制访问，妥善加密保存。备份不包含各出口实例的 `node.env`，迁移服务器时需单独保存这些文件。

登录面板，点击右上角头像左侧的齿轮，选择「备份恢复」进入 `/console/#/backup`。

1. 点击「开始备份」，浏览器会自动下载 JSON 文件。文件名按主控时间生成，例如 `happyrelay-backup-20261223-031357.json`。文件内含明文节点令牌和连接配置，请妥善保管。
2. 恢复前建议先下载一份当前备份。点击「导入备份」，选择可信的 JSON 文件，核对备份时间、节点数、规则数和文件夹数。点击「取消」不会上传文件或修改数据。
3. 点击「确认恢复」后，主控会用备份覆盖节点及令牌、转发规则、文件夹和流量统计。备份后新增的这些数据会被删除。校验或写入失败时保留原数据。成功后主控会向在线节点重新下发规则。如果节点令牌曾经重置，节点服务器上的令牌也要与恢复后的令牌一致。

恢复保留当前面板账号、密码、两步验证、登录状态和审计日志。JSON 不包含主控 `config.yml`、节点服务器上的文件或浏览器本地偏好。迁移主控时，先初始化并登录新主控，再导入备份。

JSON 文件上限为 64 MiB。使用 Nginx 反代时，如果导入返回 HTTP 413，请检查 `/api/v1/panel/backup/restore` 所在的反代配置，可将 `client_max_body_size` 设为 `64m`。

## 在线安装失败

如果在线安装提示“未确认节点回连”，表示安装脚本没有观察到节点鉴权成功。它会在失败前输出本次启动日志。可以检查主控地址、节点令牌和 Nginx WebSocket 转发，也可以查看：

```bash
journalctl -u happyrelay-node.service -n 100 --no-pager
tail -n 100 /opt/happyrelay/node/logs/node.log
```

升级前备份主控数据库和节点 `/opt/happyrelay/node/data/state`，升级时保留原配置和状态目录。

### 从控制台更新节点

在「节点探针」中可更新单台节点、批量更新或更新全部可升级节点。主控按节点架构从 `public/download/` 读取 `happyrelay-node-linux-amd64.tar.gz` 或 `happyrelay-node-linux-arm64.tar.gz`。节点通过 HTTPS 下载对应压缩包，校验压缩包及包内程序的 SHA-256，只替换 `happyrelay/node/bin/node` 对应的运行程序。旧程序保存在同目录的 `node.previous`，本地配置和流量账本保留。节点重启后，主控核对运行程序的摘要并确认升级结果。

远程更新需要 HTTPS 主控、systemd 托管并启用 `HAPPYRELAY_REMOTE_UPDATE="1"`。手动部署时请确保服务使用 `Restart=always`，以便更新完成后自动重启。只支持旧版裸文件更新的节点需先使用当前主控提供的部署命令重新安装一次。

## 节点离线安装

节点压缩包已经传到节点服务器时，在主控的节点部署弹窗选择“离线安装”，选对应架构并填写节点服务器上的压缩包绝对路径，然后复制生成的命令到该节点执行。命令会从压缩包安装节点程序和服务文件，写入当前节点令牌、节点类型及主控地址，并启用节点服务。它不下载在线安装脚本或节点程序，也不要求压缩包内另带安装脚本。

压缩包解压路径为 `/opt/happyrelay/node`。安装会保留现有节点的 `data/state` 运行状态目录。节点仍需能访问 `-u` 对应的主控地址完成鉴权和注册。主控使用 HTTP 地址时，节点可直接建立明文控制连接，不需要 `--trust-private-network`。该标记仍用于允许私网 HTTP/WS 隧道协议，与节点连接主控的控制通道设置无关。
