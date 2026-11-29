package Data_Array_ST

import r "gopurs/output/gopurs_runtime"

func NewImpl(_ r.Value) r.Value {
	return r.STArrayNew()
}

func PeekImpl(just func(r.Value) r.Value, nothing r.Value, i int64, arr r.Value) r.Value {
	if v, ok := r.STArrayPeek(arr, i); ok {
		return just(v)
	}
	return nothing
}

func PokeImpl(i int64, a r.Value, arr r.Value) bool {
	return r.STArrayPoke(arr, i, a)
}

func LengthImpl(arr r.Value) int64 {
	return r.STArrayLength(arr)
}

func PopImpl(just func(r.Value) r.Value, nothing r.Value, arr r.Value) r.Value {
	if v, ok := r.STArrayPop(arr); ok {
		return just(v)
	}
	return nothing
}

func PushAllImpl(xs r.Value, arr r.Value) int64 {
	return r.STArrayPushAll(xs, arr)
}

func PushImpl(x r.Value, arr r.Value) int64 {
	return r.STArrayPush(arr, x)
}

func ShiftImpl(just func(r.Value) r.Value, nothing r.Value, arr r.Value) r.Value {
	if v, ok := r.STArrayShift(arr); ok {
		return just(v)
	}
	return nothing
}

func UnshiftAllImpl(xs r.Value, arr r.Value) int64 {
	return r.STArrayUnshiftAll(xs, arr)
}

func UnshiftImpl(x r.Value, arr r.Value) int64 {
	return r.STArrayUnshift(arr, x)
}

func SpliceImpl(start int64, count int64, xs r.Value, arr r.Value) r.Value {
	return r.STArraySplice(start, count, xs, arr)
}

func UnsafeFreezeImpl(arr r.Value) r.Value {
	return r.STArrayUnsafeFreeze(arr)
}

func UnsafeThawImpl(xs r.Value) r.Value {
	return r.STArrayUnsafeThaw(xs)
}

func FreezeImpl(arr r.Value) r.Value {
	return r.STArrayFreeze(arr)
}

func ThawImpl(xs r.Value) r.Value {
	return r.STArrayThaw(xs)
}

func CloneImpl(arr r.Value) r.Value {
	return r.STArrayClone(arr)
}

func SortByImpl(f func(r.Value, r.Value) r.Value, toInt func(r.Value) int64, arr r.Value) r.Value {
	return r.STArraySortBy(f, toInt, arr)
}

func ToAssocArrayImpl(arr r.Value) r.Value {
	return r.STArrayToAssocArray(arr)
}
