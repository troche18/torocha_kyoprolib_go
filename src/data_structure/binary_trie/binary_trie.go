package binary_trie

type Node struct {
	count    int
	children [2]*Node
}

func NewNode() *Node {
	return &Node{
		count:    0,
		children: [2]*Node{},
	}
}

type BinaryTrie struct {
	root     *Node
	bitDepth int
	xorMask  int
}

func NewBinaryTrie(bitDepth int) *BinaryTrie {
	return &BinaryTrie{
		root:     NewNode(),
		bitDepth: bitDepth,
		xorMask:  0,
	}
}

func (bt *BinaryTrie) Insert(x int) {
	node := bt.root
	node.count++
	for b := bt.bitDepth - 1; b >= 0; b-- {
		mask := (bt.xorMask >> b) & 1
		bit := ((x >> b) & 1) ^ mask
		if node.children[bit] == nil {
			node.children[bit] = NewNode()
		}
		node = node.children[bit]
		node.count++
	}
}

func (bt *BinaryTrie) Find(x int) int {
	node := bt.root
	for b := bt.bitDepth - 1; b >= 0; b-- {
		mask := (bt.xorMask >> b) & 1
		bit := ((x >> b) & 1) ^ mask
		if node.children[bit] == nil {
			return 0
		}
		node = node.children[bit]
	}
	return node.count
}

func (bt *BinaryTrie) Discard(x int) {
	if bt.Find(x) == 0 {
		return
	}
	node := bt.root
	node.count--
	for b := bt.bitDepth - 1; b >= 0; b-- {
		mask := (bt.xorMask >> b) & 1
		bit := ((x >> b) & 1) ^ mask
		if node.children[bit] == nil {
			break
		}
		child := node.children[bit]
		if child.count > 1 {
			child.count--
			node = child
		} else {
			node.children[bit] = nil
			break
		}
	}
}

func (bt *BinaryTrie) XorMaskChange(x int) {
	bt.xorMask = x
}

func (bt *BinaryTrie) LessX(x int) int {
	node := bt.root
	ret := 0
	for b := bt.bitDepth - 1; b >= 0; b-- {
		mask := (bt.xorMask >> b) & 1
		bit := (x >> b) & 1
		bitMask := bit ^ mask
		if node.children[bitMask] == nil {
			if bit == 1 && node.children[bitMask^1] != nil {
				ret += node.children[bitMask^1].count
			}
			return ret
		}
		if bit == 1 && node.children[bitMask^1] != nil {
			ret += node.children[bitMask^1].count
		}
		node = node.children[bitMask]
	}
	return ret
}

func (bt *BinaryTrie) LowerBound(x int) *int {
	less := bt.LessX(x)
	total := bt.Size() - 1
	if less > total {
		return nil
	}
	return bt.GetKthMin(less)
}

func (bt *BinaryTrie) GetMin() *int {
	return bt.GetKthMin(0)
}

func (bt *BinaryTrie) GetMax() *int {
	return bt.GetKthMax(0)
}

func (bt *BinaryTrie) GetKthMin(k int) *int {
	k++
	node := bt.root
	total := node.count
	if total < k {
		return nil
	}
	ret := 0
	for b := bt.bitDepth - 1; b >= 0; b-- {
		ret <<= 1
		mask := (bt.xorMask >> b) & 1
		if node.children[0^mask] == nil {
			node = node.children[1^mask]
			ret += 1
			continue
		}
		if node.children[1^mask] == nil {
			node = node.children[0^mask]
			continue
		}
		leftCount := node.children[0^mask].count
		if k <= leftCount {
			node = node.children[0^mask]
		} else {
			k -= leftCount
			node = node.children[1^mask]
			ret += 1
		}
	}
	return &ret
}

func (bt *BinaryTrie) GetKthMax(k int) *int {
	k++
	total := bt.Size()
	if total < k {
		return nil
	}
	return bt.GetKthMin(total - k)
}

func (bt *BinaryTrie) Size() int {
	return bt.root.count
}
