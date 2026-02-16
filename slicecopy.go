package bootcamp

func SliceCopy(dst, src []int) {
	if src != nil && dst != nil {
		var swap []int = dst
		copy(dst, src)
		copy(src, swap)
	} else {
		src = src
		dst = dst
	}
}
