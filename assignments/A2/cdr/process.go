package cdr

import (
	"context"
	"fmt"
	"sync"
)

func Process(ctx context.Context, cdrs []CDR, workerCount int) (Summary, error) {
	fmt.Printf("[PROCESS] starting with %d workers and %d CDRs\n",
		workerCount, len(cdrs))

	jobs := make(chan CDR, 10)
	results := make(chan Summary, 10)

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		workerID := i + 1

		go func() {
			defer wg.Done()
			worker(ctx, workerID, jobs, results)
		}()
	}

	go func() {
		wg.Wait()
		fmt.Println("[PROCESS] all workers finished, closing results")
		close(results)
	}()

	var summary Summary
	done := make(chan struct{})

	go func() {
		summary = aggregate(results)
		close(done)
	}()

	cancelled := false

	for _, cdr := range cdrs {
		fmt.Printf("[PROCESS] sending CDR %s to jobs\n", cdr.ID)

		select {
		case jobs <- cdr:
			fmt.Printf("[PROCESS] CDR %s sent to jobs\n", cdr.ID)

		case <-ctx.Done():
			fmt.Println("[PROCESS] context cancelled while sending jobs")
			cancelled = true
		}

		if cancelled {
			break
		}
	}

	close(jobs)
	fmt.Println("[PROCESS] all CDRs submitted, jobs channel closed")

	<-done

	fmt.Printf("[PROCESS] final summary: %+v\n", summary)

	if ctx.Err() != nil {
		return summary, ctx.Err()
	}
	return summary, nil
}
