# Proposal

## Why

The README warns that the bindings are likely leaking memory, and an audit of
the current tree found three remaining unbounded per-call leaks despite the
existing engine leak gates:

1. `StringName.AsString()` (and therefore `StringName.ToUtf8()`, used in
   virtual and property callbacks) never destroys the temporary
   `PackedByteArray` it creates, leaking one engine buffer per conversion.
2. Reflective ptrcall decoding of a `PackedVector4Array` argument copy-
   constructs an owned value and never destroys it, leaking one refcount per
   call and contradicting the container borrow contract.
3. Varcall returns of Go-created `Array`, `Dictionary`, `Callable`, `Signal`,
   and `Packed*Array` values never release their Go-side source value, leaking
   one reference per return. The existing spec records this as deferred
   behavior.

The engine leak gates only observe `ObjectDB` leaks and (in the editor run)
orphan `StringName`s, so they cannot detect these built-in refcount leaks.

## What Changes

- Release the temporary `PackedByteArray` in `StringName.AsString()` after
  extracting the `String`, preserving `String` caller-ownership.
- Decode reflective ptrcall `PackedVector4Array` arguments as a raw borrow
  byte-copy, matching every other packed-array type.
- Release the Go-side source reference after varcall encoding for every
  non-echo refcounted copy-return built-in (`StringName`, `NodePath`,
  `Callable`, `Signal`, `Array`, `Dictionary`, and all nine `Packed*Array`
  types) through both reflective and generated typed dispatch, including
  variadic returns. Echo suppression and post-call owned-argument release keep
  their current ordering.
- Add engine-free matrix/decoder tests plus in-engine leak probes: repeated
  `StringName` conversions must not grow static memory, ptrcall
  `PackedVector4Array` consumption must not retain buffer references, and a
  varcall fresh container return must release its source (verified by a
  contained `RefCounted` reference count), with an echo case proving no
  double-release.
- Update the README's memory-leak note to state the remaining known bounded
  echo-clone leak accurately.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stringname-lifecycle-management`: add the temporary-buffer release contract
  for `StringName` conversions.
- `container-lifecycle-management`: make explicit that `PackedVector4Array`
  ptrcall decoding is a borrow and that varcall container returns release
  non-echo sources.
- `borrow-echo-detection`: extend non-echo source release to varcall for all
  covered refcounted built-ins and list the full copy-return set
  (`Callable`, `Signal`, `Dictionary` included); retain the accepted
  same-content clone leak in both call styles.

## Non-goals

- Changing content-based echo classification; an unmutated defensive clone
  returned through a releasing path remains the documented one-reference-per-
  call bounded leak.
- Adding a valgrind/ASan/LSan or general engine-heap leak gate.
- Fixing unrelated minor allocations found during the audit (the per-class
  `C.CString(class_userdata)` lifetime and commented-out debug-helper
  `Destroy()` calls).

## Impact

Affected code: `pkg/builtin/char_string.go`,
`pkg/core/method_bind_reflect.go`, `pkg/core/variant_refect_value.go`,
`cmd/generate/typedwrapper/ret_release.go.tmpl` (and regenerated
`pkg/core/ret_release.gen.go`), `pkg/core/method_bind_borrow_echo_typed_test.go`,
new regression fixtures under `test/pkg`, `test/demo/main.gd`, and `README.md`.
No public API shapes change; behavior changes only in reference release.
