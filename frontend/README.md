# HyperRelay Console

自托管网络转发、隧道与节点运维系统。保留身份鉴权、2FA、多用户所有权隔离、节点控制、可靠原始流量计量、备份、审计与监控。

左侧统一导航：概览、转发规则、单端隧道、节点探针、节点管理和使用手册。节点管理按管理员权限显示；个人资料和退出登录位于右上角头像菜单。使用手册统一提供中文和英文版本。

参见 [使用手册](../docs/manual/README.md) 和 [去商业化执行报告](../docs/COMMERCIAL_FEATURE_REMOVAL_REPORT.md)。配置由 config.yml 管理；旧库须先用离线维护工具归档并迁移 ACL。

验证：`go test ./...`、`go build ./cmd/master ./cmd/node ./cmd/maintenance`、`npm --prefix frontend ci`、`npm --prefix frontend run build`、`node docs/manual/build_site.mjs`。
