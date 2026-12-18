package cdr

import "fmt"

func worker(id int, jobs <-chan CDR, results chan<- Summary) {
	fmt.Printf("[WORKER-%d] started\n", id)
	for cdr := range jobs {
		fmt.Printf("[WORKER-%d] picked CDR %s\n", id, cdr.ID)
		result := processCDR(cdr)
		fmt.Printf("[WORKER-%d] sending result for CDR %s\n", id, cdr.ID)
		results <- result
	}
	fmt.Printf("[WORKER-%d] stopped - jobs channel closed\n", id)
}
