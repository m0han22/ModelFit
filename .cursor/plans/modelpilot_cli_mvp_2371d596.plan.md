---
name: ModelPilot CLI MVP
overview: "Greenfield Go CLI: hardware scan (cached, override-friendly) + split catalog/quants + compatibility/ranking + Ollama API + pull, with Viper config, polished tables/color, and global --json. Binary/module: **modelpilot**."
todos:
  - id: scaffold
    content: go mod init modelpilot; main.go + cmd/ (Cobra root/subcommands); version via -ldflags; global persistent --json
    status: pending
  - id: config
    content: "internal/config: Viper + XDG/~/.modelpilot (cache path, VRAM reserve, Ollama host); embed defaults"
    status: pending
  - id: scanner
    content: "internal/scanner: gopsutil; NVIDIA + Apple Silicon first-class; --vram-override; cache ~/.modelpilot/hardware.json + scan --refresh"
    status: pending
  - id: catalog
    content: data/models.json + data/quants.json + embed.FS; internal/catalog; VRAM from params × quant table; --catalog override
    status: pending
  - id: compat-rank
    content: internal/compat + rank + quant; find --task; scores document subjective; schema for bench overrides later
    status: pending
  - id: ollama-api
    content: "internal/ollama: HTTP GET /api/tags (installed vs catalog); pull via exec or API as appropriate; host from config"
    status: pending
  - id: install-search-ui
    content: install, local search; fatih/color + tablewriter for scan/find; README (limitations, scores transparency)
    status: pending
  - id: stubs-readme
    content: Stub bench/upgrade/compare/run; LICENSE; CI note when git exists
    status: pending
  - id: security
    content: Exec argv-only (no shell); model name allowlist; HTTPS/warning for remote Ollama; 0700/0600; catalog validate + size cap; resolve ollama/nvidia-smi paths; env-only secrets; README security model; CI govulncheck
    status: pending
isProject: false
---

# ModelPilot (ModelFit vision) — implementation plan

## Scope and naming

- **Module / binary**: `modelpilot` (commands: `modelpilot scan`, `modelpilot find`, …).
- **Repo folder**: Rename to `modelpilot` when ready so `go mod init` and docs stay consistent.

## Tech stack


| Concern            | Choice                                                                                            |
| ------------------ | ------------------------------------------------------------------------------------------------- |
| CLI                | [spf13/cobra](https://github.com/spf13/cobra)                                                     |
| Config             | [spf13/viper](https://github.com/spf13/viper) — pairs with Cobra; XDG/`~/.modelpilot`             |
| Hardware           | [shirou/gopsutil](https://github.com/shirou/gopsutil) + OS-specific GPU detection                 |
| Terminal UX        | [fatih/color](https://github.com/fatih/color) — compatibility hints (green/yellow/red)            |
| Tables             | [olekukonko/tablewriter](https://github.com/olekukonko/tablewriter) — aligned output              |
| Optional TUI later | [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) — **defer until after MVP** |


## Cobra / repo layout (idiomatic)

Avoid `cmd/modelpilot/main.go` **and** a parallel `internal/cmd/` for Cobra — that splits responsibility awkwardly.

**Use**: thin `main.go` at module root + `**cmd/**` package for all Cobra wiring (`root.go`, `scan.go`, `find.go`, …). Business logic stays under `**internal/**`.

```
modelpilot/
  main.go                         # cobra.Execute() only (~5 lines)
  cmd/
    root.go                       # root + persistent flags (--json, config path)
    version.go
    scan.go
    find.go
    install.go
    search.go
    # stubs: bench, upgrade, compare, run
  internal/
    config/                       # Viper, paths, defaults
    scanner/                      # hardware + cache read/write
    catalog/                      # load models + quants
    compat/
    rank/
    quant/
    ollama/                       # API client + pull wrapper
    bench/                        # stub / phase 2
    output/                       # optional: shared table/json helpers
  data/
    models.json
    quants.json
  testdata/                       # fixtures for tests
  go.mod
  README.md
  LICENSE
```

## Config layer (`internal/config`)

Early `~/.modelpilot/` (or XDG config dir) for:

- **Cached hardware**: `hardware.json` + timestamp; refresh policy (e.g. 24h) or `modelpilot scan --refresh`.
- **Preferences**: default VRAM **reserve** headroom (e.g. `--reserve-gb`), default task, units if needed later.
- **Ollama**: base URL (default `http://127.0.0.1:11434`) for users with remote Ollama.

Viper: config file optional; env vars and flags can override.

**Security (filesystem)**: create `~/.modelpilot/` with **0700**; write config/cache files with **0600**. On load, **warn** if existing files are world-readable. **Do not** store API keys or tokens in the config file — use **environment variables** only (e.g. future `MODELPILOT_HF_TOKEN`); document this pattern and optionally detect key-like strings in YAML and warn.

## GPU / VRAM strategy (MVP realism)


| Platform        | Method                                                           | MVP priority                     |
| --------------- | ---------------------------------------------------------------- | -------------------------------- |
| NVIDIA (all OS) | `nvidia-smi --query-gpu=name,memory.total --format=csv,noheader` | **First-class**                  |
| Apple Silicon   | `system_profiler SPDisplaysDataType -json`                       | **First-class**                  |
| AMD Linux       | sysfs / `lspci` best-effort                                      | Detect name; VRAM may be unknown |
| Others          | Best-effort                                                      | May show “unknown”               |


- **Escape hatch**: `**--vram-override <GB>**` on `scan` (and/or root/find if useful) so unsupported GPUs still get full compat/ranking.
- README: scan is **best-effort**; document NVIDIA + Apple Silicon as well-tested; subjective **quality/speed** scores (see below).

## Data: split `**models.json**` + `**quants.json**`

- `**models.json**`: per-model metadata — `id`, `family`, `tasks[]`, `params_b`, `context_window`, `ollama_name`, optional hardware hints (min RAM, cpu_ok, etc.). **No** duplicated per-quant VRAM rows if avoidable.
- `**quants.json**`: quantization tiers (e.g. Q4, Q5, Q8, FP16) with **multipliers or GB-per-billion-params** (or explicit table) so VRAM is **computed** from `params_b` + tier — adding a new model does not duplicate quant math.

**Ranking scores**: static `quality_score` / `speed_score` in data are **curated and subjective** for MVP. README must state this clearly.

**Bench overrides (design now, implement with `bench`)**: schema or sidecar (e.g. `~/.modelpilot/bench-results.json`) so `**modelpilot bench` results can override** catalog static scores per model/instance when present.

Embed both JSON files with `embed.FS`; `--catalog` / `--quants` (or single `--data-dir`) override for power users.

**Security (catalog)**: validate JSON against expected **schema** on load (required fields, types); **cap** total payload size (e.g. ~10 MB); apply the same **model-name allowlist** (see Security section) to `ollama_name` from any source.

## Global CLI behavior

- **Persistent `--json**` on the **root** command so every subcommand can emit machine-readable output without per-command duplication.
- `**modelpilot version**`: print version + optional git commit via **build flags**:
`go build -ldflags "-X github.com/you/modelpilot/cmd.version=0.1.0 -X github.com/you/modelpilot/cmd.commit=$(git rev-parse --short HEAD)"`  
(adjust import path to match `go.mod`.)

## Hardware scan cache

- Default: reuse cached scan from `~/.modelpilot/hardware.json` for fast `find` (avoid cold `nvidia-smi` every time).
- `**modelpilot scan --refresh**`: force rescan and rewrite cache.
- Document TTL (e.g. 24h) or “cache until refresh” in README.

## Ollama: API + pull (day one)

- **HTTP**: `GET /api/tags` against configurable host — list **installed** models; enrich `find` output: compatible **and** installed vs not installed (strong differentiator).
- **Install**: `ollama pull <name>` via **exec with argv** (`exec.Command("ollama", "pull", name)` — **never** `sh -c` or string concatenation). Resolve `ollama` to an absolute path where practical; clear error if binary missing. Optionally later: verify via API after pull.

**Security (transport)**: localhost HTTP is acceptable. If the configured host is **not** `127.0.0.1` / `localhost` / `::1`, **require HTTPS by default** or print an explicit warning that traffic is unencrypted; optional `--insecure` to acknowledge plaintext remote use. Use the Go HTTP client with **TLS verification enabled** by default for `https://` URLs.

## MVP features (implement in order)

### 1. `modelpilot scan` / `modelpilot version`

- CPU, cores, RAM; GPU list with VRAM where known; CUDA/Metal flags as in original plan.
- Cache + `--refresh`; `--vram-override`.
- Human: **tablewriter** + **color** for warnings; `--json`: stable structs.

### 2. `modelpilot find` (+ `--task`)

- Filter catalog; compat using computed VRAM + reserve + RAM; rank with `0.5*quality + 0.3*speed + 0.2*fit`.
- Merge **installed** state from Ollama tags when API reachable.
- `--weights` or env for tuning (optional MVP stretch).

### 3. Quantization recommendation

- Largest quant tier that fits (from `quants.json` + headroom); else CPU-only warning; tok/s placeholder until speed tables/`bench`.

### 4. `modelpilot install <name>`

- `ollama pull`; map catalog id → `ollama_name` when applicable.

### 5. `modelpilot search` (MVP)

- Local substring/tag search over embedded catalog (HF later).

**Stubs**: `bench`, `upgrade`, `compare`, `run` — help or “not implemented” until advanced phase.

## Advanced features (unchanged order, plan-aligned)

1. Speed prediction / `data/gpus.json`; calibration from `bench`.
2. `compare` — local vs API cost assumptions in config.
3. `upgrade` — invert compat to minimum hardware.
4. Multi-GPU scan + README notes on Ollama limits.
5. `bench` — real timings; **write overrides** for ranking.
6. Hugging Face — `internal/hf`.

## Killer feature: `modelpilot run` (later)

Unchanged: depends on Ollama env/version matrix; MVP = docs + static hints.

## Security

Cross-cutting requirements; implement alongside the relevant packages (`internal/ollama`, `internal/scanner`, `internal/config`, `internal/catalog`).


| Area                  | Requirement                                                                                                                                                                                   |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Process execution** | Use `exec.Command(name, arg...)` with **separate argv** only — no shell invocation. Applies to `ollama pull`, `nvidia-smi`, `system_profiler`.                                                |
| **Model / tag names** | Validate before any exec or API use: strict allowlist regex (e.g. `^[a-zA-Z0-9._:-]+$`); reject empty, control chars, shell metacharacters. Same for catalog-loaded `ollama_name`.            |
| **PATH hijacking**    | Prefer resolving `nvidia-smi` and `ollama` to known absolute paths when present (`/usr/bin`, `/usr/local/bin`, etc.), then fall back to `PATH`; optionally log resolved path in verbose mode. |
| **Remote Ollama**     | Warn on HTTP to non-loopback hosts; prefer HTTPS; TLS verify on by default; `--insecure` only if explicitly documented.                                                                       |
| **Config / cache**    | Directory `0700`, files `0600`; warn on loose permissions; **no secrets in config** — env vars for future API keys (HF, cloud compare).                                                       |
| **Catalog overrides** | Schema validation, max file size, bounded array lengths where applicable.                                                                                                                     |
| **Supply chain**      | Commit `go.sum`; `go mod verify` in CI; run `**govulncheck**` on dependencies when CI exists.                                                                                                 |


README should include a short **security model**: argv-only exec, file permissions, remote Ollama TLS expectations, and that `--catalog` loads user-supplied data (trust implication).

## Testing and quality

- Unit tests: compat, ranking, JSON load (`testdata/`); tests for **name validation** and **reject malformed catalog** fixtures.
- CI when git exists: `go test ./...`, `go mod verify`, `**govulncheck ./...**`, optional golangci-lint.

## Deliverables checklist (MVP “done”)

- Single binary; `scan` (cache + refresh + override), `find`, `install`, `search`, `version`.
- Embedded `models.json` + `quants.json`; overrides for data dir.
- Config dir with cache + Ollama URL.
- Ollama tags integration for “installed vs available.”
- README: install, examples, GPU limitations, **subjective scores**, Ollama prerequisite, **security model** (exec, permissions, remote TLS, user catalog trust).

## Mermaid — high-level flow

```mermaid
flowchart LR
  subgraph inputs [Inputs]
    HW[HardwareScan]
    Cache[CachedHW]
    Models[models.json]
    Quants[quants.json]
    CFG[Config Viper]
    Flags[CLI flags]
  end
  subgraph core [Core]
    Compat[CompatEngine]
    Rank[Ranker]
    Quant[QuantHeuristics]
  end
  subgraph ollama [Ollama]
    Tags[GET api/tags]
    Pull[ollama pull]
  end
  subgraph out [Output]
    Table[Tablewriter plus color]
    JSON[Global json out]
  end
  HW --> Cache
  Cache --> Compat
  Models --> Compat
  Quants --> Quant
  CFG --> Tags
  Compat --> Rank
  Quant --> Rank
  Flags --> Rank
  Tags --> Rank
  Rank --> Table
  Rank --> JSON
  Install[install cmd] --> Pull
```


