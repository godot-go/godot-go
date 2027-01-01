package core

import (
	"reflect"

	. "github.com/godot-go/godot-go/pkg/builtin"
	. "github.com/godot-go/godot-go/pkg/ffi"
	. "github.com/godot-go/godot-go/pkg/gdclassinit"
	"github.com/godot-go/godot-go/pkg/log"
	"go.uber.org/zap"
)

// GDExtensionTypePtrFromReflectValue writes value into the caller-provided
// output buffer rOut. For refcounted built-ins the output receives an owned
// copy-constructor result. When destroySource is true the Go-side source value
// owns a refcount that is transferred to the caller and released here; when it
// is false the source is a borrowed value (e.g. an echoed call argument) that
// holds no refcount of its own, so it must not be destroyed.
func GDExtensionTypePtrFromReflectValue(value reflect.Value, rOut GDExtensionUninitializedTypePtr, destroySource bool) {
	k := value.Kind()
	switch k {
	case reflect.Bool:
		BoolEncoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Int:
		IntEncoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Int8:
		Int8Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Int16:
		Int16Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Int32:
		Int32Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Int64:
		Int64Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Uint:
		UintEncoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Uint8:
		Uint8Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Uint16:
		Uint16Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Uint32:
		Uint32Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Uint64:
		Uint64Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Float32:
		Float32Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Float64:
		Float64Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.String:
		GoStringUtf8Encoder.EncodeReflectTypePtrArg(value, rOut)
	case reflect.Slice:
		// support-native-slice-marshalling: build an owned Packed*K from
		// the Go slice and install it into rOut; the temporary is released
		// (or moved) inside sliceEncodeReturn per the ratified idioms.
		sliceEncodeReturn(rOut, value)
	case reflect.Interface:
		log.Debug("returing interface",
			zap.String("name", value.Type().Name()),
		)
		if value.IsNil() {
			*(**GodotObject)(rOut) = nil
			return
		}
		switch inst := value.Interface().(type) {
		case Object:
			// The engine's OBJECT return-Variant destructor unreferences the
			// stored pointer, but validated_call only initializes an empty
			// OBJECT slot and never references it, so the callee owns the +1.
			// RefCounted pointees are referenced here; a plain Object (Node)
			// is not refcounted and reference() is a safe no-op for it.
			if rc, ok := inst.(RefCounted); ok {
				rc.Reference()
			}
			ObjectEncoder.EncodeTypePtrArg(inst, rOut)
		case Ref:
			obj := inst.ToObject()
			if obj == nil {
				*(**GodotObject)(rOut) = nil
				return
			}
			obj.Reference()
			ObjectEncoder.EncodeTypePtrArg(obj, rOut)
		default:
			log.Panic("unhandled go interface to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k))
		}
	case reflect.Struct:
		// Every variant type has a case here, pinned by the synchronous
		// matrix audit (test/pkg/variant_matrix_audit_tests.go driven by
		// test/demo/main.gd: test_variant_matrix_audit) across both dispatch
		// paths. A new variant type must extend the audit row as well.
		switch inst := value.Interface().(type) {
		case Variant:
			VariantEncoder.EncodeTypePtrArg(inst, rOut)
		case String:
			StringEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector2:
			Vector2Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector2i:
			Vector2iEncoder.EncodeTypePtrArg(inst, rOut)
		case Rect2:
			Rect2Encoder.EncodeTypePtrArg(inst, rOut)
		case Rect2i:
			Rect2iEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector3:
			Vector3Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector3i:
			Vector3iEncoder.EncodeTypePtrArg(inst, rOut)
		case Transform2D:
			Transform2DEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector4:
			Vector4Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector4i:
			Vector4iEncoder.EncodeTypePtrArg(inst, rOut)
		case Plane:
			PlaneEncoder.EncodeTypePtrArg(inst, rOut)
		case Quaternion:
			QuaternionEncoder.EncodeTypePtrArg(inst, rOut)
		case AABB:
			AABBEncoder.EncodeTypePtrArg(inst, rOut)
		case Basis:
			BasisEncoder.EncodeTypePtrArg(inst, rOut)
		case Transform3D:
			Transform3DEncoder.EncodeTypePtrArg(inst, rOut)
		case Projection:
			ProjectionEncoder.EncodeTypePtrArg(inst, rOut)
		case Color:
			ColorEncoder.EncodeTypePtrArg(inst, rOut)
		case StringName:
			StringNameCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case NodePath:
			NodePathCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case RID:
			RIDEncoder.EncodeTypePtrArg(inst, rOut)
		case Callable:
			// Refcounted: the generic encoder's raw copy would alias the
			// source without a reference, so the caller's release eats the
			// owner's count. Copy-construct, then release the Go-side source
			// when the call owned it (a borrow echo is caught upstream by
			// isPtrcallBorrowEcho and reaches this gate as false).
			CallableCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Signal:
			SignalCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Dictionary:
			DictionaryCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Array:
			ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedByteArray:
			PackedByteArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedInt32Array:
			PackedInt32ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedInt64Array:
			PackedInt64ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat32Array:
			PackedFloat32ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat64Array:
			PackedFloat64ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedStringArray:
			PackedStringArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector2Array:
			PackedVector2ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector3Array:
			PackedVector3ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector4Array:
			PackedVector4ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedColorArray:
			PackedColorArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		default:
			log.Panic("unhandled go struct to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k))
		}
	case reflect.Pointer:
		switch {
		case value.Type().Implements(gdObjectType):
			inst := value.Interface().(Object)
			ObjectEncoder.EncodeTypePtrArg(inst, rOut)
		default:
			log.Panic("unhandled pointer type to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k),
			)
		}
	case reflect.Array:
		switch inst := value.Interface().(type) {
		case Variant:
			VariantEncoder.EncodeTypePtrArg(inst, rOut)
		case String:
			StringEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector2:
			Vector2Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector2i:
			Vector2iEncoder.EncodeTypePtrArg(inst, rOut)
		case Rect2:
			Rect2Encoder.EncodeTypePtrArg(inst, rOut)
		case Rect2i:
			Rect2iEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector3:
			Vector3Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector3i:
			Vector3iEncoder.EncodeTypePtrArg(inst, rOut)
		case Transform2D:
			Transform2DEncoder.EncodeTypePtrArg(inst, rOut)
		case Vector4:
			Vector4Encoder.EncodeTypePtrArg(inst, rOut)
		case Vector4i:
			Vector4iEncoder.EncodeTypePtrArg(inst, rOut)
		case Plane:
			PlaneEncoder.EncodeTypePtrArg(inst, rOut)
		case Quaternion:
			QuaternionEncoder.EncodeTypePtrArg(inst, rOut)
		case AABB:
			AABBEncoder.EncodeTypePtrArg(inst, rOut)
		case Basis:
			BasisEncoder.EncodeTypePtrArg(inst, rOut)
		case Transform3D:
			Transform3DEncoder.EncodeTypePtrArg(inst, rOut)
		case Projection:
			ProjectionEncoder.EncodeTypePtrArg(inst, rOut)
		case Color:
			ColorEncoder.EncodeTypePtrArg(inst, rOut)
		case StringName:
			StringNameCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case NodePath:
			NodePathCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case RID:
			RIDEncoder.EncodeTypePtrArg(inst, rOut)
		case Callable:
			// Refcounted: the generic encoder's raw copy would alias the
			// source without a reference, so the caller's release eats the
			// owner's count. Copy-construct, then release the Go-side source
			// when the call owned it (a borrow echo is caught upstream by
			// isPtrcallBorrowEcho and reaches this gate as false).
			CallableCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Signal:
			SignalCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Dictionary:
			DictionaryCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case Array:
			ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedByteArray:
			PackedByteArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedInt32Array:
			PackedInt32ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedInt64Array:
			PackedInt64ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat32Array:
			PackedFloat32ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat64Array:
			PackedFloat64ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedStringArray:
			PackedStringArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector2Array:
			PackedVector2ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector3Array:
			PackedVector3ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedVector4Array:
			PackedVector4ArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		case PackedColorArray:
			PackedColorArrayCopyConstructor(rOut, inst.NativeConstPtr())
			if destroySource {
				inst.Destroy()
			}
		default:
			log.Panic("unhandled array value type to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k),
				zap.Any("inst", inst),
			)
		}
	default:
		log.Panic("unhandled native value to GDExtensionTypePtr",
			zap.Any("value", value),
			zap.Any("kind", k),
		)
	}
}

func GDExtensionVariantPtrFromReflectValue(value reflect.Value, rOut GDExtensionUninitializedVariantPtr, destroySource bool) {
	log.Debug("GDExtensionVariantPtrFromReflectValue called",
		zap.String("type", value.Type().Name()),
	)
	k := value.Kind()
	switch k {
	case reflect.Bool:
		BoolEncoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Int:
		IntEncoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Int8:
		Int8Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Int16:
		Int16Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Int32:
		Int32Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Int64:
		Int64Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Uint:
		UintEncoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Uint8:
		Uint8Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Uint16:
		Uint16Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Uint32:
		Uint32Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Uint64:
		Uint64Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Float32:
		Float32Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Float64:
		Float64Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.String:
		GoStringUtf8Encoder.EncodeReflectVariantPtrArg(value, rOut)
	case reflect.Slice:
		// support-native-slice-marshalling: build the Packed*K through the
		// shared return builder, then move the cell into the Variant like
		// the packed cell cases below (engine takes ownership).
		sliceEncodeReturnVariant(rOut, value)
	case reflect.Interface:
		if value.IsNil() {
			CallFunc_GDExtensionInterfaceVariantNewNil(rOut)
			return
		}
		switch inst := value.Interface().(type) {
		case Object:
			ObjectEncoder.EncodeVariantPtrArg(inst, rOut)
		case Ref:
			obj := inst.ToObject()
			if obj == nil {
				CallFunc_GDExtensionInterfaceVariantNewNil(rOut)
				return
			}
			ObjectEncoder.EncodeVariantPtrArg(obj, rOut)
		default:
			log.Panic("unhandled go interface to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k),
			)
		}
	case reflect.Array:
		switch inst := value.Interface().(type) {
		case Variant:
			VariantEncoder.EncodeVariantPtrArg(inst, rOut)
		case Vector2:
			Vector2Encoder.EncodeVariantPtrArg(inst, rOut)
		case String:
			StringEncoder.EncodeVariantPtrArg(inst, rOut)
		case Vector2i:
			Vector2iEncoder.EncodeVariantPtrArg(inst, rOut)
		case Rect2:
			Rect2Encoder.EncodeVariantPtrArg(inst, rOut)
		case Rect2i:
			Rect2iEncoder.EncodeVariantPtrArg(inst, rOut)
		case Vector3:
			Vector3Encoder.EncodeVariantPtrArg(inst, rOut)
		case Vector3i:
			Vector3iEncoder.EncodeVariantPtrArg(inst, rOut)
		case Transform2D:
			Transform2DEncoder.EncodeVariantPtrArg(inst, rOut)
		case Vector4:
			Vector4Encoder.EncodeVariantPtrArg(inst, rOut)
		case Vector4i:
			Vector4iEncoder.EncodeVariantPtrArg(inst, rOut)
		case Plane:
			PlaneEncoder.EncodeVariantPtrArg(inst, rOut)
		case Quaternion:
			QuaternionEncoder.EncodeVariantPtrArg(inst, rOut)
		case AABB:
			AABBEncoder.EncodeVariantPtrArg(inst, rOut)
		case Basis:
			BasisEncoder.EncodeVariantPtrArg(inst, rOut)
		case Transform3D:
			Transform3DEncoder.EncodeVariantPtrArg(inst, rOut)
		case Projection:
			ProjectionEncoder.EncodeVariantPtrArg(inst, rOut)
		case Color:
			ColorEncoder.EncodeVariantPtrArg(inst, rOut)
		case StringName:
			StringNameEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case NodePath:
			NodePathEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case RID:
			RIDEncoder.EncodeVariantPtrArg(inst, rOut)
		case Callable:
			CallableEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case Signal:
			SignalEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case Dictionary:
			DictionaryEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case Array:
			ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedByteArray:
			PackedByteArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedInt32Array:
			PackedInt32ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedInt64Array:
			PackedInt64ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat32Array:
			PackedFloat32ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedFloat64Array:
			PackedFloat64ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedStringArray:
			PackedStringArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedVector2Array:
			PackedVector2ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedVector3Array:
			PackedVector3ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedVector4Array:
			PackedVector4ArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		case PackedColorArray:
			PackedColorArrayEncoder.EncodeVariantPtrArg(inst, rOut)
			if destroySource {
				inst.Destroy()
			}
		default:
			log.Panic("unhandled array type to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k))
		}
	case reflect.Pointer:
		switch {
		case value.Type().Implements(gdObjectType):
			ObjectEncoder.EncodeReflectVariantPtrArg(value, rOut)
		default:
			log.Panic("unhandled pointer type to GDExtensionTypePtr",
				zap.Any("value", value),
				zap.Any("kind", k),
			)
		}
	case reflect.Struct:
		className := value.Type().Name()
		encoder, ok := GDRegisteredGDClassEncoders.Get(className)
		if ok {
			encoder.EncodeReflectVariantPtrArg(value, rOut)
			return
		}
		log.Panic("unhandled go struct to GDExtensionTypePtr",
			zap.Any("value", value),
			zap.Any("kind", k))
	default:
		log.Panic("unhandled native value to GDExtensionTypePtr",
			zap.Any("value", value),
			zap.Any("kind", k))
	}
}
