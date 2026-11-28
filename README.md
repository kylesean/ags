# ags

**中文** | [English](README.en.md)

`agy` 多账号切换器：多个 Google 账号养在本地池里，一条命令把系统 Keyring 切到指定账号，原生 `agy` 照常用。

> ## ⚠️ v0.10 范围变更（先读这段）
>
> 本版本**删除了全部额度查询能力**，以及依赖它的反向代理、`daemon` 托管模式、`serve`、`probe` 抓包探针和 `login` 自建 OAuth。
>
> 原因：这些功能都要访问 Antigravity 的内部端点、并复用它的 OAuth client。官方《Additional Terms of Service》第 6 条把这件事写得很明确（见 [合规边界](#合规边界)）。
>
> **现在 `ags` 不发任何 Google API 请求**，只做本地凭据搬运。
>
> 升级后 `ags serve` / `ags daemon` / `ags login` / `ags probe` 会报「未知命令」——这不是 bug。需要旧功能请回到 `v0.9.7`。

## 安装

```sh
# 一键脚本（Linux / macOS）
curl -fsSL https://raw.githubusercontent.com/kylesean/ags/main/install.sh | sh

# Go 工具链
go install github.com/kylesean/ags/cmd/ags@latest

# 预编译包：GitHub Releases 按系统架构下载解压到 PATH（Windows 用 zip）
```

**Termux（Android）**：安装脚本会自动识别 Termux。没有桌面 Secret Service 时，`ags` 自动降级读写 agy 的本地凭据文件 `~/.gemini/antigravity-cli/antigravity-oauth-token`（可用 `AGY_TOKEN_FILE` 覆盖）。

## 多语言

```sh
ags                 # 跟随 LANG / LC_ALL
ags -lang en        # 强制英文
AGS_LANG=ja ags     # 强制日文
```

其它语言回落到中文。

## 快速开始

### 1. 入池（每个账号只做一次）

凭据必须由**官方客户端签发** —— `ags` 不再自己登录：

```sh
agy                 # 用官方 agy 登录账号 A（浏览器授权，正常流程）
ags add A           # 把 agy 刚写进 Keyring 的凭据抓进池子

agy                 # 在 agy 里退出 → 登录账号 B
ags add B
```

之后这两个号就存在本地池里，不用再重复登录。

### 2. 日常切号

```sh
ags list            # 看有哪些号、当前是哪个
ags use B           # 把 B 的凭据写进系统 Keyring
ags                 # 或者直接进选择器，挑一个回车
```

切完重启 `agy`（交互式会话执行 `/resume` 恢复）。

## 看额度

`ags` 不查额度。**查询由官方客户端负责，`ags` 只把它的输出渲染成表**：

```sh
# 管道
agy -p "/usage" --output-format json | ags usage

# 或落盘再看
agy -p "/usage" --output-format json > u.json
ags usage -file u.json
```

交互式会话里也可以直接在 agy 敲 `/usage`。

输出会按组排好（GEMINI → 其它 → Argon），每个窗口一条进度条 + 一个状态行：

```text
GEMINI MODELS

  Weekly Limit Remaining
  [████████████████░░░░░░░░] 65.85%
  Quota available

  Five Hour Limit Remaining
  [██████████░░░░░░░░░░░░░░] 42.80%
  Quota available
```

## 命令

| 命令 | 说明 |
| --- | --- |
| `ags` | 账号选择器：列池 → 选一个 → 写 Keyring |
| `ags <agy 参数>` | 原样透传给 agy（例：`ags --print 'hi'`、`ags -c`） |
| `ags add <name>` | 捕获当前 Keyring 凭据入池（先用官方 agy 登录） |
| `ags list` | 列出账号池 |
| `ags status` | 当前 Keyring 身份与池状态 |
| `ags use <name>` | 把池里的账号写进 Keyring（离线） |
| `ags drop <name>` | 从池中移除账号 |
| `ags usage [-file PATH]` | 解析 `agy -p "/usage"` 的 JSON（离线） |

## 常用选项

```sh
ags -lang en                       # 切语言（en / zh / ja）
ags --print 'hi'                   # agy 参数直接透传（`--` 之后也行）
ags usage -file u.json             # 从文件读；不给 -file 则读 stdin
```

## 合规边界

官方《Google Antigravity Additional Terms of Service》第 6 条：

> Using third party software, tools, or services to access the Service (e.g. using OpenClaw with Antigravity OAuth) is a breach of this Agreement. Such actions may be grounds for suspension or termination of your Antigravity and/or Gemini CLI accounts.

`v0.10` 的设计目标就是落到这条线以内：**不借 Antigravity 的 OAuth 访问任何 Google 端点**。

| 操作 | 出网？ |
| --- | --- |
| `ags`（选择器）/ `add` / `list` / `status` / `drop` / `use` | **否** —— 只读写本地池与系统 Keyring |
| `ags usage` | **否** —— 只解析你喂给它的文本 |
| `ags <agy 参数>` | 由 agy 自己出网（那是官方客户端） |

剩下的唯一争议点是「多账号轮换」本身；那已经不是技术层面能定性的问题，但至少这个工具本身不再触碰任何 Google API。

## 注意

- 切换后必须重启 `agy` 生效（`agy` 启动时读一次 Keyring 并缓存），交互式会话用 `/resume` 恢复。
- 过期 token 会被原样写入 Keyring：`agy` 是官方客户端，它自己会续期。若 refresh token 也已失效，重新用 `agy` 登录，然后 `ags drop <name>` 再 `ags add <name>`。
- 账号池目录 `0700`、凭据文件 `0600`。
- 无桌面 Secret Service 的环境自动降级到 agy 的本地凭据文件。

## 开发

```sh
go build ./...
go vet ./...
go test ./...
```

## 致谢

`v0.9.x` 的额度查询、反向代理与托管模式来自早期设计；`v0.10` 因条款风险整体移除，历史实现仍可在 `v0.9.7` 标签中查阅。
