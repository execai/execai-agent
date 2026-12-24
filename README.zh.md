[English](README.md) | [Русский](README.ru.md) | [Español](README.es.md) | [Deutsch](README.de.md) | **中文**

🌐 **官网：**[execai.ru](https://execai.ru) · 💬 网页聊天：[chat.execai.ru](https://chat.execai.ru) · 🖥 编辑器：[ExecAI Studio](https://github.com/execai/execai-studio)

---

# execai — 终端 AI 编程助手

execai — 终端优先的 AI 编程助手，与你喜欢的 LLM 提供方（Claude、GPT-5、Kimi K3、GLM-5.2 等）无缝协作 — 用你自己的订阅，或者用我们的。这是一个 Claude Code 风格的 CLI agent，真正跑在你自己的机器上：读文件、执行命令、与 kubernetes 对话，然后把结果聊给你听。它支持 **12 个来源** — 我们的 ExecAI 后端 + 你自己的 Z.ai / Kimi Code / Anthropic / OpenAI 订阅 + 本地的 Claude Code / OpenAI Codex CLI / Ollama（云端或本地）。你可以随时在它们之间切换，会话历史保持共享。另外还支持 **任意你自己的 OpenAI 或 Anthropic 兼容地址**（LM Studio、vLLM、LiteLLM、公司网关……）。每个来源的模型列表都来自提供商本身，而不是内置在 agent 里的列表。

```
execai R6.78 · openai/gpt-5 · it@execai.ru · ~
Type a task. /model — models, /help — commands, /quit — exit.

› check free disk space on server dev01
```

![demo](scripts/demo.gif)

![execai ui — 独立窗口中的对话](docs/ui-demo-en.gif)

*`execai ui` — 独立窗口中的同一对话：三种外观，浅色和深色主题 — [指南](docs/en/ui.md)。*

> **ℹ 只有 ExecAI 模型需要 ExecAI 账号和套餐**（`execai` 源；任意套餐，前 3 天 1 ₽）——Work 和 Max 套餐还提供同步（以后还将提供网页控制台）。你自己的提供商密钥（`/connect zai|kimi|openai|anthropic|openrouter|custom <key>`、本地 `claude-cli` / `codex-cli`）和本地模型（`/source ollama`）无需账号即可使用；密钥永远不会离开你的机器。开通套餐：[execai.ru](https://execai.ru)。

**Ink-style 渲染**（自 R5.107 起默认开启）：消息历史直接写入终端 scrollback（原生文本选择可用，且不会在更新时被清空）。流式输出和输入区域位于底部的动态区域。就像 Claude Code 一样。

---

## 目录

1. [第七版新功能](#第七版新功能)
1. [安装](#安装)
2. [首次运行](#首次运行)
3. [与 agent 对话](#与-agent-对话)
4. [源 — ExecAI 与订阅](#源--execai-与订阅)
5. [模型](#模型)
6. [图片和文件](#图片和文件)
7. [Effort — 推理强度](#effort--推理强度)
8. [Loop 和 Autoloop — 重复与等待](#loop-和-autoloop--重复与等待)
9. [Agent 记忆（EXECAI/MEMORY.md）](#agent-记忆)
10. [项目与后台模式 —— 网页 → 代理](#项目与后台模式--网页--代理)
11. [消费 / `/usage`](#消费--usage)
12. [命令与快捷键](#命令与快捷键)
13. [会话与历史](#会话与历史)
14. [文件位置](#文件位置)
15. [故障排查](#故障排查)

---

## 安装

### Linux / macOS（Intel 与 Apple Silicon）

```bash
curl -fsSL https://raw.githubusercontent.com/execai/execai-agent/main/install.sh | bash
```

二进制文件默认来自 **GitHub Releases**。在俄罗斯/独联体，Yandex 镜像通常快得多——脚本会为 `ru` 区域设置自动选择它，也可以强制使用：

```bash
curl -fsSL https://storage.yandexcloud.net/execai-agent-prod/execai/stable/install.sh | MIRROR=yandex bash
```

二进制文件默认来自 **GitHub Releases**。在俄罗斯/独联体地区 Yandex 镜像通常快得多 — 脚本会为 `ru` locale 自动选择，也可以用 `MIRROR=yandex` 强制指定。

脚本会：
- 检测你的架构（`linux-amd64`、`linux-arm64`、`darwin-amd64`、`darwin-arm64`），
- 校验 SHA256，
- 将二进制文件放到 `/usr/local/bin/execai`（使用免密 sudo）或 `~/.local/bin/execai`，
- 清理 PATH 中过时的 execai 副本，以及 rc 文件中失效的 `/tmp/execai*` 条目，
- 在 macOS 上，自动去除 `com.apple.quarantine`（Gatekeeper）。

安装完成后 — 在**新终端**里直接输入 `execai`。在当前终端里 — 如果你之前装过 `execai` 且 bash 缓存了旧路径，`hash -r` 就能解决。

### Windows 10/11（amd64 和 ARM64）

```powershell
iwr -useb https://storage.yandexcloud.net/execai-agent-prod/execai/stable/install.ps1 | iex
```

自动识别架构（amd64 / arm64，适配 Copilot+ PC），请求一次 **UAC** 权限，将安装目录加入 Defender 排除列表（否则杀毒软件可能会误删二进制文件），把 `execai.exe` 下载到 `%LOCALAPPDATA%\execai\`，并注册到 User PATH。

> 请从 **Windows Terminal** 运行（不要用老的 `cmd.exe`/conhost）— 这样 TUI（bubbletea）才能正确渲染。

安装完成后，验证一下：
```bash
execai version
# execai R7.NN
```

### 更新

```bash
execai update          # 用当前发布版本替换正在运行的副本
execai update --check  # 只显示版本
execai update --user   # 安装到 ~/.local/bin（Windows：%LOCALAPPDATA%\execai）
```

绝不调用 `sudo`，也不会删除其他 execai 副本。下载内容会与 SHA256SUMS 核对；如果新版本无法启动，则保留旧版本。`execai ui` 的面板菜单中也有同样的功能。

### 固定到特定版本

```bash
curl -fsSL https://raw.githubusercontent.com/execai/execai-agent/main/install.sh | VERSION=7.2 bash
```

### 手动下载

如果你更愿意自己拿二进制文件而不运行安装脚本 — 所有版本连同校验和都在 GitHub Releases：

**https://github.com/execai/execai-agent/releases/latest**

选择你平台对应的归档文件（`execai-{linux,darwin,windows}-{amd64,arm64}.{tar.gz,zip}`），对照 `SHA256SUMS` 校验，解压后放到 PATH 中。

---

## 首次运行

```bash
execai
```

不带任何参数时，会打开聊天 TUI。

**如果你还没登录** — agent 会显示一个浏览器确认链接，并自动为你打开：

```
👉 Open in your browser and confirm this is your agent:
   https://chat.execai.ru/agents/connect/U7XQ9F4P

(waiting, polling every 3s… once you confirm, we continue)
```

在浏览器里：
1. 如果你还没登录 ExecAI — 先登录（Yandex / VK / 邮箱）。
2. 在"Connect agent"页面，alias 字段已预填为你的主机名。可以接受，也可以修改（比如 "yz-laptop"）。点击"Confirm"。

Agent 会立刻收到 JWT 并继续运行。Token 有效期 90 天，每次 connect 时会自动续期。

首次运行时，聊天会显示 **«入门»** — 五个步骤（登录、模型、同步、把文件夹绑定到网页项目、用手机调用），每一步都标明是否已完成。`/start` 再次显示这些步骤，`/machine` — «本机» 卡片，`/phone` — 用手机调用这台机器的二维码 — [说明](docs/en/start.md)。

### 什么是持久 agent

每个 agent 都绑定到你机器上一个**稳定的 host-id**：
- Linux — `/etc/machine-id`
- macOS — `IOPlatformUUID`
- Windows — `HKLM\SOFTWARE\Microsoft\Cryptography\MachineGuid`
- 回退方案 — `~/.config/execai/host_id`（首次安装时生成的 UUID）

这意味着：如果你重装 execai、删掉 `credentials.json`、再次登录 — **后端会复用已有的会话**，agent_id 保持不变。你的设备列表里不会出现重复项。

你可以在 `chat.execai.ru/settings/agents`（左下角 UserMenu → "Agents"，终端图标）查看所有 agent 并解绑任意一个。

---

## 与 agent 对话

用自然语言描述你的任务即可：

```
› check how much space /var/log takes on server dev01
```

Agent 会：
- 弄清楚你需要什么，
- 决定使用哪个工具（Bash、Read、Grep 等），
- 在运行前展示命令，如果有危险会请求确认，
- 执行命令、读取结果、回答你。

### 危险命令的确认

只读操作（`ls`、`cat`、`git status`、`kubectl get`、`grep`）会自动运行。会改变状态的命令（`rm`、`>`、`chmod`、`kubectl delete`、`git push`）会弹出提示：

```
⚠  Confirm Bash execution
   kubectl delete pod foo-xxx
   
   [y] Once  [a] All Bash this session  [s] This command this session  [f] FOREVER  [n] Deny
```

| 按键 | 含义 |
|---|---|
| **y** | 仅本次允许 |
| **a** | 直到 execai 重启前，允许所有 Bash 调用 |
| **s** | 直到重启前，允许这条完全一样的命令（包括参数） |
| **f** | 永久允许（持久化到 `~/.config/execai/permissions.json`） |
| **n** 或 Esc | 拒绝 — agent 会收到 "user refused" |

导航：← → 或 Tab 移动焦点，Enter 确认，或直接用快捷键 `y/a/s/f/n`。

### 内置工具

| 工具 | 作用 |
|---|---|
| **Bash** | 执行 shell 命令，支持流式输出（行一出现就显示） |
| **Read** | 读取文件，支持 offset/limit，自动识别二进制 |
| **Write** | 创建/覆盖文件（需要确认） |
| **Edit** | 在文件中精确替换字符串（需要确认） |
| **Grep** | 在文件树中做正则搜索 |
| **Glob** | 按 `**/*.go` 这类模式查找文件 |
| **LS** | 列出目录 |
| **Tree** | 按深度 N 显示文件树 |
| **WebFetch** | 打开网页：HTML → 可读文本 + 可继续访问的链接（不执行 JS） |
| **WebSearch** | 联网搜索，返回答案与引用来源（需要 ExecAI 账号） |
| **AskUser** | 当决定权在你时，提出带 2–4 个选项的问题 |
| **Task** | 把子任务交给子智能体：多个并行运行，只读或可编辑 |
| **TaskWait** | 等待后台子智能体并收集结果 |
| **TaskExtend** | 给子智能体增加步数，或让到达上限的子智能体继续 |
| **TodoWrite** | Agent 内部的任务规划器 |
| **schedule_wakeup** | AI 自己安排 N 秒后唤醒（详见 [Autoloop](#loop-和-autoloop--重复与等待)） |
| **wait** | 在本轮内等待：N 秒，或直到 shell 检查成功（`until`，每 `interval` 秒轮询一次；最长 30 分钟） |

---

## 源 — ExecAI 与订阅

Agent 可以对接 **12 个不同的来源**。会话历史是共享的 — 随意切换，不会丢失上下文。

| 源 | 是什么 | 计费 |
|---|---|---|
| **execai**（默认） | 我们的网关 → 约 34 个模型任选 | ExecAI 套餐 |
| **zai** | 直连 Z.ai GLM Coding Plan | 你的 Z.ai 订阅 |
| **zai-api** | Z.ai 开放平台，按量计费 —— **与订阅同一把密钥** | Z.ai 按量计费 |
| **kimi** | Kimi Code Coding Plan（kimi.com/code） | 你的 Kimi Code 订阅 |
| **kimi-api** | Moonshot Platform 按 token 付费 | Moonshot 按 token 付费 |
| **anthropic** | 直连 Claude API（sk-ant-...） | Anthropic 按 token 付费 |
| **openai** | 直连 OpenAI API（sk-proj-...） | OpenAI 按 token 付费 |
| **openrouter** | OpenRouter — 一个密钥调用所有厂商（Claude、GPT、Gemini、DeepSeek、Qwen…） | OpenRouter 按量计费 |
| **claude-cli** | 委派给你本地的 `claude` CLI | 你的 Claude Pro/Max/Team OAuth |
| **codex-cli** | 委派给你本地的 `codex` CLI | 你的 ChatGPT Plus/Pro/Team OAuth |
| **ollama** | 云端（ollama.com）或本地（`ollama serve`） | 你的订阅 / 本地 0 ₽ |
| **custom** | 你自己的地址：任意 OpenAI 或 Anthropic 兼容服务器 — LM Studio、vLLM、llama.cpp、LiteLLM、DeepSeek、Groq、公司网关…… | 按该服务器的计费方式 |

### 套餐与门控

只有 ExecAI 模型（`execai` 源）需要 ExecAI 套餐：每次调用这类模型之前——聊天中的一轮、`/compact`、`execai run`、`execai serve` 中的任务、编辑器面板中的一轮——代理都会检查套餐（`GET /billing-vbai/my_plan`）。没有套餐或未登录时，代理不会调用模型，而是提示在哪里[开通套餐](https://chat.execai.ru/settings/payment)。任意套餐均可，前 3 天 1 ₽；仅有按量余额不算套餐。你自己的所有源——zai、zai-api、kimi、kimi-api、openai、anthropic、openrouter、claude-cli、codex-cli、自定义提供商、Ollama（本地和云端）——无需套餐、无需登录。`/plan`（或 `execai plan`）显示套餐状态；结果保存在 `plan.json` 中。只有当 ExecAI 模型是当前源时才会查询计费服务（启动时、每天、收到 402 后、切换到 `execai` 时以及执行 `/plan` 时）；使用你自己的密钥时从不查询。无法连接计费服务时，保存的结果最多沿用 7 天。`execai run` 和简单 REPL 与聊天一样使用当前源。

### 1. ExecAI — 默认

登录后 agent 会使用我们的计费。无需额外配置。

```
src : ExecAI   provider : anthropic   model : claude-sonnet-4-6
```

### 2. Z.ai Coding Plan

你自己的 $3-60/月订阅 → 你直接访问 GLM-5.2，我们不收任何费用。

1. 获取 **Coding Plan** key（不是普通的 API-key！）：
   - https://z.ai/manage-apikey/apikey-list → **Individual Coding Plan > Plan Overview**
   - 团队版：https://z.ai/manage-apikey/coding-plan/team/my-plan

   > ⚠️ 普通的 API-key 会按 token 计费，**不会**从你的订阅里扣。

2. `/connect zai sk-zai-XXXXX`
3. `/source zai` → 主模型 **GLM-5.2**

### 3. Kimi Code Coding Plan

Moonshot AI 的另一款独立产品 — 相当于他们家的 Claude Code，有独立订阅。他们的旗舰 **K3** 除了最低档位以外的所有套餐都能用。

1. 在 https://www.kimi.com/code/console 拿到 key（API keys 部分）。
2. ```
   /connect kimi sk-XXXXX
   /source kimi
   ```
3. 你的套餐会通过 `/coding/v1/models` 自动检测 — 状态栏会根据实际可用情况显示 `kimi (K3)`、`kimi (K3 + HighSpeed)` 或 `kimi (K2.7 Code)`。

模型：`k3`（主模型）、`kimi-for-coding`（K2.7 Code）、`kimi-for-coding-highspeed`。`/usage` 显示你的**真实配额**：周限制 + 滚动窗口（5 小时）+ 进度条。

### 4. Moonshot Platform（按 token 付费的 API）

普通的按 token 计费 API key（不是订阅）。如果你想在 Kimi Code 之外使用 Moonshot 模型：

1. 在 https://platform.moonshot.ai/console/api-keys 获取 key。
2. ```
   /connect kimi-api sk-XXXXX
   /source kimi-api
   ```

模型目录会动态从你账户的 `/v1/models` 拉取。主模型 → `kimi-latest`（自动别名为当前旗舰）。Key 会在 `/connect` 时校验 — 遇到 401/403 会立刻拒绝，并提示你哪个 key 该用在哪里。

### 5. Anthropic API

从 https://console.anthropic.com/settings/keys 拿到的直连 key — 按 token 付费。

```
/connect anthropic sk-ant-XXXXX
/source anthropic
```
模型：claude-sonnet-4-6、claude-opus-4-8、claude-haiku-4-5。

### 6. OpenAI Platform（按 token 付费的 API）

从 https://platform.openai.com/api-keys 拿到的直连 key — 按 token 付费。

```
/connect openai sk-proj-XXXXX
/source openai
```

模型目录会从你账户的 `/v1/models` 拉取。主模型 → **gpt-5** → o3 → gpt-4.1 → gpt-4o（按优先级排序）。

### 7. Claude Code CLI（Claude Pro/Max/Team OAuth）

如果你已经装好了 `claude`（Claude Code），并且拥有 **Pro/Max/Team** 订阅 — 可以通过本地 OAuth 会话直接用它的配额，不需要额外的 key。

```
/connect claude-cli    # 检查 `claude` 是否在 PATH 中
/source claude-cli
```

模型直接向 `claude` 本身查询（与 Claude Agent SDK 相同的 `initialize` 请求，不消耗 token）：正是你的套餐和 CLI 版本提供的模型，使用 Claude Code 自己的名称。**默认** 不传 `--model`，使用 `claude config` 中的模型。

⚠️ **注意事项：**
- execai 的工具（Bash/Read/Write）在 claude-cli 下**不能用** — 它会启动自己的工具，用它自己的权限
- 历史以纯文本 prompt 的形式传入（没有 session-id）

### 8. OpenAI Codex CLI（ChatGPT Plus/Pro/Team OAuth）

`claude-cli` 在 OpenAI 端的等价物。通过本地 `codex` 二进制文件使用你的 ChatGPT 订阅配额（Plus/Pro/Team/Enterprise）。

**安装 codex**（Linux/macOS）：
```bash
curl -fsSL https://chatgpt.com/codex/install.sh | sh
codex login    # 在浏览器里用 ChatGPT 账户完成 OAuth
```
Windows：
```powershell
powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"
```

**在 execai 中：**
```
/connect codex-cli
/source codex-cli
```

模型直接向 `codex` 本身查询（`codex app-server` → `model/list`，与 Codex 编辑器扩展相同）：正是你的 ChatGPT 套餐提供的模型，它自己的默认模型排在最前。注意事项和 claude-cli 一样 — execai 的工具用不了，codex 会启动它自己的。

### 9. Ollama — 云端或本地

一条命令，两种模式：

**云端（ollama.com）：**
```
/connect ollama <api-key>          # key 在 https://ollama.com/settings/keys 获取
/source ollama
```
模型列表来自你的账户（带密钥请求 `/api/tags`）。Anthropic 兼容端点，支持 effort。

**本地（你自己的 Ollama）：**
```
ollama pull llama3.2               # 外部命令，你想跑什么就 pull 什么
/connect ollama local              # localhost:11434
/connect ollama local http://192.168.1.10:11434   # 你自己的 URL
/source ollama
```
模型目录通过 `/api/tags` 动态拉取。0 ₽。OpenAI 兼容端点。

### 10. 自定义提供商 — 任意 OpenAI 或 Anthropic 兼容地址

本地的 LM Studio / vLLM / llama.cpp 服务器、LiteLLM、公司网关、DeepSeek、Groq、Together、Mistral —— 任何支持这两种协议之一的服务。

```
/connect custom
```
会分步询问：**名称** → **接口类型**（1 — OpenAI 兼容 `…/chat/completions`，2 — Anthropic 兼容 `…/v1/messages`）→ **地址**（base URL）→ **API 密钥**（没有就回车）。模型列表从服务器的 `/models` 获取；如果没有，就由你自己列出模型 ID。Esc 取消。密钥只保存在你的机器上，不会写入输入历史。

一行写完 —— 适合脚本，以及已经知道答案的人：
```
/connect custom "LM Studio" openai http://localhost:1234/v1
/connect custom deepseek openai https://api.deepseek.com sk-XXXXX
/connect custom corp anthropic https://llm.corp.local sk-XXXXX --header "X-Tenant: dev"
/connect custom vllm openai http://gpu-box:8000 --models qwen3-coder,llama-4
```
名称会成为来源 id：`/source lm-studio`、`/disconnect lm-studio`。可以直接粘贴文档里的完整端点 URL —— `/chat/completions` 或 `/v1/messages` 会被去掉；裸地址是否需要 `/v1`，由 agent 询问服务器后确定。服务器没有列出的模型：`/model <id>` 会按输入使用并记住。Anthropic 兼容的自定义端点支持 effort/thinking。编辑器面板中流程相同：**连接来源 → 自定义提供商**。

### 关于切换

- **历史共享。** `/source zai` → `/source execai` → `/source ollama` — 上下文一直都在。
- **计费相互隔离。** 使用外部订阅时，ExecAI 计费**不会**扣你的钱。
- **`/subscriptions`** — 查看已连接的订阅，`/disconnect <provider>` — 移除。
- **`/source` 不带参数** — 快速选择器。
- **`/provider`** 是 `/source` 的完整别名——用你先想到的那个词即可。

---

## 模型

`/model` 不带参数 — 列出所有可用模型。`/model <id>` 或 `/model <num>` — 切换。

用自动补全更方便：
```
/model<Tab>   →  所有模型菜单，带过滤
/model deeps  →  按子串过滤
```

### 目录里都有什么（按源）

每个列表都 **来自提供商本身** —— agent 里没有内置任何列表，所以套餐新增的模型当天就会出现，下架的模型也会消失。列表在 `/connect` 时获取，每天在后台刷新一次，并保存以便离线使用。

| 来源 | 列表从哪里来 |
|---|---|
| **execai** | 约 34 个模型 —— Claude/GPT/DeepSeek/Kimi/MiniMax/Qwen/GLM，我们后端的目录 |
| **zai**、**zai-api**、**kimi**、**kimi-api**、**anthropic**、**openai**、**openrouter** | 用你的密钥请求提供商的 `/models` —— 使用提供商自己的模型名称 |
| **claude-cli** | `claude` 本身（你的套餐和 CLI 版本的模型） |
| **codex-cli** | `codex app-server`（你的 ChatGPT 套餐的模型） |
| **ollama** | `/api/tags` —— 本地运行器已下载的模型，或你的 ollama.com 账户可运行的模型 |
| **custom** | 服务器的 `/models`，加上你列出的模型 |

非对话类条目（embeddings、语音、图像、审核）会被过滤掉。提供商没有列出任何模型的来源也照样能用：`/model <id>`。

切换源时主模型会自动切换。价格和说明都在 `/model` 里。

---

## 图片和文件

### 图片

直接把 PNG/JPG/GIF/WEBP **拖拽**到终端窗口里，或者**用引号写路径**：

```
› '/home/user/Pictures/Screenshot.png' what's in this image?
```

Agent 会：
- 在你的消息里找到路径（文件名里带空格和非 ASCII 字符也没事，只要用引号括起来），
- base64 编码，
- 作为 `image_url` 发送给 vision 模型，
- 拿回描述。

**Vision 模型**（能看图的）：claude-sonnet-4-6、gpt-5.5、glm-5v-turbo、glm-4.5v。如果你当前选的不是 vision 模型 — 通过 `/model` 切换。

### 文件（文本/代码）

只要提到路径 — agent 会通过 `Read` 工具读取：

```
› take a look at internal/chat/tui.go and suggest a refactor
```

大文件会分块读取。如果 AI 漏掉了重要信息，问得更具体点（"读 100-200 行"或"找函数 X"）。

### 从剪贴板附加文件

终端无法从剪贴板传递图片（Ctrl+V）— 这是所有 TUI 的通用限制。拖拽文件是可以的（终端会粘贴路径）。

---

## Effort — 推理强度

在 Anthropic 兼容的源上支持：**zai、kimi、anthropic、ollama-cloud、claude-cli**。模型会先在内部"思考"再作答。在难题上效果会显著更好，但速度更慢、消耗更多配额。

### 等级

```
/effort                      # 打开选择器
```

六档：**off**（0）· **low**（1024）· **medium**（4096）· **high**（8192）· **xhigh**（16384）· **max**（32000）token。

选择器里的操作：**← →** 选择，**Enter** 应用，**Esc** 取消。

**Shift+Tab** 在不打开选择器的情况下循环切换 effort 等级（部分终端不支持 — 遇到这种情况回退用 `/effort`）。

设置持久化到 `~/.config/execai/config.json`，状态栏显示为 `effort : high`。

---

## Loop 和 Autoloop — 重复与等待

### `/loop` — 简单重复器

按定时器运行一个 prompt：

```
/loop 5m check the CI build status
```

每 5 分钟 agent 会重发这个 prompt。适合轮询 — "等某件事发生"。

```
/loop          # 显示当前状态
/loop stop     # 停止
```

状态栏会显示 `🔁 loop: 5m`。只在 TUI 打开时生效。

### Autoloop — AI 自己决定何时唤醒

更聪明的方式：给 AI 一个 `schedule_wakeup` 工具，让它自己决定何时回到某个任务。

例如：
```
› run `npm install`, wait for it to finish, then check the logs for errors
```

AI 会：
1. 运行 `npm install`（流式输出到聊天里）
2. 看到 install 大约需要 5 分钟
3. 调用 `schedule_wakeup(delay_seconds=300, reason="waiting for npm install", prompt_on_wake="check logs and errors")`
4. 结束当前响应
5. **5 分钟后 TUI 用 "check logs and errors" 唤醒 agent**
6. AI 从中断的地方继续 — 它能看到完整的会话历史

在 UI 里看起来是这样：
```
🌙 autoloop: wake in 5m (waiting for npm install) → prompt: "check logs and errors"
... 5 minutes later ...
› 🌙 [autoloop] check logs and errors
● ...AI continues...
```

如果 AI 判断任务已经完成 — 它就不再调用 `schedule_wakeup`，autoloop 自己就停了。

**什么时候用哪个：**
- `/loop` — 固定间隔，你已经知道要等多久
- Autoloop — 让 AI 自己判断，你只需要描述任务

---

## 第七版新功能

第七代是迄今最大的一次更新。完整说明（英文）：[scripts/release-notes](scripts/release-notes/)。

- **并行子代理。** 模型用 `Task` 工具分派子任务：同一条回复中的多个 `Task` 同时运行，`background: true` 不会打断对话，`TaskWait` 收集结果。模式 `read`（只读工具，从不提问）或 `write`（编辑工具；权限会向你询问，并标注代理名称），模型 `same | fast | <id>`。谁在做什么：输入框上方的 **「代理」** 区块、`/agents`、`/agents open N`、`/agents stop N`；编辑器面板和 execai.ru 的机器卡片上显示同一份列表。
- **默认模型改为 GLM 5.3 Flash（7.32）。** 在尚未选择模型时，代理会使用它而不是 Claude Opus 5.6：费用低很多倍。你正在使用的模型不会改变；可用 `/model` 切换。
- **在窗口中选择项目文件夹（7.30）。** `execai ui` 标题栏中的文件夹名称是一个按钮：从用户主目录开始选择文件夹、输入路径或选用最近的文件夹，并在当前窗口或新窗口中打开。外观和主题会一并保留。
- **无需 sudo 即可更新，Claude 新模型自动出现（7.28）。** `execai update` 或 `execai ui` 菜单中的同一项会安装当前发布版本；`--user` 安装到用户主目录。更新 Claude Code 后，其新模型会自动出现在列表中并显示版本号。已从目录下架的模型会由同系列的最新模型替代。
- **会保留被替换内容的同步、通知和随你迁移的项目记忆（7.21）。** 在 7.15 及更早版本中，只要某台电脑把项目绑定到空文件夹或刚克隆的文件夹，或删除了 `.execai/`，同步就可能在你所有的电脑上抹掉该项目的记忆——请更新所有电脑和 ExecAI Studio。现在，没有文件的文件夹会从服务器补齐，绝不会被当作删除；每个文件按内容而不是按时间判定，因此两台电脑上对不同文件的修改都会保留；服务器从未有过的内容会保留为副本，代理会告诉你；被替换的版本在这台电脑上保留 30 天；同步消息也会显示在编辑器面板中——[指南](docs/en/sync.md)。当你在别的窗口时，代理会告诉你一轮已完成，或它在等待你的批准或回答：桌面通知、终端自身的通知（通过 SSH 也能用）和响铃；`/notifications system|bell|off|test`。在编辑器面板中，窗口在后台时用桌面通知代替编辑器内的通知。项目记忆现在保存在 `.execai/EXECAI.md`，也就是同步会携带的文件夹，因此能到达你的其他电脑；根目录的 `EXECAI.md` 仍作为项目说明被读取，`/project memory` 可将其复制过去。来自网页的任务只在这台电脑绑定到该项目的文件夹中运行。编辑器面板全程使用界面语言。
- **入门引导、机器卡片和手机链接（7.15）。** 首次启动显示五个带勾选的步骤：登录、连接模型、开启同步、把文件夹绑定到项目、从手机调用；`/start` 可再次显示。`/machine` 是这台电脑的卡片：版本、套餐、哪些模型来源有响应、同步携带什么、网页能否联系到它（`/machine check` 重新询问每个来源）。`/phone` 绘制二维码：手机打开网页聊天，任务将发往这台机器。编辑器面板和 `execai ui` 中同样有「入门」和「我的机器」。修复：默认模式下终端的启动行（包括登录提示）没有打印出来。
- **子代理步数可见、可延长（7.8）。** 默认 50 步，启动时最多 100 步；「代理」区块和面板中显示「第 12/50 步 · 剩 38」。随时加步数：面板中的 **+25**、`/agents more N [步数]`，或由模型自己调用 `TaskExtend`；到达上限的子代理可以从停下的地方继续。新子代理的默认值：`/agents limit N` 或面板菜单。不再有五分钟强制中断：只保留 2 小时的安全上限，防止卡死（`EXECAI_SUBAGENT_TIMEOUT`，`0` 表示不限）。
- **来自网站的任务直接进入编辑器面板。** 打开项目的 VS Code / ExecAI Studio 窗口会自动接收来自网页聊天或手机的任务：任务以带「来自网站」标记的聊天形式出现，权限询问同时到达面板和网站。在面板菜单中绑定项目。Work 和 Max 套餐。
- **独立窗口中的面板 — `execai ui`。** 不需要编辑器的同一面板：没有标签页和地址栏的窗口；没有合适的浏览器时，则是 127.0.0.1 上带一次性链接的标签页。 三种外观 — Workbench、Conversation、Teletype — 各有浅色和深色主题，权限请求可以用按键回答 — [指南](docs/en/ui.md)。
- **带口令的同步 — `execai sync on`。** 记忆、设置和提供商密钥在你的机器上用同步口令加密；服务器只保存密文，无法读取。项目按项目同步：`/project publish` 把文件夹变成网页项目，`/project bind` 把网页项目展开到文件夹。Work 和 Max 套餐；`execai sync keys export|import` 直接传递提供商密钥，不经过服务器，也不需要套餐 — [指南](docs/en/sync.md)。
- **从其他代理迁移。** `CLAUDE.md`、`.cursorrules`、`AGENTS.md`、`.windsurfrules`、`GEMINI.md`、`copilot-instructions.md` 会被收入记忆：`/memory import`、`execai import --dry-run` — [指南](docs/en/migrate.md)。
- **ExecAI 模型按套餐使用，自己的密钥无需套餐。** `/plan` 显示套餐；`zai|kimi|openai|anthropic|openrouter|custom|claude-cli|codex-cli|ollama` 这些来源无需账号即可使用。

---

## 在编辑器中 — VS Code、Cursor、ExecAI Studio

同一个 agent 也运行在 [VS Code / Cursor 扩展](https://marketplace.visualstudio.com/items?itemName=execai.execai) 和 [ExecAI Studio](https://github.com/execai/execai-studio) 中。自 R6.8x 起面板支持多聊天：

- **聊天并行运行。** 每个聊天都是独立的会话，拥有自己的历史和权限。在某个聊天回答时切换标签是即时的——流在后台继续，回来时面板会从头重放本轮。同时最多运行 3 轮（`EXECAI_IDE_PARALLEL`），其余的等待空位并如实告知。
- **标签徽标。** 闪烁的点——agent 正在那里工作；绿点——已完成但你还没看；`?`——等待你的回答（权限或 AskUser 问题）；⏰——已安排唤醒。当你在别处时完成或提问的聊天还会弹出带 **打开** 按钮的提示。
- **唤醒在编辑器中同样有效。** 当模型调用 `schedule_wakeup` 时，聊天会显示「将于 14:05 唤醒 — 原因」并附 **立即** / **取消** 按钮，标签获得 ⏰。唤醒随聊天保存：关闭编辑器再打开——过期的立即触发，未来的恢复计时。
- **用 `wait` 代替承诺。** 模型被要求绝不写「五分钟后我再检查」：它会调用 `wait`（短等待，在本轮内，可轮询命令）或 `schedule_wakeup`（长等待，释放聊天）。
- **在独立窗口或浏览器中 — `execai ui`。** 同一个面板，运行在 127.0.0.1，无需编辑器。在项目目录运行 `execai ui`：如果安装了 Google Chrome、Chromium、Microsoft Edge、Yandex Browser、Brave 或 Vivaldi，面板会以没有标签页和地址栏的窗口打开；没有这类浏览器或窗口未能打开时，则通过一次性链接在默认浏览器的标签页中打开。关闭窗口或按 Ctrl+C 会停止面板；在同一文件夹再次运行会显示已打开的窗口。参数：`--window` — 只用窗口，`--browser` — 始终用标签页，`--no-open` — 只打印地址。从另一个终端停止：`execai ui --stop`；停止所有文件夹的面板：`--stop --all`。启动图标：`execai ui --install-shortcut`（用 `--remove-shortcut` 移除）。在 Safari 中通过「文件 → 添加到程序坞」创建窗口，并用 `execai ui --code` 给出的一次性代码登录 — [说明](docs/en/ui.md)。

---

## Agent 记忆

Agent 会跨会话记住事实 — 类似 Claude Code，但更简单。它会自动加载到 system prompt 里（只加载索引，不是全部内容）— 上下文保持轻量。

记忆、设置、权限和服务商密钥可以在你所有的电脑上保持一致，并用你的同步密码加密（«Work» 和 «Max» 套餐）：`/sync on` — [说明](docs/en/sync.md)。

### 文件放在哪里

**用户记忆**（跨项目、关于你个人的事实）：
```
~/.config/execai/memory/
├── MEMORY.md              ← 索引（始终在 system prompt 里）
├── user_role.md           ← 每条事实 1 个文件
├── feedback_style.md
├── project_alpha.md
└── reference_jenkins.md
```

每个文件 — frontmatter + 简短正文：
```markdown
---
name: user-role
description: senior Go engineer, live in EU
metadata:
  type: user
---

- Write in Go, less often Python
- Prefer bubbletea for TUI
- Don't use sudo unless absolutely necessary
```

在 `MEMORY.md` 里 — 一行引用对应文件：
```
- [🎯 My stack](user_role.md) — Go, bubbletea, EU timezone
```

**项目记忆**（当前 repo 专属）：
```
<CWD>/.execai/EXECAI.md    ← 单文件；随项目同步到你的其他电脑
<CWD>/EXECAI.md            ← 项目说明（常在 git 中）：每轮都会读取，只有你要求时代理才会写入
```

旧版本把项目记忆放在根目录的 `EXECAI.md` 中。它仍会被读取，但在电脑之间同步的只有 `.execai/`；`/project memory` 会把它复制过去（根目录的文件保留，相同内容只读取一次）。

### 4 种记录类型

| 类型 | 内容 | 例子 |
|---|---|---|
| **user** | 角色、技能、偏好 | "Write in Go, tech lead" |
| **feedback** | 你希望它怎么表现 | "Don't do long summaries. Why: I don't read them" |
| **project** | 计划、截止日期、决策 | "R5 — new branch for subscriptions, deadline Q3" |
| **reference** | 指向外部系统的指针 | "Jenkins: jenkins.mycompany.com, Grafana dashboards" |

### 怎么用

直接在聊天里告诉它要记住什么：
```
› remember that I write in Go and prefer bubbletea
```
模型会创建 `user_role.md`（或更新已有的）+ 在 `MEMORY.md` 里加一行。

```
› project R5 — new branch for subscriptions/GUI, don't merge into R4
```
在用户记忆里创建 `project_r5.md`。如果这条事实是关于**当前 repo**的 — 则更新 CWD 里的 `.execai/EXECAI.md`。

模型**不会**用琐碎的事件性事实塞满记忆（"今天我修了个 bug" — 那属于 git log）。它只记录持久性的东西。

**所有源**都能用 — system prompt 是一样的。

### 搜索记忆 — 先搜自己的，再搜其他智能体的

```
› /memory find 定价
```

先在智能体自己的记忆中搜索。如果没有，就去看本机其他智能体的记忆 — Claude Code
的项目目录（`~/.claude/projects/<项目>/memory/`）、全局目录和 `CLAUDE.md` — 然后
**询问是否把找到的内容收进我们的记忆**。不会悄悄复制：找到和收下是两回事，后者由你决定。

---

## 项目与后台模式 —— 网页 → 代理

*自 v6.17 起。网页侧需要 execai.ru 项目目录中的「代理」工具 —— 正在逐步开放。*

你的机器可以成为**网页聊天项目里的一个工具**：把目录绑定到项目一次，启动后台监听器 —— 然后在浏览器里让模型在你的机器上干活。模型像调用其他项目工具（ssh、git）一样调用代理，任务**在项目目录里**执行，答案回到聊天中。

### 绑定目录

```
/project              # 你的项目；● —— 已绑定到当前目录
/project bind <名称>  # 绑定当前目录 + 把这台机器加入项目
/project on|off       # 与网页项目卡片里相同的开关
/project unbind       # 解除绑定并把机器从项目移除
/project memory       # 把根目录的 EXECAI.md 复制到 .execai/，使其随项目同步
```

绑定做两件事：记住「这台机器上的这个目录 = 那个项目」，并向项目添加一条普通的工具记录 —— 就像 ssh 配置一样 —— 机器会出现在网页项目卡片中，带有开/关开关。界面显示机器别名；稳定的机器 id 在重新登录后保持不变。

### `execai serve` —— 后台监听器

```
execai serve
```

监听并执行来自网页聊天的任务。要点：

- 任务**在其项目绑定的目录中**执行，而不是 `serve` 启动的地方。目录不存在 → 明确报错，而不是在错误的地方运行。
- **允许的工具 = 你的 `permissions.json`**（你在 TUI 中用「永久允许」确认过的）。文件为空 → 全部允许，启动时会大声警告。
- **名单之外的，代理会直接在网页聊天里问你** *（自 v6.33 起）*：任务进行中会弹出问题，显示代理想执行的确切命令，选项与 TUI 相同 —— 「一次」「本任务内整个工具」「本任务内这条命令」「永久允许」「拒绝」。「永久允许」会写入机器上的 `permissions.json`。约 2 分钟内未回答（或标签页已关闭）→ 代理收到拒绝：沉默永远不会扩大权限。
- `--read-only` —— 只看不动模式：不改文件、不跑命令。
- 每次工具调用都写入**审计日志** `~/.config/execai/serve-audit.log`（8 MB 轮转）—— 可以看到代理夜里做了什么。
- 每台机器一个守护进程（pid-lock）。`execai serve --status` 显示 pid/运行时长/接入点；`--stop` 平滑停止（让当前任务做完）；`--stop --force` 5 秒后 SIGKILL —— 当前任务的结果会丢失，聊天里会看到超时。
- 代理离线 → 聊天在约 12 秒内诚实收到「代理无响应」；任务留在队列中，`serve` 一启动就会执行。投递需要确认（ack）—— 发进死连接的任务不会丢失。
- 关闭终端，进程随之结束。想让它活下去：
  `setsid nohup execai serve > ~/.execai-serve.log 2>&1 &`

此模式下 AskUser 被禁用（指模型的澄清提问；权限提问见上文，会进入网页聊天），迭代上限更低（每任务 30 次）。

---

## 消费 / `/usage`

```
/usage
```

根据当前的 `/source` 显示不同内容：

**ExecAI（默认）：** 你的套餐 + 余额 + 4 个限流窗口（5h/day/week/month）带进度条 + 最近 14 次迭代（模型、token、₽ 价格）。

**Kimi Code（`/source kimi`）：** 从 `api.kimi.com/coding/v1/usages` 获取的真实配额 — 按可用模型的套餐、周限制及重置时间、滚动窗口（5 小时等）。

**Moonshot Platform（`/source kimi-api`）、OpenAI（`/source openai`）、Anthropic、Z.ai：** 本地 token 计数器 + 到提供方仪表盘的链接（真实计费在那边）。

---

## 命令与快捷键

### 斜杠命令

| 命令 | 作用 |
|---|---|
| `/help` | 所有命令 |
| `/start` | 入门：五个步骤，每一步标明是否已完成（首次运行时显示） |
| `/machine [check]` | «本机» 卡片：操作系统、版本、登录、套餐、模型来源、同步、是否接收网页任务；`check` —— 重新检查来源 |
| `/phone` | 二维码和链接：在手机上打开网页聊天，并已选好这台机器来执行任务 |
| `/model [id]` | 切换模型 |
| `/source [name]` | 切换源（execai/zai/kimi/kimi-api/anthropic/openai/claude-cli/codex-cli/ollama） |
| `/provider [name]` | `/source` 的完整别名——同样的菜单、同样的切换 |
| `/connect <provider> [args...]` | 连接一个订阅。不带参数 — 显示帮助 |
| `/disconnect <provider>` | 断开一个订阅 |
| `/subscriptions`（或 `/subs`） | 列出所有连接 |
| `/usage` | 套餐 + 消费（按源不同） |
| `/effort` | 推理强度选择器（用于 Anthropic 兼容的源） |
| `/max-iterations [N]` | 每轮 tool-use 迭代上限。不带参数显示当前值（默认 40）。到达上限时 — 软停止 |
| `/paste` | 粘贴列表（Ctrl+V 粘贴的大段内容） — [Pasted #N — L lines, C chars] |
| `/paste show <N>` | 查看粘贴 #N 的内容 |
| `/project [bind <名称>\|on\|off\|unbind]` | 把目录绑定到网页聊天项目；on/off —— 项目开关（自 v6.17） |
| `/loop <interval> <prompt>` | 固定定时循环 |
| `/loop stop` | 停止 |
| `/log` | 最近 20 次 LLM 请求（看看实际是哪个模型在回答） |
| `/new` | 新会话（当前会话会被保存） |
| `/sessions` | 列出所有会话 |
| `/resume <num\|id>` | 打开已保存的会话 |
| `/compact` | 通过 LLM 把历史压缩为摘要（用于长会话） |
| `/autocompact [N\|off]` | 自动压缩阈值：历史在达到模型上下文窗口的 N% 时自动压缩（默认 80） |
| `/cd <path>` | 切换工作目录 |
| `/clear` | 清除历史（Ctrl+L） |
| `/whoami` | 当前登录的是谁 |
| `/config` | 查看配置 |
| `/permissions` | 持久化的工具权限 |
| `/notifications [system\|bell\|off\|test]` | 当你在其他窗口时，本轮结束或智能体等待你就提醒：桌面通知加响铃（`system`，默认）、只通过终端（`bell`）或不提醒。只保存在这台电脑上 — [指南](docs/en/notifications.md) |
| `/classic on\|off` | 切换到经典 TUI（alt-screen+mouse），而不是 Ink-style。需要重启 |
| `/mouse on\|off` | 鼠标捕获（仅在经典 TUI 下有意义） |
| `/login` | 重新登录 |
| `/logout` | 退出登录 |
| `/quit` | 退出（Ctrl+D） |

> 提示：输入 `/` 后自动补全菜单会展示所有命令。**不带参数**的命令，从菜单里选中即立即执行（单次 Enter）。带空格分隔参数的命令（`/model `、`/source `、`/cd `）会等待输入。

### 快捷键

| 按键 | 动作 |
|---|---|
| **Enter** | 发送 |
| **Shift+Enter** | 新行（多行输入） |
| **↑ / ↓** | 输入历史（类似 bash） |
| **Tab** | 接受自动补全建议 |
| **Shift+Tab** | 循环切换 effort 等级（或打开选择器） |
| **PgUp / PgDn** | 滚动聊天 |
| **Ctrl+R** | 模糊搜索会话 |
| **Ctrl+C** | 取消流式输出（或按两次退出） |
| **Ctrl+D** | 退出（按两次确认） |
| **Ctrl+L** | 清除历史 |
| **Shift+drag** | 选中文本（如果鼠标被捕获 — 用 `/mouse off` 恢复正常选中） |
| **鼠标滚轮** | 滚动视口 |

---

## 会话与历史

每次交互后，会话会自动保存到 `~/.config/execai/sessions/<uuid>.json`。重启时：
- 如果同一目录下有 24 小时以内的会话 — 会自动恢复
- 否则开新会话

`/sessions` — 列出所有会话。`/resume 3` — 打开第 3 个。`/resume <id>` — 按 ID 打开。

`Ctrl+R` — 模糊搜索：输入任意关键词 → 会搜索所有会话的**标题和内容**。

`/compact` — 如果会话太长导致上下文溢出，agent 会把较老的部分压缩成一段摘要，同时保留最后 6 轮。

**自动压缩**会替你完成这件事：agent 跟踪模型上下文窗口的占用（有 provider usage 时用精确值，否则用保守估算；状态栏的 `ctx: NN%` 指示当前占用），越过阈值即自动压缩——默认 80%。用 `/autocompact 90` 调整，用 `/autocompact off` 关闭。切割点绝不会把工具调用与其结果分开，最后 6 条消息始终原样保留。编辑器面板（VS Code / Cursor / ExecAI Studio）同样生效。

输入历史（`↑/↓`）也会保存到 `~/.config/execai/input_history` — 重启后依然存在。

---

## 文件位置

| 操作系统 | 路径 |
|---|---|
| Linux   | `~/.config/execai/` |
| macOS   | `~/Library/Application Support/execai/` |
| Windows | `%APPDATA%\execai\` |

| 文件 | 内容 |
|---|---|
| `config.json` | api_base、selected_model_id、thinking_budget（effort） |
| `credentials.json` | JWT（权限 0600） |
| `host_id` | 稳定的 machine-id（仅在 /etc/machine-id 等不可用时作为回退） |
| `subscriptions.json` | 已连接的订阅（key 是明文 — 请妥善保管） |
| `permissions.json` | 持久化的工具白名单 |
| `sessions/<uuid>.json` | 每个会话的历史 |
| `memory/MEMORY.md` | 用户记忆索引（见 [记忆](#agent-记忆)） |
| `memory/*.md` | 单条事实（user/feedback/project/reference） |
| `input_history` | 你最近 200 条输入 |
| `requests.log` | LLM 请求日志（供 `/log` 使用） |
| `auth-poll.log` | Device-flow 登录诊断日志（用于调试） |
| `models_cache.json` | 模型目录缓存 — 断网时依然能让 execai 离线启动 |
| `installed_arch_sha` | 自动更新检查用的架构 SHA |
| `last_remote_sha` | 版本比较时间戳 |

### 记忆 — 见专门章节

[Agent 记忆](#agent-记忆) — 用户 + 项目结构，每次会话自动加载到 system prompt。

---

## 故障排查

**安装后 `execai: command not found`**：
- 当前会话里：`exec bash -l` 或者开个新终端
- 或者手动：`export PATH="$HOME/.local/bin:$PATH"`

**`/source zai` 时提示 "zai subscription is not connected"**：
- 先 `/connect zai <key>`。key 在哪拿 — 见 [源](#源--execai-与订阅) 章节

**Z.ai 上出现 429 "Insufficient balance"**：
- 你用的是普通 API-key，不是 Coding Plan key。去这里拿正确的 Coding Plan key：https://z.ai/manage-apikey/apikey-list（Individual Coding Plan 部分）

**聊天中出现 404 "Not found"（ExecAI）**：
- 网关可能不认识这个端点。反馈给开发者 — 可能需要重新部署 aicore-vbai。

**TUI 打不开、黑屏**：
- Windows 上用 **Windows Terminal**，不要用老的 conhost。Linux 上 — 任意现代终端（gnome-terminal、kitty、alacritty）。
- Defender：`Add-MpPreference -ExclusionPath "$env:LOCALAPPDATA\execai"`，然后重装。

**编码错乱**（比如 `Ð�escribe` 而不是 `Describe`）：
- 老版本 bubbles 的 bug。更新 execai：`curl -fsSL .../install.sh | bash`。

**自动更新一直不到**：
- 启动时底部状态栏会显示 `✓ execai R6.X — latest version` 或 `🔔 New version available`。
- 更新：`execai update`。
- 如果不工作 — `EXECAI_UPDATE_CHANNEL=R6` 可以覆盖 channel。

**图片明明写了路径却没发出去**：
- 路径里有空格或非 ASCII 字符时，检查是否用引号（单引号或双引号）括起来：`'/path/to/Screenshot.png'`
- 或者路径没有空格时不用引号：`/path/to/foo.png`
- 如果 AI 还说 "没图片" — 检查模型，必须是 vision 模型（sonnet/gpt-5/glm-5v 等）

**请求卡住**：
- `Ctrl+C` 取消当前请求。历史会保留。

**聊天里出现 "Reached N iterations limit"**：
- 这**不是**错误 — 是达到 tool-use 迭代上限（默认 40）后的软停止。
- 直接说 "continue" — agent 会再取一批同样大小的迭代，从上次停下的地方继续。
- 如果任务是自主型且很大 — 提高上限：`/max-iterations 100`（范围 1-500）。
- 会保存到 `~/.config/execai/config.json`，对之后的对话生效。

**"context deadline exceeded" / 模型加载不出来**：
- 自 R5.67 起，execai **始终**能启动，哪怕没有网络。
- 首次运行时会从 API 拉取目录并缓存到 `~/.config/execai/models_cache.json`。
- 断网时 — 使用缓存并显示 `ℹ Using cached catalog`。
- 如果连缓存都没有 — 会启用内置回退（Claude Sonnet 4.6），TUI 能打开，真实请求可能失败但界面是活的。

---

## 支持

- Bug/功能请求：[github.com/execai/execai-agent/issues](https://github.com/execai/execai-agent/issues)
- ExecAI 文档：https://chat.execai.ru/

---

**execai** — by ExecAI/VBAI。类 MIT 许可证。
