# ags

**中文** | [English](README.en.md)

`agy`（Google Antigravity CLI）纯本地多账号切换器：把多个官方 `agy` 签发的账号保存在本地凭据池里，一条命令切换系统 Keyring，原生 `agy` 照常用。

**零网络请求**：`ags` 不访问任何 Google API，只做本地凭据存取与 Keyring 切换。

## 安装

```sh
# 一键安装（Linux / macOS / Termux）
curl -fsSL https://raw.githubusercontent.com/kylesean/ags/main/install.sh | sh

# Go 工具链
go install github.com/kylesean/ags/cmd/ags@latest

# 预编译包：从 GitHub Releases 下载对应架构解压到 PATH（Windows 为 zip）
```

> **Termux（Android）**：安装脚本会自动识别 Termux。无桌面 Secret Service 时，自动降级读写 `~/.gemini/antigravity-cli/antigravity-oauth-token-unified`（兼容旧版 `antigravity-oauth-token`）。

## 快速开始

### 1. 入池（每个账号只做一次）

凭据必须由官方 `agy` 签发，登录完成后用 `ags add` 抓进本地池：

```sh
agy login           # 用官方 agy 登录账号 A
ags add A           # 捕获当前 Keyring 凭据入池

agy logout
agy login           # 登录账号 B
ags add B
```

入池后两个账号会以 `0600` 权限保存在本地，之后无需反复登录。

### 2. 日常切号

两种方式任选其一：

**方式一：命令行直接切换**

```sh
ags list            # 查看池内账号及当前激活账号（● 标记）
ags use B           # 将账号 B 写入系统 Keyring
```

**方式二：交互式编号选择**

```sh
ags                 # 列出池内账号，输入编号或账号名回车切换（直接回车取消）
```

切完后重启 `agy` 生效（交互式会话可用 `/resume` 恢复）。查额度请直接用官方 `agy usage` 或会话内的 `/usage`。

## 命令一览

| 命令 | 说明 |
| --- | --- |
| `ags` | 交互式账号选择器：输入编号或账号名写入 Keyring |
| `ags add <name>` | 捕获当前 Keyring 凭据入池（先用官方 `agy` 登录） |
| `ags list` | 列出本地账号池与当前 Keyring 身份 |
| `ags status` | 查看当前 Keyring 详情与池状态 |
| `ags use <name>` | 将指定账号写回 Keyring（纯离线） |
| `ags drop <name>` | 从池中移除账号 |
| `ags <agy -参数>` / `ags -- <agy 参数>` | 原样透传给原生 `agy`（例：`ags --print 'hi'`、`ags -- usage`） |

## 选项与环境变量

界面支持中文、英文、日文，默认自动跟随系统 locale（未识别语言回落中文）：

```sh
ags -lang en list           # 临时指定语言（zh / en / ja）
AGS_LANG=ja ags status      # 通过环境变量指定语言
```

| 环境变量 | 说明 |
| --- | --- |
| `AGS_LANG` | 指定界面语言（`zh` / `en` / `ja`），优先级低于 `-lang` |
| `AGS_DATA_DIR` | 自定义账号池根目录（默认 `$XDG_DATA_HOME/ags`） |
| `AGY_KEYRING_USER` | 覆盖 Keyring 账号槽位名（默认优先 `antigravity-unified`，回落 `antigravity`） |
| `AGY_TOKEN_FILE` | 覆盖无 Secret Service 时的本地降级凭据文件路径 |

## 注意事项

- **切换后需重启 `agy`**：`agy` 启动时读一次 Keyring 并缓存，切完后重启进程即可生效。
- **过期 token 会原样写入**：`agy` 自己负责续期。若 refresh token 也失效，用 `agy login` 重新登录后执行 `ags drop <name>` 再 `ags add <name>`。
- **权限与无损透传**：池目录 `0700`、凭据文件 `0600`；`v0.10.2+` 会原样保存原始凭据 JSON 与来源槽位，切号时无损写回。
- **从旧版 `agy` 升级到 `1.6.1+`**：若环境已存在新版 `antigravity-unified` 凭据而尝试切回旧池账号，`ags` 会拒绝覆盖并提示用新版 `agy` 重登后 `drop` + `add` 刷新，避免被新槽位遮蔽导致切号静默失效。

## 合规边界

Google Antigravity Additional Terms of Service 第 6 条明确禁止第三方软件借 Antigravity OAuth 访问其服务：

> Using third party software, tools, or services to access the Service (e.g. using OpenClaw with Antigravity OAuth) is a breach of this Agreement. Such actions may be grounds for suspension or termination of your Antigravity and/or Gemini CLI accounts.

| 操作 | 是否出网 |
| --- | --- |
| `ags` / `add` / `list` / `status` / `use` / `drop` | **否** —— 仅读写本地池与系统 Keyring |
| `ags <agy 参数>` / `ags -- <agy 参数>` | 由原生 `agy` 自行出网 |

<details>
<summary>从 v0.9.x 升级必读（v0.10 范围变更）</summary>

自 `v0.10.0` 起，因上述条款风险，已彻底移除额度查询（`usage`）、反向代理、托管模式（`daemon` / `serve`）、抓包探针（`probe`）与自建 OAuth（`login`）。升级后执行这些旧命令会提示「未知命令」，这并非 bug。历史实现仍保留在 `v0.9.7` 标签中。

</details>

## 开发

```sh
go build ./...
go vet ./...
go test -race ./...
```
