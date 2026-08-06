package main

func difference(s1, s2 []string) []string {
	exclude := make(map[string]struct{}, len(s2))

	for _, e := range s2 {
		exclude[e] = struct{}{}
	}

	res := make([]string, 0)
	for _, e := range s1 {
		if _, ok := exclude[e]; !ok {
			res = append(res, e)
		}
	}

	return res
}
