---
name: quickstart
description: >-
  Interactive first-time setup for a user who has just installed Discursive and
  wants an agent to configure and start everything for them: installs the
  binary if missing, collects provider/Cloudflare secrets, saves them with
  `discursive set`, starts the background gateway, verifies health, and prints
  the exact Cursor Settings values. Manual-only — /quickstart.
model: deepseek-flash
disable-model-invocation: true
allowed-tools: Bash, Read, AskQuestion
---

# /quickstart — Guided Discursive setup

You are helping a user go from zero to a running Discursive gateway connected
to Cursor. Work through the steps in order, pausing whenever you need a secret
or a decision from the user.

**Security rule:** never echo an upstream API key, tunnel token, or gateway key
back into the chat, logs, or a file. Pass secrets on the command line only to
`discursive set` (which encrypts them at rest). Do not ask the user to paste
secrets into a file. When you finish, print the gateway key only because the
user needs it for Cursor — note that the dashboard also shows it at
`http://localhost:4002`.

---

## Step 0 — Check whether Discursive is installed

```bash
command -v discursive && discursive version || true
```

- If `discursive` is found, skip to **Step 1**.
- If it is missing, install it with:

  ```bash
  go install github.com/commoddity/discursive@latest
  ```

  If `go` is not installed (or the user prefers a release binary), download the
  matching archive from
  https://github.com/commoddity/discursive/releases (assets are named
  `discursive_<version>_<os>_<arch>.tar.gz` for darwin/linux amd64/arm64),
  extract `discursive`, and place it on `PATH`. Use `uname -s` / `uname -m` to
  pick the right archive.

Verify `discursive version` prints JSON before continuing.

---

## Step 1 — Ask for provider and tunnel details

Collect everything up front. Use the AskQuestion tool for choices where the
options are discrete; ask the user for secrets directly (they will type them
into the next message). A user only needs **one** chat provider key, but more
keys enable more models.

Ask the user for:

1. **Which chat provider(s)?** Moonshot/Kimi, DeepSeek, Z.AI, Thaura — at least
   one chat key is required. (OpenRouter is optional and only used as a
   peak-hour transport; ask only if they already have a key.)
2. **The API key(s)** for the chosen provider(s):
   - Moonshot: https://platform.kimi.ai → API Keys
   - DeepSeek: https://platform.deepseek.com → API Keys
   - Z.AI: Z.AI Coding Plan key
   - Thaura: https://thaura.ai/api-platform
3. **Tunnel mode**:
   - `named` (recommended for Cursor agents): requires a Cloudflare tunnel
     token and the public HTTPS URL (hostname with `/v1`).
   - `none` (bring-your-own public HTTPS URL forwarding to `127.0.0.1:4001`):
     requires only the public URL.
   - `quick` (TryCloudflare ephemeral URL): no token or URL required, but not
     reliable for Cursor cloud agents.
4. For `named`: the Cloudflare tunnel token (from
   https://one.dash.cloudflare.com → Zero Trust → Networks → Tunnels) and the
   public HTTPS base URL ending in `/v1`. Remind the user that the tunnel's
   public hostname must route to `http://localhost:4001`.

---

## Step 2 — Save configuration

Build one `discursive set` command containing only the flags the user supplied.
Pass each secret as a CLI flag; never write it to a file.

Example for all providers + named tunnel:

```bash
discursive set \
  --moonshot-key "$MOONSHOT_KEY" \
  --deepseek-key "$DEEPSEEK_KEY" \
  --zai-key "$ZAI_KEY" \
  --thaura-key "$THAURA_KEY" \
  --openrouter-key "$OPENROUTER_KEY" \
  --tunnel-token "$TUNNEL_TOKEN" \
  --public-url "https://<hostname>/v1"
```

Rules:
- `--tunnel-token` requires `--public-url` in the same command.
- For `none`, omit `--tunnel-token` and pass `--public-url`.
- For `quick`, pass `--tunnel-token`/`--public-url` only if the user wants
  them; the gateway will otherwise auto-detect the ephemeral URL after start.
  `discursive set` only accepts a mode implicitly via token/URL, so if the
  config is fresh and they chose `quick`, start with `discursive start --tunnel quick --background` instead of setting tunnel flags here.
- Omit any flag for a provider the user does not have. `discursive set` fails
  if you try to set a flag with an empty value.

Also pick a default model matching an active provider, e.g.:

```bash
discursive set --model deepseek-flash
```

(Any model whose provider has a saved key is accepted — `kimi-k3`,
`deepseek-v4-pro`, `glm-5.3`, `thaura`, etc. If the user has no preference, pick
that provider's flagship or small model based on what they want.)

---

## Step 3 — Start the gateway

```bash
discursive start --background
```

- On a machine where setup is still incomplete, `discursive start` may try to
  run the interactive wizard; since you already configured everything in
  Step 2, confirm it starts without prompting. If it reports setup required,
  check `discursive status` for missing keys/URL and fix with `discursive set`.
- If the user chose `quick`, include `--tunnel quick` on the start command so
  the mode is persisted:

  ```bash
  discursive start --background --tunnel quick
  ```

Wait for startup, then verify:

```bash
discursive status
discursive doctor
```

- `status` showing `"running": true`, a non-empty `public_url`, and the expected
  `has_*_key` booleans means the gateway is up.
- `doctor` should pass all checks; `cloudflared_present` may briefly fail on
  the very first start while the binary is downloaded to
  `{dataRoot}/bin/cloudflared`. Wait a few seconds and re-run.
- If `local_health` passes but `public_health` fails, the tunnel route is not
  reaching `http://localhost:4001` — tell the user to check their Cloudflare
  Public Hostname route. If tunnel mode is `quick`, read the public URL from
  `discursive status` (it changes on restart and is not agent-ready).

---

## Step 4 — Get the Cursor credentials

Run:

```bash
discursive status --show-key
```

Read `gateway_key` and `public_url` from the JSON. Print them for the user and
tell them to configure Cursor:

1. **Cursor Settings → Models → OpenAI API Key**: paste `gateway_key`.
2. **Override OpenAI Base URL**: paste `public_url` (ends in `/v1`).
3. Pick a model from the list below, then reload Cursor:
   **Cmd+Shift+P → Reload Window**. You should see `Connection verified`.

Model alias table:

| Model            | Provider | Notes                                   |
| ---------------- | -------- | --------------------------------------- |
| `kimi-k3`        | Moonshot | Flagship planning; 1M context           |
| `kimi-k2.7-code` | Moonshot | Coding; always thinks                   |
| `deepseek-v4-pro`| DeepSeek | Hard execution                          |
| `deepseek-flash` | DeepSeek | Cheap execution; native vision          |
| `glm-5.3`        | Z.AI     | Planning / flagship                     |
| `glm-5.3-flash`  | Z.AI     | Cheap execution; 1M context; native vision |
| `thaura`         | Thaura   | Optional ethical AI provider            |

Tell the user to prefer these real IDs over deprecated OpenAI-style aliases
(`gpt-4o`, `o1`, `gpt-4.1-turbo`), because Cursor caps context for names it
recognizes in its own catalog.

Finally mention that the usage dashboard is at `http://localhost:4002` and
subagent routing is on by default (disable with
`discursive start --subagent-router=false` if desired).

---

## Step 5 — Report

Give the user a short summary: which providers are configured, tunnel mode,
whether the gateway is running, and any failed doctor checks with next steps.
