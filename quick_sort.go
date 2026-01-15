package main

func QuickSorter(data []int, below int, upper int) []int {
	if below < upper {
		part := partition(data, below, upper)
		QuickSorter(data, below, part-1)
		QuickSorter(data, part+1, upper)
	}

	return data
}

func partition(data []int, below int, upper int) int {
	pivot := data[upper]
	i := below

	for j := below; j < upper; j++ {
		if data[j] <= pivot {
			data[i], data[j] = data[j], data[i]
			i++
		}

	}

	data[i], data[upper] = data[upper], data[i]
	return i
}
