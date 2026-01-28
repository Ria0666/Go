//go:build !solution

package hotelbusiness

type Guest struct {
	CheckInDate  int
	CheckOutDate int
}

type Load struct {
	StartDate  int
	GuestCount int
}

func insertionSortInts(a []int) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

func ComputeLoad(guests []Guest) []Load {
	if len(guests) == 0 {
		return nil
	}

	mapDelta := make(map[int]int)
	for _, g := range guests {
		mapDelta[g.CheckInDate]++
		mapDelta[g.CheckOutDate]--
	}

	days := make([]int, 0, len(mapDelta))
	for d, v := range mapDelta {
		if v != 0 {
			days = append(days, d)
		}
	}
	insertionSortInts(days)

	count := 0
	result := make([]Load, 0, len(days))
	for _, d := range days {
		count += mapDelta[d]
		result = append(result, Load{StartDate: d, GuestCount: count})
	}
	return result
}
