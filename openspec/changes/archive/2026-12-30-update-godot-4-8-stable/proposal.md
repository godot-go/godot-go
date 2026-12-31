# Proposal

## Why

The repository's bundled headers, generated bindings, documentation, and CI still
target Godot 4.7 while the local Godot 4.8-stable rebuild
(`4.8.stable.custom_build.6b1d9928d`) is available. Bindings must be refreshed
from the matching release so they expose Godot 4.8's API additions and pick up
its GDExtension interface changes.

## What Changes

- Replace `godot_headers/extension_api.json` and
  `godot_headers/godot/gdextension_interface.h` with headers dumped from the
  Godot 4.8-stable binary.
- Regenerate all `*.gen.*` bindings with `make generate`, bringing in Godot
  4.8's 33 new classes, new methods, enums, singleton, native-structure fields,
  and the `object_set_script_instance` signature change.
- Update version references from 4.7 to 4.8-stable in `README.md`, the demo's
  `compatibility_minimum`/project features, and all GitHub Actions workflow
  Godot downloads. The legacy `ci_build_godot_{linux,windows}.yaml` build
  workflows download official Godot 4.8-stable binaries instead of compiling a
  2023 Godot checkout.
- Keep codegen census fixtures and any version-pinned documentation consistent
  with the regenerated API.
- **Non-goals**: no new hand-written binding features, no fixes for unrelated
  4.8 engine changes, no upgrade of vendored libbacktrace (unchanged in 4.8), and
  no push or pull request.

## Capabilities

### New Capabilities

- `godot-release-alignment`: the bundled GDExtension headers, regenerated
  bindings, documentation, demo compatibility declaration, and CI toolchain stay
  pinned to the same declared Godot stable release.

### Modified Capabilities

None.

## Impact

- `godot_headers/**` and all generated `pkg/**/*.gen.*` files.
- `README.md`, `test/demo/example.gdextension`, `test/demo/project.godot`,
  `.github/workflows/ci_{linux,macos,windows}.yaml`, and
  `.github/workflows/ci_build_godot_{linux,windows}.yaml`.
- Generated FFI wrapper signature for `object_set_script_instance` and the
  generated class/interface surface (additions plus removed
  `GDScriptTextDocument` LSP methods).
