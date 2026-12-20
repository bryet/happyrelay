# happyrelay 主控与节点纯手动部署指南

本文面向 Debian / Ubuntu Linux，使用 GitHub Release 中已构建的原生二进制。逐条执行系统工具命令，用编辑器创建配置文件和 systemd 服务文件，全程不执行安装脚本，不设置环境变量，也不使用 `Environment` 或 `EnvironmentFile`。

主控使用 SQLite。本指南将主控配置为在本机 `127.0.0.1:18888` 提供纯 HTTP，由你自行配置 Nginx 等反向代理对外提供 HTTPS。GitHub Release 同时提供主控压缩包和独立的两种架构节点程序。主控压缩包也内置两种节点程序，供主控安装后发布到自己的下载目录。项目运行文件分别放在 `/opt/happyrelay/master`、`/opt/happyrelay/node`。

## 1. 操作前准备

使用 root 账号操作。服务器应已具备 `curl`、`tar`、`install`、`sqlite3`、`systemctl` 和 `nano`。本指南使用 Release 中已构建的文件，不需要在服务器安装 Go、Node.js 或其他构建依赖。

以下示例中的值必须手工替换：

| 示例值 | 替换内容 |
| --- | --- |
| `vX.Y.Z` | [项目 Releases](https://github.com/bryet/happyrelay/releases) 中实际发布的同一个版本标签；这是占位符 |
| `relay.example.com` | Nginx 反代对外使用的 HTTPS 域名，替换为你的主控域名 |
| `203.0.113.30` | 隧道出口节点实际 IP |
| `REPLACE_WITH_ADMIN_PASSWORD` | 首次管理员密码 |
| `REPLACE_WITH_NODE_TOKEN` | 主控“节点管理”中对应节点的令牌 |

检查主控和各节点的 CPU 架构：

```bash
uname -m
```

| 输出 | 下载架构 |
| --- | --- |
| `aarch64` / `arm64` | `arm64` |
| `x86_64` / `amd64` | `amd64` |

主控与节点可以使用不同架构。每台机器只运行符合自身架构的二进制。

确认云安全组和主机防火墙允许以下实际需要的连接：

- 浏览器、节点到 Nginx：Nginx 对外 HTTPS 端口，通常为 TCP `443`。
- Nginx 到同机主控：回环地址 TCP `18888`，无需向公网开放主控端口。
- 隧道入口到隧道出口：使用 QUIC 时为 UDP `28888`；使用 TLS/SMUX 时为 TCP `28888`，或自行选择的隧道端口。
- 客户端到隧道入口或单端隧道：转发规则实际监听的 TCP / UDP 端口。
- 承担目标拨号的节点到目标服务：目标实际端口。

本指南的首次安装步骤用于空目录。已有数据库或正在运行的服务，请先按第 10 节备份和停服，不要覆盖已有配置或节点持久状态。

## 2. 主控：下载并安装发布文件

以下命令在**主控服务器**执行。

创建目录：

```bash
install -d -m 0755 /opt/happyrelay/master/bin /opt/happyrelay/master/data /opt/happyrelay/master/logs /opt/happyrelay/master/public/download
install -d -m 0700 /opt/happyrelay/master/config /opt/happyrelay/master/systemd /opt/happyrelay/master/backups /opt/happyrelay/master/packages/unpacked
cd /opt/happyrelay/master/packages
```

**arm64 主控**下载：

```bash
curl --disable --fail --location --show-error --output happyrelay-linux-arm64.tar.gz https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/happyrelay-linux-arm64.tar.gz
```

**amd64 主控**改用：

```bash
curl --disable --fail --location --show-error --output happyrelay-linux-amd64.tar.gz https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/happyrelay-linux-amd64.tar.gz
```

主控发布包内包含 amd64 和 arm64 节点程序，后续步骤会直接从包内复制到主控下载目录。

arm64 解包命令如下；amd64 主控将文件名改为 `happyrelay-linux-amd64.tar.gz`：

```bash
tar -xzf happyrelay-linux-arm64.tar.gz -C /opt/happyrelay/master/packages/unpacked
cat /opt/happyrelay/master/packages/unpacked/VERSION
```

确认 `VERSION` 与所选 Release 标签一致，然后安装程序和发布包内已构建的控制台、手册、静态资源：

```bash
install -m 0755 /opt/happyrelay/master/packages/unpacked/master /opt/happyrelay/master/bin/master
install -m 0755 /opt/happyrelay/master/packages/unpacked/maintenance /opt/happyrelay/master/bin/maintenance
install -m 0644 /opt/happyrelay/master/packages/unpacked/VERSION /opt/happyrelay/master/VERSION
cp -a /opt/happyrelay/master/packages/unpacked/public/. /opt/happyrelay/master/public/
```

发布包内的安装/管理脚本不需要执行。当前发布包已包含 `public/console/` 和 `public/docs/`，部署服务器无需安装 Go 或 Node.js，也无需构建前端。

## 3. 主控：HTTP 与反向代理

主控进程仅监听 `127.0.0.1:18888`，使用 HTTP，不生成或读取主控 TLS 证书。由你在 Nginx 中配置 HTTPS 证书和反向代理，将外部请求转发到 `http://127.0.0.1:18888`。反代需支持 WebSocket 升级，并转发 `/download/` 路径。节点和浏览器使用 Nginx 对外的 HTTPS 域名访问主控。

确保 Nginx 提供系统 CA 信任的完整证书链，并转发 `Host`、`X-Forwarded-Proto` 请求头及 WebSocket 升级头。节点使用操作系统默认 CA 校验 Nginx 的 HTTPS 证书，不需要单独下载主控证书文件。

## 4. 主控：创建配置并初始化管理员

创建配置文件：

```bash
nano /opt/happyrelay/master/config/config.yml
```

手工填写以下内容：

```yaml
database-path: "sqlite3:///opt/happyrelay/master/data/data.db"
listen: "127.0.0.1:18888"
listen-network: "tcp"
html-path: "/opt/happyrelay/master/public"
debug: false
default-rate-limit: 120
user-rate-limit: 60
allow-origins: ""
trusted-proxies:
  - "127.0.0.1"
tls-cert: ""
tls-key: ""
redis:
  enabled: false
operations:
  site_info:
    title: happyrelay
    allow_register: false
    allow_single_tunnel: true
    register_captcha_policy: 0
    ui_style: obsidian
  site_notice: "欢迎使用 happyrelay"
  telegram-bot-config:
    enable: false
  auto_backup_config:
    enable: false
    interval_hours: 24
    keep_count: 7
    backup_dir: "/opt/happyrelay/master/backups"
  metrics_config:
    enable: false
```

保存后设置权限，以命令行参数指定首次密码并启动主控：

```bash
chmod 0600 /opt/happyrelay/master/config/config.yml
cd /opt/happyrelay/master
/opt/happyrelay/master/bin/master -config /opt/happyrelay/master/config/config.yml -admin-pass 'REPLACE_WITH_ADMIN_PASSWORD'
```

程序会创建 SQLite 数据库、迁移表结构并创建管理员。用户名为 `admin`，密码是刚才手工指定的值。看到管理员创建和主控启动成功日志后，按 **Ctrl+C** 停止本次前台进程，再设置数据库权限：

```bash
chmod 0600 /opt/happyrelay/master/data/data.db
```

`-admin-pass` 只用于这次初始化；已有管理员时它会重置密码。后续常驻服务的启动命令中不保留密码参数，不创建 `admin.env`。

## 5. 主控：手工创建 systemd 服务

```bash
nano /opt/happyrelay/master/systemd/happyrelay-master.service
```

填写：

```ini
[Unit]
Description=happyrelay Master
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/happyrelay/master
ExecStart=/opt/happyrelay/master/bin/master -config /opt/happyrelay/master/config/config.yml
Restart=on-failure
RestartSec=5
LimitNOFILE=1048576
UMask=0077
StandardOutput=append:/opt/happyrelay/master/logs/master.log
StandardError=append:/opt/happyrelay/master/logs/master.log

[Install]
WantedBy=multi-user.target
```

注册并启动：

```bash
chmod 0600 /opt/happyrelay/master/systemd/happyrelay-master.service
ln -s /opt/happyrelay/master/systemd/happyrelay-master.service /etc/systemd/system/happyrelay-master.service
systemctl daemon-reload
systemctl enable happyrelay-master.service
systemctl start happyrelay-master.service
systemctl status happyrelay-master.service --no-pager
curl --disable --fail --location --max-redirs 0 --show-error http://127.0.0.1:18888/api/v1/system/info
```

健康接口应成功返回。配置好反代后，浏览器访问 `https://relay.example.com/console/`，使用第 4 节创建的管理员登录。

## 6. 主控：发布节点程序

主控发布包已包含两种架构的节点程序。部署后在**主控服务器**将它们复制到下载目录：

```bash
install -m 0755 /opt/happyrelay/master/packages/unpacked/node-assets/node_linux_amd64 /opt/happyrelay/master/public/download/node_linux_amd64
install -m 0755 /opt/happyrelay/master/packages/unpacked/node-assets/node_linux_arm64 /opt/happyrelay/master/public/download/node_linux_arm64
```

在线节点安装脚本已随主控发布包安装到 `/download/happyrelay-install.sh`。

升级现有主控时，清除旧版发布的签名和清单文件，并移除旧签名密钥：

```bash
rm -f /opt/happyrelay/master/public/download/node_linux_amd64.sig /opt/happyrelay/master/public/download/node_linux_arm64.sig /opt/happyrelay/master/public/download/release-signing.pub /opt/happyrelay/master/public/download/release-signing.pub.sha256 /opt/happyrelay/master/public/download/SHA256SUMS.txt
rm -f /opt/happyrelay/master/keys/release-signing.key /opt/happyrelay/master/keys/release-signing.pub
rmdir /opt/happyrelay/master/keys 2>/dev/null || true
```

用编辑器将 `/opt/happyrelay/master/public/download/happyrelay_config.json` 填为以下内容，避免页面列出尚未生成的离线包：

```json
{
  "clientScript": "/download/happyrelay-install.sh",
  "enableFunctions": [],
  "offlinePkgs": {}
}
```

静态下载文件发布后立即可用，不需要重启主控。可以检查下载入口：

```bash
curl --disable --fail --location --max-redirs 0 --head http://127.0.0.1:18888/download/node_linux_arm64
curl --disable --fail --location --max-redirs 0 --head http://127.0.0.1:18888/download/node_linux_amd64
```

## 7. 节点：准备主控连接

在主控控制台打开“节点管理”，添加或选择对应的“隧道入口”“隧道出口”，取得该节点令牌；单端隧道改从左侧“单端隧道”页面创建和管理。隧道出口的连接地址需填写入口节点实际可达的地址，例如 `203.0.113.30:28888`；已有默认节点中的 `127.0.0.1` 也应按实际网络修改。

从本节开始，命令都在**节点服务器**执行。创建目录：

```bash
install -d -m 0755 /opt/happyrelay/node/bin /opt/happyrelay/node/logs
install -d -m 0700 /opt/happyrelay/node/config /opt/happyrelay/node/systemd /opt/happyrelay/node/data/state /opt/happyrelay/node/packages
```

节点使用反代公开的 HTTPS 域名连接主控，例如 `https://relay.example.com`。节点程序通过系统默认 CA 信任库校验反代证书，不需要下载主控证书文件。只有在节点与主控之间明确使用可信私网 HTTP 时，才在节点启动参数中加入 `-trust-private-network`。

## 8. 节点：下载并安装

在**节点服务器**按本机架构从 GitHub Release 下载独立节点程序。**arm64 节点**执行：

```bash
curl --disable --fail --location --show-error --output /opt/happyrelay/node/packages/node https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/node_linux_arm64
```

**amd64 节点**执行：

```bash
curl --disable --fail --location --show-error --output /opt/happyrelay/node/packages/node https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/node_linux_amd64
```

如果节点服务器无法访问 GitHub，可从已经部署的主控通过 HTTPS 反代下载对应文件，把上面 URL 替换为 `https://relay.example.com/download/node_linux_arm64` 或 `https://relay.example.com/download/node_linux_amd64`。下载后安装：

```bash
install -m 0755 /opt/happyrelay/node/packages/node /opt/happyrelay/node/bin/node
/opt/happyrelay/node/bin/node -version
```

GitHub Release 下载会跟随发布资源的重定向。两种下载来源都无需下载或执行节点安装脚本。

## 9. 节点：手动运行并创建服务

### 9.1 先在前台确认接入

将 `REPLACE_WITH_NODE_TOKEN` 换成该节点自己的令牌。不同节点管理条目使用各自的令牌。

**隧道入口**：

```bash
/opt/happyrelay/node/bin/node -t REPLACE_WITH_NODE_TOKEN -u https://relay.example.com -state-dir /opt/happyrelay/node/data/state
```

**隧道出口**：

```bash
/opt/happyrelay/node/bin/node -o -t REPLACE_WITH_NODE_TOKEN -u https://relay.example.com -state-dir /opt/happyrelay/node/data/state -ws-port 28888 -tunnel-type quic
```

**单端隧道**也使用 `-o`。可使用与出口相同的启动命令，在主控配置单端转发规则。

看到 `鉴权成功！已接入主控`，并确认主控节点管理显示在线后，按 **Ctrl+C** 停止前台节点，再创建常驻服务。出口程序在 `-ws-port` 指定端口同时启动 QUIC/UDP 和 TLS/TCP 监听，该端口的两种监听都应没有冲突。实际转发协议由主控规则选择；TLS/SMUX 场景可把默认参数改为 `-tunnel-type smux`，并在主控规则中设置对应协议和正确连接地址。

### 9.2 创建 systemd 服务

```bash
nano /opt/happyrelay/node/systemd/happyrelay-node.service
```

下面是**隧道出口 / 单端隧道**示例。隧道入口把 `ExecStart` 换成第 9.1 节入口命令，去掉 `-o` 和出口隧道监听参数。

```ini
[Unit]
Description=happyrelay Node
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/happyrelay/node
ExecStart=/opt/happyrelay/node/bin/node -o -t REPLACE_WITH_NODE_TOKEN -u https://relay.example.com -state-dir /opt/happyrelay/node/data/state -ws-port 28888 -tunnel-type quic
Restart=on-failure
RestartSec=5
LimitNOFILE=1048576
UMask=0077
StandardOutput=append:/opt/happyrelay/node/logs/node.log
StandardError=append:/opt/happyrelay/node/logs/node.log

[Install]
WantedBy=multi-user.target
```

令牌直接保存在服务文件的启动参数中，因此服务文件权限设为 `0600`。不创建 `node.env`，不设置 `SSL_CERT_FILE` 或其他环境变量。

```bash
chmod 0600 /opt/happyrelay/node/systemd/happyrelay-node.service
ln -s /opt/happyrelay/node/systemd/happyrelay-node.service /etc/systemd/system/happyrelay-node.service
systemctl daemon-reload
systemctl enable happyrelay-node.service
systemctl start happyrelay-node.service
systemctl status happyrelay-node.service --no-pager
tail -n 50 /opt/happyrelay/node/logs/node.log
```

在主控核对节点在线状态、心跳和配置回执，再添加一条实际转发规则并验证业务连接。

当前节点命令行没有远程更新或远程终端的启用开关。本文的无环境变量运行方式保持这两项默认关闭，节点升级按下一节手动替换程序。

## 10. 手动维护、备份和升级

### 日志与服务管理

```bash
systemctl status happyrelay-master.service --no-pager
tail -n 100 /opt/happyrelay/master/logs/master.log
systemctl restart happyrelay-master.service
```

节点服务器使用 `happyrelay-node.service` 和 `/opt/happyrelay/node/logs/node.log`。修改服务文件后先执行 `systemctl daemon-reload`，再重启对应服务。

### 主控升级前备份

在主控停服并做 SQLite 一致性备份。示例备份目录只使用一次，后续备份手工选择新的目录名：

```bash
systemctl stop happyrelay-master.service
install -d -m 0700 /opt/happyrelay/master/backups/before-upgrade
sqlite3 /opt/happyrelay/master/data/data.db ".backup '/opt/happyrelay/master/backups/before-upgrade/data.db'"
cp -a /opt/happyrelay/master/config /opt/happyrelay/master/systemd /opt/happyrelay/master/backups/before-upgrade/
cp -a /opt/happyrelay/master/bin /opt/happyrelay/master/public /opt/happyrelay/master/VERSION /opt/happyrelay/master/backups/before-upgrade/
chmod 0600 /opt/happyrelay/master/backups/before-upgrade/data.db
```

下载新 Release 到新的暂存目录，按第 2 节解包并替换主控程序、控制台和手册。保留现有 SQLite、配置和服务；不再传 `-admin-pass`。启动主控并检查本机 HTTP 健康接口，再按第 6 节从新主控包复制两种架构的节点程序到下载目录。静态资源更新后如覆盖了分发 JSON，重新检查其下载列表。升级后的节点首次需要重新运行主控页面提供的在线安装命令，后续才可使用新的自动更新流程。

若需要回退，先停服，成套恢复同一备份中的数据库、配置、程序和静态资源，再启动核验。

### 节点升级

在节点先按第 8 节下载符合本机架构的新程序到 `packages/`，确认下载完成后再替换：

```bash
systemctl stop happyrelay-node.service
cp -a /opt/happyrelay/node/bin/node /opt/happyrelay/node/packages/node.previous
install -m 0755 /opt/happyrelay/node/packages/node /opt/happyrelay/node/bin/node
systemctl start happyrelay-node.service
systemctl status happyrelay-node.service --no-pager
tail -n 50 /opt/happyrelay/node/logs/node.log
```

保持节点令牌、服务参数和 `/opt/happyrelay/node/data/state` 不变。不要删除 journal、序号或 ACK 水位。

### 重置管理员密码

主控停服后，用参数执行一次前台启动：

```bash
systemctl stop happyrelay-master.service
/opt/happyrelay/master/bin/master -config /opt/happyrelay/master/config/config.yml -admin-pass 'REPLACE_WITH_NEW_ADMIN_PASSWORD'
```

看到密码重置与服务启动成功后按 **Ctrl+C**，再恢复常驻服务：

```bash
systemctl start happyrelay-master.service
```

日常改密也可使用右上角头像进入“个人资料”。

## 11. NAT 出口的端口映射

当前实现由入口主动连接出口，节点到主控的 HTTPS/WSS 连接只负责鉴权、配置、心跳和统计，不承载转发业务数据。页面原来没有出站监听字段，但出口程序已会监听隧道端口，默认是 `28888`。

入口若能通过内网或 VPN 直接访问出口，使用该可达地址即可。否则 NAT 出口需要配置可达的端口映射。以单个出口实例为例：

| 配置项 | 示例 |
| --- | --- |
| 出口节点内网 IP | `192.168.1.20` |
| 出口节点实际监听 | `28888`，启动参数 `-ws-port 28888` |
| NAT 公网地址及映射端口 | `203.0.113.40:40000` |
| 路由器映射 | 公网 `40000` → `192.168.1.20:28888` |
| 主控中出口节点的连接地址 | `203.0.113.40:40000` |

规则弹窗只增加可选的“连接端口”。例如填写 `40000`，主控让入口连接出口公网主机的 `40000`；出口仍使用原来的 `-ws-port 28888` 监听。多条规则继续共享该出口的监听，修改映射字段不会新开本地端口。留空保持节点原有连接地址和端口。

在 NAT 网关中手动建立映射并放行对应协议：QUIC 使用 UDP，TLS/SMUX 使用 TCP。公网映射端口不必与节点监听端口相同，也不要把公网映射端口误写为节点本地监听端口。

如果没有入口可访问的网络路径，也无法建立端口映射，当前隧道实现不能让该 NAT 出口接收入口流量。支持这一场景需要新增由出口主动连接公网入口的反向隧道；当前尚未实现。单端隧道在 NAT 内本地运行时，外部客户端访问其监听端口也需要可达路径。

## 12. 常见问题

| 现象 | 手动检查或处理 |
| --- | --- |
| 节点连接出现 `curl (60)` 或证书不受信任 | 确认节点访问的是 Nginx 对外域名，且反代提供系统 CA 信任的完整证书链 |
| 从主控下载返回重定向错误 | 主控 `/download/` 资源应直接返回；检查 Nginx 是否把路径转发到主控 |
| 节点程序下载中断 | 重新下载主控发布的对应架构程序，再执行安装 |
| `Exec format error` | 核对 `uname -m`，重新下载对应架构的节点程序 |
| 节点鉴权失败 | 核对主控 URL、对应节点令牌和 `-o`；重置令牌后同步修改服务文件并重启 |
| 出口在线但隧道不通 | 核对出口连接地址、隧道端口、TCP/UDP 协议、规则及双方防火墙 |
| 转发节点本机服务 | 使用 `127.0.0.1:端口`、`[::1]:端口` 或 `localhost:端口`；它们指向执行拨号的出口节点，直接转发时为入口节点 |
| 规则目标是私网地址，拨号被拒绝 | 按实际目标给承担拨号的节点添加 `-allow-targets`，例如 `-allow-targets 10.0.0.5/32`，随后重启服务 |
| 端口已被占用 | 前台进程应已用 Ctrl+C 停止；用 `ss -lntup` 检查，并确保只启动一个对应实例 |

完成部署后，主控持有 SQLite；节点持有自己的令牌、程序及持久状态。主控与节点之间使用 Nginx 对外 HTTPS 时，由节点系统 CA 信任库校验反代证书。程序启动仅依赖配置文件和命令行参数。
