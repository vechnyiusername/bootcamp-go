package bootcamp

func SliceGetClone(src []int) []int {
	if src != nil {
		cp := cap(src)
		ln := len(src)
		dst := make([]int, ln, cp)
		copy(dst, src)
		return dst
	} else {
		return nil
	}
}
