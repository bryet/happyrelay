# Deployment Configuration and Upgrades

The Master uses `/opt/happyrelay/master`: configuration in `config/config.yml`, administrator credentials in `config/admin.env`, database in `data/data.db`, backups in `backups/` and keys in `keys/`. The Node independently uses `/opt/happyrelay/node`, with settings, signing keys and journals in `config/`, `keys/` and `data/state/`.

Only SQLite file paths and `sqlite://`, `sqlite3://` or `file:` URIs are supported.

`config.yml` is authoritative; restart after changes. The `operations` map accepts `site_info`, `site_notice`, `telegram-bot-config`, `device-offline-notify-config`, `auto_backup_config` and `metrics_config`. Public site metadata is restricted to necessary fields. Registration defaults to disabled. Styles are obsidian, infra, emerald and swiss.

```yaml
operations:
  site_info:
    title: happyrelay
    allow_register: false
    allow_single_tunnel: true
    register_captcha_policy: 0
    ui_style: obsidian
  site_notice: Welcome to happyrelay
  telegram-bot-config:
    enable: false
  auto_backup_config:
    enable: false
    interval_hours: 24
    keep_count: 7
  metrics_config:
    enable: false
```

Protect secret configuration with mode `0600`. Environment overrides include `TELEGRAM_BOT_TOKEN`, `TELEGRAM_WEBHOOK_SECRET` and `METRICS_TOKEN`.

Initialize administrators with `ADMIN`, `ADMIN_PASS` or `-admin-pass`. Use `maintenance -command account -database <DSN> -uid <UID>` locally for roles, bans and technical limits. Supply passwords through `MAINTENANCE_PASSWORD` rather than command arguments.

Stop writers and obtain consistent database/configuration/release backups. Run `check` or `dry-run`, then `archive -archive <private-file>` with SHA-256 and `apply -archive <file> -export-config <new-file>` to expand ACL and export configuration. Review and merge the export; production configuration is never overwritten.

Cleanup requires separate approval and financial reconciliation before `cleanup -approve-cleanup`, followed by `verify`. Only SQLite is supported. Backups must capture a consistent WAL state; copying an active database file is insufficient. Restore from matching archives and backups on failure. Old binaries cannot use the cleaned database; rollback must restore matching database, configuration and release artifacts.

Use `maintenance -command accounts -database <DSN>` to inspect local UIDs, names, roles and bans without exporting credentials.
