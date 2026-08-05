package main

func intersect(s1, s2 []int) (bool, []int) {
	m := make(map[int]struct{}, len(s1))

	for _, e := range s1 {
		m[e] = struct{}{}
	}

	res := make([]int, 0)
	for _, e := range s2 {
		if _, ok := m[e]; ok {
			res = append(res, e)
			delete(m, e)
		}
	}

	if len(res) != 0 {
		return true, res
	} else {
		return false, res
	}
}
