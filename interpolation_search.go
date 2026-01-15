package main

func InterpolationSearch(data []int, target int, low int, high int) bool {
	if high >= low {
		mid := low + (high-low)*(target-data[low])/(data[high]-data[low])

		if data[mid] == target {
			return true
		}

		if data[mid] > target {
			return InterpolationSearch(data, target, low, mid-1)
		}

		return InterpolationSearch(data, target, mid+1, high)
	}

	return false
}
