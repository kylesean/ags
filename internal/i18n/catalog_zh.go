package i18n

// zhCatalog 是简体中文文案（项目原语言，也是缺译文时的兜底）。
//
// key 集合在这里是权威：其它语言缺 key 会被 TestAllKeysTranslated 判失败。
var zhCatalog = map[string]string{
	// ---- 顶层 ----
	"cli.usage": `ags — agy 多账号切换器（纯本地：不发任何 Google API 请求）

用法:
  ags                  账号选择器：选一个号写进系统 Keyring
  ags <agy 参数>        原样透传给 agy（例：ags --print 'hi'）
  ags <命令> [参数]     执行子命令

命令:
  add      捕获当前系统 Keyring 凭据入池（先用官方 agy 登录）
  list     列出账号池中的账号
  status   显示当前 Keyring 身份与账号池状态
  drop     从池中移除指定账号
  use      把池里的账号写进 Keyring（离线，不验额、不续期）
  usage    解析 agy -p "/usage" 的 JSON 输出（离线）

看额度（由官方客户端负责查询，ags 只做渲染）:
  agy -p "/usage" --output-format json | ags usage
  agy -p "/usage" --output-format json > u.json && ags usage -file u.json

各命令用 "<命令> -h" 查看参数。
`,
	"cli.unknownCmd": "未知命令 %q\n\n%s",
	"cli.error":      "ags: %s",

	// ---- 通用 ----
	"common.yes":          "是",
	"common.no":           "否",
	"common.present":      "有",
	"common.absent":       "无",
	"common.dash":         "-",
	"common.expiredAt":    "已过期（%s）",
	"common.inDurationAt": "%s 后（%s）",
	"common.warning":      "警告",

	// ---- 列头 ----
	"col.name":    "名字",
	"col.email":   "邮箱",
	"col.expiry":  "token 过期",
	"col.refresh": "refresh",
	"col.current": "当前",

	// ---- add ----
	"add.usage":     "用法: ags add <name>",
	"add.exists":    "池里已有 %q，要覆盖请先 ags drop %s",
	"add.readFail":  "读取当前凭据失败: %w",
	"add.emailChk":  "检查邮箱是否已在账号池失败: %w",
	"add.emailDup":  "邮箱 %s 已存在（账号 %s），请使用不同 Google 账号；如需替换请先 ags drop %s",
	"add.captured":  "已捕获 → %s",
	"add.noRefresh": "无 refresh_token，之后无法自动续期",
	"add.stored":    "存放",

	// ---- login ----

	// ---- list ----
	"list.noArgs":            "list 不接受参数",
	"list.empty":             "账号池为空（%s）",
	"list.emptyHint":         "用法: 先在 agy 登录某号，再 ags add <name>",
	"list.keyring":           "keyring 当前: %s",
	"list.keyringUnreadable": "keyring 当前: (读取失败或未登录)",

	// ---- status ----
	"status.noArgs":      "status 不接受参数",
	"status.keyringHdr":  "== keyring 当前身份 ==",
	"status.readFail":    "读取失败: %v",
	"status.email":       "邮箱",
	"status.auth":        "auth",
	"status.expiry":      "token 过期",
	"status.refresh":     "refresh",
	"status.poolHdr":     "== 账号池 ==",
	"status.poolEmpty":   "(空)",
	"status.accountLine": "  %s %s  token 过期 %s%s",
	"status.poolDir":     "池目录: %s",
	"status.selectionMismatch": "提示: ags 于 %s 把 keyring 写为 %s (%s)，当前 keyring 是 %s；" +
		"要用 %s 请执行 ags use %s 并重启 agy",

	// ---- drop ----
	"drop.usage":   "用法: ags drop <name>",
	"drop.deleted": "已删除 %s",

	// ---- use ----
	"use.usage":    "用法: ags use [--force] <name>",
	"use.noToken":  "账号 %s 无可用 token 且无 refresh_token",
	"use.switched": "已切换 keyring → %s (%s)",
	"use.restart":  "请重启 agy 生效（交互式会话执行 /resume 恢复）",

	// ---- usage ----
	"usage.account":       "Account: %s",
	"usage.noGroups":      "未找到任何额度组（上游可能改接口或 UA 已过期）",
	"usage.parseSource":   "来源: %s（agy 官方输出，本地解析）",
	"usage.parseStdin":    "stdin",
	"usage.noStdin":       "没有输入：把 agy 的输出管道进来，或用 -file 指定文件。\n  例: agy -p \"/usage\" --output-format json | ags usage",
	"usage.parseFail":     "解析 agy 输出失败: %w",
	"usage.parseEmpty":    "输入里没有额度组：确认这是 agy -p \"/usage\" --output-format json 的输出",
	"usage.parseReadFail": "读取输入失败: %w",
	"usage.window5h":      "五小时额度剩余",
	"usage.windowWeekly":  "每周额度剩余",
	"usage.available":     "额度可用",
	"usage.unknown":       "额度未知",
	"usage.refreshesIn":   "将于 %s 后刷新",
	"usage.refreshesSoon": "即将刷新",

	// 时长片段：中英日的数量词差异很大，必须按片段拼，不能整句替换。
	"usage.durDaysHours": "%d天%d小时",
	"usage.durDays":      "%d天",
	"usage.durHoursMins": "%d小时%d分",
	"usage.durHours":     "%d小时",
	"usage.durMins":      "%d分",

	// ---- tui ----
	"tui.pickHdr":     "选择要切到的账号：",
	"tui.pickPrompt":  "输入编号或账号名（回车取消）: ",
	"tui.empty":       "账号池是空的：先用官方 agy 登录，再执行 ags add <name>",
	"tui.cancelled":   "已取消",
	"tui.badChoice":   "无效的选择: %s",
	"tui.agyNotFound": "找不到 agy，请先安装并加入 PATH: %w",

	// ---- 账号池 / keyring ----
	"pool.syncFail":        "同步账号 %s 到 Keyring 失败: %w",
	"pool.loadFail":        "加载切换账号 %q 失败: %w",
	"pool.identityChanged": "账号 %s 身份已变化，拒绝写入 Keyring",
	"pool.noCredentials":   "账号 %s 缺少可写入的凭据",

	// ---- serve / daemon ----

	// ---- probe ----

	// ---- flag 说明 ----
	"flag.account":      "只查询指定账号",
	"flag.upstream":     "CloudCode 上游地址",
	"flag.usageTimeout": "每个账号的额度查询超时",
	"flag.compact":      "单行紧凑输出（脚本/管道用）",
	"flag.parseFile":    "配合 -parse：从文件读取；留空或 - 读 stdin",

	// ---- 额度 ----
	// ---- 之前漏掉的 key（由 TestAllUsedKeysExist 抓出）----
	"usage.noArgs": "usage 不接受位置参数",
	// ---- 底层错误（用户可能需要行动的那些）----
	"keyring.noEntry":         "keyring 中没有 service=%s / username=%s 条目（是否尚未在 agy 登录？）",
	"keyring.readFail":        "读取 keyring 失败: %w",
	"keyring.badJSON":         "凭据不是合法 JSON: %w",
	"keyring.idTokenSegments": "id_token 段数异常（%d 段，应为 3）",
	"keyring.nilSecret":       "凭据为 nil",
	"keyring.marshalFail":     "序列化凭据失败: %v",
	"keyring.writeFail":       "写入 keyring 失败: %v",
	"keyring.emptyEntry":      "keyring 条目内容为空",
	"keyring.tokensEmpty":     "凭据里 access_token 与 refresh_token 均为空",
	"keyring.noIDToken":       "凭据缺少 id_token（agy 自己登录时写的格式没有它）",
	"keyring.noEmail":         "凭据里既没有 id_token 的 email，也没有 id_token_email",
	"keyring.decodeFail":      "解码 id_token payload 失败: %v",
	"keyring.claimsFail":      "解析 id_token claims 失败: %v",
	"serve.modelsLoaded":      "模型映射已加载",
}
