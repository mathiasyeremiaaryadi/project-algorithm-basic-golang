package main

func InsertionSorter(data []int) []int {
	for i := 1; i < len(data); i++ {
		j := i
		for j > 0 {
			if data[j-1] > data[j] {
				data[j-1], data[j] = data[j], data[j-1]
			}
			j--
		}
	}

	return data
}
