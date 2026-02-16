package bootcamp

func SliceClone(src, dst *[]int) {
	if src != nil && dst != nil {
		cp := cap(*src)
		ln := len(*src)
		*dst = make([]int, ln, cp)
		copy(*dst, *src)
	} else {
		src = src
		dst = dst
	}
}
