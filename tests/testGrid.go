package tests

import "crunch02/internal"

func Test1() bool {
	matrix := [][]byte{{'.', '.', '.'}, {'*', '.', '.'}, {'.', '.', '*'}}
	if !internal.IsValidGrid(matrix) {
		return false
	}

	return true
}

// TODO

// 8x8
// ...*...*
// ***.*..*
// *.*..*..
// ........
// ........
// *.......
// *.......
// ........

// resources to generate: `https://onlinetexttools.com/generate-text-from-regex`
// pattern: [\.\*]{n}
// Number of text instances to create: m
