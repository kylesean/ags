# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [v0.10.2] - 2026-12-24

### Added
- **原始凭据 JSON 无损透传**：`ags add` 入池时额外保存原始凭据 JSON（`raw_secret`）与来源 Keyring 槽位（`keyring_account`），`ags use` 切号时原样压缩写回原槽位，避免未来 `agy` 升级新增未知字段时被静默丢弃（旧池文件仍向后兼容）。
- **`AGY_KEYRING_USER` 环境变量覆盖**：若未来 `agy` 再次调整 Keyring 账号名，用户可通过环境变量临时指定槽位而无需等待发版。

### Fixed
- **兼容 agy 1.6.1 的 keyring 凭据**（#3，感谢 @frederick-wang）：agy 1.6.1 把凭据改存到
  `service=gemini / username=antigravity-unified`，并新增 `unified` 字段。
  此前 `ags add` 会报 keyring 中没有 `username=antigravity` 条目。
  现在读取优先查 `antigravity-unified`，找不到时回落旧的 `antigravity`
  条目；写回按凭据来源槽位或 `unified` 标记选择对应账号，并在池中保留
  `id_token_email` 与 `unified`（同时兼容旧池账号切号时回填
  `id_token_email`），避免切号后丢字段；当环境已存在 `antigravity-unified`
  而尝试切回旧格式账号时会明确报错提示重新入池，避免静默失效。降级文件路径
  同时兼容 `antigravity-oauth-token-unified` 与旧的
  `antigravity-oauth-token`。

## [v0.10.1] - 2026-12-16

### Removed
- 移除 `ags usage`（`-file` / 管道 JSON 解析与进度条渲染），`ags` 彻底精简为纯账号切换器。查额度请直接使用官方 `agy`（`/usage` 或 `agy -p "/usage"`）。

### Changed
- 清理 `ags usage` 相关三语词条与帮助文案（中/英/日），`lang_regression_test` 同步禁止帮助中再出现 `usage`。
- 更新中/英 README：移除 `ags usage` 与 `-file` 说明，在升级提示中补充 `ags usage`。

## [v0.10.0] - 2026-11-28

**破坏性变更**：`ags` 收缩为纯本地账号切换器，不再访问任何 Google API。

### Removed
- **额度查询**：`internal/quota` 整包删除，`ags usage` 不再自己请求
  `retrieveUserQuotaSummary` / `loadCodeAssist`。
- **反向代理与托管模式**：`internal/proxy`、`internal/cloudcode`、`ags serve`、
  `ags daemon`、`ags`（托管入口）一并删除。这条路径会改写 Authorization、
  伪装 User-Agent、替 agy 转发流量。
- **`ags login`**：自带 OAuth 流程，内置 Antigravity 的 client_id 换 token ——
  正是 ToS 第 6 条点名的「third-party software … with Antigravity OAuth」。
- **`ags probe`**：抓包探针依赖代理栈，随代理一起删除。
- **额度相关状态**：`Account` 上的 `QuotaExhausted` / `CooldownUntil` /
  `LastQuotaCheck` / `CooldownCause` 与 `internal/pool/picker.go` 全部移除。

### Added
- **`ags usage [-file PATH]`**：解析 `agy -p "/usage" --output-format json` 的输出，
  渲染成与原 `ags usage` 相同的分组进度条。不读凭据、不联网，管道可用：
  `agy -p "/usage" --output-format json | ags usage`。
- **`ags`（裸命令）改为账号选择器**：列池 → 选编号或名字 → 写 Keyring；
  `ags <agy 参数>` 仍然原样透传。
- 解析器同时认 snake_case（agy 的 `remaining_fraction` / `reset_time`）与
  camelCase（上游旧格式），蛇形优先。

### Changed
- `ags use <name>` 变为纯本地操作：不验额度、不续期、不联网。过期 token 原样
  写入，由 agy 自己续期。`--force` / `-quota-threshold` / `-upstream` / `-timeout`
  随之移除。
- 帮助文案（中/英/日）重写为 v0.10 的命令集；`lang_regression_test` 现在同时
  断言「已删除的子命令不许再出现在帮助里」。
- README（中/英）重写：新增 v0.10 范围变更提示、合规边界表与迁移说明。

### Fixed
- 选择器里主动取消（回车/EOF）不再返回错误码，改为退出码 0。
- `ags usage` 在 stdin 是终端时报错并给出用法，而不是静默阻塞等输入。

### Migration
- 升级后 `serve` / `daemon` / `login` / `probe` 会报「未知命令」：这是预期行为。
- 需要旧功能请使用 `v0.9.7`。
- 新号入池改为：官方 `agy` 登录 → `ags add <name>`。

## [v0.9.7] - 2026-11-11

### Fixed
- **keyring 里的 agy 凭据读不出身份**：agy 自己登录时写的是它自己的 schema ——
  `{token, id_token_email, auth_method}`，**没有 `id_token`**（`token` 里还多一个
  `expires_in`）。而 ags 的 `Secret.Email()` 只从 `id_token` 里解邮箱，于是 agy 一
  登录（它会覆盖 keyring 里那唯一一条条目），`ags status` 就报「凭据缺少 id_token」，
  `ags list` 末尾显示「读取失败或未登录」，**`ags add` 直接失败**（文档里
  「agy 登录 → `ags add`」的推荐流程因此中断），池空时 `serve` / `tui` 的 keyring
  回落也起不来。
  现在 `Secret` 认 `id_token_email`：`Email()` 先试 `id_token`（Google 签发，最权威），
  解不出来时回落到它；新增 `Secret.ClientID()`，没有 `id_token` 就返回空串，由
  `token.Refresh` 回落到内置 client_id，不再把整条链路判死。
  `add` 与 `serve` 的空池回落都改用它，不再硬要求 `Claims()`。
- **英文界面里蹦出中文**：`internal/keyring` 里几条错误（缺 id_token、条目为空、
  token 全空、写 keyring 失败…）是硬编码中文，没进文案表。现在补了 9 个
  `keyring.*` key，三种语言齐全。

## [v0.9.6] - 2026-11-11

### Changed
- **`expires` 说清是谁的过期时间**：`list` / `status` / `login` 的列头与标签统一改成
  「token 过期」—— 账号本身不过期（`refresh_token` 长期有效），会过期的是寿命约
  1 小时的 access_token，而且每次续期都会把时刻重置成「此刻 + 1 小时」。
  值也从单一相对时间改成相对值 + 钟点并列（`29m 后（19:44）`），
  过期时给出具体时刻（`已过期（11-08 19:15）`），不再是光秃秃的「已过期」。
  以前只有相对值，看起来像「根本没有过期时间」。
- **`state.json` 的含义收窄为「ags 上次写入 keyring 的身份」**：它以前只由
  `daemon` 在真正切换时落盘，`ags use` / `ags tui` 把 keyring 改回别的号却不更新，
  快照就会长期停在一个月前的那次切换上。现在写 keyring 统一经过
  `syncKeyringAccount`，`use` / `tui` / `daemon` 三条路径都会刷新快照；
  快照写失败只影响提示（尽力而为），不会让已经成功的切换失败。

### Fixed
- **额度检查对「没有默认项目」的账号一律 403**：`retrieveUserQuotaSummary` 的请求体
  以前恒为 `{}`，全靠上游从 token 自行解析项目。解析得到就 200，解析不到就回
  `403 SUBSCRIPTION_REQUIRED`，文案是「你没有这个产品的有效许可证」—— 于是同一个
  free-tier 的两个号，A 正常、B 永远被读成「没订阅」，日志里只剩一段误导人的许可证
  错误，选号也就永远落到 A。
  现在先 `POST /v1internal:loadCodeAssist` 取 `cloudaicompanionProject`，再带上
  `{"project":"<id>"}` 请求额度；解析不到（接口失败、字段缺失、空串）时回退到 `{}`，
  保住能自解析项目的账号。项目 id 不缓存：它按 token 解析，换号或换订阅后会漂。
  代价是每个账号多一次只读往返（轮询 3 分钟一次）。
  实测 2026-11-11：B 带 project 后返回 `gemini-weekly 0.29%`，不再 403。
- **`ags status` 的重启提示会给出反向建议**：旧文案无条件断言「keyring 仍是旧身份，
  请重启 agy 生效」，但 keyring 里完全可能才是较新的那个 —— 比如 `ags use` 换过号，
  daemon 的旧快照却还留着。现在只陈述事实：
  `ags 于 <时间> 把 keyring 写为 B (…)，当前 keyring 是 A；要用 B 请执行 ags use B 并重启 agy`，
  附上时间戳让用户自己判断新旧，不再假设哪一侧落后。
- **测试污染真实缓存（第二次）**：`cmdUse` 现在写 keyring 后也会刷新 `state.json`，
  `use_regression_test.go` 因此把假账号 `B@x` 写进了真实的
  `~/.cache/ags/state.json`。除了各测试自行隔离，`cmd/ags` 现在用包级 `TestMain`
  把 `AGS_CACHE_DIR` 钉在临时目录 —— 这类测试再也碰不到用户缓存。

## [v0.9.0 – v0.9.5] - 2026-10-24

这几个 tag 当时在同一天连续切出，变更没有拆进各自的段落。为避免把 10 月的
内容记成「最新版本」，这里按内容合并成一段；逐条对应关系见各 tag 的 commit。

### Changed
- **README 去掉冗余的 `README_zh.md`**：它停留在 v0.6.0、落后 17 个 commit，
  却仍被打进发布包 —— 结果包里同时有两份互相矛盾的中文说明。
  现在只保留 `README.md`（中文，GitHub 默认展示）与 `README.en.md`（英文），
  发布包同步改为携带这两份。

### Docs
- **README 补充「两种方式怎么选」**：之前只写了能不能自动重启，没写体验代价。
  现在明确：方式一（`ags` 托管）下 agy 会显示 "Enterprise Gateway"、
  看不到邮箱、原生 `/usage` 被接管 —— 这是 agy 对企业网关模式的既定行为，
  并给出「在意原生界面用方式二，在意免手动重启用方式一」的取舍建议。
- **README 单列「查额度」章节**：`ags usage` 现在是分组进度条，值得单独说明，
  附带 `-compact` 给脚本用。
- **命令表补充适用场景**：`ags login` 标注「新号首选」、`ags add` 标注
  「已在 agy 登录过时用」，并补上遗漏的 `ags probe`。

### Added
- **终端多语言（中/英/日）**：新增 `internal/i18n`。语言按 POSIX 优先级探测 ——
  `-lang` 参数 > `AGS_LANG` > `LC_ALL` > `LC_MESSAGES` > `LANG` > 系统区域设置
  （macOS 读 `AppleLanguages`、Windows 读 `GetUserDefaultUILanguage`、Linux 交给 env）。
  不用操作系统名判断语言：中文用户完全可能装着英文系统，locale 才是用户意图。
- **`-lang` 开关**：`ags -lang en usage`。它会在进入子命令前被摘掉，
  不会被当成未知 flag 透传给 agy。

### Fixed
- **多语言下的表格错位**：新增 `internal/term`，按**视觉列宽**（CJK 占 2 列）
  对齐、截断与折行。旧实现「超宽就原样返回」会让整张表往右偏；现在
  `PadRight` 保证返回值恰好是目标宽度（必要时截断加省略号）。
- **窄终端溢出**：`list` 的列宽现在会按 `COLUMNS` 整体收缩（从最宽列开始砍），
  保证总宽不超屏；`usage` 的组描述（实测 200+ 字符）按终端宽度折行。
  实测 40/50/60/80 列下最长行分别为 38/48/58/78。
- **`list` 名字列硬编码 12 列**：改为按最长名字自适应（上限 20），
  名字一长不再顶歪后面的列。
- **过期时间出现 `38m0s`**：`Round(time.Minute)` 之后仍会带 `0s`，
  改为按分钟格式化。
- **`ags -lang en --help` 打印 agy 帮助**：`-lang` 未被识别为自有开关，
  整个参数被当作 TUI 参数透传。

## [v0.8.1] - 2026-10-24

### Fixed
- **模型发现清单兜底告警**：上游没给 `agentModelSorts`，或给了但一个都对不上
  （说明改了字段名/结构）时，会退回按 id 排序的清单 —— 那份清单里可能有
  displayName 与 key 错位的条目，agy 会按显示名反推 id，选到就报
  "no longer available"。现在这两种回退都会在启动日志里明确告警，
  且区分措辞（「没给」vs「对不上」）。告警由 `cloudcode.Models.Warnings`
  承载，serve 的启动路径与后台重试路径共用 `reportModelTable` 统一输出。

## [v0.8.0] - 2026-10-24

### Changed
- **`ags usage` 重做输出**：按额度组渲染进度条，样式对齐 agy 原生 `/usage` ——
  组名全大写、`Models within this group:` 描述、`[████░░░░] 47.44%` 条形，
  以及 `Quota available` / `Refreshes in 26h 12m` 状态行。组顺序固定为
  GEMINI → 3p → Argon（旧版是 Go map 顺序，每次都可能不同）。
  `-compact` 保留原来的单行表格给脚本用。
- **429 重试覆盖整个账号池**：原来写死 `attempt >= 1`，每个请求只试一个号；
  现在按池大小重试（`proxy.CandidateCounter`），单号池自然退化为不重试。

### Fixed
- **全池冷却时的 503 缺 `Retry-After`**：新增 `pool.AllCoolingError`，
  把「暂时都在冷却」与「池空 / token 全废」分开 —— 前者带 `Retry-After`
  告知等多久，后者不带（等下去也不会好）。旧实现两者都是裸 503。
- **全池冷却时轮询不加速**：`nextQuotaInterval` 在整池冷却且恢复时刻临近时
  把间隔压到 30 秒下限（`recoveryPollFloor`），恢复后自动回到常规节奏；
  冷却是「一周后才恢复」时不加速，避免无意义刷接口。
- **额度恢复后账号仍被冻结到 resetTime**：新增 `Account.CooldownCause`
  区分冷却来源。额度来源的冷却（可能远在一周后）在额度确认恢复时立刻解除
  （`ClearQuotaCooldown`）；429 来源的短避让保持不动。
- **UA 过期自检**：启动拉完模型表后检查是否缺少新代际模型（`gemini-4-argon*`），
  缺了就告警 —— 因为 UA 过期是静默降级，不报错但少给模型与额度组。
- **`ags usage` 失败时错误被打印两遍**：改为逐账号打印 + 末尾一句摘要。
- **`TestFormatCooldown` 在 23:59 附近偶发失败**：测试用「现在 + 90 秒」，
  跨天时断言必挂。改为锚定本地正午。

## [v0.7.0] - 2026-10-23

### Fixed
- **上游 User-Agent 代际（agy ≥1.2.8 起）**：`antigravity-cli/1.2.9` 已被上游**静默降级** —— `fetchAvailableModels` 只回 23 个模型（缺 Gemini 4 Argon），`retrieveUserQuotaSummary` 干脆不返回 `Gemini Models` 组。表现是 `ags usage`/`serve` 永远显示「未找到 GEMINI 组」，自动切号完全失效，且没有任何报错。现改为 `antigravity/cli/<本机 agy 版本> (aidev_client; os_type=…; arch=…)`，版本在启动时从 `agy --version` 读取。
- **模型发现（agy ≥1.4）**：agy 启动时先 `GET /v1beta/models?pageSize=1000`（后跟 `/v1/models`）问网关要模型表。serve 原先把这个请求透传给上游，得到 Google 的 HTML 404，agy 于是退回内置目录并发 `gemini-3.1-pro-preview` 这类已下线的名字 —— 用户看到的是「一提问就 404 NOT_FOUND」。网关现自行回答这两种发现请求。
- **努力档位模型（Gemini 4 Argon 一族）**：agy 1.4.6 会把选中的档位从模型名里摘掉、改走 `thinkingConfig`，实际发 `gemini-4-argon`（裸名），而上游只有 `gemini-4-argon-{low,medium,high}`。新增档位别名推导后，Argon 与 Claude 的 Low/Medium/High 都不再 404。
- **额度分组 `Gemini 4 Argon`**：上游新增独立计量的 Argon 组（只有周窗口 `gemini-argon-wtu-weekly`）。旧的三级认组在模糊匹配时会把 Argon 组认成主 GEMINI 组；现在 Argon 单独成一路参与耗尽判定，主组槽位不被侵占。
- **`Describe` 显示 Argon**：`ags usage` 与切号日志会多出一段 `Argon 周 xx.xx%`，便于解释「主组还有额度却切号」。

## [v0.6.0] - 2026-10-04

### Fixed
- **托管模式 Gateway 环境变量失效**：agy ≥1.2.x 已移除 `AGY_GATEWAY_URL`，只认 `AGY_LLM_GATEWAY_URL`（实测 1.2.16 二进制中旧名出现 0 次）。`ags` 改为注入 `AGY_LLM_GATEWAY_URL`，修复新版 agy 下 Gateway 未被接管的问题。

### Added
- **无 Secret Service 环境降级**：仅当 Keyring 后端不可达（如 Termux / 无头服务器无 DBus Secret Service）时才回落 agy 本地凭据文件 `~/.gemini/antigravity-cli/antigravity-oauth-token`（可用 `AGY_TOKEN_FILE` 覆盖）；后端可达但无条目或写失败一律如实报错，不降级。
- **Android/Termux 支持**：发布 `android/arm64` 预编译包；`install.sh` 自动识别 Termux 并安装到 `$PREFIX/bin`。
- **无头登录体验**：`ags login` 在无图形会话（无 `DISPLAY`/`WAYLAND_DISPLAY`）时不再尝试拉起浏览器；Termux 下改用 `termux-open-url`。

## [v0.5.1] - 2026-09-29

### Fixed
- **测试污染真实用户缓存**：`daemon_regression_test.go` 只隔离了账号池（`AGS_DATA_DIR`），`daemonSyncOnce` 内部的落盘仍走 `os.UserCacheDir()`，导致 `go test` 把假账号 `b@x` 写进真实的 `~/.cache/ags/state.json`，令 `ags status` 显示误导性的重启提示。

### Added
- **`AGS_CACHE_DIR`**：可覆盖缓存根目录（daemon 选中状态 `state.json` 与 TUI 日志 `tui.log`），便于测试隔离与自定义存放；未设置时仍回落系统用户缓存目录。

## [v0.5.0] - 2026-09-27

### Changed
- **彻底改名 `agsw` → `ags`**：二进制、仓库、Go module、环境变量（`AGS_*`，兼容旧 `AGSW_*`）、数据目录（旧 `~/.local/share/agsw` 自动迁走）全统一；`agsw gui` 早已移除，历史版本见下。

## [v0.4.2] - 2026-09-27

### Fixed
- **TUI 未知 flag 透传 agy**：`agsw --dangerously-skip-permissions` 这类 agy 参数不再报错进帮助界面；只有 `--` 仍可强制其后全归 agy。

## [v0.4.1] - 2026-09-27

### Added
- **daemon 选中落盘与 `status` 重启提示**：`state.json` 记录选中账号，`status` 在 Keyring 与选中不一致时直接提示重启。

### Fixed
- **`stopAgy` 按 OS 区分**：Windows 跳过注定失败的 `Interrupt`，短等待后直接 Kill；Unix 保持优雅中断。

## [v0.4.0] - 2026-09-27

### Added
- **`agsw daemon`（轻量本体）**：前台常驻，只做额度轮询 + Keyring 同步 + 重启提醒，不劫持流量、不托管 agy；原生 `/usage` 与同步状态天然一致。
- **`agsw use <name> [--force]`（手动范式）**：先验额度再写 Keyring，无额度拒绝（`--force` 强行）。
- **429 单号即查**：触发只查当事账号（1 次请求），常规轮询才全量。
- **轮询抖动**：每轮叠加 ±25%，打散机械周期节拍。

### Changed
- **默认轮询间隔 1m → 3m**（`DefaultQuotaInterval`）；`serve`/`tui`/`daemon` 共用。
- **401 触发自愈**：上游 401 打 30s 冷却并唤醒额度轮询，对齐 429。
- **429 冷却保持**：健康轮询不再洗掉未过期的 429/401 避让（`SetCooldownMax`/`ClearExpiredCooldown` 原子语义）；耗尽分支取最晚。
- **`RefreshAll` 并发化**：不再持全局锁跨网络刷新，各号持细粒度锁并发。
- **CLI 改名**：裸 `agsw` 即 TUI，移除 `agsw gui` 子命令（TUI 日志改 `~/.cache/agsw/tui.log`）；400 错误体改 JSON 编码；损坏池文件跳过时打日志；组识别精确优先于模糊；`--print=` 等值形态识别。

### Fixed
- **空池 TUI 启动死路**：池空回落伪账号不再导致 `syncKeyringAccount` 失败退出；伪账号标记化，刷新不落盘，真名 `keyring` 账号不受影响。
- **`gui` flag 对等**：TUI 透传 `upstream/refresh/user-agent/passthrough/strip-field`。

## [v0.3.0] - 2026-09-24

### Added
- **`Selector.FreshToken` 与闲置/冷却账号凭据保鲜**：即使账号处于业务冷却状态也能独立进行 Token 刷新，彻底解决配额监控协程对闲置及冷却账号轮询时遭遇 401 报错的死循环问题，确保配额重置即刻感知并解冻。
- **活跃账号粘性（Active Account Affinity）**：选号策略优先沿用当前健康账号，避免旧账号解冻时突发“反抢”导致频繁切号。
- **模型别名后台重试与并发安全**：启动期 `FetchModels` 遇网络故障时转入后台指数退避重试，并为 `proxy.Server` 的模型别名映射表增加读写锁，消除并发竞态。
- **并发额度查询 (`agsw usage`)**：并发拉取账号池各账号实时配额信息，保持稳定显示顺序，消除串行网络延迟。
- **在飞请求保护与平滑切号**：GUI 模式下在飞请求处理期间切号自动暂存，待当前 Prompt 的 SSE 流完整输出并交付后再触发 Keyring 同步与重启，绝不中断生成。

### Fixed
- **429 故障重试时的响应头污染**：`retryResponseWriter` 独立缓冲响应头，仅在最终交付时同步，避免首轮 429 错误头泄漏至重试后的成功响应中。
- **超限响应与重试请求体的连接泄漏**：引入 `multiReadCloser` 保留底层 `Close()` 能力，防止连接与文件描述符泄漏。
- **响应体截断时的 `Content-Length` 不一致**：修复上游错误响应及 429 响应体截断后 `Content-Length` 头未同步校正导致客户端 `unexpected EOF` 的问题。
- **CONNECT 探针单向关闭挂起**：双向流量搬运均接入通道通知，任一端收到 EOF 立即关闭双向连接，解决上游先断开时连接挂死的问题。
- **已被删除账号的僵尸复活**：Token 刷新落盘前校验文件存在性，已被 `agsw drop` 的账号不再回写落盘。
- **GUI 模式子进程退出与启动等待异常**：修复子进程崩溃退出错误被吞问题，并修复 `serve` 异常退出时 `waitGateway` 盲目等待超时的缺陷。

## [v0.2.0] - 2026-09-24

### Added
- **统一启动器 (`agsw` / `agsw gui`)**：直接拉起本地 Gateway 并托管 `agy` 进程，自动注入 `AGY_GATEWAY_URL` 与 `NO_PROXY`。
- **自动 Keyring 同步与会话恢复**：账号切换后自动写入系统 Keyring，用户通过 `/resume` 即可无缝切换凭据。

## [v0.1.0] - 2026-09-23

### Added
- **`agsw login <name>`**：独立 OAuth2 授权码流程（PKCE S256 + 127.0.0.1 本地回环回调），支持多平台默认浏览器自动拉起与凭据直写账号池。
- **`agsw serve`**：反向代理服务，支持 Gemini 与 Cloud Code 双向信封改写、SSE 流式解壳、模型别名转换与请求级凭据注入。
- **额度感知与轮换**：后台轻量轮询上游配额接口，配额耗尽自动标记账号冷却；配合代理上游 429 响应即时触发快速探测与换号。
- **`agsw probe`**：流量探针工具，支持 HTTP 网关与 CONNECT 代理透明抓包诊断，敏感凭据自动脱敏。
- **账号池管理**：`add`、`list`、`status`、`drop` 命令，凭据文件采用严苛权限控制与原子写入。

### Changed
- **选号器细粒度并发控制**：Token 网络刷新重构为单账号互斥与 double-checked locking，解除全局锁对其他健康账号的读写阻塞。
- **代理 429 响应被动联动**：新增 `StatusReporter` 接口，代理层拦截 429 立即触发账号临时避让并唤醒配额轮询协程。
- **全平台浏览器拉起适配**：抽离操作系统分发逻辑，支持 Linux (`xdg-open`)、macOS (`open`) 与 Windows (`rundll32`)。

### Fixed
- **超限/异常响应体泄漏与截断修复**：`readAllLimited` 修复边界字节截断问题，超限时利用 `io.MultiReader` 保留已读字节并无缝回退透传流，避免连接泄漏。
- **OAuth 回调服务平滑退出**：回调处理器显式刷新 HTTP 响应并在后台优雅关闭，消除高并发下本地 TCP 提前断开 (EOF) 竞争。
- **SSE 换行符跨端归一化**：规范化换行处理，防止上游混合 CRLF/LF 导致客户端事件解析停滞。

### Security
- 凭据文件采用 0600 权限与临时文件原子重命名写入，账号名称严格校验防止路径穿越。
- 诊断探针自动脱敏 `Authorization`、`Cookie` 等关键凭据。
- 额度冷却状态保持纯内存维护，避免污染持久化凭据。
