package main

type Stream[T Displayable] interface {
	Items() []T
	Filter(func(T) bool) Stream[T]
	Map(func(T) T) Stream[T]
	Max(func(T, T) bool) (T, bool)
	Reduce(func(T, T) T, T) T
	Distinct() Stream[T]
}

type StreamImpl[T Displayable] struct {
	data []T
}

func (s StreamImpl[T]) Items() []T {
	return s.data
}

func (s StreamImpl[T]) Filter(predicate func(T) bool) Stream[T] {
	var filtered []T

	for _, item := range s.data {
		if predicate(item) {
			filtered = append(filtered, item)
		}
	}

	return StreamImpl[T]{data: filtered}
}

func (s StreamImpl[T]) Map(mapper func(T) T) Stream[T] {
	mapped := make([]T, len(s.data))

	for i, item := range s.data {
		mapped[i] = mapper(item)
	}

	return StreamImpl[T]{data: mapped}
}

func (s StreamImpl[T]) Max(comparator func(T, T) bool) (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}

	maxItem := s.data[0]

	for _, item := range s.data[1:] {
		if comparator(item, maxItem) {
			maxItem = item
		}
	}

	return maxItem, true
}

func (s StreamImpl[T]) Reduce(reducer func(T, T) T, initial T) T {
	result := initial

	for _, item := range s.data {
		result = reducer(result, item)
	}

	return result
}

func (s StreamImpl[T]) Distinct() Stream[T] {
	seen := make(map[string]bool)
	var distinct []T

	for _, item := range s.data {
		key := item.display()
		if !seen[key] {
			seen[key] = true
			distinct = append(distinct, item)
		}
	}

	return StreamImpl[T]{data: distinct}
}

func CreateStream[T Displayable](items []T) Stream[T] {
	storedItems := make([]T, len(items))
	copy(storedItems, items)
	return StreamImpl[T]{data: storedItems}
}
