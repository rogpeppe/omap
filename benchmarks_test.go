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

func BenchmarkInlineInsert(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		var m MapInline[int, int]
		for _, item := range insertP {
			m.Set(item, item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func BenchmarkGenericInsert(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		var m MapGeneric[int, int, inlineComparer[int]]
		for _, item := range insertP {
			m.Set(item, item)
			i++
			if i >= b.N {
				return
			}
		}
	}
}

func BenchmarkFuncInsert(b *testing.B) {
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

// iterator setup
func BenchmarkInlineSeek(b *testing.B) {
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

func BenchmarkGenericSeek(b *testing.B) {
	b.StopTimer()
	size := 100_000
	m, _ := randGenericMap(size)
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		for range m.From(i % size).All() {
			break
		}
	}
}

func BenchmarkFuncSeek(b *testing.B) {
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

func BenchmarkInlineDeleteInsert(b *testing.B) {
	b.StopTimer()
	m, insertP := randInlineMap(benchmarkTreeSize)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		m.Delete(insertP[i%benchmarkTreeSize])
		m.Set(insertP[i%benchmarkTreeSize], i)
	}
}

func BenchmarkGenericDeleteInsert(b *testing.B) {
	b.StopTimer()
	m, insertP := randGenericMap(benchmarkTreeSize)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		m.Delete(insertP[i%benchmarkTreeSize])
		m.Set(insertP[i%benchmarkTreeSize], i)
	}
}

func BenchmarkFuncDeleteInsert(b *testing.B) {
	b.StopTimer()
	m, insertP := randFuncMap(benchmarkTreeSize)
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		m.Delete(insertP[i%benchmarkTreeSize])
		m.Set(insertP[i%benchmarkTreeSize], i)
	}
}
func BenchmarkInlineDelete(b *testing.B) {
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

func BenchmarkGenericDelete(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newGenericMap(insertP)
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

func BenchmarkFuncDelete(b *testing.B) {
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

func BenchmarkInlineGet(b *testing.B) {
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

func BenchmarkGenericGet(b *testing.B) {
	b.StopTimer()
	insertP := rand.Perm(benchmarkTreeSize)
	removeP := rand.Perm(benchmarkTreeSize)
	b.StartTimer()
	i := 0
	for i < b.N {
		b.StopTimer()
		m := newGenericMap(insertP)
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

func BenchmarkFuncGet(b *testing.B) {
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

func BenchmarkInlineAscend(b *testing.B) {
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

func BenchmarkGenericAscend(b *testing.B) {
	arr := rand.Perm(benchmarkTreeSize)
	m := newGenericMap(arr)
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

func BenchmarkFuncAscend(b *testing.B) {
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

func randInlineMap(size int) (*MapInline[int, int], []int) {
	insertP := rand.Perm(size)
	var m MapInline[int, int]
	for _, item := range insertP {
		m.Set(item, item)
	}
	return &m, insertP
}

func newInlineMap(els []int) *MapInline[int, int] {
	var m MapInline[int, int]
	for _, item := range els {
		m.Set(item, item)
	}
	return &m
}

func randGenericMap(size int) (*MapGeneric[int, int, inlineComparer[int]], []int) {
	insertP := rand.Perm(size)
	var m MapGeneric[int, int, inlineComparer[int]]
	for _, item := range insertP {
		m.Set(item, item)
	}
	return &m, insertP
}

func newGenericMap(els []int) *MapGeneric[int, int, inlineComparer[int]] {
	var m MapGeneric[int, int, inlineComparer[int]]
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
