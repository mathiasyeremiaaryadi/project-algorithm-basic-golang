package main

import "fmt"

func main() {
	data := []int{31, 13, 12, 4, 18, 16, 7, 2, 3, 0, 10}
	fmt.Println("Original data: ", data)
	fmt.Println("Bubble sort: ", BubbleSorter(data))
	fmt.Println("Selection sort: ", SelectionSorter(data))
	fmt.Println("Insertion sort: ", InsertionSorter(data))
	fmt.Println("Merge sort: ", MergeSorter(data))
	fmt.Println("Quick sort: ", QuickSorter(data, 0, len(data)-1))

	fmt.Println("Linear Search for 7: ", LinearSearch(data, 7))
	fmt.Println("Binary Search for 7: ", BinarySearch(BubbleSorter(data), 7, 0, len(data)-1))
	fmt.Println("Interpolation Search for 7: ", InterpolationSearch(BubbleSorter(data), 7, 0, len(data)-1))
}
