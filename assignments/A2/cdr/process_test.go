package cdr

import (
	"context"
	"testing"
)

func TestProcessCDR(t *testing.T) {
	ctx := context.Background()

	cdr := CDR{
		ID:       "1",
		Caller:   "9876543210",
		Callee:   "9876543211",
		Duration: 120,
	}

	got, err := processCDR(ctx, cdr)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.TotalRecords != 1 {
		t.Errorf("expected TotalRecords=1, got %d", got.TotalRecords)
	}

	if got.TotalDuration != 120 {
		t.Errorf("expected TotalDuration=120, got %d", got.TotalDuration)
	}

	if got.ShortCalls != 0 {
		t.Errorf("expected ShortCalls=0, got %d", got.ShortCalls)
	}

	if got.LongCalls != 1 {
		t.Errorf("expected LongCalls=1, got %d", got.LongCalls)
	}
}
