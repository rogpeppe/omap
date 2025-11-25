// Copyright 2024 The Go Authors. All rights reserved.

// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// These benchmarks are based on the ones in github.com/google/btree.

package omap

import (
	"cmp"
	"math/rand/v2"
	"sort"
	"testing"
)

const benchmarkTreeSize = 10_000

func BenchmarkInsert(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedInsert)
	b.Run("Type=GenericFunc", benchmarkFuncInsert)
}

func benchmarkOrderedInsert(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		var m Map[int, int]
		for _, item := range insertP {
			m.Set(item, item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func benchmarkFuncInsert(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		m := NewMapFunc[int, int](cmp.Compare)
		for _, item := range insertP {
			m.Set(item, item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func BenchmarkSeek(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedSeek)
	b.Run("Type=GenericFunc", benchmarkFuncSeek)
}

func benchmarkOrderedSeek(b *testing.B) {
	b.StopTimer()
	size := 100_000
	m, _ := randInlineMap(size)
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		for range m.From(i % size).All() {
			break
		}
	}
}

func benchmarkFuncSeek(b *testing.B) {
	b.StopTimer()
	size := 100_000
	m, _ := randFuncMap(size)
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		for range m.From(i % size).All() {
			break
		}
	}
}

func BenchmarkDeleteInsert(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedDeleteInsert)
	b.Run("Type=GenericFunc", benchmarkFuncDeleteInsert)
}

func benchmarkOrderedDeleteInsert(b *testing.B) {
	b.StopTimer()
	m, insertP := randInlineMap(benchmarkTreeSize)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		m.Delete(insertP[i%benchmarkTreeSize])
		m.Set(insertP[i%benchmarkTreeSize], i)
	}
}

func benchmarkFuncDeleteInsert(b *testing.B) {
	b.StopTimer()
	m, insertP := randFuncMap(benchmarkTreeSize)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		m.Delete(insertP[i%benchmarkTreeSize])
		m.Set(insertP[i%benchmarkTreeSize], i)
	}
}

func BenchmarkDelete(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedDelete)
	b.Run("Type=GenericFunc", benchmarkFuncDelete)
}

func benchmarkOrderedDelete(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newInlineMap(insertP)
		b.StartTimer()
		for _, item := range removeP {
			m.Delete(item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func benchmarkFuncDelete(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newFuncMap(insertP)
		b.StartTimer()
		for _, item := range removeP {
			m.Delete(item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func BenchmarkGet(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedGet)
	b.Run("Type=GenericFunc", benchmarkFuncGet)
}

func benchmarkOrderedGet(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newInlineMap(insertP)
		b.StartTimer()
		for _, item := range removeP {
			m.Get(item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func benchmarkFuncGet(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newFuncMap(insertP)
		b.StartTimer()
		for _, item := range removeP {
			m.Get(item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func BenchmarkAscend(b *testing.B) {
	b.Run("Type=GenericOrdered", benchmarkOrderedAscend)
	b.Run("Type=GenericFunc", benchmarkFuncAscend)
}

func benchmarkOrderedAscend(b *testing.B) {
	arr := rand.Perm(benchmarkTreeSize)
	m := newInlineMap(arr)
	sort.Ints(arr)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j := 0
		for k := range m.All() {
			if k != arr[j] {
				b.Fatalf("mismatch: expected: %v, got %v", arr[j], k)
			}
			j++
		}
	}
}

func benchmarkFuncAscend(b *testing.B) {
	arr := rand.Perm(benchmarkTreeSize)
	m := newFuncMap(arr)
	sort.Ints(arr)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j := 0
		for k := range m.All() {
			if k != arr[j] {
				b.Fatalf("mismatch: expected: %v, got %v", arr[j], k)
			}
			j++
		}
	}
}

func randInlineMap(size int) (*Map[int, int], []int) {
	insertP := rand.Perm(size)
	var m Map[int, int]
	for _, item := range insertP {
		m.Set(item, item)
	}
	return &m, insertP
}

func newInlineMap(els []int) *Map[int, int] {
	var m Map[int, int]
	for _, item := range els {
		m.Set(item, item)
	}
	return &m
}

func randFuncMap(size int) (*MapFunc[int, int], []int) {
	insertP := rand.Perm(size)
	m := NewMapFunc[int, int](cmp.Compare)
	for _, item := range insertP {
		m.Set(item, item)
	}
	return m, insertP
}

func newFuncMap(els []int) *MapFunc[int, int] {
	m := NewMapFunc[int, int](cmp.Compare)
	for _, item := range els {
		m.Set(item, item)
	}
	return m
}

type inlineComparer[K cmp.Ordered] struct{}

func (inlineComparer[K]) Compare(k1, k2 K) int {
	return cmp.Compare(k1, k2)
}
