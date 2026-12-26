package set

import (
	"maps"
	"slices"
)

type Set[T comparable] interface {
	Add(item T)
	Delete(item T)
	Exists(item T) bool
	Len() uint
	Clear()
	Union(other Set[T]) Set[T]
	Empty() bool
	Items() []T
	Iterate(startIndex uint, fn func(item T) bool, steps ...uint)
}

type hashSet[T comparable] struct {
	items map[T]struct{}
}

func NewHashSetFromSlice[T comparable](items []T) Set[T] {
	set := NewHashSet[T]()
	for _, item := range items {
		set.Add(item)
	}
	return set
}

func NewHashSet[T comparable]() Set[T] {
	return &hashSet[T]{
		items: make(map[T]struct{}),
	}
}

func (s *hashSet[T]) Add(item T) {
	s.items[item] = struct{}{}
}

func (s *hashSet[T]) Delete(item T) {
	delete(s.items, item)
}

func (s *hashSet[T]) Exists(item T) bool {
	_, exists := s.items[item]
	return exists
}

func (s *hashSet[T]) Len() uint {
	return uint(len(s.items))
}

func (s *hashSet[T]) Clear() {
	s.items = make(map[T]struct{})
}

func (s *hashSet[T]) Union(other Set[T]) Set[T] {
	result := NewHashSet[T]()
	for item := range s.items {
		result.Add(item)
	}
	if other == nil {
		return result
	}
	for _, item := range other.Items() {
		result.Add(item)
	}
	return result
}

func (s *hashSet[T]) Empty() bool {
	return len(s.items) == 0
}

func (s *hashSet[T]) Items() []T {
	return slices.AppendSeq(make([]T, 0, len(s.items)), maps.Keys(s.items))
}

func (s *hashSet[T]) Iterate(startIndex uint, fn func(item T) bool, steps ...uint) {
	keys := s.Items()
	step := uint(1)
	if len(steps) > 0 && steps[0] > 0 {
		step = steps[0]
	}
	for i := startIndex; i < uint(len(keys)); i += step {
		if !fn(keys[i]) {
			break
		}
	}
}
