# Design

## Context

See `proposal.md` for the motivation. The three leak sites sit in separate
ownership layers:

- `StringName.AsString` (`pkg/builtin/char_string.go`) creates an owned
  `PackedByteArray` through `ToUtf8Buffer()` and returns a new `String`. The
  buffer's `Destroy()` is commented out. `ToUtf8` calls `AsString` and already
  destroys the returned `String`.
- Reflective ptrcall decoding (`pkg/core/method_bind_reflect.go`) treats every
  `Packed*Array` except `PackedVector4Array` as a raw byte-copy borrow;
  `PackedVector4Array` alone calls a copy constructor. The ptrcall call path
  (`GoMethodMetadata.Ptrcall`) releases decoded `Ref` arguments but never
  destroys container arguments, so the copy's `+1` leaks.
- Return encoding has two implementations that must stay in parity:
  - reflective: `GDExtensionVariantPtrFromReflectValue` in
    `pkg/core/variant_refect_value.go` only checks `destroySource` for
    `StringName` and `NodePath`;
  - typed dispatch: `newVarcallRetDestroyer` in
    `cmd/generate/typedwrapper/ret_release.go.tmpl` returns a destroy closure
    only for `StringName`/`NodePath`; the generated wrappers and the variadic
    wrappers already call the closure in the order encode → source release →
    owned-argument release.

The copy-return family is the 16 types implementing `RetCopyEncodable`:
`StringName`, `NodePath`, `Callable`, `Signal`, `Array`, `Dictionary`, and the
nine `Packed*Array` types. `builtin.String` is outside this family by existing
design.

## Goals / Non-Goals

**Goals:**

- Release every Go-side source reference the copy-return family creates on a
  non-echo return, on both ptrcall and varcall, through reflective and typed
  dispatch.
- Keep the two dispatch implementations in exact parity and update the
  generator template rather than hand-editing generated output.
- Add regression coverage that fails on each of the three leaks without
  depending on engine-side `ObjectDB`/`StringName` warnings.

**Non-Goals:**

- Replacing content-based borrow-echo classification with ownership tracking;
  the accepted same-content clone leak stays.
- Changing `builtin.String` return ownership.
- Adding a general heap-leak gate (valgrind/ASan/LSan).
- Fixing the unrelated minor allocations listed in the proposal's Non-goals.

## Decisions

### Decision 1: Fix `StringName.AsString` at the conversion site

Restore `defer buf.Destroy()` in `AsString` right after `ToUtf8Buffer()`, before
returning `buf.GetStringFromUtf8()`. `GetStringFromUtf8()` constructs a new
`String` from the bytes; it does not consume the packed array, so the buffer
is dead after that call and the returned `String` stays caller-owned.
`ToUtf8` continues to destroy the `String` it creates.

- **Why at `AsString`:** `AsString` is a public conversion and the direct
  caller in `classdb_callback.go`, `object_binding.go`, and other `ToUtf8`
  paths. Fixing only `ToUtf8` would leave direct `AsString` callers leaking.
- **Alternative:** build the `String` with a direct GDExtension interface
  helper instead of through `PackedByteArray`. Rejected: larger change, and
  the buffer conversion is already the established path.

### Decision 2: `PackedVector4Array` ptrcall decode is a raw borrow

Change the reflective ptrcall decode case to `v := *(*PackedVector4Array)(arg)`,
matching `PackedByteArray`, `PackedVector3Array`, and the rest. This satisfies
the existing general container requirement and avoids both the copy
constructor call and any need for a ptrcall post-call container releaser.

- **Why not destroy the copy after the call:** the ptrcall contract is that
  container arguments are borrows with no Go-side refcount; a copy-and-destroy
  scheme would still add an engine constructor per call and diverge from the
  typed wrapper family, which raw-loads slots.
- **Existing test gap:** the consume-method registration list includes
  `PackedVector2Array` and `PackedVector3Array` but no
  `PackedVector4Array`; add the missing fixture and bind it reflectively
  (`ClassDBBindMethod`) so ptrcall decodes through the reflective path.

### Decision 3: One varcall return-release matrix for all copy-return types

Make both implementations agree that every type in the copy-return family
honors `destroySource`:

- Reflective: in `GDExtensionVariantPtrFromReflectValue`, after encoding, call
  `inst.Destroy()` when `destroySource` is true for `Callable`, `Signal`,
  `Dictionary`, `Array`, and each `Packed*Array`, exactly as already done for
  `StringName`/`NodePath`. Leave `String` alone (not in the family).
- Typed/generated: change `newVarcallRetDestroyer` in the template to return
  `func(r R) { r.RetDestroy() }` for every emitted `RetCopyEncodable` type
  (remove the type-specific switch). Then regenerate with `make generate`.
  Existing template logic already computes the echo gate from compared argument
  locals and calls `destroy` before releasing owned decoded arguments, so
  wrappers, static wrappers, and variadic wrappers all inherit the corrected
  release without further changes.

Ownership/order reasoning:

- Fresh return (non-echo): encoder copies into output Variant → source
  destroyed after encoding → any owned decoded arguments released.
- Echo of a varcall container argument: decoded argument is an owned copy;
  the return value is byte-identical, so echo classification suppresses
  encoder source release; the post-call owned-argument cleanup destroys the
  decoded copy exactly once. Output Variant holds its own reference.
- Echo of a ptrcall borrow: unchanged semantics; source is a borrow and is not
  destroyed.
- Variadic returns have no borrows; existing variadic wrappers call the
  destroyer unconditionally, so fixing the factory fixes them too.
- Same-content clone: still classified as echo, still retains one reference
  per call (accepted, documented in `borrow-echo-detection`).

- **Alternatives considered:** release owned container arguments before
  encoding (unsafe: returned value may alias the argument), or let the
  argument cleanup destroy returned containers (cannot tell fresh source from
  argument; double-free on echo). Encoding first, echo-gated source release,
  then argument cleanup is the only order consistent with both echo and
  fresh-return ownership.

### Decision 4: Regression strategy without engine ObjectDB warnings

Add tests in two layers:

1. **Engine-free unit tests**
   - Extend `pkg/core/method_bind_borrow_echo_typed_test.go`: the varcall
     destroyer is non-nil for every `RetCopyEncodable` type, including
     `PackedVector4Array`, `Array`, `Dictionary`, `Callable`, `Signal`, and
     all packed arrays, and still honors echo gating in the generated wrapper
     (existing stub coverage).
   - Add an engine-free test for the reflective ptrcall `PackedVector4Array`
     decode path: invoking the decoder against a byte-filled cell returns the
     same bytes without touching the (unloaded) engine copy constructor, which
     would panic/fail in an engine-free test if the old constructor call
     remained.
2. **In-engine probes** (new `test/pkg` fixture methods registered on `Example`
   and asserted from `test/demo/main.gd`):
   - `StringName` conversion loop: create one long `StringName`, repeatedly call
     `ToUtf8`/`AsString`, measure `OS.GetStaticMemoryUsage()` before/after;
     leak amplification (a few MB) with a generous tolerance. Before the fix
     the delta is on the order of the buffer size times iterations; after the
     fix it is near zero.
   - Reflective ptrcall `PackedVector4Array` consume: GDScript loops creating
     a large `PackedVector4Array`, calls the reflectively bound consume method,
     drops the local, and measures static memory before/after; leaked refcounts
     keep the buffers alive before the fix.
   - Varcall fresh container return: Go method builds an `Array` containing a
     `RefCounted` argument and returns it; called through `.call()`. After the
     GDScript local is dropped, a Go helper reports the contained object's
     reference count and the test asserts it returned to the pre-call baseline.
     A leaked source `Array` keeps the contained refcount elevated by one;
     this is deterministic and avoids memory heuristics. Add the corresponding
     varcall echo case (return the argument unchanged) to prove no double
     release and baseline refcount.
   - Matrix parity remains covered by the engine-free factory test for all
     types; the in-engine probe covers the representative container path.

### Decision 5: README wording

Replace the blanket "more than likely leaking memory" bullet with an accurate
statement: leaks are gated and fixed for object/stringname/builtin refcount
paths, with the documented bounded same-content clone leak noted by reference
to the borrow-echo behavior. No code behavior depends on this text.

## Risks / Trade-offs

- [Static-memory probes can be noisy across platforms/allocators] → amplify
  the leak (megabyte-scale delta before the fix) and use a tolerance well
  below the leaked amount; keep probes synchronous with no unrelated engine
  work between measurements. If a platform proves noisy, the deterministic
  refcount probe still gates the varcall fix and engine-free tests gate the
  decode/release matrices.
- [Double-release on varcall echoes] → echo compare runs before source
  destroy, and source destroy runs before `destroyOwnedContainerArgs`; add the
  echo probe asserting baseline refcount and no crash, and rely on the
  existing `call("test_echo_array", ...)` round-trip tests.
- [Reflective and typed matrices drift again] → update both in this change and
  keep the template as the source of truth for typed dispatch; engine-free
  matrix tests name every member.
- [Memory probe strings/arrays themselves allocate] → create measurement
  objects before baseline and only leak the code under test inside the
  measured window.

## Migration Plan

No runtime state or API migration. Apply code changes, run `make generate` to
regenerate `pkg/core/ret_release.gen.go` (and any affected generated files),
then run `make test_gate`, `make test_dispatch_budget`, and with a Godot binary
`make test`. Rollback is a straight revert of the change; no persisted data.
