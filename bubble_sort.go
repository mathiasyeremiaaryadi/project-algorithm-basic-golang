package main

func BubbleSorter(data []int) []int {
	isSwapped := true

	for isSwapped {
		isSwapped = false

		for i := 1; i < len(data); i++ {
			if data[i-1] > data[i] {
				temp := data[i]
				data[i] = data[i-1]
				data[i-1] = temp

				isSwapped = true
			}
		}
	}

	return data
}
