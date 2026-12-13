package st

// Uses gopurs_runtime directly for the STArray mutable runtime ABI primitives.
import "gopurs/output/gopurs_runtime"

func NewImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayNew()
}

func PeekImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, i int64, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayPeek(arr, i); ok {
		return just(v)
	}
	return nothing
}

func PokeImpl(i int64, a gopurs_runtime.Value, arr gopurs_runtime.Value) bool {
	return gopurs_runtime.STArrayPoke(arr, i, a)
}

func LengthImpl(arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayLength(arr)
}

func PopImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayPop(arr); ok {
		return just(v)
	}
	return nothing
}

func PushAllImpl(xs gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayPushAll(xs, arr)
}

func PushImpl(x gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayPush(arr, x)
}

func ShiftImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayShift(arr); ok {
		return just(v)
	}
	return nothing
}

func UnshiftAllImpl(xs gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayUnshiftAll(xs, arr)
}

func UnshiftImpl(x gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayUnshift(arr, x)
}

func SpliceImpl(start int64, count int64, xs gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArraySplice(start, count, xs, arr)
}

func UnsafeFreezeImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayUnsafeFreeze(arr)
}

func UnsafeThawImpl(xs gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayUnsafeThaw(xs)
}

func FreezeImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayFreeze(arr)
}

func ThawImpl(xs gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayThaw(xs)
}

func CloneImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayClone(arr)
}

func SortByImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, toInt func(gopurs_runtime.Value) int64, arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArraySortBy(f, toInt, arr)
}

func ToAssocArrayImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayToAssocArray(arr)
}
