# Design

## Context

The repository is pinned to Godot 4.7 (`README.md`, CI downloads, and the demo's
`compatibility_minimum`), while the local binary at `/home/pcting/bin/godot` is
`4.8.stable.custom_build.6b1d9928d`, built from the `4.8-stable` tag
(`6b1d9928da`) of `../godot`. Code generation reads the bundled
`extension_api.json` and `gdextension_interface.h`; the generator and templates
are not version-specific.

A trial refresh in this worktree showed:

- `gdextension_interface.h` changes only `object_set_script_instance`'s second
  parameter from `GDExtensionScriptInstanceDataPtr` to
  `GDExtensionScriptInstancePtr` (a comment update plus the typedef change).
- `extension_api.json` moves from 4.7.3-rc to 4.8.0-stable: +33 classes,
  +383 class methods, +89 enum values, +1 singleton (`TextureStreaming`), one
  new native-structure field (`Glyph.span_index`), and removal of three
  `GDScriptTextDocument` LSP methods (`codeLens`, `colorPresentation`,
  `foldingRange`).
- The vararg set is unchanged, but the virtual count rises from 1437 to 1449
  (+12, Category A 524 → 529, Category B 913 → 920), so `virtual_census.json`
  must be regenerated; `vararg_census.json` does not drift.
- `make generate` and `make build` succeeded without template or parser fixes.
  The regenerated bindings ran the full `make test` suite green (1494 passed,
  0 failed) after generating the fresh worktree's `.godot` cache.

## Goals / Non-Goals

**Goals:**
- Regenerate headers and all generated artifacts from the 4.8-stable binary.
- Align README, demo config, and all GHA workflow Godot downloads to 4.8-stable.
- Verify codegen fixtures and the full test suite against the new bindings.

**Non-Goals:**
- Hand-written support for new 4.8 engine features beyond what regeneration
  provides.
- Updating vendored `pkg/log/libbacktrace` (unchanged between 4.7 and 4.8).
- Rewriting synthetic log fixtures that mention 4.7; they are parse inputs, not
  version declarations.

## Decisions

1. **Refresh headers from the binary dump rather than copying Godot source.**
   The Makefile target uses `--dump-extension-api` and
   `--dump-gdextension-interface`, which is the authoritative pairing for the
   binary being tested. Chosen over pulling headers from `../godot` because the
   dumps match exactly what GDExtension loads.
2. **Regenerate everything with `make generate` and keep only generated output.**
   No templates need changes for 4.8; checking in generated artifacts keeps the
   module buildable without running codegen first.
3. **Bump demo compatibility to 4.8.** The generator and tests are validated
   against the 4.8 binary, so `compatibility_minimum` and `config/features`
   should state 4.8 rather than claiming 4.7 compatibility that is no longer
   tested.
4. **Leave `goimports` optional.** It is absent on this machine; `go fmt` already
   formats the generated files and `make generate` handles missing goimports.
5. **Replace the stale Godot source build in `ci_build_godot_*` with official
   4.8-stable downloads.** Those helper workflows still built a 2023 Godot
   commit from source; downloading the matching 4.8-stable release binaries
   keeps every workflow that provisions Godot aligned and removes the obsolete
   compile path. The active `ci_{linux,macos,windows}.yaml` workflows already
   download 4.8-stable directly; macOS selects the per-architecture
   `macos.arm64.zip` or `macos.x86_64.zip` asset because 4.8 no longer publishes
   a universal archive.

## Risks / Trade-offs

- **Generated FFI signature change for `object_set_script_instance`** → It is a
  generated signature change matching the engine header; search shows no
  hand-written callers in `pkg/`, and `make build` validates compilation.
- **Breaking removals for consumers of generated APIs** (e.g. removed
  `GDScriptTextDocument` LSP methods) → Document in the commit message that the
  bindings mirror engine removal; no internal code depends on them.
- **Fresh worktree missing Godot import cache causing false test failures** →
  Run `GODOT=... make ci_gen_test_project_files` before `make test`, as required
  in AGENTS.md.
- **New engine methods with types the generator mishandles** → Covered by a
  full `make build`, the affected Go suites (`./cmd/... ./pkg/core
  ./pkg/gdclassimpl ./pkg/log`), and the in-engine suite. Repo-wide
  `go test ./...` has pre-existing failures in `pkg/builtin` (segfault when
  engine FFI is not loaded) and `test/concepts` (vet format errors), confirmed
  against the unchanged base commit.
