<!-- discursive-readme: TOC is manual; do not auto-regenerate. Subheaders: omit in toc -->
<p align="center">
  <img src=".github/img/Discursive.png" alt="Discursive" width="600" />
</p>

<div align="center">
  <blockquote>
    <em>*/dĭ-skûr′sĭv/* - proceeding coherently from topic to topic; marked by analytical reasoning</em>
  </blockquote>
  <p>A gateway proxy that enables <a href="https://cursor.com">Cursor</a>'s full agentic workflow with alternative providers.</p>
</div>

<p align="center">
  <a href="https://docs.z.ai/"><img src=".github/img/zai.svg" alt="Z.AI" height="35" valign="middle" /></a>
  &ensp;&middot;&ensp;
  <a href="https://api-docs.deepseek.com/"><img src=".github/img/deepseek.svg" alt="DeepSeek" height="35" valign="middle" /></a>
  &ensp;&middot;&ensp;
  <a href="https://platform.kimi.ai/"><img src=".github/img/moonshot-white.svg" alt="Moonshot Kimi" height="35" valign="middle" /></a>
  &ensp;&middot;&ensp;
  <a href="https://thaura.ai/"><img src=".github/img/thaura.png" alt="Thaura AI" height="35" valign="middle" /></a>
  &ensp;&middot;&ensp;
  <a href="https://openuncensored.com/"><img src=".github/img/open-uncensored.svg" alt="OpenUncensored" height="35" valign="middle" /></a>
</p>

<h3 align="center">Written in <a href="https://go.dev/"><img src=".github/img/go.svg" alt="Go" height="28" valign="middle" /></a></h3>

---

### Table of Contents <!-- omit in toc -->

<!-- omit from toc -->
- [📦 Quickstart](#-quickstart)
- [☁️ Setting up Cloudflare](#️-setting-up-cloudflare)
- [📊 Usage Dashboard](#-usage-dashboard)
- [🪐 Providers](#-providers)
- [🖥 CLI Commands](#-cli-commands)
- [⚡ Features](#-features)
  - [⚡ Subagent Routing](#-subagent-routing)
  - [⚒️ Tool Result Compression](#-tool-result-compression)
  - [🤐 Terseness (always on)](#-terseness-always-on)
  - [👁 Vision & Images](#-vision--images)
  - [⚡ Context Caching Optimization](#-context-caching-optimization)
- [⚙️ Config](#️-config)
  - [⌨️ Shell Completion](#️-shell-completion)
  - [🌍 Environment Variables](#-environment-variables)
  - [🔄 CI / Release](#-ci--release)
- [🔒 Security](#-security)
- [⚠️ Data Retention & Employer Use](#️-data-retention--employer-use)
- [🧪 Methodology](#-methodology)
- [📜 License](#-license)

---

## 📦 Quickstart

### 🤖 Let an agent do it <!-- omit in toc -->

You can hand the whole setup to Cursor. Copy
[`.cursor/skills/quickstart/SKILL.md`](.cursor/skills/quickstart/SKILL.md) to
`~/.cursor/skills/quickstart/SKILL.md` (or `.cursor/skills/quickstart/SKILL.md`
in your project), then type `/quickstart` in Cursor. The agent will:

- install `discursive` if it is missing
- ask for your provider key(s) and Cloudflare tunnel details
- save everything with `discursive set` (secrets stay encrypted, never echoed)
- start the gateway in the background and run `discursive doctor`
- print the exact `gateway_key` and `public_url` to paste into Cursor Settings

Prefer doing it by hand? Follow the steps below.

### 1️⃣. Install <!-- omit in toc -->

```bash
go install github.com/commoddity/discursive@latest
```

Or download a [release binary](https://github.com/commoddity/discursive/releases) and put it on your `PATH`.

### Prerequisites <!-- omit in toc -->

- [Go](https://go.dev/dl/) 1.26.5+ (only if installing via `go install`; release binaries need no Go)
- A public HTTPS front door for Cursor cloud (Cloudflare tunnel — see [Setting up Cloudflare](#️-setting-up-cloudflare))

`cloudflared` is **downloaded and cached automatically** on first start at
`{dataRoot}/bin/cloudflared` — no manual install required.

On first run, the interactive wizard prompts for:

| Item                                          | Required | Where to get / notes                                                               |
| --------------------------------------------- | -------- | ---------------------------------------------------------------------------------- |
| Moonshot / Kimi API key                       | ⚠️ Prompted | [platform.kimi.ai](https://platform.kimi.ai) → API Keys. Only any **one** chat provider key is strictly required — if you only use Z.AI or Thaura, skip the Moonshot/DeepSeek prompts and add your key with `discursive set --zai-key` / `--thaura-key`. |
| DeepSeek API key                              | ⚠️ Prompted | [platform.deepseek.com](https://platform.deepseek.com) → API Keys                         |
| Cloudflare tunnel token                       | ✅ Yes (named tunnel) | [Setting up Cloudflare](#️-setting-up-cloudflare)                                 |
| Public HTTPS URL                              | ✅ Yes (named / BYO URL) | Tunnel hostname with `/v1` appended                                              |
| Z.AI, Thaura, OpenUncensored API keys         | No       | Enable more models in the picker — `discursive set --zai-key` / `--thaura-key` / `--openuncensored-key` |
| OpenRouter key                                | No       | [Peak-hour reroute](#-openrouter-peak-hour-reroute-only) only — `discursive set --openrouter-key` |




### 2️⃣. Start the gateway <!-- omit in toc -->

```bash
discursive start --background
```

On first run, the gateway auto-invokes the interactive wizard (see [Prerequisites](#prerequisites)).

Keys are encrypted at rest. Secrets are never sent to Cursor or logged.

The gateway listens on `localhost:4001`. It logs the `gateway_key` and
`public_url` you'll need for the next step:

```bash
discursive status --show-key | jq
```

Gateway keys are masked by default. Pass `--show-key` to print the full
`gateway_key` for Cursor setup.

> **💡 Subagent routing is on by default.** Simple work (lookups, search,
> extraction, automation) may route to a cheaper model on the same provider.
> See [Subagent Routing](#-subagent-routing), or disable with
> `discursive start --subagent-router=false`.



### 3️⃣. Configure Cursor <!-- omit in toc -->

Open **Cursor Settings → Models** and enter:


| Setting                  | Value                                                 |
| ------------------------ | ----------------------------------------------------- |
| OpenAI API Key           | `gateway_key` from `discursive status --show-key`     |
| Override OpenAI Base URL | `public_url` from `discursive status` (ends in `/v1`) |
| Model                    | Pick from the table below (e.g. `kimi-k3`)            |


Reload Cursor: **Cmd+Shift+P → Reload Window**. You should see
`Connection verified` above the Base URL field.

> **💡 Tip:** Copy Gateway Key and Tunnel URL from the
> [Usage Dashboard at http://localhost:4002](http://localhost:4002) - hover the
> `?` icons next to ☁️ Tunnel and 🔐 Gateway Key.



### 4️⃣. Switch providers <!-- omit in toc -->

Change the model in Cursor's picker - no restart needed:


| Model                          | Provider | Upstream ID             | Use                                                    |
| ------------------------------ | -------- | ----------------------- | ------------------------------------------------------ |
| `kimi-k3`                      | Moonshot | `kimi-k3`               | Planning / flagship; 1M context; configurable reasoning |
| `kimi-k2.7-code`               | Moonshot | `kimi-k2.7-code`        | Coding; always thinks                                   |
| `deepseek-v4-pro`              | DeepSeek | `deepseek-v4-pro`       | Hard execution; configurable reasoning                  |
| `deepseek-flash`               | DeepSeek | `deepseek-flash`        | Cheap execution; native vision; configurable reasoning  |
| `glm-5.3`                      | Z.AI     | `glm-5.3`               | Planning / flagship; always thinks; configurable reasoning |
| `glm-5.3-flash`                | Z.AI     | `glm-5.3-flash`         | Cheap execution; 1M context; native vision             |
| `thaura`                       | Thaura   | `thaura`                | Optional ethical AI provider                            |
| `deepseek-v4.1-flash-1214-uncensored` | OpenUncensored | `deepseek-v4.1-flash-1214-uncensored` | Uncensored DeepSeek flash; native vision; thinking toggle |
| `glm-5.3-flash-uncensored`     | OpenUncensored | `glm-5.3-flash-uncensored` | Uncensored GLM 5.3 Flash; 1M context; thinking toggle |
| `glm-5.4-uncensored`           | OpenUncensored | `glm-5.4-uncensored`    | Uncensored GLM 5.4; 128K context; thinking toggle |
| `gpt-5-nano`                   | Thaura   | `thaura`                | Compat alias for `thaura`                               |

**Backwards-compat aliases** (still resolved, but deprecated — they map real
provider IDs to names in Cursor's built-in catalog, which caps context):

| Alias                         | Routes to            | Note                                                                  |
| ----------------------------- | -------------------- | --------------------------------------------------------------------- |
| `gpt-4o`                      | `kimi-k3`            | Cursor assumes ~128k context; prefer `kimi-k3` (1M default)           |
| `gpt-4o-mini`                 | `kimi-k2.7-code`     | Cursor assumes ~128k context; prefer `kimi-k2.7-code` (1M default)    |
| `o1`                          | `deepseek-v4-pro`    | Cursor assumes ~200k context; prefer `deepseek-v4-pro` (1M default)   |
| `o3-mini`                     | `deepseek-flash`     | Cursor assumes ~200k context; prefer `deepseek-flash` (1M default)    |
| `deepseek-v41-flash-1017`     | `deepseek-flash`     | Compat alias                                                          |
| `gpt-4.1-turbo`               | `glm-5.3`            | Cursor assumes ~200k context; prefer `glm-5.3` (1M default)           |
| `gpt-4-turbo`                 | `glm-5.3`            | Cursor rewrites `gpt-4.1-turbo` → this client-side                    |
| `gpt-4.1`                     | `glm-5.3-flash`      | Cursor assumes ~200k context; prefer `glm-5.3-flash` (1M default)     |
| `glm-4.7`                     | `glm-5.3-flash`      | Legacy alias replaced by `glm-5.3-flash`                              |
| `glm-5p3-flash`               | `glm-5.3-flash-uncensored` | Cursor-sent GLM 5.3 Flash string → OpenUncensored               |
| `glm-5p3`                     | `glm-5.4-uncensored` | Cursor-sent GLM 5.3 string → OpenUncensored                            |
| `glm-5.2`                     | `deepseek-v4.1-flash-1214-uncensored` | Cursor-sent GLM 5.2 string → OpenUncensored             |

> **Why real IDs?** Model names Cursor doesn't recognize get a 1M-token
> context budget; OpenAI-family aliases (`gpt-4o`, `o1`, `gpt-4.1-turbo`) hit
> Cursor's own catalog caps (~128k–200k) and compress long chats early. Stick
> to the real provider IDs in the first table.

Models with configurable reasoning (`kimi-k3`, `deepseek-v4-pro`,
`deepseek-flash`, `glm-5.3`, `glm-5.3-flash`,
`deepseek-v4.1-flash-1214-uncensored`, `glm-5.3-flash-uncensored`,
`glm-5.4-uncensored`) can be tuned from the dashboard
**Model Controls** card. DeepSeek and OpenUncensored also have a thinking
on/off toggle. `kimi-k2.7-code` always thinks.




### ⏮️. (Optional) Switch back to Cursor's models <!-- omit in toc -->

In Cursor Settings → Models: turn off "Override OpenAI API Key" and
"Override OpenAI Base URL", then pick a Cursor-native model.

---



## ☁️ Setting up Cloudflare

Cursor's cloud cannot reach `localhost` so a Cloudflare tunnel is needed to give the gateway a public HTTPS URL.

### Tunnel modes

| Mode    | How it works                                                                 | Agent-ready |
| ------- | ---------------------------------------------------------------------------- | ----------- |
| `named` | Default. Cloudflare Zero Trust named tunnel using your saved token.          | ✅ Yes       |
| `none`  | Bring-your-own public HTTPS URL (Cloudflare or any proxy forwarding to `:4001`). | ✅ Yes       |
| `quick` | TryCloudflare ephemeral URL, auto-detected on each start. URL changes on restart. | ⚠️ Not for Cursor cloud agents |

### Named tunnel setup (default)

1. Go to [Cloudflare Zero Trust → Tunnels](https://one.dash.cloudflare.com/)
2. Click **Add a tunnel**, choose **Cloudflared**, give it a name
3. Copy the tunnel token - paste into the Discursive wizard
4. Under **Public Hostname**, add a route:
  - **Subdomain**: e.g. `discursive`
  - **Domain**: your Cloudflare zone
  - **Service**: `http://localhost:4001`
5. Public URL for the wizard: hostname from step 4 with `/v1` appended
  (e.g. `https://discursive.yourdomain.com/v1`)

---

## 📊 Usage Dashboard

The gateway serves a local dashboard at `http://localhost:4002` (loopback only).
The dashboard runs automatically as part of the Go binary with `discursive start`.

<p align="center">
  <img src=".github/img/usage-dashboard.png" alt="Usage Dashboard" width="900" />
</p>

- **System Health**: tunnel status, gateway key (hover `?` to copy), port, provider readiness
- **Provider Balances**: live top-up balances (click a card to open the provider top-up page); 15-minute polling
- **Month Projection**: projected month-end spend, factoring in the Z.AI flat subscription ($64/mo Pro plan)
- **Month to Date**: MTD spend and token totals
- **Spend by Period / Model / Provider**: charts with FX conversion (USD/EUR/CNY via Frankfurter, refreshed daily)
- **Tool Compression**: summarizer cost and chars saved stats
- **Model Controls**:
  - Global toggle for tool-result compression (off by default; applies immediately, no restart)
  - Per-model **Reasoning Effort** selectors and thinking toggles grouped by provider
- **Sessions**: per-session browser with token and cost breakdowns

> The dashboard is not exposed via the public tunnel.

---



## 🪐 Providers

> 💡 Models with configurable reasoning (`kimi-k3`, `deepseek-v4-pro`,
> `deepseek-flash`, `glm-5.3`, `glm-5.3-flash`,
> `deepseek-v4.1-flash-1214-uncensored`, `glm-5.3-flash-uncensored`,
> `glm-5.4-uncensored`) can be tuned from
> the dashboard **Model Controls** card. DeepSeek and OpenUncensored also have a
> thinking on/off toggle. `kimi-k2.7-code` always thinks.

### 🪻 [Z.AI](http://Z.AI) <!-- omit in toc -->

GLM Coding Plan base URL: `https://api.z.ai/api/coding/paas/v4`.

| API model ID    | Cache hit / MTok | Input / MTok | Output / MTok | Role                       |
| --------------- | ---------------- | ------------ | ------------- | -------------------------- |
| `glm-5.3`       | $0.26            | $1.40        | $4.40         | Planning; always thinks    |
| `glm-5.3-flash` | $0.015           | $0.075       | $0.25         | Budget; 1M context; vision |
| `glm-4.6v`      | $0.03            | $0.12        | $0.27         | Vision worker (internal)   |

Z.AI billing is points-based on the Coding Plan ($64/mo Pro plan, used for month
projection only). Usage is metered in plan credits with official multipliers
(`glm-5.3`: 170/690/2400 per MTok cache-hit/input/output; `glm-5.3-flash`:
56/230/800; `glm-4.6v`: 30/120/270) and billed at **50% of standard credit rate
off-peak**. `discursive usage` excludes Z.AI from MTD USD totals; subscription
cost appears in the month projection. Z.AI HTTP 429s are retried up to three
times with short exponential backoff.

- [Pricing](https://docs.z.ai/guides/overview/pricing) · [API docs](https://docs.z.ai/api-reference/introduction)



### 🐋 DeepSeek <!-- omit in toc -->

Peak hours (01:00–04:00 and 06:00–10:00 UTC, Monday–Friday) bill at 2× off-peak rates.


| API model ID      | Tier     | Cache hit / MTok | Cache miss / MTok | Output / MTok | Role           |
| ----------------- | -------- | ---------------- | ----------------- | ------------- | -------------- |
| `deepseek-v4-pro` | Off-peak | $0.022           | $0.66             | $1.98         | Hard reasoning |
| `deepseek-v4-pro` | Peak     | $0.044           | $1.32             | $3.96         |                |
| `deepseek-flash`  | Off-peak | $0.003           | $0.15             | $0.60         | Cheap + vision |
| `deepseek-flash`  | Peak     | $0.006           | $0.30             | $1.20         |                |


- [Pricing](https://api-docs.deepseek.com/quick_start/pricing) · [API docs](https://api-docs.deepseek.com/)



### 🌙 Moonshot (Kimi) <!-- omit in toc -->


| API model ID     | Cache hit / MTok | Input / MTok | Output / MTok | Role                  |
| ---------------- | ---------------- | ------------ | ------------- | --------------------- |
| `kimi-k3`        | $0.30            | $3.00        | $15.00        | Flagship; 1M context  |
| `kimi-k2.7-code` | $0.19            | $0.95        | $4.00         | Coding; always thinks |


- [Pricing](https://platform.kimi.ai/docs/pricing/chat) · [API docs](https://platform.kimi.ai/docs/)



### 🐪 Thaura <!-- omit in toc -->


| API model ID | Input / MTok | Output / MTok | Role                   |
| ------------ | ------------ | ------------- | ---------------------- |
| `thaura`     | $0.50        | $2.00         | OpenAI-compatible chat |


Incubated by [Tech for Palestine](https://techforpalestine.org/).

`gpt-5-nano` is a compatibility alias for `thaura`.

- [API platform](https://thaura.ai/api-platform)



### <img src=".github/img/open-uncensored.svg" alt="OpenUncensored" height="22" valign="middle" /> OpenUncensored <!-- omit in toc -->

OpenAI-compatible base URL: `https://api.openuncensored.com/v1`.

| API model ID | Cache hit / MTok | Input / MTok | Output / MTok | Role |
| ------------ | ---------------- | ------------ | ------------- | ---- |
| `deepseek-v4.1-flash-1214-uncensored` | $0.015 | $0.33 | $1.32 | Uncensored DeepSeek flash; native vision |
| `glm-5.3-flash-uncensored` | $0.045 | $0.11 | $0.45 | Uncensored GLM 5.3 Flash; 1M context |
| `glm-5.4-uncensored` | $0.26 | $1.40 | $4.40 | Uncensored GLM 5.4; 128K context |

Rates are the first-party OpenUncensored GPU list prices. Fallback hosts may bill a different listed price.

Each model can be served by more than one host. Discursive sends only `routing.strategy` (`default`/`auto`, `cost`/`cheapest`, `throughput`/`fastest`, `speed`, `random`). Host lists and fallbacks stay on OpenUncensored defaults. Leave strategy unset to use the key default on the credits page.

```bash
discursive set --openuncensored-strategy cheapest
```

The dashboard **Model Controls** card also saves routing for new requests immediately.

- [Docs](https://openuncensored.com/docs) · [Credits](https://openuncensored.com/credits)



### 🔀 OpenRouter (Peak-hour reroute only) <!-- omit in toc -->

If an OpenRouter key is configured **and has remaining prepaid balance**, during
provider peak billing the gateway swaps to each model's OpenRouter twin.

Otherwise, traffic falls through to the direct provider and pays peak rates.


| Provider | Peak window                                        | Direct model → OpenRouter twin                                                                                          |
| -------- | -------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| DeepSeek | 01:00–04:00 and 06:00–10:00 UTC (Mon–Fri) | `deepseek-flash` → `deepseek/deepseek-v4.1-flash-1214`; `deepseek-v4-pro` → `deepseek/deepseek-v4-pro-0813` |
| Z.AI     | Mon–Fri 06:00–10:00 UTC                            | `glm-5.3` → `z-ai/glm-5.3`; `glm-5.3-flash` → `z-ai/glm-5.3-flash`                                                      |


- Moonshot and Thaura never peak. **Outside peak hours OpenRouter is never used** (hard send-time guard, even if a client bypasses the router).
- No OpenRouter key (or zero credits)? Traffic falls through to the direct provider and pays peak rates.
- Configure with `discursive set --openrouter-key`.
- Set `DISCURSIVE_FORCE_PEAK=1` to simulate peak hours for testing.

OpenRouter list pricing (no peak/off-peak tiers):


| Upstream ID                       | Cache hit / MTok | Input / MTok | Output / MTok |
| --------------------------------- | ---------------- | ------------ | ------------- |
| `deepseek/deepseek-v4.1-flash-1214` | $0.003           | $0.15        | $0.60         |
| `deepseek/deepseek-v4-pro-0813`   | $0.022           | $0.66        | $1.98         |
| `z-ai/glm-5.3`                    | $0.26            | $1.40        | $4.40         |
| `z-ai/glm-5.3-flash`              | $0.015           | $0.075       | $0.25         |


---



## 🖥 CLI Commands

All output is JSON on stdout - pipe through `jq`. Interactive prompts on stderr.


| Command                          | Description                                                                                                                                                                                    |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `discursive start`               | Start gateway (`--background`, `--subagent-router`, `--tunnel`, `--public-url`, `--log-level`)                                                                                                 |
| `discursive stop`                | Stop background gateway                                                                                                                                                                        |
| `discursive status`              | Config + runtime state (`--show-key` for full gateway key)                                                                                                                                     |
| `discursive doctor`              | Health checks (keys, port, tunnel, cloudflared, log dir)                                                                                                                                       |
| `discursive usage`               | Token + cost estimates (`--date`, `--session`, `--days`)                                                                                                                                       |
| `discursive usage purge`         | Delete usage events older than `--max-age` (default `90d`; `--dry-run`)                                                                                                                        |
| `discursive usage prune-snapshots` | Delete balance snapshots older than `--max-age` (default `90d`; `--dry-run`)                                                                                                                 |
| `discursive init`                | First-time setup wizard (`--moonshot-key`, `--deepseek-key`, `--zai-key`, `--thaura-key`, `--openrouter-key`, `--openuncensored-key`, `--tunnel-token`, `--public-url`)                                               |
| `discursive set`                 | `--moonshot-key`, `--deepseek-key`, `--zai-key`, `--thaura-key`, `--openrouter-key`, `--openuncensored-key`, `--openuncensored-strategy`, `--tunnel-token`, `--public-url`, `--model`, `--rotate-gateway-key`, `--show-key`, `--clear <provider>` |
| `discursive log-level`           | Show/change `DISCURSIVE_LOG_LEVEL` (`debug`, `info`, `warn`, `error`)                                                                                                                          |
| `discursive logs`                | Tail `gateway.log` (`-f`, `-n N`)                                                                                                                                                              |
| `discursive version`             | Print version                                                                                                                                                                                  |

Global persistent flag: `--portable` (store data next to the executable).


Run `discursive --help` for the full command tree.

---



## ⚡ Features

Routing, peak-hour transport, and response shaping - all on by default.

### ⚡ Subagent Routing

The gateway can downgrade individual requests to a cheaper model when the work
is simple enough. Subagent routing is **on by default**.

> The router runs inside the gateway. Cursor still sends your chosen model;
> the gateway may route cheap work to that provider's small model upstream.

### `discursive start` flags <!-- omit in toc -->


| Flag                | Default  | Purpose                               |
| ------------------- | -------- | ------------------------------------- |
| `--subagent-router` | `true`   | Content-based flash downgrade         |
| `--log-level`       | `info`   | `debug`, `info`, `warn`, `error`      |
| `--background`      | `false`  | Detach to daemon                      |
| `--tunnel`          | (config) | `named`, `none`, or `quick`           |
| `--public-url`      | (config) | Public HTTPS base URL ending in `/v1` |


```bash
discursive start --subagent-router --log-level debug   # routing on + debug
discursive start --subagent-router=false             # disable routing
```

### What gets downgraded <!-- omit in toc -->

The last user message determines whether the task is cheap enough for a flash model:


| Request type                     | Action    | Downgrade target            |
| -------------------------------- | --------- | --------------------------- |
| Simple lookup / explanation      | downgrade | same provider's small model |
| Summarization / synthesis        | downgrade | same provider's small model |
| Code search / exploration        | downgrade | same provider's small model |
| Structured extraction            | downgrade | same provider's small model |
| Automation / mechanical work     | downgrade | same provider's small model |
| Mechanical lint / lint-cleanup   | downgrade | same provider's small model |
| Editing / refactoring            | keep      | original model              |
| Complex reasoning / architecture | keep      | original model              |
| Unknown / unclassified           | keep      | original model              |


Downgrades use `config.SmallModelFor(provider)` - never cross-provider. Classification strips Cursor-injected XML boilerplate (viewed files, attachments, selections, summaries) so it reads the actual user prompt.

**Examples:**

- DeepSeek `deepseek-v4-pro` → `deepseek-flash`
- Moonshot `kimi-k3` → `kimi-k2.7-code`
- Z.AI `glm-5.3` → `glm-5.3-flash`



### ⚒️ Tool Result Compression

Tool-result compression reduces upstream tokens in long agent sessions. It is **off by default**.

💡 Toggle from the usage dashboard (`http://127.0.0.1:4002` → **Model Controls**; no restart).

- Tool output above **24,000 chars** (and **20,000+** aggregate across compressible
messages) is summarized by the provider's small model.
- Below those thresholds, no summarizer call runs.
- **Verbatim tools are never compressed:** file readers (`read`, `read_file`, …), search (`search`, `grep`, `find`), diffs (`diff`, `blame`), web fetches (`fetch_url`, `web_fetch`), and patches (`apply_patch`).
- Each compression adds ~1–3s latency.
- Results are cached by content hash (30-minute TTL) with singleflight deduplication.
- On summarizer failure, content is truncated or returned unchanged (fail-open).



### 🤐 Terseness (always on)

The gateway injects a numbered terseness directive into the last system message and lowers `max_tokens` per model on every request. Response content is never edited.

| Model | Output cap (tokens) |
| ----- | ------------------- |
| `deepseek-flash`, `kimi-k2.7-code`, `glm-5.3-flash` | 4096–8192 |
| `deepseek-v4-pro`, `kimi-k3`, `glm-5.3`, `thaura` | 8192–16384 |

The cap only ever lowers an explicit higher client value. Z.AI models also get an always-on English-only language pin to stop Chinese fallback drift.



### 👁 Vision & Images

- **Native vision passthrough** on `deepseek-flash`, `glm-5.3-flash`, and OpenRouter `z-ai/glm-5.3-flash` — images are sent as-is.
- **Describer worker** for text-only models: images are described by a vision-capable model (`glm-4.6v` for Z.AI, `deepseek-flash` for DeepSeek, provider vision model for Moonshot/Thaura) and replaced with text before the chat call.
- Descriptions are cached in memory (10-minute TTL) and persisted to SQLite (`usage/vision_cache.db`) by content hash.
- Models without a configured vision key strip images with a visible system note; if the describer fails, a placeholder note keeps the conversation alive.



### ⚡ Context Caching Optimization

- For Moonshot, each request gets a `prompt_cache_key` (from the session id) to improve KV-cache hit rates.
- Tools arrays are sorted by function name in place so cache prefixes stay stable across turns.
- Usage records split cache-hit vs cache-miss prompt tokens for accurate billing.

---



## ⚙️ Config

Shell integration, environment overrides, and release pipeline.

---



### ⌨️ Shell Completion

```bash
discursive completion zsh > ~/.oh-my-zsh/completions/_discursive   # zsh
discursive completion bash | sudo tee /etc/bash_completion.d/discursive  # bash
```

See `discursive completion --help` for fish and PowerShell.

---



### 🌍 Environment Variables


| Variable                                | Purpose                          | Default              |
| --------------------------------------- | -------------------------------- | -------------------- |
| `DISCURSIVE_LOG_LEVEL`                  | Log verbosity                    | `info`               |
| `DISCURSIVE_USAGE_IDLE`                 | Idle window before usage summary | `30s`                |
| `DISCURSIVE_FORCE_PEAK`                 | Treat all peak-eligible models as in peak billing (testing) | unset |
| `DISCURSIVE_OPENROUTER_SORT`            | OpenRouter `provider.sort`       | `throughput`         |
| `DISCURSIVE_OPENROUTER_MAX_LATENCY_P90` | Soft p90 latency cap (seconds)   | `2.5`                |
| `DISCURSIVE_OPENROUTER_IGNORE`          | Host slugs to skip               | `wafer,morph,venice` |

Runtime data lives under the OS app data dir (`~/Library/Application Support/Discursive` on macOS, `$XDG_DATA_HOME/Discursive` or `~/.local/share/Discursive` on Linux), or next to the executable with `--portable`.


---



### 🔄 CI / Release


| Trigger             | Job     | What runs                                                                         |
| ------------------- | ------- | --------------------------------------------------------------------------------- |
| Push to `main` / PR | Verify  | `golangci-lint` + `go test ./...` + `go build ./...`                              |
| Tag `v*`            | Release | GoReleaser → [GitHub Releases](https://github.com/commoddity/discursive/releases) |


---



## 🔒 Security

- Upstream provider keys encrypted at rest; never sent to Cursor or logged
- Cursor receives only the generated gateway key (`sk-...`)
- Gateway binds to loopback; Cloudflare tunnel is the public surface
- `status` masks the gateway key by default - use `--show-key` for Cursor setup

---



## ⚠️ Data Retention & Employer Use

**Do not use Discursive for closed-source work, employer-confidential code, or any project where your organization forbids sending prompts to third-party AI providers** unless you have explicit approval and have reviewed the policies below.

Discursive is a proxy: Cursor traffic (prompts, tool results, file paths, and code snippets in context) is forwarded to the upstream provider for the model you selected. 

During peak hours, DeepSeek and Z.AI traffic may also route through [OpenRouter](https://openrouter.ai/). 

Discursive does not control how those providers retain, log, train on, or transfer your data - policies differ by provider and change over time.


| Provider                  | Retention / privacy docs                                                                                                                                                                                                                             |
| ------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Moonshot (Kimi)           | [API data security](https://www.kimi.ai/help/kimi-api/api-data-security) · [Privacy policy](https://platform.kimi.ai/docs/agreement/userprivacy)                                                                                                     |
| DeepSeek                  | [Privacy policy](https://cdn.deepseek.com/policies/en-US/deepseek-privacy-policy.html) · [Terms of use](https://cdn.deepseek.com/policies/en-US/deepseek-terms-of-use.html)                                                                          |
| Z.AI                      | [Privacy policy](https://docs.z.ai/legal-agreement/privacy-policy) (includes [API DPA](https://docs.z.ai/legal-agreement/privacy-policy#data-processing-addendum-for-api-services)) · [Terms of use](https://docs.z.ai/legal-agreement/terms-of-use) |
| Thaura                    | [Privacy policy](https://thaura.ai/privacy-policy) · [Data processing addendum](https://thaura.ai/data-processing-addendum)                                                                                                                          |
| OpenRouter (peak reroute) | [Privacy policy](https://openrouter.ai/privacy) · [Data collection](https://openrouter.ai/docs/guides/privacy/data-collection) · [Zero data retention](https://openrouter.ai/docs/guides/features/zdr)                                               |
| OpenUncensored            | [Privacy](https://openuncensored.com/privacy) · [Terms](https://openuncensored.com/terms)                                                                                                                                                              |


Cursor also processes agent requests on its infrastructure before they reach your
gateway. Check your employer's policy on Cursor plus any provider you route through
Discursive.

---



## 🧪 Methodology

Discursive was developed using [Turboplan](https://github.com/commoddity/turboplan),
a methodology for AI-assisted software delivery - sequenced phases, layered
verification, and self-evolving agent rules.

---



## 📜 License

MIT
