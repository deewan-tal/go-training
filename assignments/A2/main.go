package main

import (
	"bufio"
	"cdr/cdr"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	file, err := os.Open("data/cdrs.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	var cdrs []cdr.CDR

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.Split(line, ",")
		if len(parts) != 4 {
			continue
		}

		id := parts[0]
		caller := parts[1]
		callee := parts[2]
		duration, err := strconv.Atoi(parts[3])
		if err != nil {
			continue
		}

		record := cdr.CDR{
			ID:       id,
			Caller:   caller,
			Callee:   callee,
			Duration: duration,
		}

		cdrs = append(cdrs, record)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	summary, err := cdr.Process(ctx, cdrs, 3)
	if err != nil {
		fmt.Printf("Processing failed: %v\n", err)
	}
	fmt.Printf("Final Summary: %+v\n", summary)
}
