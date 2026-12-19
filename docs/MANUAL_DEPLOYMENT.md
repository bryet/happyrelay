# happyrelay 主控与节点纯手动部署指南

本文面向 Debian / Ubuntu Linux，使用 GitHub Release 中已构建的原生二进制。逐条执行系统工具命令，用编辑器创建配置文件和 systemd 服务文件，全程不执行安装脚本，不设置环境变量，也不使用 `Environment` 或 `EnvironmentFile`。

主控使用 SQLite 和自签 HTTPS，监听 `18888`。节点直接从主控下载证书、公钥、程序和签名。项目运行文件分别放在 `/opt/happyrelay/master`、`/opt/happyrelay/node`。

## 1. 操作前准备

使用 root 账号操作。服务器应已具备 `curl`、`openssl`、`tar`、`sha256sum`、`install`、`od`、`sqlite3`、`systemctl`、`nano` 和系统 CA 管理工具 `update-ca-certificates`。节点的准备过程不包含访问 GitHub 或软件仓库安装依赖。

以下示例中的值必须手工替换：

| 示例值 | 替换内容 |
| --- | --- |
| `vX.Y.Z` | [项目 Releases](https://github.com/bryet/happyrelay/releases) 中实际发布的同一个版本标签；这是占位符 |
| `203.0.113.10` | 主控实际 IP，须同时替换证书 SAN、节点连接 URL 和访问地址 |
| `203.0.113.30` | 隧道出口节点实际 IP |
| `REPLACE_WITH_ADMIN_PASSWORD` | 首次管理员密码 |
| `REPLACE_WITH_NODE_TOKEN` | 主控“节点管理”中对应节点的令牌 |

检查主控和各节点的 CPU 架构：

```bash
uname -m
```

| 输出 | 下载架构 | 节点 ELF 机器类型 |
| --- | --- | --- |
| `aarch64` / `arm64` | `arm64` | `183` |
| `x86_64` / `amd64` | `amd64` | `62` |

主控与节点可以使用不同架构。每台机器只运行符合自身架构的二进制。

确认云安全组和主机防火墙允许以下实际需要的连接：

- 浏览器、节点到主控：TCP `18888`。
- 隧道入口到隧道出口：使用 QUIC 时为 UDP `28888`；使用 TLS/SMUX 时为 TCP `28888`，或自行选择的隧道端口。
- 客户端到隧道入口或单端隧道：转发规则实际监听的 TCP / UDP 端口。
- 承担目标拨号的节点到目标服务：目标实际端口。

本指南的首次安装步骤用于空目录。已有数据库或正在运行的服务，请先按第 10 节备份和停服，不要重新生成已有证书、签名私钥或节点持久状态。

## 2. 主控：下载并安装发布文件

以下命令在**主控服务器**执行。

创建目录：

```bash
install -d -m 0755 /opt/happyrelay/master/bin /opt/happyrelay/master/data /opt/happyrelay/master/logs /opt/happyrelay/master/public/download
install -d -m 0700 /opt/happyrelay/master/config /opt/happyrelay/master/keys /opt/happyrelay/master/certs /opt/happyrelay/master/systemd /opt/happyrelay/master/backups /opt/happyrelay/master/packages/unpacked
cd /opt/happyrelay/master/packages
```

先下载该版本的校验清单：

```bash
curl --disable --fail --location --show-error --output SHA256SUMS.txt https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/SHA256SUMS.txt
```

**arm64 主控**下载：

```bash
curl --disable --fail --location --show-error --output happyrelay-linux-arm64.tar.gz https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/happyrelay-linux-arm64.tar.gz
sha256sum happyrelay-linux-arm64.tar.gz
```

**amd64 主控**改用：

```bash
curl --disable --fail --location --show-error --output happyrelay-linux-amd64.tar.gz https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/happyrelay-linux-amd64.tar.gz
sha256sum happyrelay-linux-amd64.tar.gz
```

查看清单，将输出的 64 位 SHA-256 与清单中**同名发布包**对应的值人工核对，完全相同才继续：

```bash
cat SHA256SUMS.txt
```

清单还列有另一架构主控包和两份节点程序，此时不要求这些文件都已下载。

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

## 3. 主控：手动生成自签 HTTPS 证书

以下仍在**主控服务器**执行，仅用于首次部署。命令中的 `203.0.113.10` 必须替换为节点和浏览器实际访问的主控 IP。

```bash
openssl req -x509 -newkey rsa:2048 -nodes -sha256 -days 3650 -subj "/CN=happyrelay Master" -addext "subjectAltName=IP:203.0.113.10,IP:127.0.0.1" -addext "basicConstraints=critical,CA:TRUE,pathlen:0" -addext "keyUsage=critical,digitalSignature,keyEncipherment,keyCertSign" -addext "extendedKeyUsage=serverAuth" -keyout /opt/happyrelay/master/certs/tls.key -out /opt/happyrelay/master/certs/tls.crt
chmod 0600 /opt/happyrelay/master/certs/tls.key
chmod 0644 /opt/happyrelay/master/certs/tls.crt
cp /opt/happyrelay/master/certs/tls.crt /opt/happyrelay/master/certs/master-ca.crt
install -m 0644 /opt/happyrelay/master/certs/master-ca.crt /opt/happyrelay/master/public/download/master-ca.crt
openssl x509 -in /opt/happyrelay/master/certs/tls.crt -noout -subject -dates -ext subjectAltName
```

自签证书就是本例的信任证书。主控的 `tls.key` 留在主控；节点只取得公开的 `master-ca.crt`。

如已准备可信 CA 签发的服务器证书，可手动放置完整证书链到 `tls.crt`、服务器私钥到 `tls.key`，在下一节配置同样的文件路径。节点使用证书覆盖的 IP 或域名访问主控；对于系统已信任的证书，无需执行第 7 节的自签证书导入步骤。此时第 5、6 节的主控 curl 检查也使用系统信任库，去掉 `--cacert` 及其文件路径参数。

## 4. 主控：创建配置并初始化管理员

创建配置文件：

```bash
nano /opt/happyrelay/master/config/config.yml
```

手工填写以下内容：

```yaml
database-path: "sqlite3:///opt/happyrelay/master/data/data.db"
listen: "0.0.0.0:18888"
listen-network: "tcp"
html-path: "/opt/happyrelay/master/public"
debug: false
default-rate-limit: 120
user-rate-limit: 60
allow-origins: ""
trusted-proxies: []
tls-cert: "/opt/happyrelay/master/certs/tls.crt"
tls-key: "/opt/happyrelay/master/certs/tls.key"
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
curl --disable --cacert /opt/happyrelay/master/certs/master-ca.crt --fail --location --max-redirs 0 --show-error https://127.0.0.1:18888/api/v1/system/info
```

健康接口应成功返回。浏览器访问 `https://203.0.113.10:18888/console/`，使用第 4 节创建的管理员登录。自签证书需要在浏览器中确认信任，或将该公开证书导入管理电脑的信任库。

## 6. 主控：下载、签名并发布节点程序

主控部署并通过健康检查后，在**主控服务器**下载与主控同一 Release 的两份节点程序：

```bash
cd /opt/happyrelay/master/packages
curl --disable --fail --location --show-error --output node_linux_amd64 https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/node_linux_amd64
curl --disable --fail --location --show-error --output node_linux_arm64 https://github.com/bryet/happyrelay/releases/download/vX.Y.Z/node_linux_arm64
sha256sum node_linux_amd64 node_linux_arm64
cat SHA256SUMS.txt
```

人工核对两份程序的 SHA-256 与清单同名条目，**两份都完全一致**后再继续。

首次部署生成专属节点签名私钥并导出公钥；升级时复用原私钥，跳过生成命令：

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:4096 -out /opt/happyrelay/master/keys/release-signing.key
chmod 0600 /opt/happyrelay/master/keys/release-signing.key
openssl pkey -in /opt/happyrelay/master/keys/release-signing.key -pubout -out /opt/happyrelay/master/keys/release-signing.pub
chmod 0644 /opt/happyrelay/master/keys/release-signing.pub
```

分别签名和验证两种架构：

```bash
openssl dgst -sha256 -sign /opt/happyrelay/master/keys/release-signing.key -out /opt/happyrelay/master/packages/node_linux_amd64.sig /opt/happyrelay/master/packages/node_linux_amd64
openssl dgst -sha256 -sign /opt/happyrelay/master/keys/release-signing.key -out /opt/happyrelay/master/packages/node_linux_arm64.sig /opt/happyrelay/master/packages/node_linux_arm64
openssl dgst -sha256 -verify /opt/happyrelay/master/keys/release-signing.pub -signature /opt/happyrelay/master/packages/node_linux_amd64.sig /opt/happyrelay/master/packages/node_linux_amd64
openssl dgst -sha256 -verify /opt/happyrelay/master/keys/release-signing.pub -signature /opt/happyrelay/master/packages/node_linux_arm64.sig /opt/happyrelay/master/packages/node_linux_arm64
```

两次均输出 `Verified OK` 后发布：

```bash
install -m 0755 /opt/happyrelay/master/packages/node_linux_amd64 /opt/happyrelay/master/public/download/node_linux_amd64
install -m 0755 /opt/happyrelay/master/packages/node_linux_arm64 /opt/happyrelay/master/public/download/node_linux_arm64
install -m 0644 /opt/happyrelay/master/packages/node_linux_amd64.sig /opt/happyrelay/master/public/download/node_linux_amd64.sig
install -m 0644 /opt/happyrelay/master/packages/node_linux_arm64.sig /opt/happyrelay/master/public/download/node_linux_arm64.sig
install -m 0644 /opt/happyrelay/master/keys/release-signing.pub /opt/happyrelay/master/public/download/release-signing.pub
```

节点发布签名私钥与 HTTPS 私钥各有用途，都只保存在主控私有目录；公开下载目录中只有公钥、公开证书、程序及签名。

本流程不制作脚本安装用的离线包。用编辑器将 `/opt/happyrelay/master/public/download/happyrelay_config.json` 填为以下内容，避免页面列出尚未生成的离线包：

```json
{
  "clientScript": "/download/happyrelay-install.sh",
  "enableFunctions": [],
  "offlinePkgs": {}
}
```

静态下载文件发布后立即可用，不需要重启主控。可以检查下载入口：

```bash
curl --disable --cacert /opt/happyrelay/master/certs/master-ca.crt --fail --location --max-redirs 0 --head https://127.0.0.1:18888/download/node_linux_arm64
curl --disable --cacert /opt/happyrelay/master/certs/master-ca.crt --fail --location --max-redirs 0 --head https://127.0.0.1:18888/download/node_linux_amd64.sig
```

## 7. 节点：手动建立主控证书信任

在主控控制台打开“节点管理”，添加或选择对应的“隧道入口”“隧道出口”，取得该节点令牌；单端隧道改从左侧“单端隧道”页面创建和管理。隧道出口的连接地址需填写入口节点实际可达的地址，例如 `203.0.113.30:28888`；已有默认节点中的 `127.0.0.1` 也应按实际网络修改。

从本节开始，除明确标注的哈希查询外，命令都在**节点服务器**执行。创建目录：

```bash
install -d -m 0755 /opt/happyrelay/node/bin /opt/happyrelay/node/logs
install -d -m 0700 /opt/happyrelay/node/config /opt/happyrelay/node/certs /opt/happyrelay/node/keys /opt/happyrelay/node/systemd /opt/happyrelay/node/data/state /opt/happyrelay/node/packages
```

先在**主控服务器的可信终端**查看公开证书 SHA-256，并记下完整值：

```bash
sha256sum /opt/happyrelay/master/certs/master-ca.crt
```

再在**节点服务器**下载公开证书并查看 SHA-256：

```bash
curl --disable --insecure --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/certs/master-ca.crt https://203.0.113.10:18888/download/master-ca.crt
sha256sum /opt/happyrelay/node/certs/master-ca.crt
openssl x509 -in /opt/happyrelay/node/certs/master-ca.crt -noout -subject -dates -ext subjectAltName
```

**必须人工确认节点证书哈希与主控可信终端给出的哈希完全相同，且证书覆盖实际主控 IP，才继续。** 此处的 `--insecure` 仅用于取得待核对的公开证书；后续程序、公钥和签名下载均严格验证 TLS。

当前节点二进制没有 `--ca-cert` 启动参数。无环境变量的部署需要把核对后的证书导入 Debian / Ubuntu 系统信任库：

```bash
install -m 0644 /opt/happyrelay/node/certs/master-ca.crt /usr/local/share/ca-certificates/happyrelay-master.crt
update-ca-certificates
curl --disable --fail --location --max-redirs 0 --show-error https://203.0.113.10:18888/api/v1/system/info
```

最后一条命令不带 `--insecure` 或自定义 CA 参数，应成功返回健康信息。节点进程也会使用该系统信任库验证主控 HTTPS / WSS。

系统 CA 注册文件、systemd 注册链接属于操作系统接口；项目持有的原始证书、服务文件与业务数据仍在 `/opt/happyrelay` 下。

## 8. 节点：从主控下载、验签并安装

在**节点服务器**执行。先从已受信任的主控下载节点签名公钥：

```bash
curl --disable --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/keys/release-signing.pub https://203.0.113.10:18888/download/release-signing.pub
```

**arm64 节点**下载程序及签名：

```bash
curl --disable --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/packages/node https://203.0.113.10:18888/download/node_linux_arm64
curl --disable --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/packages/node.sig https://203.0.113.10:18888/download/node_linux_arm64.sig
```

**amd64 节点**改用：

```bash
curl --disable --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/packages/node https://203.0.113.10:18888/download/node_linux_amd64
curl --disable --fail --location --max-redirs 0 --show-error --output /opt/happyrelay/node/packages/node.sig https://203.0.113.10:18888/download/node_linux_amd64.sig
```

选择符合节点架构的其中一组，不要连续下载两组覆盖同一个暂存文件。验签并核对 ELF：

```bash
openssl dgst -sha256 -verify /opt/happyrelay/node/keys/release-signing.pub -signature /opt/happyrelay/node/packages/node.sig /opt/happyrelay/node/packages/node
od -An -tx1 -N6 /opt/happyrelay/node/packages/node
od -An -tu2 -j18 -N2 /opt/happyrelay/node/packages/node
```

要求签名输出 `Verified OK`，前六字节为 `7f 45 4c 46 02 01`，机器类型与第 1 节一致：arm64 为 `183`，amd64 为 `62`。全部符合后安装：

```bash
install -m 0755 /opt/happyrelay/node/packages/node /opt/happyrelay/node/bin/node
/opt/happyrelay/node/bin/node -version
```

节点只使用主控的下载入口，所有下载均拒绝重定向；无需下载或执行节点安装脚本。

## 9. 节点：手动运行并创建服务

### 9.1 先在前台确认接入

将 `REPLACE_WITH_NODE_TOKEN` 换成该节点自己的令牌。不同节点管理条目使用各自的令牌。

**隧道入口**：

```bash
/opt/happyrelay/node/bin/node -t REPLACE_WITH_NODE_TOKEN -u https://203.0.113.10:18888 -state-dir /opt/happyrelay/node/data/state
```

**隧道出口**：

```bash
/opt/happyrelay/node/bin/node -o -t REPLACE_WITH_NODE_TOKEN -u https://203.0.113.10:18888 -state-dir /opt/happyrelay/node/data/state -ws-port 28888 -tunnel-type quic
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
ExecStart=/opt/happyrelay/node/bin/node -o -t REPLACE_WITH_NODE_TOKEN -u https://203.0.113.10:18888 -state-dir /opt/happyrelay/node/data/state -ws-port 28888 -tunnel-type quic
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
cp -a /opt/happyrelay/master/config /opt/happyrelay/master/keys /opt/happyrelay/master/certs /opt/happyrelay/master/systemd /opt/happyrelay/master/backups/before-upgrade/
cp -a /opt/happyrelay/master/bin /opt/happyrelay/master/public /opt/happyrelay/master/VERSION /opt/happyrelay/master/backups/before-upgrade/
chmod 0600 /opt/happyrelay/master/backups/before-upgrade/data.db
```

下载新 Release 到新的暂存目录，按第 2 节校验、解包和替换主控程序、控制台、手册。保留现有 SQLite、配置、服务、TLS 证书及两种私钥；不再传 `-admin-pass`。启动主控并检查健康接口，再按第 6 节下载同版本的新节点程序，用**原有**签名私钥签名并发布。静态资源更新后如覆盖了分发 JSON，重新检查其下载列表。

若需要回退，先停服，成套恢复同一备份中的数据库、配置、程序和静态资源，再启动核验。

### 节点升级

在节点先按第 8 节下载新程序和签名到 `packages/` 并验签；复用原有可信公钥，不覆盖为来源未经确认的新公钥。确认版本和架构后：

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
| 节点下载出现 `curl (60)` 或连接提示证书不受信任 | 完成第 7 节哈希核对和系统信任导入；确认访问 IP 在证书 SAN 中 |
| 自签证书重新签发后节点掉线 | 重新取得并核对新证书、更新系统 CA 文件，执行 `update-ca-certificates`，再重启节点 |
| 下载返回重定向错误 | 当前资源应由主控直接返回；修正主控或前置代理，直接提供 `/download/` 文件 |
| `Verified OK` 未出现 | 核对主控公钥、程序、签名和版本；重新下载，验签成功前不安装 |
| `Exec format error` | 核对 `uname -m` 和 ELF 机器类型，下载正确架构 |
| 节点鉴权失败 | 核对主控 URL、对应节点令牌和 `-o`；重置令牌后同步修改服务文件并重启 |
| 出口在线但隧道不通 | 核对出口连接地址、隧道端口、TCP/UDP 协议、规则及双方防火墙 |
| 转发节点本机服务 | 使用 `127.0.0.1:端口`、`[::1]:端口` 或 `localhost:端口`；它们指向执行拨号的出口节点，直接转发时为入口节点 |
| 规则目标是私网地址，拨号被拒绝 | 按实际目标给承担拨号的节点添加 `-allow-targets`，例如 `-allow-targets 10.0.0.5/32`，随后重启服务 |
| 端口已被占用 | 前台进程应已用 Ctrl+C 停止；用 `ss -lntup` 检查，并确保只启动一个对应实例 |

完成部署后，主控持有 SQLite、TLS 私钥和节点签名私钥；节点持有自己的令牌、可信公开证书、公钥、程序及持久状态。程序启动仅依赖配置文件和命令行参数。
