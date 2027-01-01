package pkg

import (
	"fmt"
	"strings"

	. "github.com/godot-go/godot-go/pkg/builtin"
	. "github.com/godot-go/godot-go/pkg/gdclassimpl"
)

// In-engine regression probes for the remaining builtin refcount leaks
// (openspec change fix-remaining-builtin-leaks).
//
// The engine leak gates only see ObjectDB leaks and orphan StringNames; a
// leaked PackedByteArray/Array cow buffer is invisible to them. These probes
// therefore amplify each leak and observe either Godot's static memory counter
// or the reference count of a RefCounted held inside a leaked container.
// Return codes follow the existing convention: 1 on success, negative per
// failed assertion.

func (e *Example) TestStringNameConversionLeakProbe() int32 {
	const nameLen = 4096
	const iterations = 2048
	// A leak of the intermediate PackedByteArray in StringName.AsString (and
	// therefore ToUtf8) retains ~4 KiB per call; the two loops below leak on
	// the order of 16 MiB before the fix, while the fixed code stays near zero.
	const deltaLimit = 2 << 20

	sn := NewStringNameWithUtf8Chars(strings.Repeat("x", nameLen))
	defer sn.Destroy()

	if got := len(sn.ToUtf8()); got != nameLen {
		fmt.Printf("  stringname_conversion_leak: warm-up length %d, want %d\n", got, nameLen)
		return -1
	}

	os := GetOSSingleton()
	before := os.GetStaticMemoryUsage()
	for range iterations {
		s := sn.AsString()
		s.Destroy()
	}
	for range iterations {
		if got := len(sn.ToUtf8()); got != nameLen {
			fmt.Printf("  stringname_conversion_leak: length %d, want %d\n", got, nameLen)
			return -2
		}
	}
	after := os.GetStaticMemoryUsage()
	delta := uint64(0)
	if after > before {
		delta = after - before
	}
	if delta > deltaLimit {
		fmt.Printf("  stringname_conversion_leak: FAIL: static memory grew %d bytes (limit %d)\n", delta, deltaLimit)
		return -3
	}
	return 1
}

// leakProbeRef is a long-lived reference the varcall return probes place inside
// a freshly built Array. If the return path leaks the Go-side Array source,
// the leaked container keeps the RefCounted alive and its reference count stays
// one above the baseline instead of returning once the GDScript result drops.
var leakProbeRef RefImage

func (e *Example) TestBuiltinLeakProbePrepare(ref RefImage) int32 {
	if ref == nil || !ref.IsValid() {
		return -1
	}
	acquired, ok := NewRefImageAsRefAcquired(ref.ToObject()).(RefImage)
	if !ok || acquired == nil || !acquired.IsValid() {
		return -2
	}
	if leakProbeRef != nil {
		leakProbeRef.Unref()
	}
	leakProbeRef = acquired
	return 1
}

func (e *Example) TestBuiltinLeakProbeRefCount() int32 {
	if leakProbeRef == nil || !leakProbeRef.IsValid() {
		return -1
	}
	obj := leakProbeRef.ToObject()
	if obj == nil {
		return -2
	}
	return obj.GetReferenceCount()
}

func (e *Example) TestBuiltinLeakProbeCleanup() int32 {
	if leakProbeRef != nil {
		leakProbeRef.Unref()
		leakProbeRef = nil
	}
	return 1
}

func leakProbeArray() Array {
	out := NewArray()
	if leakProbeRef != nil && leakProbeRef.IsValid() {
		v := NewVariantGodotObject((*GodotObject)(leakProbeRef.ToObject().AsGDExtensionObjectPtr()))
		out.Append(v)
		v.Destroy()
	}
	return out
}

func (e *Example) TestVarcallReturnArrayWithRefTyped() Array {
	return leakProbeArray()
}

func (e *Example) TestVarcallReturnArrayWithRefReflective() Array {
	return leakProbeArray()
}

func (e *Example) TestReflectiveEchoArray(arr Array) Array {
	return arr
}
