func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	} 

	m1 := make(map[string]int)
	m2 := make(map[string]int)

	for i := 0; i < len(s) ; i++ {
		m1[string(s[i])] ++
		m2[string(t[i])] ++
	}

	fmt.Println(m1)
	fmt.Println(m2)

	valid := true
	for i, _ := range m1 {
		if m1[i] != m2[i]{
			valid = false
			break
		}
	}

	return valid
}
