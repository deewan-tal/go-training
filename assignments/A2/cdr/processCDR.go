package cdr

import (
	"context"
	"fmt"
	"time"
)

func processCDR(ctx context.Context, cdr CDR) (Summary, error) {
	fmt.Printf("[PROCESSCDR] CDR %s started (Caller=%s, Callee=%s, Duration=%d)\n",
		cdr.ID, cdr.Caller, cdr.Callee, cdr.Duration)

	select {
	case <-time.After(1 * time.Second):
		// processing finished

	case <-ctx.Done():
		fmt.Printf("[PROCESSCDR] CDR %s cancelled\n", cdr.ID)
		return Summary{}, ctx.Err()
	}

	var summary Summary

	summary.TotalRecords = 1
	summary.TotalDuration = cdr.Duration

	if cdr.Duration <= 60 {
		summary.ShortCalls = 1
	} else {
		summary.LongCalls = 1
	}

	fmt.Printf("[PROCESSCDR] CDR %s finished\n", cdr.ID)

	return summary, nil
}
