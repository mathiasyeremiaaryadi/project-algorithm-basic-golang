package main

func BinarySearch(data []int, target int, low int, high int) bool {
	mid := (high - low) / 2

	if high >= low {
		if data[mid] == target {
			return true
		}

		if data[mid] > target {
			return BinarySearch(data, target, low, mid-1)
		}

		return BinarySearch(data, target, mid+1, high)
	}

	return false
}
