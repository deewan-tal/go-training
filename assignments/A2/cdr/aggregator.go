package cdr

import "fmt"

func aggregate(results <-chan Summary) Summary {
	var total Summary

	fmt.Println("[AGGREGATE] started")

	for result := range results {
		total.TotalRecords += result.TotalRecords
		total.TotalDuration += result.TotalDuration
		total.ShortCalls += result.ShortCalls
		total.LongCalls += result.LongCalls
	}

	fmt.Printf("[AGGREGATE] finished: %+v\n", total)

	return total
}
