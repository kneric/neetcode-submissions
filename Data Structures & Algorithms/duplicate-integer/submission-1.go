func hasDuplicate(nums []int) bool {
    m := make(map[int]int)
	dupes := false

	for _, n := range nums{
		m[n] ++
		_, sum := m[n]
		
		if sum && m[n] >= 2 {
			dupes = true
			break
		}
	}

	return dupes
}
