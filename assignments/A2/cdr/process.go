package cdr

import (
	"fmt"
	"sync"
)

func Process(cdrs []CDR, workerCount int) Summary {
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
			worker(workerID, jobs, results)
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

	for _, cdr := range cdrs {
		fmt.Printf("[PROCESS] sending CDR %s to jobs\n", cdr.ID)
		jobs <- cdr
	}

	close(jobs)
	fmt.Println("[PROCESS] all CDRs submitted, jobs channel closed")

	<-done

	fmt.Printf("[PROCESS] final summary: %+v\n", summary)
	return summary
}
