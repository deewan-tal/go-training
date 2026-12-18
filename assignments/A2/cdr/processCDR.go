package cdr

import "fmt"

func processCDR(cdr CDR) Summary {
	fmt.Printf("[PROCESSCDR] CDR %s started (Caller=%s, Callee=%s, Duration=%d)\n",
		cdr.ID, cdr.Caller, cdr.Callee, cdr.Duration)

	result := Summary{
		TotalRecords:  1,
		TotalDuration: cdr.Duration,
		ShortCalls:    0,
		LongCalls:     0,
	}

	if cdr.Duration <= 60 {
		result.ShortCalls = 1
	} else {
		result.LongCalls = 1
	}

	fmt.Printf("[PROCESSCDR] CDR %s finished\n", cdr.ID)

	return result
}
