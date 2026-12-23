# happyrelay 跟进 HyperRelay 的升级计划与逐文件对照

> 本文记录 v1.0.9 阶段的历史差异。后续请从 [v1.1.0 接入记录](HYPERRELAY_V1.1.0_DIFF.md) 继续核对。旧规则级出口端口已移除，改用出口实例公网地址。入口只使用本机监听端口，后续合并请跳过上游入口端口映射。

基准版本为 HyperRelay **v1.0.9**，目标快照为 happyrelay **2273a92**。核对日期为 2026-12-23。本文用于将后续原版修复移入 happyrelay，保留当前单账号面板、节点和部署行为。

**下次升级从[第 2 节](#upgrade)开始。** 先算旧原版与新原版之间的增量，再到[第 4 节](#files)按路径查找修改原因和验收项。遇到删除、测试、依赖或完全相同的文件，可在[全量文件索引](HYPERRELAY_V1.0.9_FILES.csv)中按任一侧相对路径搜索。发布前请检查[第 3 节](#checks)的现有差异，尤其是在线更新和下载目录。

| 需要查什么 | 直接查看 |
| --- | --- |
| 版本依据、相同范围、统计口径 | [1　基线和文件范围](#scope) |
| 新版变化落在哪些本地文件 | [2　升级步骤与只读筛选脚本](#upgrade) |
| 当前哪些行为不能直接照搬、哪些需实测 | [3　优先核对项](#checks) |
| 哪个文件改了什么 | [4　修改、新增及改名](#files) · [5　导入和排版](#imports) |
| 哪些路径已迁移、删除，原有测试去哪了 | [6　迁移与裁剪](#removed) |
| 何时可以发布、失败怎样回退 | [7　回归与回退](#acceptance) |

<a id="scope"></a>
## 1. 基线和文件范围

| 对象 | 提交或文件树 |
| --- | --- |
| 原版目录 `HyperRelay-v1.0.9/` 的 `v1.0.9` | `a936f1817515509f2e24859326cb638fb225eb1a` |
| 修改版历史中的等价起点 | `2a7103d2303b7cfdae83099d45d030848d9de43d` |
| 两个起点共同的 Git tree | `bd2aa4b3473f23486e23e8f18e02367198a780a2` |
| 修改版目录 `happyrelay/` 的 `main` 快照 | `2273a924df0e8aec509ba77b38b87fe2f35af12b` |

两个 HEAD 的可达历史没有相同提交 ID，但上表两个起点的根 tree 完全相同，包含文件名、内容和 Git 文件模式。可在 happyrelay 内直接查看这 **19 个提交**的累计差异，无需合并两套历史。统计冻结在上述提交，未计入本次生成的计划和索引。

### 1.1 总量与相同部分

按相同路径比较，原版 **4,829** 个文件，修改版 **1,054** 个。共有 **829** 个同名路径，其中 **664** 个逐字节相同，**165** 个有变更。两边所有受跟踪文件的工作区内容均重新读取并与 Git blob 核对，未见偏差。对二进制、预编译资源和实验数据按内容与用途核对，未逐条重放历史实验。

| 目录 | 原版 | 修改版 | 同名相同 | 同名修改 | 仅原路径 | 仅新路径 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 根文件及 `.github/` | 13 | 9 | 1 | 8 | 4 | 0 |
| `cmd/` | 5 | 3 | 0 | 3 | 2 | 0 |
| `internal/master/` | 162 | 82 | 7 | 64 | 91 | 11 |
| `internal/node/` | 58 | 31 | 5 | 26 | 27 | 0 |
| `pkg/` | 211 | 96 | 55 | 39 | 117 | 2 |
| `frontend/` | 47 | 27 | 4 | 20 | 23 | 3 |
| `public/` | 735 | 597 | 592 | 2 | 141 | 3 |
| `scripts/` | 349 | 8 | 0 | 2 | 347 | 6 |
| `docs/` | 2,967 | 4 | 0 | 1 | 2,966 | 3 |
| `node-rs/` | 23 | 0 | 0 | 0 | 23 | 0 |
| `release/` | 24 | 0 | 0 | 0 | 24 | 0 |
| `third_party/` | 235 | 0 | 0 | 0 | 235 | 0 |
| `deps/` | 0 | 197 | 0 | 0 | 0 | 197 |
| **合计** | **4,829** | **1,054** | **664** | **165** | **4,000** | **225** |

按 `git diff -M50%` 归并路径后，**198 个原样迁移、1 个改名并修改、165 个同名修改、26 个新增、3,801 个删除**，共 4,191 项差异。4,000 和 225 各扣除同一批 199 个迁移路径即可得到 3,801 和 26。文本差异为新增 10,418 行、删除 1,116,828 行，其中单是被移除的 `docs/` 文件就有 976,707 行。大量差异来自历史资料、构建产物和测试。

- **应用 Go 源码**只算 `cmd/`、`internal/`、`pkg/` 下非测试 Go 文件。原版 225 个，修改版 199 个，66 个完全相同，129 个同名修改，30 个移除，4 个新增。129 个中有 52 个仅导入或排版调整，其余 77 个也包含注释、常量和配置键变化。
- **相同的运行基础**包括 `pkg/resource/`、`pkg/pool/` 中保留的非测试实现、`pkg/protocol/plan.go`、`pkg/meter/counters.go`、`pkg/relay/relay.go`、`pkg/terminal/session.go`、节点文件锁与磁盘空间检测、主控限频和浏览器策略。入口、调用条件和测试范围仍需一起核对。
- **其他完全相同文件**包括 `LICENSE`、地区库 `internal/master/geoip/country.mmdb.gz`、前端 `src/Announcement.tsx`、`src/main.tsx`、`tsconfig.json`、`vite.config.js`，以及 `public/favicon.ico` 和 591 个 `public/assets/vendor/` 文件。依赖目录另有 197 个原样迁移文件。
- **本机忽略项**为 happyrelay 的 `frontend/node_modules/` 6,386 项、`dist/` 1,268 项、`frontend/dist/` 3 项、`docs/manual/site/` 8 项，合计 7,665 项。它们与 `.git/` 均不计入源码差异。原版受跟踪的同类站点成品仍按原路径列入。现存两份主控压缩包的 `VERSION` 为 `v-test`，含当前工作流未打包的 `maintenance`，其中安装脚本、CLI 和证书脚本也与当前源码不同。验收时从新提交重新构建。

索引共 **4,855 行数据**，包含每项的两侧路径、状态、增删行数、变更前后说明、升级动作、最后涉及该路径的本地提交及完整 blob ID。缺失的一侧留空，二进制增删行显示 `-`。末两列按文件提取 Go 函数、方法和类型的声明名差集，供检索使用，无法体现函数体、签名或同名接收者差异。`最后涉及提交` 反映该路径最后一次变化，完整演变需看 `git log`。

### 1.2 复核已有改动

以下命令均从 `happyrelay/` 根目录执行。固定两端提交可以防止后来新增的文档或代码混入本次统计。

```bash
base=2a7103d2303b7cfdae83099d45d030848d9de43d
fork=2273a924df0e8aec509ba77b38b87fe2f35af12b
git rev-parse "$base^{tree}"
git -C ../HyperRelay-v1.0.9 rev-parse 'v1.0.9^{tree}'
git diff -M50% --shortstat "$base" "$fork"
git diff -M50% --name-status "$base" "$fork" | cut -f1 | sort | uniq -c
git log --reverse --oneline "$base..$fork"
git diff "$base" "$fork" -- internal/master/service/plan_compile.go
git log --oneline "$base..$fork" -- internal/master/service/plan_compile.go
```

| 历史位置 | 追溯用途 |
| --- | --- |
| `a7b4018`、`06cb938` | 初轮裁剪、改名、兼容路径处理 |
| `be3ce28`、`36975c4`、`ad1d15d`、`98ea303` | 发布触发、部署流程、NAT 及相关改动 |
| `83138c1` | 大批历史资料、测试和资源裁剪 |
| `0258351` 至 `9c7826a` 共七次提交 | 在线安装、包布局、脚本和依赖目录的多轮调整 |
| `e43ed26`、`d2eff22`、`c9d73a8`、`3765596`、`2273a92` | API 文档、移除 Telegram、继续精简单账号和商业逻辑、旧配置清理、备份恢复 |

历史记录中的中间方案可能已被后续提交覆盖。例如 `be3ce28` 提到手动触发，当前工作流同时接受 `v*` 标签和手动触发。旧[商业功能移除计划](COMMERCIAL_FEATURE_REMOVAL_PLAN.md)中的 `/admin` 兼容、单端自动迁移、备用组和签名更新等表述也需要以当前源码复核。

<a id="upgrade"></a>
## 2. 下一次原版更新怎么做

1. **固定三个版本。** 保存上一次已吸收的原版、待跟进的原版、修改版当前提交。先看 `git status --short`，所需本地改动应有独立快照。下面的脚本只读提交树，未提交的文件不会参与分类。工作区干净后可用 `git switch -c sync/hyperrelay-版本号` 建独立同步分支，替换示例版本号。
2. **先查上游增量。** 如果新仓库包含两个版本，用 `git -C "$NEW_REPO" diff -M50% --name-status v1.0.9 "$NEW_REF"` 先识别上游重命名。两份快照分属不同仓库时，直接运行下面的脚本。第一次旧基线可用 happyrelay 自己的 `2a7103d`。
3. **根据路径选做法。** 同内容文件优先接入原版增量，检查调用方；导入调整按第 5 节处理。双方都改过的文件，将上游修复逐段移进本地实现。被裁剪的文件先查功能是否移到了别处。上游新增文件应检查依赖、接口和测试；上游删除的文件先查本地引用。新增重名和上游重命名必须复核，避免误删本地实现。
4. **分组提交。** 建议依次合并依赖和构建、配置与模型、身份及 API、节点计划与协议、计量及备份、前端、发布脚本。跨层改动按可编译的一组提交。每组记录来源提交、保留的本地差异和验证结果。
5. **验证并推进基线。** 完成第 7 节后，记录已吸收的上游提交、对应的本地提交、未采用变更及理由。下一次 `OLD_REPO` 和 `OLD_REF` 指向这次验收通过的上游快照。若只挑选部分修复，继续保留未处理清单，以免下次漏掉。此索引保留为 v1.0.9 快照，按版本另存新版对照并更新路径映射。

### 2.1 只读筛选脚本

在 happyrelay 根目录复制整段。默认值以当前相同的 v1.0.9 文件树自检，输出应为 0。实际升级时把 `NEW_REPO` 改为新版原版仓库路径，`NEW_REF` 改为该仓库的标签或完整提交。两侧均需为可读的 Git 仓库，使用相同的对象哈希格式。脚本不写文件、不切换分支、不联网。

```bash
export OLD_REPO=. OLD_REF=2a7103d2303b7cfdae83099d45d030848d9de43d
export NEW_REPO=../HyperRelay-v1.0.9 NEW_REF=HEAD
python3 - <<'PY'
from collections import Counter
import os, subprocess

def tree(repo, ref):
    raw = subprocess.check_output(['git', '-C', repo, 'ls-tree', '-rz', ref])
    result = {}
    for entry in raw.split(b'\0'):
        if entry:
            meta, path = entry.split(b'\t', 1)
            result[os.fsdecode(path)] = meta  # 模式、对象类型、blob ID
    return result

base = tree(os.environ['OLD_REPO'], os.environ['OLD_REF'])
new = tree(os.environ['NEW_REPO'], os.environ['NEW_REF'])
local = tree('.', 'HEAD')
remap = {
    'scripts/release/hyperrelay.sh': 'scripts/release/happyrelay.sh',
    'public/download/hyperrelay_update.json': 'public/config/happyrelay_update.json',
    'public/download/hyperrelay_config.json': 'public/config/happyrelay_config.json',
    'public/download/hyperrelay-install.sh': 'public/download/happyrelay-install.sh',
}
counts = Counter()
for path in sorted(base.keys() | new.keys()):
    old, next_version = base.get(path), new.get(path)
    if old == next_version:
        continue
    dest = remap.get(path, path)
    if path.startswith('third_party/'):
        dest = 'deps/' + path.split('/', 1)[1]
    here = local.get(dest)
    if here == next_version:
        action = '已一致' if here else '双方已删'
    elif old is None:
        action = '新增重名，手工核对' if here else '上游新增，检查是否需要'
    elif next_version is None:
        action = '上游删除，检查替代实现和引用'
    elif here is None:
        action = '本地已裁剪，审阅修复能否复用'
    elif here == old:
        action = '可优先移植，检查接口与模块名'
    else:
        action = '双方均改，逐段合并'
    counts[action] += 1
    print(action, path, dest, sep='\t')
print('上游变化路径数', sum(counts.values()), dict(counts))
PY
```

脚本按上游路径比较，重命名可能显示为一删一增。上游如把 `third_party/` 迁到新目录，或变更安装脚本名称，应同步修改映射。若本地新增了独立功能，如 `panel_backup.go`，上游没有同名改动时不会出现在结果里，仍需从依赖它的模型、路由和流量逻辑反向检查。

**用实际历史验证过的例子。** 在默认设置下把 `OLD_REF` 临时改为 `4e31660`，它与原版 v1.0.8 文件树一致。对照 v1.0.9 可得到 12 条变化，含 8 个手册文件、已裁剪的 `internal/master/service/multi_node_test.go` 和 3 个双方修改的文件。后三个分别为 `internal/master/service/node_manager.go`、映射后的 `public/download/happyrelay-install.sh` 和 `scripts/release/offline.sh`。本次应查可信反代下的 HTTPS 能力、对应测试和安装开关。该历史增量已经包含在当前基线，勿重复移植。

### 2.2 查看一个文件的三份内容

以下示例沿用上面的四个变量，适用于双方都存在的文本文件。对迁移文件分别填写 `up_path` 和 `local_path`。可先看差异，再用 `git merge-file -p` 预览合并结果。若出现冲突标记，应人工逐段处理。下面预览只在临时目录写三个副本，退出时自动清理。

```bash
up_path=internal/master/service/plan_compile.go
local_path=internal/master/service/plan_compile.go
(
  set -e
  scratch=$(mktemp -d)
  trap 'rm -f "$scratch/old" "$scratch/new" "$scratch/local" && rmdir "$scratch"' EXIT
  git -C "$OLD_REPO" show "$OLD_REF:$up_path" > "$scratch/old"
  git -C "$NEW_REPO" show "$NEW_REF:$up_path" > "$scratch/new"
  git show "HEAD:$local_path" > "$scratch/local"
  git diff --no-index -- "$scratch/old" "$scratch/new" || test "$?" -eq 1
  git merge-file -p --diff3 -L happyrelay -L old-upstream -L new-upstream \
    "$scratch/local" "$scratch/old" "$scratch/new"
)
```

举例说，原版若调整出口健康检查，要同时查看 `resolveOutboundBackends`、`compileRulePlanForNodes` 和 `compileTunnelPolicyForNodes`。接入健康检查修复后，确认同组权重仍生效、映射端口覆盖所有候选地址、已退役的 `fallback_group` 和链式授权没有重新进入计划。

<a id="checks"></a>
## 3. 升级前优先核对的行为

### 3.1 API、配置和数据

`internal/master/router/router.go` 内按 HTTP 方法和完整路径计数，`/api/v1` 下显式注册 **151 → 61** 项。42 项方法与路径相同，109 项仅原版有，19 项仅修改版有。其中 15 项从 `/admin` 对应到 `/panel`，另 4 项为新增。数量包含 WebSocket 的 GET 注册，不含静态资源。相同路径仍可能改变权限或响应。当前接口细节见 [API_REFERENCE.md](API_REFERENCE.md)。

| v1.0.9 | happyrelay | 合并时检查 |
| --- | --- | --- |
| `/admin/devicegroup*` 和部分 `/user/devicegroup*` | `/panel/devicegroup*` 共 12 项 | 保留节点列表、写入、令牌、排序、流量、规则状态和文件夹，旧别名返回 404 |
| `/admin/audit_logs`、`/admin/backup/list`、`/admin/backup/now` | 相同后缀改用 `/panel` | 审计过滤参数为 `actor`，数据库热备与 JSON 备份分开 |
| 无对应接口 | `POST /user/change_username`、`POST /panel/backup/export`、`POST /panel/backup/restore`、`POST /system/node/kick/offline/:handle` | 检查全会话撤销、恢复事务和单实例离线清理 |
| `/user/forward*`、`/user/2fa/*`、`/client/ws`、`/client/config_v2` | 保留 | 规则归当前会话账号。2FA 设置接口仍在，资料页只有改名和改密。`/client/config` 别名已移除 |
| 注册、验证码、Telegram 找回、通知、支付、商城、返佣、续费、代管、拨测及管理 KV | 删除相应路由 | 未知 API 应返回 HTTP 404。保留接口的未登录响应可能是 HTTP 200 加业务码 401 |
| `/metrics`、`/tz.html`、`/tz2.html`、旧根页面 | 前三者 404，根页面跳转 `/console/` | 避免旧页面、旧 bundle 和 SPA 回退掩盖错误 |

**单账号与迁移。** 原版的 `Order`、`UserGroup`、`Plan`、`RedeemCode`、`AffiliateLog`、`UserNotificationSetting`、`ChainOutbound` 退出模型列表。`User` 不再声明管理员、套餐、余额、邀请、流量额度和 Telegram 等字段。`DeviceGroup` 去掉倍率、组等级和备用组，`ForwardRule` 去掉计费余数。审计列由 `admin_id/admin_username` 变为 `actor_id/actor_username`。`AutoMigrate` 不代表旧数据已经完成转换。当前代码没有把旧多账号、旧节点类型和旧审计记录统一转换为新结构的流程。对已有 happyrelay 做源码升级时保持现有 UID、节点 ID、令牌和规则归属；原版旧库应先在隔离副本上检查和制定迁移方案。

**启动与配置。** 首次创建时使用 `PANEL_USER` 和 `PANEL_PASS` 或主控 `-panel-pass`。用户名默认为 `admin`。安装器参数是 `--panel-user` 和 `--panel-pass`，环境变量是 `HAPPYRELAY_PANEL_USER`、`HAPPYRELAY_PANEL_PASS`。已有账号重启时保留用户名，显式重置密码会清除会话。`-bootstrap-only` 仍会执行数据库迁移和初始化，不能当只读检查使用。

`operations` 仅读取 `site_info`、`site_notice`、`device-offline-notify-config`、`auto_backup_config` 四个键，修改文件后重启。Redis 仍可选。`config.example.yml` 给出 `127.0.0.1:18888` 和 operations 示例；`install.sh` 默认 HTTP 新装写 `0.0.0.0:18888`，域名模式写 `127.0.0.1`，生成的最小配置省略 operations。上线前检查实际监听范围、HTTPS 终止位置和可信反代列表。

### 3.2 高耦合改动要一起验收

| 场景 | 需要同时成立的条件 |
| --- | --- |
| NAT 公网映射 | 例如用户访问入口 `12000`，出口隧道在 `28888` 监听，公网映射为 `41000 → 28888`。规则 `tunnel_public_port=41000` 只改入口拨往出口的端口，包括所有 `TunnelBackends`。入口业务监听、出口共享监听及业务目标端口保持原值。清空后按原地址连接，直转不应用映射。 |
| 双类型与多实例 | 保留 `in/out`、直转策略、出入口配对、同组多实例健康选择和加权。单端、链式、仅监控和跨组备用已退出。组内部分实例离线与全组权重为零需分别验证。 |
| 目标地址 | 回环指向实际拨号节点。经出口时指向出口本机，直转时指向入口本机。显式阻断和主控受保护地址优先。检查具体端口的私网例外、DNS 及 IPv4/IPv6。 |
| 控制和隧道 | 控制 URL 校验放宽，HTTP/WS 会明文传输控制信息，生产部署优先 HTTPS。业务 HTTP/WS 隧道另受私网信任开关约束。终端和更新仍有 Linux、HTTPS 和能力开关等条件。ALPN、签名消息标签及浏览器 WebSocket 子协议已改名，不能预设新旧两版互通。 |
| 探针 | 断开在线连接与清理离线展示记录的操作分开。手动清理不删节点、规则和流量。心跳或重连可恢复展示。旧 LookingGlass 消息仍有类型定义，节点仅明确拒绝。 |
| 计量 | 原始字节保留在规则、节点及 `user_raw_traffic`、`node_traffic` 日统计中。`forwarded_bytes` 由当前规则计数求和。保留 journal、ACK、去重和水位。显式 state-dir 直接使用该目录，默认按主控地址与组 ID 派生子目录。升级前定位实际目录，不能只凭默认值推断。 |
| 备份 | SQLite 热备覆盖整库。面板 JSON v1 包含节点令牌、规则、文件夹关系、统计、计量所有者和流进度。导出先结清待入账批次。恢复把数据归到当前账号，覆盖业务数据并清空收件箱，同一计量所有者合并确认水位，提交后清理连接再下发。账号、会话、审计、主控配置和节点本地 journal 不通过 JSON 恢复。备份文件应按敏感数据保管。 |

### 3.3 当前源码与发布包之间的待验证项

下面依据工作流、Go 和 Shell 调用关系整理，尚未进行真实安装、跨机器联调或线上更新。它们属于当前快照的情况，升级时应将修复与保留现有定制分开记录。

| 优先检查 | 依据与影响 | 发布前验证 |
| --- | --- | --- |
| 节点在线更新 | `.github/workflows/release.yml` 与 `install.sh::sync_node_downloads` 只留下安装脚本和两个节点压缩包。`pkg/protocol/maintenance.go::NodeReleaseName`、主控 `publishedNodeDigest` 和节点 `installNodeRelease` 仍要求 `node_linux_amd64` 或 `node_linux_arm64` 裸文件。按此布局无法直接满足读取要求。 | 分别验证下载安装和面板更新。统一包格式与摘要对象，确认新进程实际回连、BootID 变化、摘要匹配和任务成功。 |
| 更新来源与重启 | 原版有签名验证，当前安装链不再沿用，远程更新使用 HTTPS 和任务摘要，已去独立签名与 ELF 架构检查。手动包 `node.env` 默认关闭更新，服务为 `on-failure`。在线脚本新装默认打开更新，生成服务时使用 `always`。 | 单独确认发布来源、架构与完整性验证；手动部署启用维护后验证正常退出能否拉起。不能把安装器回连成功当作 OTA 成功。 |
| 部署弹窗的分发配置 | `NodePages.tsx` 请求 `/config/happyrelay_config.json`，工作流也会复制该文件。当前 Gin 路由没有挂载 `/config`，无额外静态映射时可能收到根 HTML。 | 同时检查响应类型和 JSON 中的 `nodePkgs`。离线下载链接和默认命令另有生成逻辑，不能只测它们。 |
| 离线流程 | `offline.sh` 期望同目录有 `happyrelay-install.sh` 和 `node`。工作流把它放在主控包根，安装脚本在 `public/download/`，节点包的程序在 `bin/node`。控制台的离线命令也仍从主控下载脚本。 | 分别验证本地 `--tarball`、手动解压和完全断网安装，不假定离线包装脚本开箱可用。 |
| 自签 CA | `cert.sh` 自签流程生成 `public/download/master-ca.crt`，主控安装最后调用的 `sync_node_downloads` 会清理三项名单之外的文件。 | 自签新装和升级后分别核对 CA 下载、证书信任、HTTPS 回连及后续续期。 |
| 主控目录 | 解压包及 `start-master.sh` 使用 `master/master` 和 `master/config.yml`。安装器使用 `master/bin/master` 和 `master/config/config.yml`，均位于 `/opt/happyrelay/` 下。 | 按现有部署方式核对 systemd 的 ExecStart、配置和数据路径。手动布局不能直接假定被脚本识别为可原地升级。 |

<a id="files"></a>
## 4. 修改、新增及改名文件逐项对照

下表共 **140 项**，包括 113 个单独说明的同名改动、26 个 Git 新增文件和 1 个改名后继续修改的脚本。文件名均为修改版仓库相对路径。`M` 为同名修改，`A` 为新增，`R061` 为 Git 估算相似度 61% 的改名。每组可按文件名检索，精确行数和提交见 CSV。

[工程、依赖与启动](#group-1) · [主控路由、身份与审计](#group-2) · [节点、规则和下发计划](#group-3) · [探针、终端和远程更新](#group-4) · [计量、持久化与备份](#group-5) · [节点、转发和隧道](#group-6) · [控制台与静态资源](#group-7) · [安装、发布和文档](#group-8) · [当前保留的自动化测试](#group-9)

<a id="group-1"></a>
### 4.1 工程、依赖与启动（19 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `.gitattributes` | 指定 Dockerfile 和脚本换行 | 删除 Dockerfile 条目，保留 sh、yml、yaml 的 LF | 保持脚本可在 Linux 运行 |
| M `.gitignore` | 保留原版工程约定 | 忽略 dist、前端与手册生成目录、节点包、密钥、数据库等 | 核对新产物和本地配置边界 |
| M `README.md` | 完整原版使用与发布说明 | 改写为单账号、双节点类型、构建、备份和安装说明 | 同发布包和手册一起更新 |
| M `go.mod` | 模块 hyperrelay，两个 replace 指向 third_party | 模块 happyrelay，replace 指向 deps，去 MySQL 和 go-captcha，uuid 改间接，go-proxyproto、x/net、x/sys 改直接 | 对齐上游版本与本地补丁 |
| M `go.sum` | 含原版驱动及验证码依赖校验记录 | 随模块图清理校验记录 | 按合并后的 go.mod 核对 |
| M `config.example.yml` | 相对路径、代理列表空、Redis 开启示例 | 绝对路径、信任本机代理、默认关闭 Redis，增加 operations 示例 | 区分示例和安装器生成值 |
| M `cmd/master/main.go` | 当前目录配置、admin-pass、MIGRATE=1，启动自动续费和 Telegram | 使用 apppath、panel-pass 和 bootstrap-only，保留自动热备、观测和聚合，启动离线清理 | 核对首次建库与重启 |
| M `cmd/node/main.go` | HYPERRELAY_*、部分 NYANPASS_*、Rust worker 和发布公钥选项 | 使用 HAPPYRELAY_*，移除 Rust 与公钥接线，保留资源限制、迁移、重启请求 | 与 node.env、安装器同步 |
| A `pkg/apppath/paths.go` | 路径散落各处 | 集中定义 /opt/happyrelay 下的 master、node 和 Windows 驱动器路径 | 与服务单元及脚本逐项核对 |
| A `pkg/storage/sqlite.go` | 主控内部分支选择驱动 | 统一 SQLiteDSN 和 SQLiteFilePath，区分本地文件、内存和 file: URI，拒绝其他数据库协议 | 覆盖路径解析、磁盘检查与热备 |
| M `internal/master/config/config.go` | 原版数据库与静态目录默认值 | 改默认路径，读取 operations 并限制四个键，校验 SQLite、部分敏感配置权限和代理地址 | 对照 config_service.go |
| M `internal/master/model/db.go` | 支持 MySQL、SQLite 与本地文件 | 只打开 SQLite，沿用单连接，记录可解析的文件绝对路径 | 保留 AutoMigrate 和计划准入回调 |
| M `internal/master/model/models.go` | 多用户、商业、通知、链式模型及旧审计列 | 缩小 User、DeviceGroup、ForwardRule，删除七类模型，审计改 actor 字段 | 逐列核对新库和旧库副本 |
| M `internal/master/model/bootstrap.go` | 管理员、用户组、三类默认节点、套餐和 KV 种子 | 首次事务创建唯一账号及归属该账号的一入一出，拒绝多账号和被禁账号，已有账号不补种 | 空备份重启仍应为空 |
| M `internal/master/service/config_service.go` | 数据库 KV 读写、缓存及商业配置 | 从 operations 或默认值读取，PutKV 返回配置文件管理提示，保留四种界面风格校验 | 新配置需同步白名单和重启说明 |
| M `internal/master/service/diagnostics.go` | 读取 hyperrelay:database-file | 读取 happyrelay:database-file | 随 db.go 同步磁盘诊断 |
| M `internal/master/service/traffic_admission.go` | 流量准入读取原版数据库路径键 | 改读 happyrelay:database-file | 保持磁盘余量检查生效 |
| M `pkg/diagnostics/diagnostics.go` | HYPERRELAY_DIAGNOSTICS | HAPPYRELAY_DIAGNOSTICS | 同步诊断环境变量 |
| A `internal/master/geoip/NOTICE` | 原版用 README.md 说明数据来源 | 单列 DB-IP 归属、许可、版本与摘要，数据库内容相同 | 更新数据时同步声明 |

<a id="group-2"></a>
### 4.2 主控路由、身份与审计（10 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `internal/master/router/router.go` | 用户和管理员分组，商业、注册、拨测、指标和旧别名 | 改为 /user、/panel 和系统接口，移除旧路由，增加资料、备份及单条清理，未知 API 返回 HTTP 404 | 比对方法、路径、鉴权和静态资源 |
| M `internal/master/middleware/auth.go` | 支持旧明文凭据、AdminRequired、原状态子协议 | 仅 bcrypt，统一会话鉴权，状态协议 happyrelay-status | 与登录、探针浏览器端同改 |
| M `internal/master/api/auth.go` | 注册、验证码、通用列更新和代改密码等 | 新增当前账号改名，改密只作用于自己，登录保留 TOTP 挑战 | 核对参数、错误码和重新登录 |
| M `internal/master/service/user_service.go` | 多用户注册管理、邀请、套餐及到期数据 | 登录检查唯一账号，12 小时会话，改名改密与全会话注销同事务，汇总原始流量 | 保留并发登录时复核和技术限制 |
| M `internal/master/api/totp.go` | 含管理员重置及 Telegram 找回接口 | 保留本人设置、启用和禁用 2FA | 核对 /user/2fa 路由 |
| M `internal/master/service/totp_service.go` | 含管理员代重置、Telegram 验证码 | 保留 TOTP 与恢复码，签发方默认 happyrelay | 测试二次登录与恢复码 |
| M `internal/master/api/kv.go` | 登录后可读 Telegram Bot 元数据 | 游客读 site_info，登录后还可读 site_notice，写处理器未挂路由 | 校验未知键被拒绝 |
| M `internal/master/api/admin.go` | 多类资源的管理端排序 | HandlePanelReorder 只处理节点排序并传递错误 | 保留面板节点排序接口 |
| M `internal/master/api/audit.go` | 管理员写操作，按 admin 检索 | 按面板操作者记录，actor 检索，跳过备份正文 | 验证审计范围与敏感内容排除 |
| M `internal/master/service/audit_service.go` | AdminID、AdminUsername 及 admin_username 过滤 | ActorID、ActorUsername 和 actor_username 过滤 | 同步模型、查询及 UI |

<a id="group-3"></a>
### 4.3 节点、规则和下发计划（19 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `internal/master/model/config_device_group.go` | 支持入口、站点出口、单端、链式和仅监控 | 只保留入口与站点出口及其别名，空类型默认入口，拒绝未知类型和 chain 配置 | 与 NodeTypes 和写入校验对齐 |
| M `internal/master/api/device_group.go` | 按用户、管理员或目标 UID 区分节点请求 | 交给当前会话的节点管理服务 | 核对重置令牌、列表和排序 |
| M `internal/master/service/device_group_service.go` | 倍率、组等级、备用组、单端权限及配额 | 按账号归属管理 in/out，去倍率、组等级、fallback_group，校验配置并调度计划 | 保留令牌、协议、访问约束与流量 |
| M `internal/master/api/folder.go` | 管理员可指定规则文件夹所属 UID | 规则文件夹使用当前账号，节点文件夹接口仍在 | 不能因界面隐藏而删除存储 |
| M `internal/master/service/device_group_folder_service.go` | 部分统计忽略数据库错误 | 返回计数错误，调整解绑与绑定流程 | 回归空文件夹与计数 |
| M `internal/master/service/forward_folder_service.go` | 可按目标 UID 管理规则文件夹 | 按当前账号查改、验证归属与绑定 | 与备份关联表一起验证 |
| M `internal/master/service/policy.go` | 用户组等级、单端权限、监控节点和链式同步 | 按身份、禁用状态、节点存在性及类型检查，保留 direct_policy 和 allowed_in/out | 分别测直连和配对限制 |
| M `internal/master/service/allow_targets.go` | 按管理员、单端归属、链末端及备用组推导 | 按实际入口或出口推导安装参数，允许生成私网目标例外 | 验证实际拨号节点和端口范围 |
| M `internal/master/service/outbound_policy.go` | 接受链式配置和 relay 专用 epoch | 引入节点配置校验，移除链式出口分支 | 保留普通出口策略同步 |
| M `internal/master/model/config_forward.go` | 规则没有公网隧道端口字段 | 解析、序列化和合并 tunnel_public_port | 验证新建、编辑、清空与恢复 |
| M `internal/master/api/forward_rule.go` | 规则操作能切换到代管 UID | 列表、创建、删除、清零、搜索面向当前登录账号 | 核对按 ID 删除和批量接口 |
| M `internal/master/api/forward_rule_batch.go` | 含跨用户批量处理器 | 去掉管理员和目标 UID 分支 | 同步服务签名和前端请求 |
| M `internal/master/service/forward_rule_service.go` | 套餐提示、到期标志、代管和孤儿清理，拒绝 localhost | 保留 MaxRules 等限制，按当前账号操作，接受回环，校验连接端口整数 0 至 65535 | 回归 CRUD、端口冲突及目标校验 |
| M `internal/master/service/forward_batch_service.go` | 跨用户搜索、展示到期状态、指定导入账号 | 按登录账号筛选、导入和更新，检查节点配对与技术规则上限 | 与单条写入保持一致 |
| M `internal/master/model/plan_admission.go` | 统计多跳、备用组及链索引写入预算 | 仅核算保留的节点、规则和授权，校验配置，沿用总量和单节点上限 | 保留事务准入及控制消息上限 |
| M `internal/master/service/plan_snapshot.go` | 读取链、组等级、套餐、备用拓扑 | 只索引规则、入口、出口和账号技术限制，缺失所有者时报错 | 校验快照投影字段 |
| M `internal/master/service/plan_compile.go` | 套餐到期暂停、链式中继、跨组备用 | 同组健康实例加权，去商业暂停和链式派生，按规则改写入口拨号端口 | 同时验证 TunnelAddr 与 TunnelBackends |
| M `internal/master/service/plan_schedule.go` | 按组存在性与令牌保留连接 | 另核对非空实例类型与配置类型 | 类型修改后检查旧实例处理 |
| M `internal/master/service/tunnel_security.go` | 按订阅期限、链式及备用出口派发授权 | 校验节点配置和有效账号，仅实际出口获授权，保留 90 秒策略租约 | 同步协议字段和节点执行端 |

<a id="group-4"></a>
### 4.4 探针、终端和远程更新（10 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `internal/master/api/probe.go` | 探针操作按管理员接口处理，断开和删除语义混合 | 按当前用户区分断开在线实例、清理单个或全部离线记录，返回清理数 | 核对状态变化时的错误反馈 |
| M `internal/master/service/device_visibility.go` | 按管理员、单端所有者和用户组过滤 | 探针按 UID、账号可用性和 HideStatus 等于 0 过滤，共享查询 | 清理与展示必须使用同一范围 |
| M `internal/master/service/node_manager.go` | 句柄随组内数量变化，包含拨测和链式下发 | 有实例 ID 时始终带后缀，快照按可见组和令牌过滤，移除拨测分发和离线占位行 | 保留 1:N、心跳、权重、可信代理 HTTPS 判断 |
| M `internal/master/service/offline_notification.go` | Telegram 上下线事件和超时清理耦合 | 独立断开、标记清除、心跳恢复和到期回收 | 手动清理不删配置、不改变出口选路 |
| M `internal/master/service/probe_websocket.go` | 状态推送加载角色与组等级 | 重新校验账号和禁用状态，使用带上下文及错误返回的状态查询 | 对齐 HTTP 和 WebSocket 快照 |
| M `internal/master/service/telemetry_service.go` | 拨测任务、旧系统详情和管理操作 | 精简系统信息，按归属检查规则状态和维护操作，区分断开与清理 | 核对 release_version 和实例句柄 |
| M `internal/master/service/node_terminal.go` | 管理员会话和 hyperrelay-terminal | 检查节点归属、登录会话与禁用状态，改用 happyrelay-terminal 和 actor_id | 配套 terminal.html 与一次性票据 |
| M `internal/master/service/node_update.go` | 检查节点裸文件和配套签名 | 核对所有者，仍读取裸文件并生成任务摘要，不再检查 .sig | 联查发布工作流和下载目录 |
| M `internal/node/agent/node_update.go` | 下载程序及签名，校验公钥签名、摘要和 ELF 架构 | 保留 HTTPS、任务摘要和暂存替换，去公钥签名与 ELF 架构校验 | 发布来源验证属于待复核项 |
| M `pkg/protocol/maintenance.go` | 注释指向签名包，函数返回裸文件名 | 仅修改注释，NodeReleaseName 仍返回 node_linux_ 加架构 | 不可用压缩包名称代替二进制契约 |

<a id="group-5"></a>
### 4.5 计量、持久化与备份（9 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `internal/master/model/traffic_inbox.go` | TrafficStream 只有数据库映射 | 补 device_group_id、stream、through 的 JSON 标签 | 作为备份 v1 文件格式维护 |
| M `internal/master/service/traffic_inbox.go` | 接收批次时读取倍率等计费元数据 | 移除倍率查询，保留可靠接收、序号窗口和去重 | 复核重复、乱序、重放和 ACK |
| M `internal/master/service/traffic_apply.go` | 同时累计计费量、余数和原始量 | 累计规则、入口和出口原始字节及两类日统计，增加整数溢出检查 | 同一笔流量不能按出入口累加为用户总量 |
| M `internal/master/service/traffic_aggregator.go` | 定期入账后检查商业配额 | 抽取 applyPendingTraffic 供聚合和导出复用，不再因额度暂停 | 保留事务、重试和收据压缩 |
| M `internal/master/service/backup_service.go` | 数据库备份与 Prometheus 输出在同文件 | 保留 SQLite VACUUM INTO 热备、轮转及列表，改默认路径和文件名前缀，去指标导出 | 区分整库热备和 JSON 导出 |
| M `internal/master/middleware/config_body.go` | 普通 API 统一受 MaxControlBytes 限制 | 只为 /panel/backup/restore 单独限流式读取 64 MiB | 核对代理上传限制，其他接口仍为 2 MiB |
| A `internal/master/api/backup.go` | 原 API 文件包含热备和指标 | 接管 list、now，新增 JSON 导出、严格解析和恢复，返回附件文件名 | 验证 400、413、415、422 与 no-store |
| A `internal/master/service/panel_backup.go` | 无同等业务数据导入导出 | 格式 happyrelay 版本 1，结清待入账批次，校验并事务替换，合并水位、清理连接并重新下发 | 用同主控和新主控分别恢复 |
| M `internal/node/agent/traffic_journal.go` | 按操作系统选根目录并搜索旧目录接管 | 默认根由 apppath 定义，取消旧目录扫描，保留显式路径和按组派生 | 记录实际 state-dir 及计量身份 |

<a id="group-6"></a>
### 4.6 节点、转发和隧道（21 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `internal/node/agent/agent.go` | 接入 Rust QUIC、公钥和中继拨号 | 删除相关字段与接线，保留 Go 隧道服务和节点生命周期 | 配套 cmd/node 与 pool |
| M `internal/node/agent/control_trust.go` | HTTP/WS 控制地址要求显式信任私网 | URL 校验接受 HTTP、HTTPS、WS、WSS，拒绝无主机、内含凭据、查询串或片段的地址 | 明文控制和明文业务隧道分别验收 |
| M `internal/node/agent/control_session.go` | 按信任策略接入，配置请求可跟随重定向并尝试接管旧状态 | 切换校验，元数据请求不跟随重定向，按组打开 journal | 核对 config_v2、WS 和重连 |
| M `internal/node/agent/control_messages.go` | 执行 LookingGlass ping 并回传 | 旧拨测请求仅返回停用错误 | 保留明确拒绝及其消息兼容 |
| M `internal/node/agent/outbound_policy.go` | 另有链式回环拨号与目标表判断 | 移除 dialRelay 和 isRelayTarget | 保留普通出站策略与目标校验 |
| M `internal/node/agent/port_manager.go` | 登记、删除 relayTargets | 去掉中继目标表和生命周期操作 | 核对监听释放和替换 |
| M `internal/node/agent/rule_coordinator.go` | 按 Relay 属性判定监听复用，带参 Pin | 去中继条件，恢复判断改名 canRestorePreviousRule，简化 Pin | 验证规则替换失败时的回退 |
| M `internal/node/agent/rule_runtime.go` | 中继规则跳过流量生产和准入 | 现有规则统一绑定计量与准入，监听接口去中继参数 | 核对单次计量及回收 |
| M `pkg/forwarder/destination.go` | 回环不通过通用目标判断 | 识别 localhost 和 IPv4/IPv6 回环，先拒绝零端口、显式阻断和受保护主控地址 | 结合实际拨号节点检查目标范围 |
| M `pkg/forwarder/listeners.go` | 可为中继传 loopback 参数单独监听 | 去掉中继专用地址选择，简化 Prepare、Pin 与 TCP/UDP PrepareListener | 与协调器和运行时一起合并 |
| M `pkg/forwarder/stream_engine.go` | HYPERRELAY_TRUSTED_PROXY_CIDRS | HAPPYRELAY_TRUSTED_PROXY_CIDRS | 与主控 trusted-proxies 分开维护 |
| M `pkg/protocol/message.go` | RuleItem 有 Relay 字段，包含拨测请求响应 | 删除 Relay，保留旧拨测消息形状用于拒绝 | 核对主控编译和节点解码 |
| M `pkg/protocol/tunnel_security.go` | TunnelGrant 携带 Relay | 删除中继标志 | 与策略比较和授权分发联动 |
| M `pkg/tunnel/diagnostics.go` | 可显示 Rust 后端 | 移除 Rust 后端标记 | 验证 Go 后端诊断 |
| M `pkg/tunnel/pool.go` | 可注入 RustQUIC 并选择 worker | 移除该选项与拨号分支，保留 Go 池 | 保留池预算、预热与连接复用 |
| M `pkg/tunnel/shared_manager.go` | 共享键包含 Rust 后端路径 | 去掉 Backend 维度 | 核对剩余共享键隔离 |
| M `pkg/tunnel/quic.go` | 含 Rust 监听、连接和关闭分支，原 QUIC ALPN | 仅 Go 实现，ALPN 改 happyrelay-quic 系列，调整证书名称 | 两端同步普通和 fastauth 协商 |
| M `pkg/tunnel/tls.go` | hyperrelay-tls 系列 ALPN | happyrelay-tls 系列，含 smux-v2 和 fastauth 组合 | 核对入口、出口协议集合 |
| M `pkg/tunnel/identity.go` | 证书 CommonName 为 hyperrelay-node | 改为 happyrelay-node | 与节点身份加载、互信测试一起核对 |
| M `pkg/tunnel/security_exchange.go` | 签名消息使用 hyperrelay-server-v2、hyperrelay-client-v2 | 改为 happyrelay-server-v2、happyrelay-client-v2 | 保留两端一致的协议标识 |
| M `pkg/tunnel/security_policy.go` | 允许单独的 DialRelay，授权比较包含 Relay | 移除中继回调和字段，保留普通授权匹配 | 验证目标授权、撤销和租约到期 |

<a id="group-7"></a>
### 4.7 控制台与静态资源（25 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `frontend/index.html` | 原版标题 | 换为 happyrelay 控制台 | 重建前端 |
| M `frontend/package.json` | hyperrelay-console，带 test:browser 与 puppeteer-core | 重命名，去浏览器测试脚本和依赖，保留 typecheck、Vite build 和 Node 引擎约束 | 补做界面回归 |
| M `frontend/package-lock.json` | 含 Puppeteer 依赖树 | 同步项目名和依赖裁剪 | 与 package.json 配套验证 npm ci |
| M `frontend/src/App.tsx` | 分角色导航、注册找回和 sessionStorage | 统一登录和侧栏，localStorage 跨标签同步，增加账号菜单、备份入口与重新登录提示 | 配套终端页及会话失效处理 |
| M `frontend/src/routes.tsx` | 用户和管理员双路由，含代管、商城和拨测 | 四个主页面及资料、备份、审计、紧凑探针和终端辅助页 | 核对旧路径不再渲染 |
| M `frontend/src/UserPages.tsx` | 含注册、商城、订单、返佣、通知及套餐资料 | 仅保留原始流量概览及本人改名改密 | 核对概览指标和会话注销 |
| M `frontend/src/AdminPages.tsx` | 管理大盘、用户、用户组、商业管理等 | 仅保留审计页，转向 /panel/audit_logs 和 actor | 别按文件名误删 |
| M `frontend/src/api.ts` | 账户角色字段、旧节点列表路径和通用 JSON 请求 | 简化 Account，节点列表用 /panel/devicegroup，支持原文件上传、附件下载和 413 提示 | 核对认证、文件名和 64 位数字保真 |
| A `frontend/src/BackupPage.tsx` | 无 JSON 备份页 | 下载、选择文件、预览数量和时间、二次确认覆盖，原文件上传 | 配套服务端版本和容量限制 |
| A `frontend/src/NodeTypes.ts` | 类型与过滤逻辑分散 | 集中维护入口、出口、别名和显示标签 | 与配置模型同步 |
| A `frontend/src/NodeDeployment.ts` | 部署拼接逻辑在页面中 | 校验 HTTP(S) 主控来源，生成同源安装命令 | 检查安装脚本名与命令参数 |
| M `frontend/src/NodePages.tsx` | 多类设备、用户和管理员视角、拨测及旧部署面板 | 分入口与出口管理、在线和离线包、探针按实例维护，去拨测和文件夹操作 | 核对同源下载、终端、状态推送和离线清理 |
| M `frontend/src/DeviceRouteFields.tsx` | 链式跳板和备用设备组选择 | 只选两类节点，保留协议及直转等路由设置 | 检查新增与编辑时的初始类型 |
| M `frontend/src/ProbePreferences.tsx` | 保存视角及旧命名空间偏好 | 去 userView，调整命名空间和节点名称，保留显示与排序 | 回归紧凑视图和刷新 |
| M `frontend/src/RuleEditor.tsx` | 入口与出口选择，无独立连接端口 | 增加连接端口，区分隧道与直转，提示回环含义 | 测试新增、克隆、编辑和清空 |
| M `frontend/src/ruleConfig.ts` | 解析原配置、策略和地址 | 增加 natMappingPort 和 natMappingPortChange，清除时发送 0 | 核对后端合并是否持久清零 |
| M `frontend/src/Rules.tsx` | 支持代管、文件夹、用量额度及到期展示 | 固定 /user/forward，去代管、文件夹控件及商业字段，保留批量和诊断 | 核对批量操作、筛选及导入导出 |
| M `frontend/src/PageParts.tsx` | 复制主要依靠 Clipboard API | 增加选区和手动复制回退，资源 hook 返回 sequence | 检查普通 HTTP 和模态框 |
| M `frontend/src/ListQuery.tsx` | 分页键 hyperrelay.console.page-size.* | 切换到 happyrelay.console.page-size.* | 核对每页条数偏好 |
| M `frontend/src/i18n.tsx` | 原语言存储键 | 改为 happyrelay.console.locale 并调整 localStorage 读取 | 确认中英文切换 |
| M `frontend/src/i18n_en.ts` | 原控制台英文词典 | 增补备份、资料和新导航，裁剪旧条目，仍有历史文案 | 以实际路由和调用判定功能 |
| M `frontend/src/theme.tsx` | 旧主题及背景存储键 | 改用 happyrelay.console.theme 和 .background，背景仍用 sessionStorage | 回归主题与背景 |
| M `frontend/src/styles.css` | 套餐、验证码、注册、双分区等样式 | 删除相关样式，新增账户菜单、备份卡片和窄屏适配 | 检查移动端弹窗和菜单 |
| M `public/index.html` | 直接加载原版预编译面板 | 转到 /console/ | 发布时带上新构建的控制台 |
| M `public/terminal.html` | 从 sessionStorage 取旧键，旧终端子协议 | 控制台会话从 localStorage 读取，使用 happyrelay-terminal | 两端同步更新 |

<a id="group-8"></a>
### 4.8 安装、发布和文档（16 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| M `.github/workflows/release.yml` | Go 测试、主控包、裸节点、SHA256SUMS 和 Docker 发布 | 支持 v* 标签及手动输入标签，仅发布两种架构的主控包与节点包，检查下载目录，去 Go 测试步骤 | 每次手动补跑测试并检查包内文件 |
| M `install.sh` | 原版主控布局、管理员初始化、分发裸节点和本地签名 | 默认仓库 bryet/happyrelay，识别 /root 本地包，检查版本及目录，按当前 SQLite 布局升级，清理旧分发文件 | 保留现有配置、数据库和备份，复查 TLS 与下载目录 |
| A `public/download/happyrelay-install.sh` | 原 hyperrelay-install.sh 下载并验签裸节点 | 识别离线文件与双架构 tar.gz，写 node.env、服务和日志，保留设置并检查回连，失败尝试回退 | 联查安装参数、CA、状态路径和重启策略 |
| A `public/config/happyrelay_config.json` | 原 download/hyperrelay_config.json 提供 offlinePkgs 等 | 改 nodePkgs 与新脚本路径，指向两种架构的压缩包 | 确认浏览器请求实际返回 JSON |
| R061 `scripts/release/happyrelay.sh` | 原 hyperrelay.sh 使用原版路径和管理员命令 | CLI 跟随新目录、服务、日志、定时备份、重置和升级方式 | 验证服务和配置路径 |
| M `scripts/release/cert.sh` | 系统级 Caddy 及旧证书目录 | 应用内 Caddy、证书、ACME 目录和定时单元，保留域名、IP、自签与 HTTP 模式 | 复核证书轮转及下载 CA 生命周期 |
| M `scripts/release/offline.sh` | 独立离线节点安装与签名验证 | 改为调用同目录 happyrelay-install.sh 并传入 --offline-directory | 检查调用位置和预期文件是否随包分发 |
| A `scripts/release/start-master.sh` | 无独立解压启动脚本 | 从脚本所在目录启动 master 并显式传入同目录 config.yml | 区分手动包与安装器布局 |
| A `scripts/release/start-node.sh` | 无该启动脚本 | 读取 config/node.env，组合接入、出口和状态参数，执行 bin/node | 核对缺失配置与出口参数 |
| A `scripts/release/node.env` | 缺少独立模板 | 预置令牌占位、主控地址、节点方向、隧道端口和维护开关 | 保留现网私有配置 |
| A `scripts/release/happyrelay-master.service` | 由安装器生成原版服务 | 提供手动解压用主控单元，运行 start-master.sh 并写本地日志 | 核对 WorkingDirectory 和 Restart |
| A `scripts/release/happyrelay-node.service` | 由节点安装器生成服务 | 增加手动解压用节点单元，运行 start-node.sh，Restart=on-failure | 远程更新后检查能否重新拉起 |
| M `docs/manual/build_site.mjs` | 多套中英文手册和 Mermaid 预渲染 | 两个语言入口共用 MANUAL_DEPLOYMENT.md，裁剪预渲染，生成页面和搜索数据 | 构建后验 /docs/ 与 /docs/en/ |
| A `docs/MANUAL_DEPLOYMENT.md` | 原版多页文档 | 新增手动部署、反代、节点接入和恢复说明 | 解压布局变化时同步更新 |
| A `docs/API_REFERENCE.md` | 无同名汇总 | 按面板、节点、会话、规则和备份整理接口 | 与 router.go 的方法和路径对表 |
| A `docs/COMMERCIAL_FEATURE_REMOVAL_PLAN.md` | 无同名记录 | 保留去商业化历次计划和过程记录 | 核对历史意图，最终行为以指定提交为准 |

<a id="group-9"></a>
### 4.9 当前保留的自动化测试（11 项）

| 状态与文件 | 原版 v1.0.9 | happyrelay | 跟进上游时 |
| --- | --- | --- | --- |
| A `internal/master/config/config_test.go` | 无此文件 | 测试拒绝 Telegram 和指标配置键 | 配置白名单变化时重跑 |
| M `internal/master/model/bootstrap_test.go` | 原版初始化测试 | 验证单账号、两类节点、移除字段、重启和多账号拒绝 | 配套模型迁移 |
| A `internal/master/router/backup_test.go` | 无此文件 | 验证备份鉴权、大小、往返、失败回滚、审计与空列表覆盖 | 保护原始 JSON 内容 |
| A `internal/master/router/probe_cleanup_test.go` | 无此文件 | 验证清理不影响尚未部署的默认节点 | 核对接口行为 |
| A `internal/master/router/profile_test.go` | 无此文件 | 验证改名、改密后重新登录 | 核对旧会话失效 |
| A `internal/master/router/router_test.go` | 无此文件 | 验证移除注册、验证码、指标、独立探针页与旧别名 | 核对 HTTP 状态和业务码 |
| A `internal/master/service/device_group_access_test.go` | 无此文件 | 验证节点管理、可见性、组织及多账号拒绝 | 核对归属与范围 |
| A `internal/master/service/panel_backup_test.go` | 无此文件 | 验证在新主控恢复面板备份 | 核对所有者及水位 |
| A `internal/master/service/probe_cleanup_test.go` | 无此文件 | 验证清理不损配置、流量或路由，覆盖心跳、断开和失败 | 覆盖多实例回归 |
| M `internal/master/service/user_service_test.go` | 多用户、注册、邀请和管理测试 | 改为会话撤销失败回滚、并发登录不得沿用旧凭据 | 另补原版保留能力测试 |
| M `internal/node/agent/control_trust_test.go` | 验证仅允许可信私网明文控制 | 改测公开与私网 URL、协议和非法形式 | 校验通过不等同于端到端可用 |

<a id="imports"></a>
## 5. 其余 52 个同名修改文件

逐个去掉本地模块导入差异后，36 个内容一致，15 个仅剩 import 行排序，另 1 个涉及空白对齐。收到新版时可优先移植这些文件的实现，再将项目内导入前缀 `hyperrelay/` 改为 `happyrelay/` 并核对格式。`pkg/tunnel/security_exchange.go`、`tls.go`、`quic.go` 等涉及协议常量的文件已放在第 4 节，不能用全局替换处理。

### 5.1 只改模块导入前缀（36 个）

| 目录 | 文件 |
| --- | --- |
| `internal/master/api/` | `client.go`、`response.go`、`status_websocket.go` |
| `internal/master/service/` | `control_lifecycle.go`、`observation.go`、`plan_negotiation.go`、`policy_compatibility.go`、`port_allocator.go`、`probe_location.go`、`rule_status.go`、`traffic_producer.go` |
| `internal/node/agent/` | `diagnostics.go`、`observation.go`、`plan_control.go`、`route_validation.go`、`rule_control.go`、`rule_reconcile.go`、`stage_observations.go`、`terminal_control.go`、`traffic_checkpoint.go`、`traffic_migration.go`、`traffic_owner.go`、`traffic_storage.go`、`user_policy.go`、`weighted_tunnel.go` |
| `pkg/forwarder/` | `counter.go`、`http_proxy.go`、`packet_engine.go`、`pending.go`、`udp.go` |
| `pkg/probe/` | `probe.go` |
| `pkg/tunnel/` | `establishment_error.go`、`native_memory.go`、`quic_datagram.go`、`quic_diagnostics.go`、`ws_server.go` |

### 5.2 导入改名或调整顺序（15 个）

| 目录 | 文件 |
| --- | --- |
| `cmd/node/` | `traffic_migration.go` |
| `internal/master/geoip/` | `country.go` |
| `pkg/forwarder/` | `loadbalancer.go`、`outbound.go`、`packet_return_batch.go`、`packet_sender.go`、`policy.go`、`provider_owner.go`、`tcp.go` |
| `pkg/relay/` | `packet_batch.go`、`packet_batch_linux_mmsg.go`、`packet_reader.go` |
| `pkg/tunnel/` | `framed_batch_relay.go`、`pool_channel.go`、`transport_contract.go` |

### 5.3 导入与空白对齐（1 个）

| 目录 | 文件 |
| --- | --- |
| `internal/node/agent/` | `destination.go` |

<a id="removed"></a>
## 6. 迁移与裁剪

### 6.1 搬迁路径

| 原路径 | 新路径 | 处理原则 |
| --- | --- | --- |
| `third_party/quic-go/` | `deps/quic-go/` | 210 个文件中 187 个原样迁移，另 23 个未带入。保留本地修改过的 quic-go 及其预算等实现。 |
| `third_party/smux/` | `deps/smux/` | 25 个文件中 10 个原样迁移，另 15 个未带入。保留连接半关闭后未读缓冲相关补丁。 |
| `public/download/hyperrelay_update.json` | `public/config/happyrelay_update.json` | 文件内容完全相同。文件名变化不能证明在线更新链路可用。 |
| `scripts/release/hyperrelay.sh` | `scripts/release/happyrelay.sh` | 改名并修改，增加和删除各 67 行。 |
| `public/download/hyperrelay-install.sh` | `public/download/happyrelay-install.sh` | 功能承接，Git 记作删除和新增。先核对双架构包、服务、状态和回连。 |
| `public/download/hyperrelay_config.json` | `public/config/happyrelay_config.json` | 功能承接，Git 记作删除和新增。旧 `offlinePkgs` 对照新 `nodePkgs`。 |

两个本地依赖的 38 个删项包括 23 个 Go 测试，以及来源说明、部分 mock、testdata、`quic-go/go.sum` 和 `internal/qtls/cipher_suite.go` 等。升级要一起检查 `go.mod` 的两条 `replace`、上游补丁说明和新增源码引用。`go test ./...` 在根模块执行时不会进入这两个嵌套模块。不要把 `deps/` 当下载缓存删除。

### 6.2 已移除的主要业务文件

以下按目录列出原版路径。对上游新增的修复，先判断它是否也影响仍保留的账号、原始流量、备份、计划或终端等功能。

| 原版目录 | 移除文件 | 功能去向 |
| --- | --- | --- |
| `internal/master/api/` | `admin_aff.go`、`affiliate.go` | 返佣、邀请和佣金管理。该文件已移除 |
| `internal/master/api/` | `admin_order.go`、`admin_plan.go`、`admin_redeem.go`、`order_helper.go`、`payment.go`、`shop.go`、`subscription.go` | 订单、套餐、兑换、收付款和续费接口。该文件已移除 |
| `internal/master/api/` | `admin_statistic.go`、`admin_user.go`、`admin_usergroup.go` | 多用户、用户组管理和运营概览。该文件已移除 |
| `internal/master/api/` | `notification.go`、`telegram.go` | 通知设置和 Telegram 绑定及回调。该文件已移除 |
| `internal/master/api/` | `looking_glass.go` | 独立网络拨测。无拨测路由，节点对旧消息返回停用错误 |
| `internal/master/api/` | `backup_metrics.go` | 热备和指标接口。热备迁往 api/backup.go，删除指标导出 |
| `internal/master/service/` | `affiliate_service.go`、`billing.go`、`money.go`、`order_service.go`、`payment_service.go`、`plan_service.go`、`redeem_service.go`、`subscription_service.go`、`usergroup_service.go` | 商城、支付、用户组及运营业务。移除对应业务 |
| `internal/master/service/` | `statistic_service.go`、`traffic_billing.go` | 运营统计或倍率计费。原始计量由 traffic_apply 等完成 |
| `internal/master/service/` | `notify_service.go`、`telegram_delivery.go` | 通知和 Telegram 投递。保留独立离线清理 |
| `frontend/src/` | `LedgerLists.ts`、`ManagementSettings.tsx` | 管理设置、商业列表辅助代码。该文件已移除 |
| `frontend/src/` | `FolderActions.tsx` | 文件夹界面操作。保留后端接口、模型和备份 |
| `pkg/tunnel/` | `rust_quic.go` | Rust QUIC 桥接。Go QUIC |

另有 `internal/master/geoip/README.md` 的来源说明改由 `NOTICE` 承接。注意名称相似的服务。原商城 `plan_service.go` 已删除，节点 `plan_compile.go`、`plan_snapshot.go`、`plan_schedule.go`、`model/plan_admission.go` 和 `pkg/protocol/plan.go` 仍在使用。转发包 `pkg/relay/` 仍承担流量转发，删除的是链式中继属性及其专用实现。

### 6.3 全部删除项按目录核账

以下按识别改名后的 `D` 统计，包含上节列出的文件，不重复相加。每个路径均能在 CSV 的原版路径列找到。

| 目录 | 删除数 | 构成 |
| --- | ---: | --- |
| `docs/` | 2,966 | `refactor/` 2,766，`manual/` 118，`acceptance/` 9，其他报告与索引 73。手册生成器保留并改写 |
| `scripts/` | 346 | `tests/` 340，另有 `check_vm_state.js`、`deploy_master_live.js`、`deploy_nodes_fixed.js`、`diagnose_rule.js`、`remote.js`、`release/docker-entrypoint.sh` |
| `public/` | 140 | `assets/` 133，`tz.html`、`tz2.html`，两份重写的原下载文件，以及三份 nyanpass 旧分发文件 |
| `pkg/` | 117 | 116 个 Go 测试及 `tunnel/rust_quic.go` |
| `internal/master/` | 91 | 61 个 Go 测试、16 个 API、13 个 service、1 个 GeoIP 说明 |
| `third_party/` | 38 | 未移入 deps 的文件，详见 6.1 |
| `internal/node/` | 27 | 全部为 agent 的 Go 测试 |
| `release/` | 24 | Docker 目录和静态副本 20 个，旧构建、打包、部署脚本 4 个 |
| `node-rs/` | 23 | Rust 源码 9 个，bench 10 个，其余为 Cargo 文件、说明和忽略规则 |
| `frontend/` | 23 | 19 个测试及夹具记录、3 个源文件和旧 README |
| 根目录 | 4 | `.dockerignore`、`Dockerfile`、`docker-compose.yml`、`remote.js` |
| `cmd/node/` | 2 | `cli_flags_test.go`、`traffic_migration_test.go` |
| **合计** | **3,801** | 按 `-M50%` 口径 |

<a id="acceptance"></a>
## 7. 回归、发布和回退

### 7.1 本次验证和现有覆盖

本次已核对所有受跟踪的文件路径、内容对象、改名对应关系以及本地提交历史。在 happyrelay 下离线运行 Go 测试、TypeScript 检查、手册生成脚本语法检查和 7 个 Shell 脚本的语法检查，均已通过。Go 提示环境的 GOPATH 和 GOROOT 同为 `/root/go`，未影响本次结果。未执行原版全套测试、前端生产构建、真实安装、发布、跨机转发或在线更新。当前 `dist/` 旧包只用于核对结构。

原版有 232 个 `*_test.go` 文件，其中 229 个被移除，3 个同名改写，另新增 8 个。修改版现有 11 个测试文件、21 个顶层 Test 函数，分布在配置、模型、路由、服务、节点 agent 五个包。`cmd/` 和 `pkg/` 下没有保留 Go 测试。当前 Release 工作流没有执行 Go 测试。每轮升级建议在干净的构建副本中执行以下步骤，`npm ci` 会重建依赖目录。

```bash
set -e
CGO_ENABLED=0 go test -mod=readonly -count=1 ./...
for f in install.sh public/download/happyrelay-install.sh scripts/release/*.sh; do
  bash -n "$f"
done
npm --prefix frontend ci
npm --prefix frontend run build
node docs/manual/build_site.mjs
test -s frontend/dist/index.html
test -s docs/manual/site/index.html
test -s docs/manual/site/en/index.html
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath ./cmd/master ./cmd/node
done
git diff --check
```

上面的多包 `go build` 用于检查交叉编译。正式打包还要按 `.github/workflows/release.yml` 逐个输出二进制，注入 `happyrelay/internal/master/service.BuildVersion`，核验主控 `/api/v1/system/info` 的 `release_version`。发布物应为 `happyrelay-linux-{amd64,arm64}.tar.gz` 以及 `happyrelay-node-linux-{amd64,arm64}.tar.gz` 共四个包。主控包内带两种架构节点压缩包、安装脚本、控制台、手册和版本文件。手动包默认布局见[手动部署指南](MANUAL_DEPLOYMENT.md)。

### 7.2 每轮验收清单

| 完成 | 场景 | 通过条件 |
| --- | --- | --- |
| ☐ | 原版差异分拣 | 每项都有移植、改写或跳过理由。上游改名和删除检查过本地引用。对照上游新增或修改的回归用例。 |
| ☐ | 新库与现有库副本 | 新库只建一个账号和两个默认节点。现有账号、规则、ID、令牌不被重置，空面板重启不补种。错误 DSN、多账号和已移除的配置键能明确报错。 |
| ☐ | 授权与资料 | 未登录拒绝操作，登录和 TOTP 正常，改名改密后所有设备重新登录。旧商业、注册及代管路径没有重新出现。 |
| ☐ | 节点与探针 | 入口、出口各至少一台，同组两实例权重变化、离线切换、重连、令牌重置和下发回执可检查。清理离线记录不损配置和统计。 |
| ☐ | 规则和传输 | 覆盖 TCP、UDP、双协议、直转、TLS、QUIC、WS、HTTP、PROXY Protocol、IPv6、回环、NAT 映射和清空。检查配对、授权、端口冲突及资源限制。 |
| ☐ | 计量及备份 | 有待确认批次时重启、重复上报及导出，验证不重记。测试恢复原主控、新主控、空备份、无效文件回滚、超限拒绝和全量 SQLite 热备可读。 |
| ☐ | 前端和文档 | 登录、四个主页面、资料、审计、备份、终端、紧凑视图、中英文和移动端均通过。检查静态资源、下载 JSON 和旧 URL 的实际响应。 |
| ☐ | 安装与运维 | 在隔离 Linux 环境分别验证两种架构，区分新装、原地升级、手动解压和本地包。检查代理、CA、服务重启、日志、终端和在线更新的整个流程。 |

优先从原版取回仍有价值的测试场景，例如 `internal/master/service/{multi_node,traffic_inbox,tunnel_security}_test.go`、`internal/node/agent/{weighted_tunnel,traffic_journal,rule_listener}_test.go`、`pkg/forwarder/listener_budget_test.go`、`pkg/tunnel/inbound_admission_test.go`。移植前按第 4 节更新包名、账号模型和预期行为。旧 `frontend/tests/`、`scripts/tests/` 中含真实环境脚本，应先区分测试夹具和会操作服务的步骤。

### 7.3 回退与记录

- 升级前留存当前可用主控和节点包、前端、实际配置、证书、服务单元、SQLite 一致性热备及节点状态目录。记录计量所有者、流序号和待确认批次。数据库热备和 JSON 涉及凭据或令牌，避免提交进仓库。
- 先在隔离副本演练。若新版本无法启动、节点持续断连、计量异常或下发失败，暂停扩大部署，先保留现场数据并停止相关写入，再恢复验证过的配套程序、配置和静态资源。数据库已变化时按演练方案恢复匹配快照，核对新增数据和 ACK 水位，避免单独回退一端造成漏计或重复。JSON 导入会覆盖业务数据，不能代替整库和节点状态回退。
- 每次完成后在下面补一行，未验证的项目明确标记。只有整轮接受后才把旧原版基线推进至新版。

| 日期 | 旧原版 → 新原版 | happyrelay 提交 | 已移植与保留项 | 未采用或待验证项 | 验证及回退记录 |
| --- | --- | --- | --- | --- | --- |
| 2026-12-23 | v1.0.9 初始基线 | `2273a92` | 本文及全量索引 | 第 3.3 节列出的发布联动 | 代码核对、Go 测试及前端和脚本静态检查。本轮无部署 |
| 待填 | 版本与 SHA | 提交或分支 | 文件及原因 | 例外与风险 | 测试结果、备份位置及回退版本 |
