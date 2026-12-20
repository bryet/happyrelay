# happyrelay 手动部署

主控和节点发布包都已包含程序、配置文件、所需目录和服务文件。将对应压缩包解压到 `/opt`，修改配置后即可启动。本文按 Debian / Ubuntu 和 systemd 编写。

## 准备

Release 仅提供主控包 `happyrelay-linux-amd64.tar.gz`、`happyrelay-linux-arm64.tar.gz`，以及节点包 `happyrelay-node-linux-amd64.tar.gz`、`happyrelay-node-linux-arm64.tar.gz`。`x86_64` 对应 `amd64`，`aarch64` 对应 `arm64`，主控和节点可以使用不同架构。

主控使用纯 HTTP。本指南默认主控和 Nginx 在同一台服务器，主控监听 `127.0.0.1:18888`，由你自己的 Nginx 对外提供 HTTPS。反代需转发 WebSocket，并把 `/download/` 路径转给主控。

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

## 部署节点

先在主控页面创建节点并取得令牌。下载节点对应架构的压缩包，直接解压到节点服务器的 `/opt`。以 amd64 为例：

```bash
tar -xzf happyrelay-node-linux-amd64.tar.gz -C /opt
```

打开随包提供的配置文件：

```bash
nano /opt/happyrelay/node/config/node.env
```

工作流已创建 `/opt/happyrelay/node` 的目录结构。填写主控 HTTPS 地址和该节点令牌。隧道入口设 `NODE_OUTBOUND="0"`。隧道出口和单端隧道设 `NODE_OUTBOUND="1"`。默认端口为 `28888`，默认协议为 `quic`。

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

节点启动脚本会读取 `config/node.env` 并启动压缩包内对应架构的程序。

## 在线安装失败

如果在线安装提示“未确认节点回连”，表示安装脚本没有观察到节点鉴权成功。它会在失败前输出本次启动日志。可以检查主控地址、节点令牌和 Nginx WebSocket 转发，也可以查看：

```bash
journalctl -u happyrelay-node.service -n 100 --no-pager
tail -n 100 /opt/happyrelay/node/logs/node.log
```

升级前备份主控数据库和节点 `/opt/happyrelay/node/data/state`，升级时保留原配置和状态目录。
