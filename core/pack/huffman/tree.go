package huffman

import "container/heap"

type huffmanTree struct {
	lead  byte
	freq  int
	left  *huffmanTree
	right *huffmanTree
}

type huffmanCode struct {
	code []byte
	size int
}

type minHeap []*huffmanTree

func (h minHeap) Len() int { return len(h) }

func (h minHeap) Less(i, j int) bool {
	if h[i].freq != h[j].freq {
		return h[i].freq < h[j].freq
	}
	return h[i].lead < h[j].lead
}

func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(*huffmanTree))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return x
}

func (h *minHeap) push(n *huffmanTree) { heap.Push(h, n) }
func (h *minHeap) pop() *huffmanTree   { return heap.Pop(h).(*huffmanTree) }

func buildHuffmanTree(freq map[byte]int) *huffmanTree {
	pq := make(minHeap, 0, 256)
	for b, f := range freq {
		if f <= 0 {
			continue
		}
		pq = append(pq, &huffmanTree{
			lead:  b,
			freq:  f,
			left:  nil,
			right: nil,
		})
	}

	heap.Init(&pq)
	if len(pq) == 0 {
		return nil
	}
	for len(pq) > 1 {
		a := pq.pop()
		b := pq.pop()
		pq.push(&huffmanTree{
			lead:  min(a.lead, b.lead),
			freq:  a.freq + b.freq,
			left:  a,
			right: b,
		})
	}
	return pq.pop()
}

func buildCodesMap(tree *huffmanTree) map[byte]huffmanCode {
	if tree == nil {
		return nil
	}
	codes := make([]byte, 0)
	answer := make(map[byte]huffmanCode)

	var dfs func(cur *huffmanTree)
	dfs = func(cur *huffmanTree) {
		if cur == nil {
			return
		}

		if cur.left == nil || cur.right == nil {
			code := make([]byte, 0, 32)
			size := len(codes)
			buf := byte(0x00)
			clean := 8
			for _, b := range codes {
				clean--
				buf |= b << clean
				if clean == 0 {
					code = append(code, buf)
					buf = 0x00
					clean = 8
				}
			}
			if clean != 8 {
				code = append(code, buf)
			}
			answer[cur.lead] = huffmanCode{
				code: code,
				size: size,
			}
			return
		}

		l := len(codes)

		codes = append(codes, 0)
		dfs(cur.left)

		codes[l] = 1
		dfs(cur.right)

		codes = codes[:l]
	}
	dfs(tree)

	return answer
}
