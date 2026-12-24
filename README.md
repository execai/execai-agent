**English** | [Русский](README.ru.md) | [Español](README.es.md) | [Deutsch](README.de.md) | [中文](README.zh.md)

🌐 **Website:** [execai.ru](https://execai.ru) · 💬 Web chat: [chat.execai.ru](https://chat.execai.ru) · 🖥 Editor: [ExecAI Studio](https://github.com/execai/execai-studio)

---

# execai — a terminal AI agent

execai is a terminal-first AI coding agent that works with your favorite LLM providers (Claude, GPT-5, Kimi K3, GLM-5.2, and more) — bring your own subscription or use ours. A CLI agent in the spirit of Claude Code that actually runs on your machine: it reads files, executes commands, talks to kubernetes, and chats back. It supports **12 sources** — our ExecAI backend + your Z.ai / Kimi Code / Anthropic / OpenAI / OpenRouter subscriptions + local Claude Code / OpenAI Codex CLI / Ollama (cloud or local) + **any OpenAI- or Anthropic-compatible endpoint of your own** (LM Studio, vLLM, LiteLLM, a corporate gateway…). Every source's model list comes from the provider itself, never from a list built into the agent. You can switch between them on the fly with a shared conversation history.

```
execai R6.78 · openai/gpt-5 · it@execai.ru · ~
Type a task. /model — models, /help — commands, /quit — exit.

› check free disk space on server dev01
```

![demo](scripts/demo.gif)

![execai ui — the chat in a window of its own](docs/ui-demo-en.gif)

*`execai ui` — the same chat in a window of its own: three looks, light and dark — [guide](docs/en/ui.md).*

> **ℹ An ExecAI account and plan are needed only for the ExecAI models** (the `execai` source; any plan, the first 3 days cost 1 ₽) — and, on the Work, Max and Month plans, for sync (later also for the web console). Your own provider keys (`/connect zai|kimi|openai|anthropic|openrouter|custom <key>`, local `claude-cli` / `codex-cli`) and local models (`/source ollama`) work without an account; the keys never leave your machine. Details in [Plan & gate](#plan--gate).

**Ink-style rendering** (default since R5.107): message history is committed to the terminal scrollback (native selection works and doesn't get reset on updates). Live streaming and input live in a dynamic area at the bottom. Just like Claude Code.

---

## Contents

1. [What's new in 7](#whats-new-in-7)
1. [Installation](#installation)
2. [First run](#first-run)
3. [Talking to the agent](#talking-to-the-agent)
4. [Sources — ExecAI and subscriptions](#sources--execai-and-subscriptions)
5. [Models](#models)
6. [Images and files](#images-and-files)
7. [Effort — reasoning level](#effort--reasoning-level)
8. [Loop and Autoloop — repeat and wait](#loop-and-autoloop--repeat-and-wait)
9. [Agent memory (EXECAI/MEMORY.md)](#agent-memory)
10. [Projects and background mode — web → agent](#projects-and-background-mode--web--agent)
11. [Spend / `/usage`](#spend--usage)
12. [Commands and hotkeys](#commands-and-hotkeys)
13. [Sessions and history](#sessions-and-history)
14. [Where the files live](#where-the-files-live)
15. [Troubleshooting](#troubleshooting)

---

## Installation

### Linux / macOS (Intel and Apple Silicon)

```bash
curl -fsSL https://raw.githubusercontent.com/execai/execai-agent/main/install.sh | bash
```

Binaries come from **GitHub Releases** by default. In Russia/CIS the Yandex mirror is usually much faster — the script picks it automatically for `ru` locales, or force it:

```bash
curl -fsSL https://storage.yandexcloud.net/execai-agent-prod/execai/stable/install.sh | MIRROR=yandex bash
```

The script will:
- detect your architecture (`linux-amd64`, `linux-arm64`, `darwin-amd64`, `darwin-arm64`),
- verify the SHA256,
- drop the binary into `/usr/local/bin/execai` (with passwordless sudo) or `~/.local/bin/execai`,
- remove stale execai copies from PATH and dead/`/tmp/execai*` entries from your rc files,
- on macOS, strip `com.apple.quarantine` automatically (Gatekeeper).

After install — in a **new terminal**, just type `execai`. In the current one — if you already had `execai` and bash cached the old path, `hash -r` will fix it.

### Windows 10/11 (amd64 and ARM64)

```powershell
iwr -useb https://storage.yandexcloud.net/execai-agent-prod/execai/stable/install.ps1 | iex
```

Auto-detects architecture (amd64 / arm64 for Copilot+ PCs), asks for **UAC** once to add the folder to Defender's exclusions (otherwise antivirus can eat the binary), downloads `execai.exe` into `%LOCALAPPDATA%\execai\`, and registers it in User PATH.

> Run it from **Windows Terminal** (not the old `cmd.exe`/conhost) — the TUI (bubbletea) renders properly there.

After install, verify:
```bash
execai version
# execai R7.NN
```

### Updating

```bash
execai update          # replace the copy that runs with the current release
execai update --check  # only show the versions
execai update --user   # install into ~/.local/bin (Windows: %LOCALAPPDATA%\execai)
```

`sudo` is never called, and other copies of execai are not removed. The download is checked against SHA256SUMS; if the new version does not start, the old one stays. In `execai ui` the same is in the menu: **Agent update…**

### Pin a specific version

```bash
curl -fsSL https://raw.githubusercontent.com/execai/execai-agent/main/install.sh | VERSION=7.2 bash
```

### Manual download

If you prefer to grab the binary yourself instead of running an installer, all releases are on GitHub with checksums:

**https://github.com/execai/execai-agent/releases/latest**

Pick the archive for your platform (`execai-{linux,darwin,windows}-{amd64,arm64}.{tar.gz,zip}`), verify against `SHA256SUMS`, extract, and put on PATH.

---

## First run

```bash
execai
```

With no arguments, the chat TUI opens.

**If you're not logged in yet** — the agent will show a browser confirmation link and open it for you automatically:

```
👉 Open in your browser and confirm this is your agent:
   https://chat.execai.ru/agents/connect/U7XQ9F4P

(waiting, polling every 3s… once you confirm, we continue)
```

In the browser:
1. If you're not logged in to ExecAI — sign in (Yandex / VK / email).
2. On the "Connect agent" page, the alias field is pre-filled with your hostname. Accept it or override (e.g. "yz-laptop"). Click "Confirm".

The agent will receive a JWT and continue right away. The token lives for 90 days and auto-renews on every connect.

On the first launch the chat shows **Getting started** — five steps (sign in, models, sync, a folder bound to a web project, calls from the phone), each marked done or not. `/start` shows them again, `/machine` — the «My machine» card, `/phone` — a QR code to call this machine from your phone — [guide](docs/en/start.md).

### What is a persistent agent

Every agent is bound to a **stable host-id** on your machine:
- Linux — `/etc/machine-id`
- macOS — `IOPlatformUUID`
- Windows — `HKLM\SOFTWARE\Microsoft\Cryptography\MachineGuid`
- Fallback — `~/.config/execai/host_id` (UUID generated on first install)

This means: if you reinstall execai, delete `credentials.json`, and log in again — **the backend reuses the existing session**, agent_id stays the same. No duplicate entries in your device list.

You can view all your agents and unlink any of them at `chat.execai.ru/settings/agents` (in UserMenu bottom-left → "Agents", terminal icon).

---

## Talking to the agent

Just describe your task in plain language:

```
› check how much space /var/log takes on server dev01
```

The agent will:
- figure out what you need,
- decide which tool to use (Bash, Read, Grep, …),
- show you the command before running it and ask for confirmation if it's dangerous,
- execute it, read the result, and answer.

### Confirming dangerous commands

Read-only things (`ls`, `cat`, `git status`, `kubectl get`, `grep`) run automatically. Commands that change state (`rm`, `>`, `chmod`, `kubectl delete`, `git push`) will prompt:

```
⚠  Confirm Bash execution
   kubectl delete pod foo-xxx
   
   [y] Once  [a] All Bash this session  [s] This command this session  [f] FOREVER  [n] Deny
```

| Key | Meaning |
|---|---|
| **y** | Allow ONCE |
| **a** | Allow ALL Bash invocations until execai restarts |
| **s** | Allow this exact command (arguments included) until restart |
| **f** | Allow FOREVER (persisted to `~/.config/execai/permissions.json`) |
| **n** or Esc | Deny — the agent gets "user refused" back |

Navigation: ← → or Tab to move focus, Enter to confirm, or the shortcuts `y/a/s/f/n`.

### Built-in tools

| Tool | What it does |
|---|---|
| **Bash** | Runs a shell command with streaming output (lines appear as they're produced) |
| **Read** | Reads a file with offset/limit, auto-detects binaries |
| **Write** | Creates/overwrites a file (with confirmation) |
| **Edit** | Precise string replacement in a file (with confirmation) |
| **Grep** | Regexp search across a file tree |
| **Glob** | Find files by pattern like `**/*.go` |
| **LS** | Directory listing |
| **Tree** | File tree up to depth N |
| **WebFetch** | Opens a page: HTML → readable text + outgoing links to follow (no JS) |
| **WebSearch** | Web search with an answer and cited sources (needs an ExecAI account) |
| **AskUser** | Asks you a question with 2–4 options when the decision is yours |
| **Task** | Hands a subtask to a subagent: several run in parallel, read-only or with editing tools |
| **TaskWait** | Waits for background subagents and collects their results |
| **TaskExtend** | Gives a subagent more steps, or continues one that ran out of steps |
| **TodoWrite** | The agent's internal task planner |
| **schedule_wakeup** | AI schedules its own wakeup in N seconds (see [Autoloop](#loop-and-autoloop--repeat-and-wait)) |
| **wait** | Waits inside the turn: N seconds, or until a shell check succeeds (`until`, polled every `interval` s; up to 30 min) |

---

## Sources — ExecAI and subscriptions

The agent can talk to **12 different sources**. The conversation history is shared — switch on the fly, don't lose context. Only the `execai` source needs an ExecAI plan (see [Plan & gate](#plan--gate)); every other source works with your own key or login and without an ExecAI account — the provider bills the tokens, not us.

| Source | What it is | Billing |
|---|---|---|
| **execai** (default) | Our gateway → any of ~34 models | ExecAI plan |
| **zai** | Z.ai GLM Coding Plan direct | Your Z.ai subscription |
| **zai-api** | Z.ai open platform, pay-per-token — **same key as the subscription** | Pay-per-token Z.ai |
| **kimi** | Kimi Code Coding Plan (kimi.com/code) | Your Kimi Code subscription |
| **kimi-api** | Moonshot Platform pay-per-token | Pay-per-token Moonshot |
| **anthropic** | Direct Claude API (sk-ant-...) | Pay-per-token Anthropic |
| **openai** | Direct OpenAI API (sk-proj-...) | Pay-per-token OpenAI |
| **openrouter** | OpenRouter — every vendor on one key (Claude, GPT, Gemini, DeepSeek, Qwen…) | Pay-per-token OpenRouter |
| **claude-cli** | Delegates to your local `claude` CLI | Your Claude Pro/Max/Team OAuth |
| **codex-cli** | Delegates to your local `codex` CLI | Your ChatGPT Plus/Pro/Team OAuth |
| **ollama** | Cloud (ollama.com) or local (`ollama serve`) | Your subscription / 0 ₽ locally |
| **custom** | Your own endpoint: any OpenAI- or Anthropic-compatible address — LM Studio, vLLM, llama.cpp, LiteLLM, DeepSeek, Groq, a corporate gateway… | Whatever that endpoint bills |

### Plan & gate

An ExecAI plan unlocks the ExecAI models (the `execai` source) — and, on the Work, Max and Month plans, sync (and the web console once it ships). Before every call to an ExecAI model — a chat turn, `/compact`, `execai run`, a task in `execai serve`, a turn in the editor panel — the agent checks your plan (`GET /billing-vbai/my_plan` with your login token). Any plan works: the Start, Work or Max weekly plans, the monthly plan, or the 3-day trial for 1 ₽; a pay-as-you-go balance alone is not a plan. Without a plan, or without signing in, the agent does not call the model and shows where to [subscribe](https://chat.execai.ru/settings/payment) instead.

Your own sources — zai, zai-api, kimi, kimi-api, openai, anthropic, openrouter, claude-cli, codex-cli, a custom endpoint, Ollama (local or cloud) — need neither a plan nor an ExecAI login, and their turns never wait for a plan check.

`/plan` (or `execai plan`) shows the state, the plan, when it ends, when it was last checked and what is allowed. The answer is cached in `plan.json`. Billing is asked only while the ExecAI models are the active source — at launch, once a day, after a 402, on a switch to `execai` and on `/plan`; on your own keys it is not asked at all. When billing is unreachable, the saved answer is trusted for up to 7 days. `execai run` and the plain REPL follow the active source just like the chat.

### 1. ExecAI — default

After login the agent uses our billing. No extra setup.

```
src : ExecAI   provider : anthropic   model : claude-sonnet-4-6
```

### 2. Z.ai Coding Plan

Your own $3-60/mo subscription → you hit GLM-5.2 directly, we don't charge for the tokens. Z.ai allows its plan in this agent; just don't present the agent as Claude Code.

1. Grab a **Coding Plan** key (not a regular API-key!):
   - https://z.ai/manage-apikey/apikey-list → **Individual Coding Plan > Plan Overview**
   - Team: https://z.ai/manage-apikey/coding-plan/team/my-plan

   > ⚠️ A regular API-key is billed pay-per-token, NOT from your subscription.

2. `/connect zai sk-zai-XXXXX`
3. `/source zai` → primary model **GLM-5.2**

### 3. Kimi Code Coding Plan

A separate Moonshot AI product — their Claude Code equivalent with its own subscription. Their flagship **K3** is available on every plan except the lowest tiers.

1. Get a key at https://www.kimi.com/code/console (API keys section).
2. ```
   /connect kimi sk-XXXXX
   /source kimi
   ```
3. Your plan is auto-detected via `/coding/v1/models` — the status bar will show `kimi (K3)`, `kimi (K3 + HighSpeed)`, or `kimi (K2.7 Code)` depending on what's actually available.

Models: `k3` (primary), `kimi-for-coding` (K2.7 Code), `kimi-for-coding-highspeed`. `/usage` shows your **real quota**: the weekly limit plus rolling windows (5h) with progress bars.

### 4. Moonshot Platform (pay-per-token API)

A regular API key for per-token billing (not a subscription). If you want Moonshot models outside of Kimi Code:

1. Get a key at https://platform.moonshot.ai/console/api-keys.
2. ```
   /connect kimi-api sk-XXXXX
   /source kimi-api
   ```

The model catalog is pulled dynamically from your account's `/v1/models`. Primary → `kimi-latest` (auto-alias to the current flagship). The key is validated at `/connect` time — on 401/403 you get an immediate rejection with a hint about which key goes where.

### 5. Anthropic API

Direct key from https://console.anthropic.com/settings/keys — pay-per-token.

```
/connect anthropic sk-ant-XXXXX
/source anthropic
```
Models: claude-sonnet-4-6, claude-opus-4-8, claude-haiku-4-5.

### 6. OpenAI Platform (pay-per-token API)

Direct key from https://platform.openai.com/api-keys — pay-per-token.

```
/connect openai sk-proj-XXXXX
/source openai
```

The catalog is pulled from your account's `/v1/models` (chat models only). Primary → the newest flagship alias without a size or date suffix (gpt-5.5, gpt-5, o3…).

### 7. Claude Code CLI (Claude Pro/Max/Team OAuth)

If you already have `claude` (Claude Code) installed and a **Pro/Max/Team** subscription — use its quota via the local OAuth session, no separate key needed.

```
/connect claude-cli    # checks that `claude` is in PATH
/source claude-cli
```

Models are asked from `claude` itself (the same `initialize` request the Claude Agent SDK uses — no tokens spent): exactly what your plan and your CLI version offer, with Claude Code's own names. **Default** runs without `--model` — the model from `claude config`.

⚠️ **Caveats:**
- execai-tools (Bash/Read/Write) do NOT work through claude-cli — it spins up its own tools with its own permissions
- History is passed as a plain-text prompt (no session-id)

### 8. OpenAI Codex CLI (ChatGPT Plus/Pro/Team OAuth)

The `claude-cli` equivalent for OpenAI. Uses your ChatGPT subscription quota (Plus/Pro/Team/Enterprise) via the local `codex` binary.

**Install codex** (Linux/macOS):
```bash
curl -fsSL https://chatgpt.com/codex/install.sh | sh
codex login    # OAuth in the browser with your ChatGPT account
```
Windows:
```powershell
powershell -ExecutionPolicy ByPass -c "irm https://chatgpt.com/codex/install.ps1 | iex"
```

**In execai:**
```
/connect codex-cli
/source codex-cli
```

Models are asked from `codex` itself (`codex app-server` → `model/list`, what the Codex editor extension uses): exactly what your ChatGPT plan offers, its own default first. Same caveats as claude-cli — execai-tools don't work, codex spins up its own.

### 9. Ollama — cloud or local

Two modes under one command:

**Cloud (ollama.com):**
```
/connect ollama <api-key>          # key from https://ollama.com/settings/keys
/source ollama
```
The model list is your account's (`/api/tags` with your key). Anthropic-compatible endpoint, effort is supported.

**Local (your own Ollama):**
```
ollama pull llama3.2               # externally, whatever you want to run
/connect ollama local              # localhost:11434
/connect ollama local http://192.168.1.10:11434   # your own URL
/source ollama
```
The catalog is pulled dynamically via `/api/tags`. 0 ₽; like every own source, it needs no ExecAI plan or login. OpenAI-compatible endpoint.

### 10. Custom provider — any OpenAI- or Anthropic-compatible endpoint

A local LM Studio / vLLM / llama.cpp server, LiteLLM, a corporate gateway, DeepSeek, Groq, Together, Mistral — anything that speaks one of the two protocols.

```
/connect custom
```
asks step by step: **name** → **interface type** (1 — OpenAI-compatible `…/chat/completions`, 2 — Anthropic-compatible `…/v1/messages`) → **address** (base URL) → **API key** (Enter for none). The model list is fetched from the endpoint's `/models`; if it has none, you list the model IDs yourself. Esc cancels. The key stays on your machine and never goes to the input history.

One line, for scripts and for those who know the answers:
```
/connect custom "LM Studio" openai http://localhost:1234/v1
/connect custom deepseek openai https://api.deepseek.com sk-XXXXX
/connect custom corp anthropic https://llm.corp.local sk-XXXXX --header "X-Tenant: dev"
/connect custom vllm openai http://gpu-box:8000 --models qwen3-coder,llama-4
```
The name becomes the source id: `/source lm-studio`, `/disconnect lm-studio`. Pasting a full endpoint URL from the docs is fine — `/chat/completions` or `/v1/messages` is trimmed off; whether a bare address needs `/v1` is settled by asking the server. A model the endpoint does not list: `/model <id>` takes it as typed and remembers it. Effort/thinking works on Anthropic-compatible custom endpoints. The editor panel has the same flow: **Connect a source → Custom provider**.

### About switching

- **History is shared.** `/source zai` → `/source execai` → `/source ollama` — context is preserved.
- **Billing is isolated.** On an external subscription, ExecAI billing does NOT charge you.
- **`/subscriptions`** — what's connected, `/disconnect <provider>` — remove.
- **`/source` with no argument** — quick picker.
- **`/provider`** is a full alias of `/source` — use whichever word comes to mind first.

---

## Models

`/model` with no argument — list of what's available. `/model <id>` or `/model <num>` — switch.

Autocomplete is more convenient:
```
/model<Tab>   →  menu of all models with a filter
/model deeps  →  filter by substring
```

### What's in the catalog (by source)

Every list comes **from the provider itself** — nothing is built into the agent, so a model your plan gains shows up the same day and a model it loses disappears. Lists are fetched at `/connect`, refreshed once a day in the background, and kept for offline use.

| Source | Where the list comes from |
|---|---|
| **execai** | ~34 models — Claude/GPT/DeepSeek/Kimi/MiniMax/Qwen/GLM, our backend's catalog |
| **zai**, **zai-api**, **kimi**, **kimi-api**, **anthropic**, **openai**, **openrouter** | the provider's `/models` with your key — with the provider's own model names |
| **claude-cli** | `claude` itself (models of your plan and CLI version) |
| **codex-cli** | `codex app-server` (models of your ChatGPT plan) |
| **ollama** | `/api/tags` — what the local runner has pulled, or what your ollama.com account can run |
| **custom** | the endpoint's `/models`, plus the models you listed |

Non-chat entries (embeddings, speech, images, moderation) are filtered out. A source whose provider lists nothing still works: `/model <id>`.

Primary auto-switches when you change source. Prices and descriptions live in `/model`.

---

## Images and files

### Images

Just **drag and drop** a PNG/JPG/GIF/WEBP into your terminal window, or **type the path in quotes**:

```
› '/home/user/Pictures/Screenshot.png' what's in this image?
```

The agent will:
- find the path in your message (spaces and non-ASCII characters in the filename are fine, if the file is quoted),
- base64-encode it,
- send it as `image_url` to a vision model,
- get back a description.

**Vision models** (that can see): claude-sonnet-4-6, gpt-5.5, glm-5v-turbo, glm-4.5v. If you have a non-vision model selected — switch via `/model`.

### Files (text/code)

Just say the path — the agent will read it via the `Read` tool:

```
› take a look at internal/chat/tui.go and suggest a refactor
```

Large files are read in chunks. If the AI misses something important, ask more specifically ("read lines 100-200" or "find function X").

### Attaching a file from the clipboard

Terminals can't pass images from the clipboard (Ctrl+V) — that's a limitation of all TUIs. Drag & drop of files (the terminal pastes the path) works.

---

## Effort — reasoning level

Supported on Anthropic-compatible sources: **zai, kimi, anthropic, ollama-cloud, claude-cli**. The model "thinks" internally first, then answers. On hard tasks it gives dramatically better results, but it's slower and eats more quota.

### Levels

```
/effort                      # open the picker
```

Six positions: **off** (0) · **low** (1024) · **medium** (4096) · **high** (8192) · **xhigh** (16384) · **max** (32000) tokens.

Controls in the picker: **← →** to select, **Enter** to apply, **Esc** to cancel.

**Shift+Tab** cycles through effort levels without opening the picker (doesn't work in some terminals — fall back to `/effort` in that case).

Persisted to `~/.config/execai/config.json`, visible in the status bar as `effort : high`.

---

## Loop and Autoloop — repeat and wait

### `/loop` — a simple repeater

Run a prompt on a timer:

```
/loop 5m check the CI build status
```

Every 5 minutes the agent resends the prompt. Useful for polling — "wait until something happens".

```
/loop          # show current status
/loop stop     # stop
```

The status bar shows `🔁 loop: 5m`. Works only while the TUI is open.

### Autoloop — the AI decides when to wake up

Smarter: the AI is given a `schedule_wakeup` tool and decides on its own when to come back to a task.

Example:
```
› run `npm install`, wait for it to finish, then check the logs for errors
```

The AI:
1. Runs `npm install` (streaming into the chat)
2. Sees that install will take ~5 minutes
3. Calls `schedule_wakeup(delay_seconds=300, reason="waiting for npm install", prompt_on_wake="check logs and errors")`
4. Ends the current response
5. **5 minutes later the TUI wakes the agent up** with the prompt "check logs and errors"
6. The AI continues from where it left off — it sees the entire conversation history

In the UI it looks like:
```
🌙 autoloop: wake in 5m (waiting for npm install) → prompt: "check logs and errors"
... 5 minutes later ...
› 🌙 [autoloop] check logs and errors
● ...AI continues...
```

If the AI decides the task is done — it simply doesn't call `schedule_wakeup`, and autoloop stops on its own.

**When to use which:**
- `/loop` — a fixed interval, you already know how long to wait
- Autoloop — the AI figures it out, you just describe the task

---

## What's new in 7

The seventh line is the biggest update of the agent so far. Full notes: [scripts/release-notes](scripts/release-notes/).

- **Subagents, in parallel.** The model hands out subtasks with the `Task` tool: several `Task` calls in one reply run at the same time, `background: true` keeps the conversation going, `TaskWait` collects the results. Mode `read` (read-only tools, never asks) or `write` (editing tools; permissions are asked from you, marked with the agent's name), model `same | fast | <id>`. Who is doing what: the **Agents** block above the input, `/agents`, `/agents open N`, `/agents stop N`; the same list in the editor panel and on the machine card at execai.ru.
- **GLM 5.3 Flash is the default model (7.32).** Where no model has been chosen yet, the agent starts on it instead of Claude Opus 5.6: it costs many times less. A model you already use stays; switch with `/model`.
- **Choose the project folder in the window (7.30).** The folder name in the header of `execai ui` is a button: pick a folder starting from your home folder, type a path or take a recent one, and open it here or in a new window. The look and the theme carry over.
- **Updates without sudo, and new Claude models on their own (7.28).** `execai update` or **Agent update…** in `execai ui` installs the current release; `--user` puts it into your home folder. After Claude Code is updated, its new models appear in the list by themselves, with versions. A model that left the catalog is replaced by the newest one of its line.
- **Sync that keeps what it replaces, notifications, project memory that travels (7.21).** In 7.15 and earlier, sync could erase a project's memory on all your computers when one of them bound the project to an empty or freshly cloned folder or had its `.execai/` removed — update every computer and ExecAI Studio. Now a folder without files is filled from the server and never taken for a deletion; each file is decided by its content, not by its time, so edits to different files on two computers both stay; what the server never had is kept as a copy and the agent says so, and replaced versions stay on this computer for 30 days; sync messages reach the editor panel — [guide](docs/en/sync.md). While you are in another window the agent tells you that a turn finished or that it waits for your approval or answer: a desktop notification, the terminal's own one (it works over SSH) and the bell; `/notifications system|bell|off|test`. In the editor panel a desktop notification replaces the in-editor one while the window is in the background. Project memory now lives in `.execai/EXECAI.md`, the folder sync carries, so it reaches your other computers; a root `EXECAI.md` is still read as project instructions and `/project memory` copies it. A task from the web runs only in the folder this computer bound to the project. The editor panel follows the interface language throughout.
- **Getting started, the machine card and the phone link (7.15).** The first launch shows five steps with ticks: sign in, connect models, turn on sync, bind the folder to a project, call from your phone; `/start` shows them again. `/machine` is the card of this computer: version, plan, which model sources answer, what sync carries, whether the web can reach it (`/machine check` re-asks every source). `/phone` draws a QR code: the phone opens the web chat where tasks go to this machine. The editor panel and `execai ui` show the same as **Getting started** and **My machine**. Fix: the start-up lines of the terminal, including the sign-in prompt, were not printed in the default mode.
- **Subagent steps you can see and extend (7.8).** 50 steps by default, up to 100 at start; "step 12/50 · 38 left" in the Agents block and in the panel. Give more on the go: **+25** in the panel, `/agents more N [steps]`, or the model itself with `TaskExtend`; a subagent that ran out of steps can be continued from where it stopped. Default for new ones: `/agents limit N` or the panel menu. No more five-minute cut-off: only a 2-hour safety limit against a hung run (`EXECAI_SUBAGENT_TIMEOUT`, `0` — none).
- **Tasks from the site land in the editor panel.** A VS Code / ExecAI Studio window with an open project accepts tasks sent from the web chat or the phone by itself: the task opens as a chat tagged «from the web», a permission question reaches both the panel and the site. Bind the project from the panel menu. Work, Max and Month plans.
- **The panel in a window of its own — `execai ui`.** The same panel without an editor: a window with no tabs and no address bar, or, without a suitable browser, a tab with a one-time link on 127.0.0.1. Three looks — Workbench, Conversation, Teletype — each in a light and a dark theme, and keys for the permission answers — [guide](docs/en/ui.md).
- **Sync with a passphrase — `execai sync on`.** Memory, settings and provider keys are encrypted on your machines with a sync passphrase; the server keeps ciphertext only and cannot read it. Projects sync per project: `/project publish` turns a folder into a web project, `/project bind` unpacks a web project into a folder. Work, Max and Month plans; `execai sync keys export|import` moves provider keys directly, with no server and no plan — [guide](docs/en/sync.md).
- **Migrating from another agent.** `CLAUDE.md`, `.cursorrules`, `AGENTS.md`, `.windsurfrules`, `GEMINI.md`, `copilot-instructions.md` are picked up into memory: `/memory import`, `execai import --dry-run` — [guide](docs/en/migrate.md).
- **ExecAI models by plan, your own keys without one.** `/plan` shows the plan; the sources `zai|kimi|openai|anthropic|openrouter|custom|claude-cli|codex-cli|ollama` work without an account.

---

## In the editor — VS Code, Cursor, ExecAI Studio

The same agent runs inside the [VS Code / Cursor extension](https://marketplace.visualstudio.com/items?itemName=execai.execai) and [ExecAI Studio](https://github.com/execai/execai-studio). Since R6.8x the panel is multi-chat:

- **Chats run in parallel.** Every chat is its own session with its own history and permissions. Switching tabs while a chat is answering is instant — the stream keeps going in the background, and when you come back the panel replays the turn from its start. Up to 3 turns run at once (`EXECAI_IDE_PARALLEL`); the rest wait for a slot and say so.
- **Tab badges.** A pulsing dot — the agent is working there; a green dot — it finished and you have not looked yet; `?` — it is waiting for your answer (a permission or an AskUser question); ⏰ — a wake-up is scheduled. A chat that finishes or asks something while you are elsewhere also raises a toast with an **Open** button.
- **Wake-ups work in the editor too.** When the model calls `schedule_wakeup`, the chat shows «will wake up at 14:05 — reason» with **Now** / **Cancel** buttons and the tab gets ⏰. The wake-up is stored with the chat: close the editor and reopen it — an overdue wake-up fires at once, a future one gets its timer back.
- **`wait` instead of promises.** The model is told never to write «I'll check in five minutes» — it calls `wait` (short waits, inside the turn, optionally polling a command) or `schedule_wakeup` (long waits, the chat is released).
- **In a window of its own or in a browser — `execai ui`.** The same panel on 127.0.0.1, no editor needed. `execai ui` in the project directory opens it as a window with no tabs and no address bar when Google Chrome, Chromium, Microsoft Edge, Yandex Browser, Brave or Vivaldi is installed; when there is no such browser or the window did not open, as a tab of the default browser with a one-time link. Closing the window or Ctrl+C stops the panel; a second run in the same folder shows the window that is already open. Flags: `--window` — a window only, `--browser` — always a tab, `--no-open` — only print the address. To stop it from another terminal: `execai ui --stop`; the panels of all folders: `--stop --all`. A launcher shortcut: `execai ui --install-shortcut` (`--remove-shortcut` removes it). In Safari the window is made with File → Add to Dock and signed in with the one-time code from `execai ui --code` — [guide](docs/en/ui.md).

---

## Migrating from another agent

Coming from Claude Code, Cursor, Codex CLI, Windsurf, Gemini CLI or GitHub Copilot? execai picks up the instructions you already wrote for them — `CLAUDE.md`, `.cursorrules`, `.cursor/rules/`, `AGENTS.md`, `.windsurfrules`, `GEMINI.md`, `.github/copilot-instructions.md`, plus the user-level ones (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`…) — and copies them into [its memory](#agent-memory). The originals are not changed.

- On first start in such a project the agent lists what it found and asks **once** (remembered per directory).
- In the chat: `/memory import`.
- From a shell or CI: `execai import --dry-run` shows what goes where without writing anything; `--from claude|cursor|codex|windsurf|gemini|copilot|all` narrows it down.

Not carried over: provider keys (connect again with `/connect`), permissions, MCP servers (not supported yet). Files with anything that looks like a key or password are skipped.

Guide: [Russian](docs/ru/migrate.md) · [English](docs/en/migrate.md)

---

## Agent memory

The agent remembers facts across sessions — like Claude Code, but simpler. It's automatically loaded into the system prompt (only the index, not everything at once) — the context stays lightweight.

Memory, settings, permissions and provider keys can be the same on all your computers, encrypted with your sync password («Work», «Max» and «Month» plans): `/sync on` — [guide](docs/en/sync.md).

### Where things go

**User memory** (cross-project, personal facts about you):
```
~/.config/execai/memory/
├── MEMORY.md              ← index (always in system prompt)
├── user_role.md           ← 1 file per fact
├── feedback_style.md
├── project_alpha.md
└── reference_jenkins.md
```

Each file — frontmatter + a short body:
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

In `MEMORY.md` — one line referencing the file:
```
- [🎯 My stack](user_role.md) — Go, bubbletea, EU timezone
```

**Project memory** (specific to this repo):
```
<CWD>/.execai/EXECAI.md    ← single file; travels with the project to your other computers (sync)
<CWD>/EXECAI.md            ← project instructions (often in git): read every turn, written only when you ask
```

Older versions kept the project memory in the root `EXECAI.md`. It is still read, but only `.execai/` travels between computers; `/project memory` copies it there (the root file stays, the same text is read once).

### 4 record types

| Type | What | Example |
|---|---|---|
| **user** | Role, skills, preferences | "Write in Go, tech lead" |
| **feedback** | How you want it to behave | "Don't do long summaries. Why: I don't read them" |
| **project** | Initiatives, deadlines, decisions | "R5 — new branch for subscriptions, deadline Q3" |
| **reference** | Pointers to external systems | "Jenkins: jenkins.mycompany.com, Grafana dashboards" |

### How to use it

Just tell the chat what to remember:
```
› remember that I write in Go and prefer bubbletea
```
The model will create `user_role.md` (or update the existing one) + add a line to `MEMORY.md`.

```
› project R5 — new branch for subscriptions/GUI, don't merge into R4
```
Creates `project_r5.md` in user memory. If the fact is about THIS repo — updates `.execai/EXECAI.md` in CWD.

The model does NOT clutter memory with episodic facts ("today I fixed a bug" — that belongs in git log). It only writes down durable things.

Works across **all sources** — the system prompt is the same.

### Searching memory — yours first, then other agents'

```
› /memory find pricing
```

Searches the agent's own memory. If nothing is there, it looks at the memory
other agents keep on this machine — Claude Code's per-project folder
(`~/.claude/projects/<project>/memory/`), its global one and `CLAUDE.md` — and
**offers to take the findings into ours**. Nothing is copied silently: finding
something and adopting it are different things, and the second one is your call.

`/memory import` pulls in what other tools left next to the project
(`CLAUDE.md`, `.cursorrules`, `AGENTS.md`, …), `/memory export` writes ours out
as markdown.

---

## Projects and background mode — web → agent

*Since v6.17. The web side needs the «Agents» tool in your project catalog on execai.ru — it is being rolled out gradually.*

Your machine can be a **tool inside a web-chat project**: bind a directory to a project once, start the background listener — and ask the model in the browser to do things on your machine. The model calls the agent like any other project tool (ssh, git), the task runs **in the project's directory**, the answer comes back into the chat.

### Binding a directory

```
/project              # your projects; ● — bound to this directory
/project bind <name>  # bind the current directory + add this machine to the project
/project on|off       # the same on/off toggle as in the web project card
/project unbind       # remove the binding and the machine from the project
/project memory       # copy the root EXECAI.md into .execai/ so it travels with the project
```

Binding does two things: remembers "this directory on this machine = that project" and adds a regular tool record to the project — like an ssh profile — so the machine appears in the web project card with an on/off toggle. The UI labels a machine as "alias (short id)" with the full id on hover; the stable machine id survives re-login.

### `execai serve` — the background listener

```
execai serve
```

Listens for tasks from the web chat and executes them. What matters:

- A task runs **in the directory bound to its project**, not where `serve` was started. Directory missing → a clear error instead of running in the wrong place.
- **Allowed tools = your `permissions.json`** (what you approved with "FOREVER" in the TUI). Empty file → everything is allowed, with a loud warning at start.
- **Anything not listed the agent asks about right in the web chat** *(since v6.33)*: while the task runs, a question pops up showing the exact command the agent wants to run, with the same choices as the TUI — "Once", "All of this tool in this task", "This command in this task", "FOREVER", "Deny". "FOREVER" is written to `permissions.json` on the machine. No answer within ~2 minutes (or the tab is closed) → the agent gets a refusal: silence never widens permissions.
- `--read-only` — look-but-don't-touch mode: no file changes, no commands.
- Every tool call is written to the **audit log** `~/.config/execai/serve-audit.log` (rotates at 8 MB) — so you can see what the agent did overnight.
- One daemon per machine (pid-lock). `execai serve --status` shows pid/uptime/endpoint; `--stop` stops gracefully (lets the current task finish); `--stop --force` kills after 5 s — the current task's result is lost and the chat will see a timeout.
- Agent offline → the chat gets an honest "agent not responding" within ~12 s; the task stays queued and runs as soon as `serve` starts. Delivery is acknowledged, so a task offered into a dead connection is never lost.
- Closing the terminal kills the process. To survive it:
  `setsid nohup execai serve > ~/.execai-serve.log 2>&1 &`

In this mode AskUser is disabled (the model's clarification questions; permission questions — see above — go to the web chat) and the iteration cap is lower (30 per task).

---

## Spend / `/usage`

```
/usage
```

Shows different things depending on the active `/source`:

**ExecAI (default):** your plan + balance + 4 rate-limit windows (5h/day/week/month) with progress bars + the last 14 iterations (model, tokens, price in ₽).

**Kimi Code (`/source kimi`):** real quota from `api.kimi.com/coding/v1/usages` — plan by available models, weekly limit with reset time, rolling windows (5h etc.).

**Moonshot Platform (`/source kimi-api`), OpenAI (`/source openai`), Anthropic, Z.ai:** local token counters + a link to the provider's dashboard (real billing lives there).

---

## Commands and hotkeys

### Slash commands

| Command | What it does |
|---|---|
| `/help` | All commands |
| `/start` | Getting started: five steps, each marked done or not (shown on the first launch) |
| `/machine [check]` | The «My machine» card: OS, version, sign-in, plan, model sources, sync, whether it takes tasks from the web; `check` — ask the sources again |
| `/phone` | QR code and link: the web chat on your phone with this machine chosen for tasks |
| `/model [id]` | Change model |
| `/source [name]` | Change source (execai/zai/kimi/kimi-api/anthropic/openai/claude-cli/codex-cli/ollama) |
| `/provider [name]` | Full alias of `/source` — same picker, same switching |
| `/connect <provider> [args...]` | Connect a subscription. No args — help |
| `/disconnect <provider>` | Disconnect a subscription |
| `/subscriptions` (or `/subs`) | List connections |
| `/usage` | Plan + spend (per-source specifics) |
| `/plan` | ExecAI plan: state, valid until, what is allowed (also `execai plan`) |
| `/effort` | Reasoning-level picker (for Anthropic-compat sources) |
| `/max-iterations [N]` | Limit on tool-use iterations per turn. No arg shows current (default 40). On exhaustion — a soft stop |
| `/paste` | List of pastes (Ctrl+V of big chunks) — [Pasted #N — L lines, C chars] |
| `/paste show <N>` | Contents of paste #N |
| `/project [bind <name>\|on\|off\|unbind]` | Bind this directory to a web-chat project; on/off — the project toggle (since v6.17) |
| `/loop <interval> <prompt>` | Fixed-timer loop |
| `/loop stop` | Stop |
| `/log` | Last 20 LLM requests (see which model actually answered) |
| `/new` | New conversation (current one is saved) |
| `/sessions` | List of conversations |
| `/resume <num\|id>` | Open a saved conversation |
| `/compact` | Compact history into a summary via the LLM (for long conversations) |
| `/autocompact [N\|off]` | Auto-compact threshold: history is compacted automatically at N% of the model's context window (default 80) |
| `/cd <path>` | Change working directory |
| `/clear` | Clear history (Ctrl+L) |
| `/whoami` | Who's logged in |
| `/config` | Show config |
| `/permissions` | Persistent tool permissions |
| `/notifications [system\|bell\|off\|test]` | Notify when a turn ends or the agent waits for you while you are in another window: a desktop notification and the bell (`system`, default), the terminal only (`bell`), or none. Stays on this computer — [guide](docs/en/notifications.md) |
| `/classic on\|off` | Toggle classic TUI (alt-screen+mouse) instead of Ink-style. Requires restart |
| `/mouse on\|off` | Mouse capture (only relevant in classic TUI) |
| `/login` | Re-login |
| `/logout` | Log out |
| `/quit` | Exit (Ctrl+D) |

> Tip: type `/` and the autocomplete menu shows every command. For commands **with no arguments**, selecting from the menu executes immediately (single Enter). Commands that take a space-separated argument (`/model `, `/source `, `/cd `) wait for input.

### Hotkeys

| Key | Action |
|---|---|
| **Enter** | Send |
| **Shift+Enter** | New line (multiline) |
| **↑ / ↓** | History of your previous inputs (like bash) |
| **Tab** | Accept an autocomplete suggestion |
| **Shift+Tab** | Cycle effort level (or open the picker) |
| **PgUp / PgDn** | Scroll the chat |
| **Ctrl+R** | Fuzzy search through sessions |
| **Ctrl+C** | Cancel stream (or twice to exit) |
| **Ctrl+D** | Exit (twice to confirm) |
| **Ctrl+L** | Clear history |
| **Shift+drag** | Select text (if the mouse is captured — `/mouse off` to select normally) |
| **Mouse wheel** | Scroll the viewport |

---

## Sessions and history

Every conversation is auto-saved to `~/.config/execai/sessions/<uuid>.json` after each exchange. On restart:
- If the same folder had a conversation younger than 24h — it resumes
- Otherwise a new one starts

`/sessions` — list of all conversations. `/resume 3` — open the third one. `/resume <id>` — by ID.

`Ctrl+R` — fuzzy search: type any word → it searches both titles AND contents of every conversation.

`/compact` — if a conversation gets too long and the context overflows, the agent will compress the older part into a single summary while keeping the last 6 turns.

**Auto-compact** does this for you: the agent tracks how full the model's context window is (exact provider usage where available, a conservative estimate otherwise; the `ctx: NN%` gauge in the status bar shows the current fill) and compacts automatically once it crosses the threshold — 80% by default. Tune it with `/autocompact 90`, turn it off with `/autocompact off`. The cut never splits a tool call from its result, and the last 6 messages always survive verbatim. Works in the editor panel (VS Code / Cursor / ExecAI Studio) too.

Input history (`↑/↓`) is also saved to `~/.config/execai/input_history` — it survives restarts.

---

## Where the files live

| OS | Path |
|---|---|
| Linux   | `~/.config/execai/` |
| macOS   | `~/Library/Application Support/execai/` |
| Windows | `%APPDATA%\execai\` |

| File | What |
|---|---|
| `config.json` | api_base, selected_model_id, thinking_budget (effort) |
| `credentials.json` | JWT (mode 0600) |
| `host_id` | Stable machine-id (only if /etc/machine-id etc. aren't available — fallback) |
| `subscriptions.json` | Connected subscriptions (keys in plaintext — store safely) |
| `plan.json` | Last answer about your ExecAI plan (mode 0600) — see [Plan & gate](#plan--gate) |
| `permissions.json` | Persistent tool allow-list |
| `sessions/<uuid>.json` | Each conversation's history |
| `memory/MEMORY.md` | User memory index (see [Memory](#agent-memory)) |
| `memory/*.md` | Individual facts (user/feedback/project/reference) |
| `input_history` | Last 200 of your inputs |
| `requests.log` | LLM request log (for `/log`) |
| `auth-poll.log` | Device-flow login diagnostics (for debugging) |
| `models_cache.json` | Model catalog cache — used when the network is down so execai still starts offline |
| `installed_arch_sha` | Architecture SHA for the auto-update check |
| `last_remote_sha` | Stamp for version comparison |

### Memory — see the dedicated section

[Agent memory](#agent-memory) — user + project structure, auto-loaded into the system prompt every session.

---

## Troubleshooting

**`execai: command not found`** after install:
- In the current session: `exec bash -l` or open a new terminal
- Or manually: `export PATH="$HOME/.local/bin:$PATH"`

**"ExecAI models come with a plan"** instead of an answer:
- The `execai` source needs a plan: pick any at https://chat.execai.ru/settings/payment (the first 3 days cost 1 ₽), then send the message again — the agent re-checks right away.
- Or use your own source — no plan or login needed: `/connect zai|kimi|openai|anthropic|openrouter|custom <key>` then `/source <name>`, or `/source ollama`.
- `/plan` shows what the agent knows. Not signed in — run `execai` and confirm in the browser (in chat: `/login`).

**"zai subscription is not connected"** on `/source zai`:
- First `/connect zai <key>`. Where to get the key — see the [Sources](#sources--execai-and-subscriptions) section

**429 "Insufficient balance"** on Z.ai:
- You're using a regular API-key, not a Coding Plan key. Grab a proper Coding Plan one: https://z.ai/manage-apikey/apikey-list (Individual Coding Plan section)

**404 "Not found"** during chat (ExecAI):
- The gateway might not know the endpoint. Report it to the developers — aicore-vbai may need to be redeployed.

**TUI won't open, blank screen**:
- On Windows use **Windows Terminal**, not the old conhost. On Linux — any modern one (gnome-terminal, kitty, alacritty).
- Defender: `Add-MpPreference -ExclusionPath "$env:LOCALAPPDATA\execai"` and reinstall.

**Encoding breaks** (`Ð�escribe` instead of `Describe`):
- Old bubbles version bug. Update execai: `curl -fsSL .../install.sh | bash`.

**Auto-update never arrives**:
- On startup the status bar at the bottom shows `✓ execai R6.X — latest version` or `🔔 New version available`.
- To update: `execai update`.
- If it's not working — `EXECAI_UPDATE_CHANNEL=R6` overrides the channel.

**Images don't get sent** even though the path is there:
- Check the path is in quotes (single or double) if it contains spaces or non-ASCII: `'/path/to/Screenshot.png'`
- Or unquoted if the path has no spaces: `/path/to/foo.png`
- If the AI still says "no image" — check the model, it must be a vision one (sonnet/gpt-5/glm-5v etc.)

**Request hung**:
- `Ctrl+C` cancels the current request. History is preserved.

**"Reached N iterations limit"** in chat:
- This is NOT an error — it's a soft stop after the tool-use iteration limit (default 40).
- Just say "continue" — the agent will take another batch of the same size and pick up where it left off.
- If the task is autonomous and large — raise the limit: `/max-iterations 100` (range 1-500).
- Saved to `~/.config/execai/config.json`, applies to subsequent turns.

**"context deadline exceeded" / models won't load**:
- Since R5.67+ execai ALWAYS starts, even with no network.
- On the first run it fetches the catalog from the API and caches it in `~/.config/execai/models_cache.json`.
- When the network goes down — it uses the cache and shows `ℹ Using cached catalog`.
- If there's no cache either — a built-in fallback (Claude Sonnet 4.6) kicks in, the TUI opens, real requests may fail but the interface is alive.

---

## Support

- Bugs/feature requests: [github.com/execai/execai-agent/issues](https://github.com/execai/execai-agent/issues)
- ExecAI docs: https://chat.execai.ru/

---

**execai** — by ExecAI/VBAI. MIT-style license.
