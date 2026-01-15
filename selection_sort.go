package main

func SelectionSorter(data []int) []int {
	for i := 0; i < len(data)-1; i++ {
		min := i
		for j := i + 1; j < len(data); j++ {
			if data[j] < data[min] {
				min = j
			}
		}

		swap(data, i, min)
	}

	return data
}

func swap(data []int, i, j int) {
	temp := data[j]
	data[j] = data[i]
	data[i] = temp
}
