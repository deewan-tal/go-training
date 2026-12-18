package cdr

func produce(jobs chan<- CDR, cdrs []CDR) {
	for _, cdr := range cdrs {
		jobs <- cdr
	}

	close(jobs)
}
