**GoRe** - **Go** projects **Re**construction into [C4-model](https://c4model.com)
---

GoRe is a CLI tool that inspects a Go codebase and reconstructs its software
architecture as a [C4 model](https://c4model.com), emitting ready-to-use
[Structurizr DSL](https://docs.structurizr.com/dsl).

## Pipeline

The tool runs a linear pipeline, wired together in `internal/cli`:

1. **Discovery** (`internal/parser`) — recursively loads the target Go module
   with `go/packages`, filtering out packages/files by configurable name and
   path patterns (e.g. tests, mocks, logging helpers).
2. **Analysis** — walks each package's AST to record its imports and how they
   are used (plain import, function call, type reference, composite literal),
   plus doc comments used later as descriptions.
3. **Resolution** — maps discovered packages and known third-party
   dependencies (looked up from a YAML **registry** of well-known
   libraries/services, e.g. databases, message brokers, cloud SDKs) onto C4
   levels (Software System / Container / Component), aggregating packages by
   configurable depth so the resulting diagram doesn't explode into hundreds
   of nodes.
4. **Model building** (`internal/model`) — assembles the resolved elements and
   their relations into a generic in-memory C4 model (systems, containers,
   components, typed relations with evidence).
5. **View building** (`internal/viewbuilder`) — derives System Context,
   Container, and Component views from the model, applying limits on the
   number of elements/relations per view and hiding low-value relation kinds.
6. **DSL generation** (`internal/generator`) — prints the model and views out
   as Structurizr DSL text.
7. **Writing** (`internal/writer`) — writes the generated DSL to disk.

## Configuration

Behavior is driven by a YAML config (`configs/gore.yaml` by default, loaded
via Viper) covering:
- paths (project to analyze, dependency registry, DSL output path),
- discovery filters (ignored package/file regex patterns),
- resolver settings (aggregation depth, name depth),
- view limits (max elements/relations per view, relation-weight cutoff,
  hidden relation kinds, focus-view count).

Most of these are also exposed as CLI flags (`--project-dir`, `--dsl-path`,
`--aggregation-depth`, `--ignore-pkgs`, `--ignore-files`, etc.) via Cobra.

A separate registry file (`configs/registry.yaml`) maps well-known import
paths to C4 metadata (name, technology, level, category) so common
infrastructure dependencies are rendered as recognizable external
systems/containers rather than opaque packages.

## Project layout

- `cmd/app` — CLI entrypoint.
- `internal/cli` — flag/config wiring and top-level pipeline orchestration.
- `internal/config` — config structs and loading (Viper-based).
- `internal/parser` — discovery, AST analysis, dependency registry, and
  resolution of packages into C4 elements.
- `internal/model` — the architecture-agnostic C4 model types.
- `internal/viewbuilder` — turns a model into a set of C4 views.
- `internal/generator` — renders the model/views as Structurizr DSL.
- `internal/writer` — writes generated DSL to disk.
- `internal/logger` — shared structured logger.
- `configs/` — example/default configuration and dependency registry.
- `examples/go-rest-api` — sample Go project used to try GoRe against.

## Status

This is a work in progress; DSL styling/theming (`generator`'s `printStyles`)
and the `generator` config section are still minimal/reserved for future use.
