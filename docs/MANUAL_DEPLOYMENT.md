# happyrelay 手动部署

主控和节点发布包都带好程序、默认配置和启动服务文件。解压到目标目录后修改配置，再启动服务即可。本文按 Debian / Ubuntu 和 systemd 编写。

## 准备

选择与主控和节点各自架构相符的 Release 文件。`x86_64` 对应 `amd64`，`aarch64` 对应 `arm64`。主控和节点可以使用不同架构。

Release 提供主控包 `happyrelay-linux-amd64.tar.gz`、`happyrelay-linux-arm64.tar.gz`，节点包 `happyrelay-node-linux-amd64.tar.gz`、`happyrelay-node-linux-arm64.tar.gz`，以及独立节点二进制 `node_linux_amd64` 和 `node_linux_arm64`。

主控使用纯 HTTP。本指南默认主控和 Nginx 在同一台服务器，主控监听 `127.0.0.1:18888`，由你自己的 Nginx 对外提供 HTTPS。反代需转发 WebSocket，并把 `/download/` 路径转给主控。

## 部署主控

在主控服务器下载对应架构的 `happyrelay-linux-*.tar.gz`，解压到固定目录。以 amd64 为例：

```bash
mkdir -p /opt/happyrelay/master
tar -xzf happyrelay-linux-amd64.tar.gz -C /opt/happyrelay/master
```

压缩包已包含主控、配置文件 `config.yml`、前端、在线手册、节点程序和 systemd 服务文件。打开配置文件，按需修改数据库路径、监听地址和反代设置：

```bash
nano /opt/happyrelay/master/config.yml
```

由本机 Nginx 反代时，保留默认的 `listen: "127.0.0.1:18888"`、空的 `tls-cert` 和 `tls-key`，并保留 `trusted-proxies` 中的 `127.0.0.1`。

首次启动时设置管理员密码：

```bash
cd /opt/happyrelay/master
chmod 0600 config.yml
./start-master.sh -admin-pass '替换为管理员密码'
```

看到主控启动成功后按 Ctrl+C 停止前台进程，再启用压缩包内的 systemd 服务：

```bash
install -m 0644 /opt/happyrelay/master/happyrelay-master.service /etc/systemd/system/happyrelay-master.service
systemctl daemon-reload
systemctl enable --now happyrelay-master.service
```

主控本机健康检查地址为 `http://127.0.0.1:18888/api/v1/system/info`。外部浏览器和节点使用你的 Nginx HTTPS 域名。Nginx 证书由节点系统 CA 信任库校验，不需要单独部署主控证书文件。

主控发布包已把两种节点程序放入 `public/download/`，页面在线安装命令可以直接使用。

## 部署节点

先在主控页面创建节点并取得节点令牌。在节点服务器下载匹配架构的 `happyrelay-node-linux-*.tar.gz`，解压到固定目录。以 amd64 为例：

```bash
mkdir -p /opt/happyrelay/node
tar -xzf happyrelay-node-linux-amd64.tar.gz -C /opt/happyrelay/node
```

打开随包提供的配置文件：

```bash
nano /opt/happyrelay/node/config/node.env
```

填写主控 HTTPS 地址和该节点令牌。入口节点设 `NODE_OUTBOUND="0"`。隧道出口和单端隧道设 `NODE_OUTBOUND="1"`，并按需修改隧道端口和协议。默认端口为 `28888`，默认协议为 `quic`。

```bash
NODE_TOKEN="替换为节点令牌"
MASTER_URL="https://替换为主控域名"
NODE_OUTBOUND="0"
HAPPYRELAY_WS_PORT="28888"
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

节点包中的 `start-node.sh` 读取 `config/node.env` 并启动对应架构的节点程序。Release 也保留独立节点二进制，供自行安排文件布局的手动部署使用。

## 在线安装失败

如果在线安装提示“未确认节点回连”，表示程序下载完成后，安装脚本没有观察到节点鉴权成功。查看 `journalctl -u happyrelay-node.service` 中的节点错误，重点核对主控 HTTPS 地址、节点令牌和 Nginx WebSocket 转发。

新版在线安装脚本会在失败前输出本次启动日志。旧脚本只显示通用提示时，可运行以下命令查看日志：

```bash
journalctl -u happyrelay-node.service -n 100 --no-pager
tail -n 100 /opt/happyrelay/node/logs/node.log
```

升级前备份主控数据库和节点 `/opt/happyrelay/node/data/state`，升级时保留原配置和状态目录。
