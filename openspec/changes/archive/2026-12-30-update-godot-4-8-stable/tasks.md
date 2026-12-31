# Tasks

## 1. Refresh Godot 4.8 headers and generated bindings

- [x] 1.1 Dump the GDExtension API and interface header from the 4.8-stable binary with `GODOT=/home/pcting/bin/godot make update_godot_headers_from_binary`; verify `godot_headers/extension_api.json` reports version 4.8.0 stable and `godot_headers/godot/gdextension_interface.h` changes `object_set_script_instance` to take `GDExtensionScriptInstancePtr`.
- [x] 1.2 Regenerate all bindings with `make generate`; verify the command completes without template/parser fixes and the generated diff includes the new 4.8 classes/methods/enums and `TextureStreaming`, the `Glyph.Span_index` field, removed `GDScriptTextDocument` LSP methods, and the updated FFI wrapper signature.
- [x] 1.3 Verify codegen fixtures still match the 4.8 API by running `go test ./cmd/...`; confirm `virtual_census.json` (1437 virtuals) and `vararg_census.json` remain unchanged or update them if the test reports drift.

## 2. Align documentation, demo, and CI with Godot 4.8-stable

- [x] 2.1 Update `README.md` (title, minimum version, tested release link, `compatibility_minimum` example) and `test/demo/example.gdextension` / `test/demo/project.godot` (`compatibility_minimum`, `config/features`) from 4.7 to 4.8-stable / 4.8; verify no stale 4.7 references remain in those files.
- [x] 2.2 Update `.github/workflows/ci_linux.yaml`, `ci_macos.yaml`, and `ci_windows.yaml` Godot install names, download URLs, and the Windows `GODOT` path from 4.7-stable to 4.8-stable; verify every download URL names `4.8-stable` archives. macOS uses its per-architecture `macos.arm64.zip`/`macos.x86_64.zip` assets.
- [x] 2.3 Replace the stale source-build checkout in `.github/workflows/ci_build_godot_linux.yaml` and `ci_build_godot_windows.yaml` with official Godot 4.8-stable release downloads; verify both workflows fetch `4.8-stable` archives and upload the existing artifact names and paths.

## 3. Integration verification and commit

- [x] 3.1 Build the extension with `make build`; verify the shared library compiles with the regenerated 4.8 bindings.
- [x] 3.2 Ensure the fresh worktree test project metadata exists (`GODOT=/home/pcting/bin/godot make ci_gen_test_project_files`), then run `GODOT=/home/pcting/bin/godot make test`; verify the runtime output gate and editor plugin gate both pass.
- [x] 3.3 Run the affected Go unit suites with `go test ./cmd/... ./pkg/core ./pkg/gdclassimpl ./pkg/log` and the fixture self-tests with `make test_gate`; verify all pass. (Repo-wide `go test ./...` has pre-existing failures in `pkg/builtin` and `test/concepts`, confirmed against the base commit.)
- [x] 3.4 Review the final diff and commit with a Conventional Commit such as `feat: update to godot 4.8-stable`; verify `git status` is clean and report the commit hash.

## Workflow follow-up

- Archive the change after review and verification are complete.
