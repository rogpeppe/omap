// Copyright 2024 The Go Authors. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TODO: rewrite deleteRange to avoid insertions.

// Package omap implements in-memory ordered maps.
package omap

// The implementation is a treap. See:
// https://en.wikipedia.org/wiki/Treap
// https://faculty.washington.edu/aragon/pubs/rst89.pdf

import (
	"cmp"
	"iter"
	"math/rand/v2"
)

// A Map is a map[K]V ordered according to K's standard Go ordering.
// The zero value of a Map is an empty map ready to use.
// A nil *Map, like a nil Go map, can be read but not written and contains no entries.
type Map[K cmp.Ordered, V any] struct {
	root *node[K, V]
	gen  uint64
}

// A node is a node in the treap.
type node[K any, V any] struct {
	parent *node[K, V]
	left   *node[K, V]
	right  *node[K, V]
	key    K
	val    V
	pri    uint64
	_size  int // number of keys in this node's subtree
}

// find looks up the key k in the map.
// It returns the parent of k as well as the position where k would be attached.
// *pos is non-nil if k is present, nil if k is missing.
// parent is nil if there are no nodes in the map, or if there is only one node and
// it's k.
func (m *Map[K, V]) find(k K) (pos **node[K, V], parent *node[K, V]) {
	pos = &m.root
	for x := *pos; x != nil; x = *pos {
		c := cmp.Compare(x.key, k)
		if c == 0 {
			break
		}
		parent = x
		if c > 0 {
			pos = &x.left
		} else {
			pos = &x.right
		}
	}
	return pos, parent
}

// Get returns the value of m[key] and reports whether it exists.
func (m *Map[K, V]) Get(key K) (V, bool) {
	pos, _ := m.find(key)
	if x := *pos; x != nil {
		return x.val, true
	}
	return *new(V), false
}

// Set sets m[key] = val.
// If the entry was present, Set returns the former value and false.
// Otherwise it returns the zero value and true.
func (m *Map[K, V]) Set(key K, val V) (old V, added bool) {
	pos, parent := m.find(key)
	if x := *pos; x != nil {
		old := x.val
		x.val = val
		return old, false
	}
	x := &node[K, V]{
		key:    key,
		val:    val,
		pri:    rand.Uint64() | 1,
		parent: parent,
		_size:  1,
	}
	*pos = x
	// Walk up, adjusting size.
	for p := x.parent; p != nil; p = p.parent {
		p._size++
	}

	m.rotateUp(x)
	return *new(V), true
}

// rotateUp rotates x upward in the tree to correct any priority inversions.
func (m *Map[K, V]) rotateUp(x *node[K, V]) {
	// Rotate up into tree according to priority.
	for x.parent != nil && x.parent.pri > x.pri {
		if x.parent.left == x {
			m.rotateRight(x.parent)
		} else {
			m.rotateLeft(x.parent)
		}
	}
}

// Delete deletes m[key] if it exists.
func (m *Map[K, V]) Delete(key K) bool {
	pos, _ := m.find(key)
	x := *pos
	if x == nil {
		return false
	}

	// Rotate x down to be leaf of tree for removal, respecting priorities.
	for x.right != nil || x.left != nil {
		if x.right == nil || x.left != nil && x.left.pri < x.right.pri {
			m.rotateRight(x)
		} else {
			m.rotateLeft(x)
		}
	}

	// Remove x, now a leaf.
	switch p := x.parent; {
	case p == nil:
		m.root = nil
	case p.left == x:
		p.left = nil
	default:
		p.right = nil
	}
	x.pri = 0 // mark deleted

	// Walk up, adjusting size.
	for p := x.parent; p != nil; p = p.parent {
		p._size--
	}

	return true
}

// Min returns the minimum key in m and true.
// If m is empty, the second return value is false.
func (m *Map[K, V]) Min() (K, bool) {
	x := m.root
	if x == nil {
		return *new(K), false
	}
	return x.minNode().key, true
}

// minNode returns the node in x's subtree with the smallest key.
// x must not be nil.
func (x *node[K, V]) minNode() *node[K, V] {
	for x.left != nil {
		x = x.left
	}
	return x
}

// Max returns the maximum key in m and true.
// If m is empty, the second return value is false.
func (m *Map[K, V]) Max() (K, bool) {
	x := m.root
	if x == nil {
		return *new(K), false
	}
	return x.maxNode().key, true
}

// maxNode returns the node in x's subtree with the smallest key.
// x must not be nil.
func (x *node[K, V]) maxNode() *node[K, V] {
	for x.right != nil {
		x = x.right
	}
	return x
}

func (m *Map[K, V]) deleteRange(lo, hi bound[K]) {
	// TODO: rewrite to avoid reinsertions.
	switch {
	case !lo.present && !hi.present:
		m.Clear() // TODO: avoid incrementing _gen twice
	case lo.present && hi.present:
		loVal, loPresent := m.Get(lo.key)
		hiVal, hiPresent := m.Get(hi.key)
		m.deleteBetweenInclusive(lo.key, hi.key)
		if !lo.inclusive && loPresent {
			m.Set(lo.key, loVal)
		}
		if !hi.inclusive && hiPresent {
			m.Set(hi.key, hiVal)
		}
	case lo.present:
		m.deleteAbove(lo)
	case hi.present:
		m.deleteBelow(hi)
	default:
		panic("unreachable")
	}
}

// Called deleteRange in rsc.io/omap.
func (m *Map[K, V]) deleteBetweenInclusive(lo, hi K) {
	after := m.splitExclusive(hi)
	_ = m.splitExclusive(lo)
	if after == nil {
		return
	}
	// Add after to m.
	// Both lo and all of after's keys are greater than any key in m.
	pos, parent := m.find(lo)
	assert(*pos == nil)
	*pos = after
	after.parent = parent
	// Adjust sizes.
	for p := parent; p != nil; p = p.parent {
		p.redoSize()
	}
	// after is now in the right place by key, but perhaps not by priority.
	m.rotateUp(after)
}

func (m *Map[K, V]) deleteAbove(lo bound[K]) {
	assert(lo.present)
	val, ok := m.Get(lo.key)
	_ = m.splitExclusive(lo.key)
	if !lo.inclusive && ok {
		m.Set(lo.key, val)
	}
}

func (m *Map[K, V]) deleteBelow(hi bound[K]) {
	assert(hi.present)
	val, ok := m.Get(hi.key)
	after := m.splitExclusive(hi.key)
	// Keep after, discard m.
	m.root = after
	if after != nil {
		after.parent = nil
	}
	if !hi.inclusive && ok {
		m.Set(hi.key, val)
	}
}

// splitExclusive splits m into two subtrees.
// The returned node contains all keys > key.
// m itself contains all keys < key.
// key itself is not part of either tree.
// Note that after's parent is not changed; it must be set by the caller.
func (m *Map[K, V]) splitExclusive(key K) (after *node[K, V]) {
	pos, parent := m.find(key)
	if *pos == nil {
		*pos = &node[K, V]{parent: parent}
	}
	x := *pos
	x.pri = 0
	x._size = 0
	m.rotateUp(x)

	m.root = x.left
	if x.left != nil {
		x.left.parent = nil
	}
	return x.right
}

// All returns an iterator over the map m from smallest to largest key.
// If m is modified during the iteration,
// All makes this guarantee: when a key is yielded, it is the successor of the key
// that was previously yielded (or the minimum key in the map, if it is the first
// key).
//
// For example, if the map contains keys 10 and 20, the iterator has yielded 10,
// and then 15 is inserted, then the next yielded key will be 15.
//
// Another example: if the map contains keys 10, 20 and 30, the iterator has yielded
// 10, and then 20 is deleted, then the next yielded key will be 30.
func (m *Map[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		x := m.root
		if x != nil {
			x = x.minNode()
		}
		gen := m.gen
		for x != nil && yield(x.key, x.val) {
			x = m.nextNode(x, gen != m.gen)
			gen = m.gen
		}
	}
}

// Backward returns an iterator over the map m from largest to smallest key.
// See [Map.All] for the guarantee provided if m is modified during the iteration.
func (m *Map[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		x := m.root
		if x != nil {
			x = x.maxNode()
		}
		gen := m.gen
		for x != nil && yield(x.key, x.val) {
			x = m.prevNode(x, gen != m.gen)
			gen = m.gen
		}
	}
}

// nextNode returns the successor node of x in the treap,
// even if x has been removed from the treap.
// x must not be nil.
func (m *Map[K, V]) nextNode(x *node[K, V], reset bool) *node[K, V] {
	if x.pri == 0 || reset {
		// x has been deleted, or the iterator calling nextNode has been invalidated.
		// Find where x.key would be in the current tree.
		var eq bool
		x, eq = m.findGE(x.key)
		if !eq {
			// The new x is already greater than the old x.key.
			return x
		}
	}

	if x.right == nil {
		for x.parent != nil && x.parent.right == x {
			x = x.parent
		}
		return x.parent
	}
	return x.right.minNode()
}

// prevNode returns the predecessor node of x in the treap,
// even if x has been removed from the treap.
// x must not be nil.
func (m *Map[K, V]) prevNode(x *node[K, V], reset bool) *node[K, V] {
	if x.pri == 0 || reset {
		// x has been deleted, or the iterator calling prevNode has been invalidated.
		// Find where x.key would be in the current tree.
		var eq bool
		x, eq = m.findLE(x.key)
		if !eq {
			// The new x is already less than the old x.key.
			return x
		}
	}

	if x.left == nil {
		for x.parent != nil && x.parent.left == x {
			x = x.parent
		}
		return x.parent
	}
	return x.left.maxNode()
}

// findGE finds the node x in m with the least key k such that k ≥ key.
func (m *Map[K, V]) findGE(key K) (x *node[K, V], eq bool) {
	pos, parent := m.find(key)
	if *pos != nil {
		return *pos, true
	}
	if parent == nil {
		return nil, false
	}
	if pos == &parent.left {
		return parent, false
	}
	return m.nextNode(parent, false), false
}

// findLE finds the node x in m with the greatest key k such that k ≤ key.
func (m *Map[K, V]) findLE(key K) (x *node[K, V], eq bool) {
	pos, parent := m.find(key)
	if *pos != nil {
		return *pos, true
	}
	if parent == nil {
		return nil, false
	}
	if pos == &parent.right {
		return parent, false
	}
	// Deleted nodes are detached from the tree, so the parent cannot be deleted
	// there will be no infinite recursion.
	assert(parent.pri != 0)
	return m.prevNode(parent, false), false
}

func (x *node[K, V]) size() int {
	if x == nil {
		return 0
	}
	return x._size
}

func (x *node[K, V]) redoSize() {
	x._size = 1 + x.left.size() + x.right.size()
}

// rotateLeft rotates the subtree rooted at node x.
// turning (x a (y b c)) into (y (x a b) c).
func (m *Map[K, V]) rotateLeft(x *node[K, V]) {
	// p -> (x a (y b c))
	p := x.parent
	y := x.right
	b := y.left

	y.left = x
	x.parent = y
	x.right = b
	if b != nil {
		b.parent = x
	}

	y.parent = p
	if p == nil {
		m.root = y
	} else if p.left == x {
		p.left = y
	} else if p.right == x {
		p.right = y
	} else {
		// unreachable
		panic("corrupt treap")
	}

	// Recompute sizes bottom-up.
	x.redoSize()
	y.redoSize()
	// parent size doesn't change.
}

// rotateRight rotates the subtree rooted at node y.
// turning (y (x a b) c) into (x a (y b c)).
func (m *Map[K, V]) rotateRight(y *node[K, V]) {
	// p -> (y (x a b) c)
	p := y.parent
	x := y.left
	b := x.right

	x.right = y
	y.parent = x
	y.left = b
	if b != nil {
		b.parent = y
	}

	x.parent = p
	if p == nil {
		m.root = x
	} else if p.left == y {
		p.left = x
	} else if p.right == y {
		p.right = x
	} else {
		// unreachable
		panic("corrupt treap")
	}

	// Recompute sizes bottom-up.
	y.redoSize()
	x.redoSize()
	// parent size doesn't change.
}

// Clear deletes m[k] for all keys in m.
func (m *Map[K, V]) Clear() {
	m.root = nil
	m.gen++
}

// Clone returns a shallow copy of m.
func (m *Map[K, V]) Clone() *Map[K, V] {
	m2 := new(Map[K, V])
	m2.root = m.root.clone(nil)
	return m2
}

func (x *node[K, V]) clone(parent *node[K, V]) *node[K, V] {
	if x == nil {
		return nil
	}
	c := *x
	x2 := &c
	x2.left = x.left.clone(x2)
	x2.right = x.right.clone(x2)
	x2.parent = parent
	return x2
}

// Len returns the number of keys in m.
func (m *Map[K, V]) Len() int { return m.root.size() }

// At returns the key and value at index i.
// It panics if i < 0 or i >= m.Len().
func (m *Map[K, V]) At(i int) (K, V) { return m.root.at(i) }

func (x *node[K, V]) at(i int) (K, V) {
	if x == nil {
		panic("index out of range")
	}
	lsz := x.left.size()
	if i == lsz {
		return x.key, x.val
	}
	if i < lsz {
		return x.left.at(i)
	}
	return x.right.at(i - lsz - 1)
}

// From returns a Range with lower bound lo, inclusive, and no upper bound.
func (m *Map[K, V]) From(lo K) Range[K, V] {
	return Range[K, V]{m: m, lo: including(lo)}
}

// Above returns a Range with lower bound lo, exclusive, and no upper bound.
func (m *Map[K, V]) Above(lo K) Range[K, V] {
	return Range[K, V]{m: m, lo: excluding(lo)}
}

// To returns a Range with upper bound hi, inclusive, and no lower bound.
func (m *Map[K, V]) To(hi K) Range[K, V] {
	return Range[K, V]{m: m, hi: including(hi)}
}

// Below returns a Range with upper bound hi, exclusive, and no lower bound.
func (m *Map[K, V]) Below(hi K) Range[K, V] {
	return Range[K, V]{m: m, hi: excluding(hi)}
}

// A Range is a subsequence of keys in a [Map].
type Range[K cmp.Ordered, V any] struct {
	m      *Map[K, V]
	lo, hi bound[K]
}

type bound[K any] struct {
	key       K
	present   bool
	inclusive bool
}

func including[K any](k K) bound[K] {
	return bound[K]{k, true, true}
}

func excluding[K any](k K) bound[K] {
	return bound[K]{k, true, false}
}

func (r Range[K, V]) inHi(k K) bool {
	if !r.hi.present {
		return true
	}
	if r.hi.inclusive {
		return cmp.Compare(k, r.hi.key) <= 0
	}
	return cmp.Compare(k, r.hi.key) < 0
}

func (r Range[K, V]) inLo(k K) bool {
	if !r.lo.present {
		return true
	}
	if r.lo.inclusive {
		return cmp.Compare(k, r.lo.key) >= 0
	}
	return cmp.Compare(k, r.lo.key) > 0
}

// To returns a Range with upper bound hi, inclusive and the same lower bound
// as r.
// It panics if r already has an upper bound.
func (r Range[K, V]) To(hi K) Range[K, V] {
	if r.hi.present {
		panic("range already has an upper bound")
	}
	r.hi = including(hi)
	return r
}

// Below returns a Range with upper bound hi, exclusive and the same lower bound
// as r.
// It panics if r already has an upper bound.
func (r Range[K, V]) Below(hi K) Range[K, V] {
	if r.hi.present {
		panic("range already has an upper bound")
	}
	r.hi = excluding(hi)
	return r
}

// Min returns the minimum key from r's underlying map that is in r and true.
// If m is empty, the second return value is false.
func (r Range[K, V]) Min() (K, bool) {
	if x := r.minNode(); x != nil {
		return x.key, true
	}
	return *new(K), false
}

// minNode returns the node with the smallest key in r,
// or nil if r is empty.
func (r Range[K, V]) minNode() *node[K, V] {
	x := r.m.root
	if x == nil {
		return nil
	}
	if !r.lo.present {
		x = x.minNode()
		if r.inHi(x.key) {
			return x
		}
		return nil
	}
	n, eq := r.m.findGE(r.lo.key)
	if eq && !r.lo.inclusive {
		n = r.m.nextNode(n, false)
	}
	if n == nil || !r.inHi(n.key) {
		return nil
	}
	return n
}

// Max returns the maximum key from r's underlying map that is in r and true.
// If m is empty, the second return value is false.
func (r Range[K, V]) Max() (K, bool) {
	if x := r.maxNode(); x != nil {
		return x.key, true
	}
	return *new(K), false
}

// maxNode returns the node with the largest key in r,
// or nil if r is empty.
func (r Range[K, V]) maxNode() *node[K, V] {
	x := r.m.root
	if x == nil {
		return nil
	}
	if !r.hi.present {
		x = x.maxNode()
		if r.inLo(x.key) {
			return x
		}
		return nil
	}
	n, eq := r.m.findLE(r.hi.key)
	if eq && !r.hi.inclusive {
		n = r.m.prevNode(n, false)
	}
	if n == nil || !r.inLo(n.key) {
		return nil
	}
	return n
}

// Clear deletes all the entries in r from r's underlying map.
func (r Range[K, V]) Clear() {
	r.m.deleteRange(r.lo, r.hi)
	r.m.gen++
}

// All returns an iterator over r's underlying map from smallest to largest key in r.
// See [Map.All] for the guarantee provided if m is modified during the iteration.
func (r Range[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		m := r.m
		x := m.root
		if x == nil {
			return
		}
		if !r.lo.present {
			x = x.minNode()
		} else {
			n, eq := m.findGE(r.lo.key)
			if eq && !r.lo.inclusive {
				n = m.nextNode(n, false)
			}
			x = n
		}
		gen := m.gen
		for x != nil && r.inHi(x.key) && yield(x.key, x.val) {
			x = m.nextNode(x, gen != m.gen)
			gen = m.gen
		}
	}
}

// Backward returns an iterator over r's underlying map from largest to smallest key in r.
// See [Map.All] for the guarantee provided if m is modified during the iteration.
func (r Range[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		m := r.m
		x := m.root
		if x == nil {
			return
		}
		if !r.hi.present {
			x = x.maxNode()
		} else {
			n, eq := m.findLE(r.hi.key)
			if eq && !r.hi.inclusive {
				n = m.prevNode(n, false)
			}
			x = n
		}
		gen := m.gen
		for x != nil && r.inLo(x.key) && yield(x.key, x.val) {
			x = m.prevNode(x, gen != m.gen)
			gen = m.gen
		}
	}
}

func assert(b bool) {
	if !b {
		panic("assertion failed")
	}
}
