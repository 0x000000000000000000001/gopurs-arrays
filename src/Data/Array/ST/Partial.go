package Data_Array_ST_Partial

import r "gopurs/output/gopurs_runtime"

func PeekImpl(i int64, xs r.Value) r.Value {
	return r.STArrayPartialPeek(i, xs)
}

func PokeImpl(i int64, a r.Value, xs r.Value) bool {
	return r.STArrayPoke(xs, i, a)
}
