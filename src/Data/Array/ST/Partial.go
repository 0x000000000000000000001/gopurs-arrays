package partial

// Uses gopurs_runtime directly for the STArray partial runtime ABI primitives.
import "gopurs/output/gopurs_runtime"

func PeekImpl(i int64, xs gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayPartialPeek(i, xs)
}

func PokeImpl(i int64, a gopurs_runtime.Value, xs gopurs_runtime.Value) bool {
	return gopurs_runtime.STArrayPoke(xs, i, a)
}
