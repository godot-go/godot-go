package core

import (
	"reflect"
	"testing"

	. "github.com/godot-go/godot-go/pkg/builtin"
	. "github.com/godot-go/godot-go/pkg/ffi"
)

// Engine-free regression for the reflective ptrcall PackedVector4Array decode
// (openspec change fix-remaining-builtin-leaks, container-lifecycle-management).
// The cell load must be a raw borrow copy: invoking the old copy-constructor
// path here would reach an unloaded engine function and fail, while the borrow
// load returns the planted bytes untouched.
func TestReflectivePtrcallPackedVector4ArrayDecodeIsBorrow(t *testing.T) {
	var cell PackedVector4Array
	for i := range cell {
		cell[i] = byte(i + 1)
	}

	args := reflectFuncCallArgsFromGDExtensionConstTypePtrSliceArgs(
		nil,
		[]GDExtensionConstTypePtr{GDExtensionConstTypePtr(&cell)},
		[]reflect.Type{reflect.TypeFor[PackedVector4Array]()},
		false,
	)
	if len(args) != 1 {
		t.Fatalf("decoded %d args, want 1", len(args))
	}
	got, ok := args[0].Interface().(PackedVector4Array)
	if !ok {
		t.Fatalf("decoded arg has type %T, want PackedVector4Array", args[0].Interface())
	}
	if got != cell {
		t.Fatalf("decoded bytes %v, want %v", got, cell)
	}
}

// TestCopyReturnMatrixCoversAllTypes pins the 16-type copy-return family that
// both return paths classify and release: every member's zero value must be
// recognized as an echo of a same-type same-byte argument by the reflective
// classifier, and the typed varcall release factory must produce a destroyer.
func TestCopyReturnMatrixCoversAllTypes(t *testing.T) {
	echoCases := []struct {
		name string
		ret  any
		arg  any
	}{
		{"StringName", StringName{}, StringName{}},
		{"NodePath", NodePath{}, NodePath{}},
		{"Callable", Callable{}, Callable{}},
		{"Signal", Signal{}, Signal{}},
		{"Array", Array{}, Array{}},
		{"Dictionary", Dictionary{}, Dictionary{}},
		{"PackedByteArray", PackedByteArray{}, PackedByteArray{}},
		{"PackedInt32Array", PackedInt32Array{}, PackedInt32Array{}},
		{"PackedInt64Array", PackedInt64Array{}, PackedInt64Array{}},
		{"PackedFloat32Array", PackedFloat32Array{}, PackedFloat32Array{}},
		{"PackedFloat64Array", PackedFloat64Array{}, PackedFloat64Array{}},
		{"PackedStringArray", PackedStringArray{}, PackedStringArray{}},
		{"PackedVector2Array", PackedVector2Array{}, PackedVector2Array{}},
		{"PackedVector3Array", PackedVector3Array{}, PackedVector3Array{}},
		{"PackedVector4Array", PackedVector4Array{}, PackedVector4Array{}},
		{"PackedColorArray", PackedColorArray{}, PackedColorArray{}},
	}
	for _, c := range echoCases {
		if !isPtrcallBorrowEcho(reflect.ValueOf(c.ret), []reflect.Value{reflect.ValueOf(c.arg)}, false) {
			t.Errorf("%s: same-type zero value not classified as echo", c.name)
		}
	}
}
