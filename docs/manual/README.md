# happyrelay 使用手册

happyrelay 是自托管的转发、隧道和节点运维系统。

运行文件统一位于 `/opt/happyrelay`，主控与节点分别使用 `master/` 和 `node/` 子目录。

- [账号、概览与个人资料](user/01-account-and-overview.md)
- [转发规则](user/02-forward-rules.md)
- [单端隧道与节点探针](user/03-single-tunnel-and-tools.md)
- [节点管理与技术 ACL](admin/02-device-groups-and-json.md)
- [节点部署与维护](admin/03-node-deployment-and-ops.md)
- [部署配置与升级](admin/04-deployment-config.md)

界面支持中文、英文和四种风格。左侧统一展示概览、转发规则、单端隧道、节点探针、节点管理和使用手册；节点管理仅对管理员显示。

点击右上角头像可进入个人资料或退出登录；个人资料仅提供修改密码。节点终端、紧凑探针和审计日志为辅助页面。涉及节点维护、技术 ACL 和部署配置的操作仍需管理员权限。
