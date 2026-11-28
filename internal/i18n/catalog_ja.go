package i18n

// jaCatalog は日本語の文言。
//
// プレースホルダは zh 表と完全に一致させること（TestPlaceholdersMatch）。
// 行幅は言語ごとに違ってよい — レイアウトは internal/term が吸収する。
var jaCatalog = map[string]string{
	// ---- トップレベル ----
	"cli.usage": `ags — agy のマルチアカウント切り替えツール（ローカルのみ: Google API へのリクエストなし）

使い方:
  ags                  アカウント選択: 1 つ選んで Keyring に書き込みます
  ags <agy の引数>      agy にそのまま渡します（例: ags --print 'hi'）
  ags <コマンド> [引数] サブコマンドを実行

コマンド:
  add      現在の Keyring 資格情報をプールに取り込む（先に公式 agy でログイン）
  list     プール内のアカウント一覧
  status   現在の Keyring 身元とプール状態
  drop     プールからアカウントを削除
  use      プールのアカウントを Keyring に書き込む（オフライン: 確認も更新もしません）
  usage    agy -p "/usage" の JSON 出力を解析（オフライン）

クォータ（照会は公式クライアント、ags は描画のみ）:
  agy -p "/usage" --output-format json | ags usage
  agy -p "/usage" --output-format json > u.json && ags usage -file u.json

各コマンドの引数は "<コマンド> -h" で確認できます。
`,
	"cli.unknownCmd": "不明なコマンド %q\n\n%s",
	"cli.error":      "ags: %s",

	// ---- 共通 ----
	"common.yes":          "あり",
	"common.no":           "なし",
	"common.present":      "あり",
	"common.absent":       "なし",
	"common.dash":         "-",
	"common.expiredAt":    "期限切れ（%s）",
	"common.inDurationAt": "%s 後（%s）",
	"common.warning":      "警告",

	// ---- 列見出し ----
	"col.name":    "名前",
	"col.email":   "メール",
	"col.expiry":  "token 有効期限",
	"col.refresh": "refresh",
	"col.current": "現在",

	// ---- add ----
	"add.usage":     "使い方: ags add <名前>",
	"add.exists":    "プールに %q が既にあります。上書きするには先に ags drop %s を実行してください",
	"add.readFail":  "現在の資格情報の読み取りに失敗しました: %w",
	"add.emailChk":  "メールが既にプールにあるかの確認に失敗しました: %w",
	"add.emailDup":  "メール %s は既に存在します（アカウント %s）。別の Google アカウントを使ってください。置き換えるには先に ags drop %s を実行してください",
	"add.captured":  "取り込みました → %s",
	"add.noRefresh": "refresh_token がないため、自動更新は行われません",
	"add.stored":    "保存先",

	// ---- login ----

	// ---- list ----
	"list.noArgs":            "list は引数を取りません",
	"list.empty":             "プールは空です（%s）",
	"list.emptyHint":         "使い方: 先に agy でログインし、次に ags add <名前> を実行してください",
	"list.keyring":           "keyring の現在値: %s",
	"list.keyringUnreadable": "keyring の現在値: (読み取り失敗、または未ログイン)",

	// ---- status ----
	"status.noArgs":      "status は引数を取りません",
	"status.keyringHdr":  "== keyring の現在の身元 ==",
	"status.readFail":    "読み取りに失敗しました: %v",
	"status.email":       "メール",
	"status.auth":        "auth",
	"status.expiry":      "token 有効期限",
	"status.refresh":     "refresh",
	"status.poolHdr":     "== アカウントプール ==",
	"status.poolEmpty":   "(空)",
	"status.accountLine": "  %s %s  token 期限 %s%s",
	"status.poolDir":     "プールのディレクトリ: %s",
	"status.selectionMismatch": "ヒント: ags は %s に keyring を %s (%s) に書き換えましたが、" +
		"現在の keyring は %s です。%s を使うには ags use %s を実行して agy を再起動してください",

	// ---- drop ----
	"drop.usage":   "使い方: ags drop <名前>",
	"drop.deleted": "%s を削除しました",

	// ---- use ----
	"use.usage":    "使い方: ags use [--force] <名前>",
	"use.noToken":  "アカウント %s には有効なトークンも refresh_token もありません",
	"use.switched": "keyring を切り替えました → %s (%s)",
	"use.restart":  "agy を再起動してください（対話セッションでは /resume で復帰）",

	// ---- usage ----
	"usage.account":       "Account: %s",
	"usage.noGroups":      "クォータグループが見つかりません（上流の API 変更、または UA が古い可能性）",
	"usage.parseSource":   "取得元: %s（agy 公式出力をローカルで解析）",
	"usage.parseStdin":    "stdin",
	"usage.noStdin":       "入力がありません: agy の出力をパイプするか -file を指定してください。\n  例: agy -p \"/usage\" --output-format json | ags usage",
	"usage.parseFail":     "agy 出力の解析に失敗しました: %w",
	"usage.parseEmpty":    "クォータグループがありません: agy -p \"/usage\" --output-format json の出力か確認してください",
	"usage.parseReadFail": "入力の読み取りに失敗しました: %w",
	"usage.window5h":      "5時間リミットの残量",
	"usage.windowWeekly":  "週間リミットの残量",
	"usage.available":     "クォータあり",
	"usage.unknown":       "クォータ不明",
	"usage.refreshesIn":   "%s 後にリセット",
	"usage.refreshesSoon": "まもなくリセット",

	// 長さの断片。日本語は助数詞が異なるため、文単位ではなく断片で結合する。
	"usage.durDaysHours": "%d日%d時間",
	"usage.durDays":      "%d日",
	"usage.durHoursMins": "%d時間%d分",
	"usage.durHours":     "%d時間",
	"usage.durMins":      "%d分",

	// ---- tui ----
	"tui.pickHdr":     "切り替えるアカウントを選択:",
	"tui.pickPrompt":  "番号かアカウント名を入力（空行で中止）: ",
	"tui.empty":       "アカウントプールが空です: 先に公式 agy でログインし、ags add <name> を実行してください",
	"tui.cancelled":   "中止しました",
	"tui.badChoice":   "無効な選択: %s",
	"tui.agyNotFound": "agy が見つかりません。インストールして PATH に追加してください: %w",

	// ---- プール / keyring ----
	"pool.syncFail":        "アカウント %s の Keyring への同期に失敗しました: %w",
	"pool.loadFail":        "切り替え先アカウント %q の読み込みに失敗しました: %w",
	"pool.identityChanged": "アカウント %s の身元が変わったため、Keyring への書き込みを拒否しました",
	"pool.noCredentials":   "アカウント %s に書き込める資格情報がありません",

	// ---- serve / daemon ----

	// ---- probe ----

	// ---- フラグの説明 ----
	"flag.account":      "指定したアカウントのみ照会",
	"flag.upstream":     "CloudCode 上流のベース URL",
	"flag.usageTimeout": "アカウントごとのクォータ照会タイムアウト",
	"flag.compact":      "1 行のコンパクト出力（スクリプト/パイプ用）",
	"flag.parseFile":    "-parse と併用：ファイルから読み込み。空または - で stdin",

	// ---- クォータ ----
	// ---- 以前漏れていた key（TestAllUsedKeysExist が検出）----
	"usage.noArgs": "usage は位置引数を取りません",
	// ---- 低レベルエラー（ユーザーの対応が必要なもの）----
	"keyring.noEntry":         "keyring に service=%s / username=%s の項目がありません（agy に未ログイン？）",
	"keyring.readFail":        "keyring の読み取りに失敗しました: %w",
	"keyring.badJSON":         "資格情報が正しい JSON ではありません: %w",
	"keyring.idTokenSegments": "id_token のセグメント数が %d です（3 であるべき）",
	"keyring.nilSecret":       "認証情報が nil です",
	"keyring.marshalFail":     "認証情報のシリアライズに失敗しました: %v",
	"keyring.writeFail":       "keyring への書き込みに失敗しました: %v",
	"keyring.emptyEntry":      "keyring のエントリが空です",
	"keyring.tokensEmpty":     "認証情報の access_token と refresh_token が両方空です",
	"keyring.noIDToken":       "認証情報に id_token がありません（agy が独自形式で書き込むと含まれません）",
	"keyring.noEmail":         "id_token の email クレームも id_token_email もありません",
	"keyring.decodeFail":      "id_token の payload デコードに失敗しました: %v",
	"keyring.claimsFail":      "id_token の claims 解析に失敗しました: %v",
	"serve.modelsLoaded":      "モデルマッピングを読み込みました",
}
