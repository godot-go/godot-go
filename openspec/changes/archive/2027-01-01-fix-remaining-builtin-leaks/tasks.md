# Tasks

## 1. StringName conversion buffer release

- [x] 1.1 In `pkg/builtin/char_string.go`, restore `defer buf.Destroy()` in `StringName.AsString` before returning `buf.GetStringFromUtf8()`, keeping the returned `String` caller-owned; verify `go test ./pkg/builtin ./pkg/core` passes and inspect the function to confirm the intermediate buffer is released before return.
- [x] 1.2 Add an in-engine `StringName` conversion probe (large name, repeated `AsString`/`ToUtf8`, static-memory delta below a generous threshold) as a `test/pkg` fixture registered on `Example`, and assert it from `test/demo/main.gd`; verify it fails against the old commented `Destroy()` and passes with 1.1 under `GODOT=... make test`.

## 2. PackedVector4Array ptrcall decode borrow

- [x] 2.1 Change the reflective ptrcall `PackedVector4Array` decode case in `pkg/core/method_bind_reflect.go` to a raw borrow load `v := *(*PackedVector4Array)(arg)`, matching the other packed arrays; add an engine-free `pkg/core` test that decodes a byte-filled cell through the reflective decoder and asserts the bytes round-trip without an engine constructor call; verify with `go test ./pkg/core -run <new test>`.
- [x] 2.2 Add `TestConsumePackedVector4Array` to `test/pkg/example.go`, bind it through reflective `ClassDBBindMethod`, and add a GDScript regression loop that creates/drops large `PackedVector4Array` values around calls and checks static-memory growth stays below the leaked-buffer threshold; verify `go test ./...` compiles and `GODOT=... make test` passes the probe.

## 3. Varcall return source release for copy-return types

- [x] 3.1 Update `cmd/generate/typedwrapper/ret_release.go.tmpl` so `newVarcallRetDestroyer` returns the `RetDestroy` closure for every `RetCopyEncodable` member instead of only `StringName`/`NodePath`; run `make generate` and update `pkg/core/method_bind_borrow_echo_typed_test.go` matrix assertions so every member, including `PackedVector4Array` and containers, is non-nil and echo-gated; verify `go test ./pkg/core -run 'BorrowEcho|Varcall'` passes and `pkg/core/ret_release.gen.go` is regenerated.
- [x] 3.2 Update `GDExtensionVariantPtrFromReflectValue` in `pkg/core/variant_refect_value.go` to destroy the source when `destroySource` is true for `Callable`, `Signal`, `Dictionary`, `Array`, and every `Packed*Array`, preserving the encode-then-destroy ordering and leaving `String` untouched; verify `go test ./pkg/core` passes and reflective/generated return-release sets match the 16-type copy-return matrix.
- [x] 3.3 Add in-engine varcall probes (Go fixture returning a fresh `Array` holding a `RefCounted`, called via `.call()` for both reflective and typed dispatch, plus an echo-return case) with a Go helper reading the contained object's reference count; assert the count returns to baseline after dropping the result and echo releases exactly once; verify under `GODOT=... make test`.

## 4. Documentation and integration verification

- [x] 4.1 Update the README memory-leak bullet to state the gated/fixed lifetimes and the remaining documented bounded same-content clone leak; verify the text matches `openspec/specs/borrow-echo-detection/spec.md` and contains no blanket leak claim.
- [x] 4.2 Run `openspec validate --strict fix-remaining-builtin-leaks`, `make test_gate`, `make test_dispatch_budget`, `go test ./pkg/...`, and (with a Godot binary) `GODOT=... make test`; verify all pass, the new probes pass, and the engine leak/orphan gates stay clean.

## Workflow follow-up

- Archive the change after review and a green full test run with a Godot binary.
