package main

import (
	"container/heap"
	"fmt"
)

/*
steps for the implmentation:

Take the frequencies

1. Create a minheap (if posible of capacity or size Len(map))

2. Traverse all the values on the MAP.
	For each value we create a new node (left and right NIL), and push it to the HEAP (the heap will automatically acomodate itself)

2. Continious for loop that stops when we have a length of the heap of 1

	loop:
	Obtain the first two values of the heap
	Create a new parent node with the
		freq: val1+val2
		val: empty
		left: firstNode
		right secondNode

	-Delete the first two nodes
	-Push the new node to the heap
*/

type node struct {
	freq  int
	value byte
	left  *node
	right *node
}

type minHeap []*node

func (pq minHeap) Len() int { return len(pq) }

func (pq minHeap) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, value so we use greater than here.
	return pq[i].value > pq[j].value
}

func (pq minHeap) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]

}

func (pq *minHeap) Push(x any) {
	// n := len(*pq)
	node := x.(*node)
	// node.index = n
	*pq = append(*pq, node)
}

func (pq *minHeap) Pop() any {
	old := *pq
	n := len(old)
	node := old[n-1]
	old[n-1] = nil // don't stop the GC from reclaiming the node eventually
	// node.index = -1 // for safety
	*pq = old[0 : n-1]
	return node
}

func newHeap() *minHeap {
	fmt.Println("new heap exec")
	minHeap := &minHeap{}
	heap.Init(minHeap)
	fmt.Println("finished exec")
	return minHeap
}

func createTree(h *minHeap) *node {

	for h.Len() >= 2 {
		first := h.Pop().(*node)
		second := h.Pop().(*node)

		parentNode := &node{
			freq: first.freq + second.freq,
			// value doesnt matter because only the values from the leafs matter
			left:  first,
			right: second,
		}
		h.Push(parentNode)
	}
	// the root basically xd
	return h.Pop().(*node)
}

func traverseTRee(root *node, binaryCode string, codeMap map[byte]string) {

	if root.left == nil && root.right == nil {
		// BASE CASE
		// save the data into a MAP or somethign with the binary value
		fmt.Printf("letra: %v  encoded: %v \n", string(root.value), binaryCode)
		codeMap[root.value] = binaryCode
		return
	}

	// recursive case
	traverseTRee(root.left, binaryCode+"0", codeMap)
	traverseTRee(root.right, binaryCode+"1", codeMap)
}

func buildBuffer(bitMap map[byte]string, content []byte) ([]byte, int) {

	buf := []byte{}
	bitCount := 0
	var currByte uint8 = 0

	for _, textByte := range content {

		binaryCode, exist := bitMap[textByte]

		// assertion just incase
		if !exist {
			panic("Hay un byte que no existe en el mapa, muy raro")
		}

		for _, bit := range binaryCode {
			currByte = currByte << 1
			if bit == '1' {
				// this is an OR operation with the 00000001 bitmask, so we modify the last bit if its 1, if not its just cero
				currByte |= 1
			}
			bitCount++

			if bitCount == 8 {
				buf = append(buf, currByte)
				currByte = 0
				bitCount = 0
			}
		}

	}

	// last byte to add because if it was incomplete then we didnt add the bitcount
	extra := 0
	if bitCount != 0 {
		extra = 8 - bitCount
		currByte <<= extra
		buf = append(buf, currByte)
	}

	return buf, extra
}


