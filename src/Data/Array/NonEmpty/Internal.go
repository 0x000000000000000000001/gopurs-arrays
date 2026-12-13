package internal

// Uses gopurs_runtime directly to preserve packed-array fast paths in
// Foldr1Impl/Foldl1Impl and runtime Value closures in Traverse1Impl.
import "gopurs/output/gopurs_runtime"

func Foldr1Impl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		acc := xs[n-1]
		for i := n - 2; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, xs[i], acc)
		}
		return acc
	}
	acc := gopurs_runtime.ArrayAccess(xsVal, n-1)
	for i := n - 2; i >= 0; i-- {
		acc = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), acc)
	}
	return acc
}

func Foldl1Impl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		acc := xs[0]
		for i := 1; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, xs[i])
		}
		return acc
	}
	acc := gopurs_runtime.ArrayAccess(xsVal, 0)
	for i := 1; i < n; i++ {
		acc = gopurs_runtime.Apply2(f, acc, gopurs_runtime.ArrayAccess(xsVal, i))
	}
	return acc
}

type listNode struct {
	head gopurs_runtime.Value
	tail *listNode
}

func Traverse1Impl(apply gopurs_runtime.Value, mapFn gopurs_runtime.Value, f gopurs_runtime.Value, arrVal gopurs_runtime.Value) gopurs_runtime.Value {
	xs := gopurs_runtime.ArrayValues(arrVal)
	emptyList := &listNode{}

	consList := gopurs_runtime.Func2(func(x gopurs_runtime.Value, tail gopurs_runtime.Value) gopurs_runtime.Value {
		xsNode := gopurs_runtime.Unbox[*listNode](tail)
		return gopurs_runtime.Any(&listNode{head: x, tail: xsNode})
	})

	finalCell := gopurs_runtime.Func(func(head gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Any(&listNode{head: head, tail: emptyList})
	})

	listToArray := gopurs_runtime.Func(func(list gopurs_runtime.Value) gopurs_runtime.Value {
		var arr []gopurs_runtime.Value
		node := gopurs_runtime.Unbox[*listNode](list)
		for node != nil && node != emptyList {
			arr = append(arr, node.head)
			node = node.tail
		}
		return gopurs_runtime.Array(arr)
	})

	acc := gopurs_runtime.Apply2(mapFn, finalCell, gopurs_runtime.Apply(f, xs[len(xs)-1]))
	for i := len(xs) - 2; i >= 0; i-- {
		acc = gopurs_runtime.Apply2(apply, gopurs_runtime.Apply2(mapFn, consList, gopurs_runtime.Apply(f, xs[i])), acc)
	}
	return gopurs_runtime.Apply2(mapFn, listToArray, acc)
}
