# ModelPilot

CLI for hardware-aware local model recommendations (work in progress).

## Config directory

ModelPilot keeps optional config and hardware cache under **one directory** (no separate XDG state path in MVP):

| `XDG_CONFIG_HOME` | Directory used |
| ----------------- | -------------- |
| Set (non-empty)   | `$XDG_CONFIG_HOME/modelpilot` |
| Unset             | `$HOME/.modelpilot` |

If `XDG_CONFIG_HOME` starts with `~` or `~/`, it is expanded with your home directory.

On first use, `Load` creates this directory (and parents) with permissions **0700** when they do not already exist.

Typical files in that folder:

- `config.yaml` — optional settings (Viper)
- `hardware.json` — cached output of **`scan`** (see [Scan](#scan) below)
- `bench_overrides.json` — optional per-model score overrides for **`find`** (see [Bench score overrides](#bench-score-overrides-optional) below)

Built-in scalar defaults (Ollama URL, VRAM reserve, default task) ship in `internal/config/defaults.json` and are embedded in the binary.

Optional `config.yaml` in that directory (Viper) may set:

- `ollama_host` — Ollama base URL (default `http://127.0.0.1:11434`)
- `reserve_gb` — VRAM headroom in GiB (default `2.0`)
- `default_task` — default task for `find` (default empty)
- `ollama_insecure_tls` — if **true**, skip TLS certificate verification for **HTTPS** Ollama (use only on trusted networks; prefer fixing certificates)

Environment overrides use prefix `MODELPILOT_` and the same key names in uppercase with underscores, for example `MODELPILOT_OLLAMA_HOST`, `MODELPILOT_RESERVE_GB`, `MODELPILOT_DEFAULT_TASK`, `MODELPILOT_OLLAMA_INSECURE_TLS` (boolean; skips TLS verify for HTTPS Ollama). Precedence is embedded defaults, then `config.yaml`, then environment.

## Catalog data (models + quants)

**Where it lives:** source files are under **`internal/catalog/data/`** (`models.json`, `quants.json`) and the same JSON is **embedded in the binary**. You do **not** need Hugging Face or any network fetch for the built-in catalog; HF integration is out of scope for this MVP.

**Scores:** **`quality_score`** and **`speed_score`** in `models.json` are **heuristic / subjective** (ranking hints only), not measured benchmarks.

**Overrides:** pass **`--data-dir DIR`** to load **`DIR/models.json`** and **`DIR/quants.json`** from disk instead of the embed, or set **`--catalog`** and **`--quants`** to explicit file paths (**both** required; **do not** combine with **`--data-dir`**). Paths may be **absolute** or **relative to the current working directory** (`filepath.Abs`).

**Validation:** on load, the CLI enforces schema **schema_version == 1**, required fields, **combined JSON size ≤ ~10 MB**, bounded array sizes, and an **`ollama_name` allowlist** (`^[a-zA-Z0-9._:-]+$`, same rule as intended for `ollama pull` / exec). Malformed or untrusted overrides should fail closed—only use catalog files you trust.

| Flag | Meaning |
| ---- | ------- |
| **`--data-dir DIR`** | Load **`DIR/models.json`** and **`DIR/quants.json`** from disk instead of the embed. |
| **`--catalog PATH`** and **`--quants PATH`** | Load those two files explicitly. **Both** must be set; **do not** combine with **`--data-dir`**. |

### Configuration and secrets

- **Where it lives:** the directory above (`$XDG_CONFIG_HOME/modelpilot` or `$HOME/.modelpilot`), with optional `config.yaml` beside `hardware.json`.
- **Environment:** any setting can be overridden with `MODELPILOT_<KEY>` (see keys above). Use this for machine-specific or CI values without editing files.
- **Secrets:** do **not** put API keys, tokens, or passwords in `config.yaml`. Keep them in the environment (e.g. a future `MODELPILOT_HF_TOKEN`) so they are not stored in plain text on disk with the rest of the config.

## Scan

**`scan` is best-effort:** CPU/RAM come from the OS; GPUs depend on what each platform exposes. Do not treat numbers as a guarantee for every machine.

**Where the cache lives:** `hardware.json` in the [config directory](#config-directory) (e.g. `$HOME/.modelpilot/hardware.json` or `$XDG_CONFIG_HOME/modelpilot/hardware.json`). It is written **atomically** with mode **0600** and includes timestamps for cache freshness.

**Reuse vs rescan:** by default, **`scan`** reuses that file if it is **newer than 24 hours** and the cached **`vram_override_gib`** still matches **`--vram-override`**. Use **`scan --refresh`** to ignore the cache and run a full scan every time.

**`--vram-override <GiB>`** (persistent on the root command, e.g. `modelfit --vram-override 12 scan`): optional **single machine-wide** VRAM budget (gibibytes) for fit/ranking when detection is wrong or unknown. Stored in `hardware.json` as `vram_override_gib`. Omit the flag (internal default **-1**) to use detected values only.

**GPU detection (MVP):** probes are **vendor-oriented** and use **argv-only** `exec` (no shell). **NVIDIA** (Linux/Windows/macOS with drivers): `nvidia-smi` CSV for name + VRAM. **Apple Silicon / macOS:** `system_profiler SPDisplaysDataType -json` for display GPUs; **unified memory** often means **no discrete VRAM** in the file—use **`--vram-override`** when needed. Other vendors may appear as unknown or empty until more probes exist.

**Output:** human mode uses a small GPU table (plus labels); **`--json`** uses `{"cached": bool, "report": <HardwareReport>}` (same payload as `hardware.json` inside `report`).

## Find

**`find`** ranks catalog models for your machine: picks the **largest quantization tier** that still fits under **VRAM − reserve** (`reserve_gb` in config), merges **quality/speed/fit** scores (`internal/rank`), and calls **Ollama `GET /api/tags`** to mark **installed** models.

- **`--task`** filters by catalog task; if omitted, uses **`default_task`** from config; if still empty, **all models** are considered.
- Requires a prior **`scan`** (or accept reduced accuracy when `hardware.json` is missing).
- **`--json`** returns stable structs: `task`, `ollama_host`, `hardware_loaded`, `ollama_tags_error` (if tags could not be fetched), `ollama_insecure_tls`, `bench_overrides_file_present`, and `rows` with `rank`, `model_id`, `ollama_name`, `quant_tier`, `fits_gpu`, `cpu_only`, `installed`, `score`, `fit`.
- A **warning** is printed to stderr when **`ollama_host`** uses plain **HTTP** to a **non-loopback** host (prefer **HTTPS** for remote Ollama).
- **`--insecure-ollama-tls`** (root flag): skip TLS verification for **HTTPS** Ollama (same as **`ollama_insecure_tls`** in `config.yaml` or **`MODELPILOT_OLLAMA_INSECURE_TLS`**). A **warning** is printed when this is active. Does not affect plain **HTTP** URLs.

### Bench score overrides (optional)

Place **`bench_overrides.json`** next to `config.yaml` (same [config directory](#config-directory)). It overrides **`quality_score`** / **`speed_score`** from the embedded catalog for **`find`** ranking (e.g. after running a future `bench` command).

```json
{
  "schema_version": 1,
  "overrides": {
    "llama-3.2-3b": { "quality_score": 8.5, "speed_score": 7.0 }
  }
}
```

Max file size **1 MiB**; **`schema_version`** must be **1**.

## Install

**`install MODEL_ID`** resolves the catalog **`ollama_name`**, validates it with the same allowlist as catalog load, then runs **`ollama pull`** via **`exec.Command` with an absolute path** to the **`ollama`** binary when possible (common install locations, then **`PATH`**) — **no shell**.

## Search

**`search QUERY`** runs a case-insensitive substring match over **`id`**, **`family`**, **`ollama_name`**, and **`tasks`**. **`--json`** returns `{ "query", "hits" }`.

## Stub commands

**`bench`**, **`upgrade`**, **`compare`**, and **`run`** are reserved subcommands and currently return “not implemented” (no config/catalog load).

## Security model (short)

- **Process execution:** external tools (**`ollama`**, **`nvidia-smi`**, **`system_profiler`**) are invoked with **argv-only** `exec` — **no shell** string interpolation.
- **PATH hardening:** **`ollama`** (install), **`nvidia-smi`** (scan), and **`system_profiler`** (macOS scan) are resolved to **absolute paths** when found under common system prefixes (`/usr/bin`, `/usr/local/bin`, `/opt/homebrew/bin`, `/usr/sbin`, etc.), then **`exec.LookPath`** as a fallback.
- **Filesystem:** the config directory is created **0700**; `hardware.json` is written **0600**. Treat user-supplied **`--catalog` / `--quants` / `--data-dir`** JSON as **trusted input** (same as any local config file).
- **Ollama transport:** **HTTP** to **localhost** is acceptable for development; for **remote** hosts, **HTTPS** is recommended — the CLI **warns** on **HTTP** to non-loopback URLs. For **HTTPS** with **private CAs** or broken chains, you can opt in to **`--insecure-ollama-tls`** / **`ollama_insecure_tls`** / **`MODELPILOT_OLLAMA_INSECURE_TLS`** (skips TLS verification; **insecure**).
- **Model names:** catalog **`ollama_name`** values must match **`^[a-zA-Z0-9._:-]+$`**; **`install`** rejects invalid names.

## Tests

Packages under `internal/…` can keep tests in a parallel tree: `test/internal/<pkg>/` using an external test package (`*_test` import path). Examples: `test/internal/config/`, `test/internal/scanner/`. Scanner parser tests load **golden files** under `test/internal/scanner/testdata/` (fake `nvidia-smi` CSV and `system_profiler` JSON) so **CI does not need a GPU**. Run `go test ./...` from the repo root.

### CI (optional)

From the repo root:

```bash
go mod verify
go test ./...
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

A GitHub Actions workflow under **`.github/workflows/ci.yml`** runs the same checks on push/PR.

## Building

From the repository root:

```bash
go build -o modelpilot .
```

By default, `modelpilot version` reports `dev` for the version and `unknown` for the commit. Those values come from variables in package `modelpilot/cmd` and can be set at **link time** with `-ldflags` and the `-X` linker flag:

| Variable   | Meaning                                      |
| ---------- | -------------------------------------------- |
| `Version`  | Release tag or semver string                 |
| `Commit`   | Short git revision (e.g. `git rev-parse --short HEAD`) |

Example release-style build:

```bash
go build -ldflags "-X modelpilot/cmd.Version=0.1.0 -X modelpilot/cmd.Commit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown)" -o modelpilot .
```

The path before `.Version` / `.Commit` must be the **import path of the `cmd` package**: `modelpilot/cmd` matches `module modelpilot` in `go.mod` and the `cmd/` directory. If you change the module path (e.g. to `github.com/org/modelpilot`), update the `-X` prefix to match, e.g. `-X github.com/org/modelpilot/cmd.Version=...`.

After building, confirm:

```bash
./modelpilot version
```
