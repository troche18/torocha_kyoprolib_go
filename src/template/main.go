package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"golang.org/x/exp/constraints"
)

func main() {
	defer out.Flush()
}

// --------------------- ライブラリ ---------------------
func Max[T constraints.Ordered](nums ...T) T {
	if len(nums) == 0 {
		var zero T
		return zero
	}

	max := nums[0]
	for _, num := range nums[1:] {
		if num > max {
			max = num
		}
	}
	return max
}

func Min[T constraints.Ordered](nums ...T) T {
	if len(nums) == 0 {
		var zero T
		return zero
	}

	min := nums[0]
	for _, num := range nums[1:] {
		if num < min {
			min = num
		}
	}
	return min
}

// -----------------------------------------------------

// --------------------- 標準入出力 ---------------------
var (
	in  = bufio.NewReaderSize(os.Stdin, 1<<20)
	out = bufio.NewWriterSize(os.Stdout, 1<<20)
)

func next() byte {
	b, err := in.ReadByte()
	for err == nil && b <= ' ' {
		b, err = in.ReadByte()
	}
	if err != nil {
		return 0
	}
	return b
}

func nextToken() string {
	buf := make([]byte, 0, 32)
	c := next()
	if c == 0 {
		return ""
	}
	for c > ' ' {
		buf = append(buf, c)
		b, err := in.ReadByte()
		if err != nil {
			break
		}
		c = b
	}
	return string(buf)
}

func readTokenLine() []string {
	toks := make([]string, 0, 16)
	for {
		for {
			b, err := in.Peek(1)
			if err != nil {
				if tok := nextToken(); tok != "" {
					toks = append(toks, tok)
					continue
				}
				return toks
			}
			if b[0] == '\n' {
				_, _ = in.ReadByte()
				return toks
			}
			if b[0] <= ' ' {
				_, _ = in.ReadByte()
				continue
			}
			break
		}
		if tok := nextToken(); tok != "" {
			toks = append(toks, tok)
		} else {
			return toks
		}
	}
}

func nextInt64() int64 {
	tok := nextToken()
	if tok == "" {
		panic("nextInt64: unexpected EOF")
	}
	v, err := strconv.ParseInt(tok, 10, 64)
	if err != nil {
		panic(err)
	}
	return v
}

func nextFloat64() float64 {
	tok := nextToken()
	if tok == "" {
		panic("nextFloat64: unexpected EOF")
	}
	v, err := strconv.ParseFloat(tok, 64)
	if err != nil {
		panic(err)
	}
	return v
}

func nextString() string { return nextToken() }

func readInt64s(n int64) []int64 {
	res := make([]int64, n)
	for i := int64(0); i < n; i++ {
		res[i] = nextInt64()
	}
	return res
}

func readFloat64s(n int64) []float64 {
	res := make([]float64, n)
	for i := int64(0); i < n; i++ {
		res[i] = nextFloat64()
	}
	return res
}

func readStrings(n int64) []string {
	res := make([]string, n)
	for i := int64(0); i < n; i++ {
		res[i] = nextString()
	}
	return res
}

func readInt64Line() []int64 {
	ws := readTokenLine()
	res := make([]int64, len(ws))
	for i, s := range ws {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic(err)
		}
		res[i] = v
	}
	return res
}

func readFloat64Line() []float64 {
	ws := readTokenLine()
	res := make([]float64, len(ws))
	for i, s := range ws {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			panic(err)
		}
		res[i] = v
	}
	return res
}

func readStringLine() []string { return readTokenLine() }

func printSlice[T any](a []T) {
	if len(a) == 0 {
		_ = out.WriteByte('\n')
		return
	}
	fmt.Fprint(out, a[0])
	for i := 1; i < len(a); i++ {
		_ = out.WriteByte(' ')
		fmt.Fprint(out, a[i])
	}
	_ = out.WriteByte('\n')
}

// -----------------------------------------------------
