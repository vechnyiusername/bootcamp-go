package bootcamp

func MissingNumber(arr []int) int {
	MergeSort := func(arr []int) {
		var _MergeSort func(arr *[]int) []int
		var Merge func(left, right []int, arr *[]int)
		Merge = func(arr1, arr2 []int, arr *[]int) {
			slc := []int{}
			var i, j int = 0, 0
			for i < len(arr1) || j < len(arr2) {
				if i == len(arr1) {
					slc = append(slc, arr2[j])
					j++
					continue
				}
				if j == len(arr2) {
					slc = append(slc, arr1[i])
					i++
					continue
				}
				if arr1[i] <= arr2[j] {
					slc = append(slc, arr1[i])
					i++
				} else {
					slc = append(slc, arr2[j])
					j++
				}
			}
			*arr = slc
		}
		_MergeSort = func(arr *[]int) []int {
			if len(*arr) <= 1 {
				return *arr
			}
			mid := len(*arr) / 2
			var left, right []int = (*arr)[:mid], (*arr)[mid:]
			_, _ = left, right
			_MergeSort(&left)
			_MergeSort(&right)
			Merge(left, right, arr)
			return *arr
		}

		sortedArr := []int{}
		for _, v := range arr {
			sortedArr = append(sortedArr, v)
		}
		_MergeSort(&sortedArr)
		for i := range arr {
			arr[i] = sortedArr[i]
		}
	}
	val := 1
	MergeSort(arr)
	for _, el := range arr {
		if el == val {
			val++
		}
	}
	return val
}
