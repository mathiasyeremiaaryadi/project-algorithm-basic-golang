package main

func MergeSorter(data []int) []int {
	if len(data) < 2 {
		return data
	}

	mid := len(data) / 2
	left := MergeSorter(data[:mid])
	right := MergeSorter(data[mid:])
	return merge(left, right)
}

func merge(left, right []int) []int {
	result := make([]int, len(left)+len(right), len(left)+len(right))
	i, j := 0, 0

	for k := 0; k < len(result); k++ {
		if i > len(left)-1 && j <= len(right)-1 {
			result[k] = right[j]
			j++
		} else if j > len(right)-1 && i <= len(left)-1 {
			result[k] = left[i]
			i++
		} else if left[i] <= right[j] {
			result[k] = left[i]
			i++
		} else {
			result[k] = right[j]
			j++
		}
	}

	return result
}
