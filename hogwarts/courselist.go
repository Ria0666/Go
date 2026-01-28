//go:build !solution

package hogwarts

func GetCourseList(prereqs map[string][]string) []string {

	stateMap := make(map[string]int)
	for c, deps := range prereqs {
		if _, ok := stateMap[c]; !ok {
			stateMap[c] = 0
		}
		for _, d := range deps {
			if _, ok := stateMap[d]; !ok {
				stateMap[d] = 0
			}
		}
	}

	order := make([]string, 0, len(stateMap))

	var dfs func(string)
	dfs = func(c string) {
		if stateMap[c] == 1 {
			panic("cyclic dependency")
		}
		if stateMap[c] == 2 {
			return
		}
		stateMap[c] = 1
		for _, p := range prereqs[c] {
			dfs(p)
		}
		stateMap[c] = 2
		order = append(order, c)
	}

	for c := range stateMap {
		if stateMap[c] == 0 {
			dfs(c)
		}
	}
	return order
}
