package main

import (
	"fmt"
)

func main() {
	// Example sorted array for testing
	arr := []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19}

	// Test binary search
	target := 7
	index := BinarySearch(arr, target)
	fmt.Printf("BinarySearch: %d found at index %d\n", target, index)

	// Test recursive binary search
	recursiveIndex := BinarySearchRecursive(arr, target, 0, len(arr)-1)
	fmt.Printf("BinarySearchRecursive: %d found at index %d\n", target, recursiveIndex)

	// Test find insert position
	insertTarget := 8
	insertPos := FindInsertPosition(arr, insertTarget)
	fmt.Printf("FindInsertPosition: %d should be inserted at index %d\n", insertTarget, insertPos)
}
// BinarySearch performs a standard binary search to find the target in the sorted array.
// Returns the index of the target if found, or -1 if not found.
func BinarySearch(arr []int, target int) int {
	checkedIdx := make(map[int]bool)
	if len(arr) == 0 {
		return -1
	}
	idx := len(arr) / 2
	for {
		if checkedIdx[idx] {
			// repeated check, stuck between
			return -1
		}
		if idx < 0 {
			idx = 0
		}
		if arr[idx] == target {
			return idx
		}
		if idx <= 0 || idx >= len(arr)-1 {
			return -1 // Not found
		}
		checkedIdx[idx] = true
		// if the element is larger, we need to go to the LEFT
		if arr[idx] > target {
			// to the left
			idx = idx - (len(arr)-idx)/2
		} else {
			// to the right
			idx = idx + (len(arr)-idx)/2
		}
	}
}

// BinarySearchRecursive performs binary search using recursion.
// Returns the index of the target if found, or -1 if not found.
func BinarySearchRecursive(arr []int, target int, left int, right int) int {
	if len(arr) == 0 {
		return -1
	}
	if left == right {
		if arr[left] == target {
			return left
		}
		return -1
	}
	idx := ((right - left) / 2)
	switch target {
	case arr[idx]:
		return idx
	case arr[left]:
		return left
	case arr[right]:
		return right
	default:
		if target > arr[right] || target < arr[left] {
			return -1
		}
	}
	if target < arr[idx] {
		// to the left
		return BinarySearchRecursive(arr, target, left+1, idx-1)
	} else {
		// to the right
		return BinarySearchRecursive(arr, target, idx+1, right-1)
	}
}

// FindInsertPosition returns the index where the target should be inserted
// to maintain the sorted order of the array.
func FindInsertPosition(arr []int, target int) int {
	if len(arr) < 1 || arr[0] >= target {
		return 0
	}
	if arr[len(arr)-1] < target {
		return len(arr)
	}
	if arr[len(arr)-1] == target {
		return len(arr) - 1
	}
	idx := len(arr) / 2
	for {
		if idx < 0 {
			idx = 0
		}
		if arr[idx] >= target {
			return idx
		}
		if idx <= 0 || idx >= len(arr)-1 {
			return -1 // Not found
		}
		// if the element is larger, we need to go to the LEFT
		if arr[idx] > target {
			// to the left
			idx = idx - (len(arr)-idx)/2
		} else {
			// to the right
			idx = idx + (len(arr)-idx)/2
		}
	}
}
