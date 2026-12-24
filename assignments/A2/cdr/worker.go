package cdr

import (
	"context"
	"fmt"
)

func worker(ctx context.Context, id int, jobs <-chan CDR, results chan<- Summary) {
	fmt.Printf("[WORKER-%d] started\n", id)
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[WORKER-%d] stopped - context cancelled\n", id)
			return

		case cdr, ok := <-jobs:
			if !ok {
				fmt.Printf("[WORKER-%d] stopped - jobs channel closed\n", id)
				return
			}

			fmt.Printf("[WORKER-%d] picked CDR %s\n", id, cdr.ID)

			result, err := processCDR(ctx, cdr)

			if err != nil {
				fmt.Printf("[WORKER-%d] CDR %s failed: %v\n", id, cdr.ID, err)
				return
			}

			fmt.Printf("[WORKER-%d] sending result for CDR %s\n", id, cdr.ID)

			select {
			case results <- result:
				fmt.Printf("[WORKER-%d] result sent for CDR %s\n", id, cdr.ID)

			case <-ctx.Done():
				fmt.Printf("[WORKER-%d] context cancelled while sending result\n", id)
				return
			}
		}
	}
}
