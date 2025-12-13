package utils

import "slices"

// Find is a generic helper function to find the first element in a slice
// that satisfies a given predicate function.
func Find[T any](slice []T, predicate func(T) bool) (T, bool) {
	for _, item := range slice {
		if predicate(item) {
			return item, true // Return the element and true (found)
		}
	}
	var zero T         // Zero value of type T
	return zero, false // Return zero value and false (not found)
}

// Map transforms a slice of type A into a slice of type B
// using the provided transformation function f.
func Map[A, B any](arr []A, f func(A) B) []B {
	newArr := make([]B, 0, len(arr))
	for _, a := range arr {
		newArr = append(newArr, f(a))
	}
	return newArr
}

func Filter[T any](arr []T, predicate func(T) bool) []T {
	return slices.DeleteFunc(arr, func(item T) bool {
		return !predicate(item)
	})
}
