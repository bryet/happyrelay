# 部署配置与升级

主控目录为 `/opt/happyrelay/master`：配置在 `config/config.yml`，管理员凭据在 `config/admin.env`，数据库在 `data/data.db`，备份在 `backups/`，密钥在 `keys/`。节点独立使用 `/opt/happyrelay/node`，配置、签名公钥和 journal 分别位于 `config/`、`keys/` 和 `data/state/`。

数据库仅支持 SQLite 文件路径或 `sqlite://`、`sqlite3://`、`file:` URI。配置以 `config.yml` 为唯一来源，修改后重启。非商业配置放在 `operations` 下，键包括 `site_info`、`site_notice`、`telegram-bot-config`、`device-offline-notify-config`、`auto_backup_config` 和 `metrics_config`。公开站点信息只返回必要字段。

```yaml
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
  metrics_config:
    enable: false
```

包含秘密的文件权限设为 `0600`。可用 `TELEGRAM_BOT_TOKEN`、`TELEGRAM_WEBHOOK_SECRET`、`METRICS_TOKEN` 覆盖秘密。站点主题可选 obsidian、infra、emerald、swiss。默认关闭公开注册。

初始化管理员使用 `ADMIN`、`ADMIN_PASS` 或 `-admin-pass`。本地维护工具 `maintenance -command account -database <DSN> -uid <UID>` 可修改封禁、角色和直接技术策略；改密通过 `MAINTENANCE_PASSWORD` 环境变量，避免命令历史存储密码。

升级前停写并取得一致数据库备份、配置和旧发布文件。执行 `maintenance -command check` 或 `dry-run`；随后 `archive -archive <私有文件>` 保存历史与 SHA-256，`apply -archive <文件> -export-config <新文件>` 展开 ACL 并导出配置。审阅并合并配置后启动验证。工具不覆盖现有生产配置。

数据清理须单独批准，备份与资金核对完成后才执行 `cleanup -approve-cleanup`，随后 `verify`。仅支持 SQLite；备份应取得包含 WAL 的一致状态，不能复制活跃主文件代替备份。失败后需依据归档与一致备份恢复。清理后旧二进制不能直接使用新库。恢复必须匹配数据库、配置、Master、Node 和静态资源版本。

用 `maintenance -command accounts -database <DSN>` 核对本机 UID、账号名、角色与封禁状态；输出不含凭据。
