package cdr

import (
	"context"
	"testing"
	"time"
)

func TestProcessCDR(t *testing.T) {
	tests := []struct {
		name          string
		duration      int
		wantShortCall int
		wantLongCall  int
	}{
		{
			name:          "long call",
			duration:      120,
			wantShortCall: 0,
			wantLongCall:  1,
		},
		{
			name:          "short call",
			duration:      60,
			wantShortCall: 1,
			wantLongCall:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			cdr := CDR{
				ID:       "1",
				Caller:   "9876543210",
				Callee:   "9876543211",
				Duration: tt.duration,
			}

			got, err := processCDR(ctx, cdr)

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if got.TotalRecords != 1 {
				t.Errorf("expected TotalRecords=1, got %d", got.TotalRecords)
			}

			if got.TotalDuration != tt.duration {
				t.Errorf("expected TotalDuration=%d, got %d",
					tt.duration, got.TotalDuration)
			}

			if got.ShortCalls != tt.wantShortCall {
				t.Errorf("expected ShortCalls=%d, got %d",
					tt.wantShortCall, got.ShortCalls)
			}

			if got.LongCalls != tt.wantLongCall {
				t.Errorf("expected LongCalls=%d, got %d",
					tt.wantLongCall, got.LongCalls)
			}
		})
	}
}

func TestProcessCDRCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cdr := CDR{
		ID:       "1",
		Caller:   "9876543210",
		Callee:   "9876543211",
		Duration: 120,
	}

	_, err := processCDR(ctx, cdr)

	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestProcess(t *testing.T) {
	ctx := context.Background()

	cdrs := []CDR{
		{ID: "1", Caller: "111", Callee: "222", Duration: 120},
		{ID: "2", Caller: "333", Callee: "444", Duration: 60},
		{ID: "3", Caller: "555", Callee: "666", Duration: 180},
	}

	got, err := Process(ctx, cdrs, 3)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.TotalRecords != 3 {
		t.Errorf("expected TotalRecords=3, got %d", got.TotalRecords)
	}

	if got.TotalDuration != 360 {
		t.Errorf("expected TotalDuration=360, got %d", got.TotalDuration)
	}

	if got.ShortCalls != 1 {
		t.Errorf("expected ShortCalls=1, got %d", got.ShortCalls)
	}

	if got.LongCalls != 2 {
		t.Errorf("expected LongCalls=2, got %d", got.LongCalls)
	}
}

func TestProcessTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	cdrs := []CDR{
		{ID: "1", Caller: "111", Callee: "222", Duration: 120},
		{ID: "2", Caller: "333", Callee: "444", Duration: 60},
		{ID: "3", Caller: "555", Callee: "666", Duration: 180},
		{ID: "4", Caller: "777", Callee: "888", Duration: 30},
		{ID: "5", Caller: "999", Callee: "000", Duration: 240},
		{ID: "6", Caller: "111", Callee: "333", Duration: 90},
	}

	got, err := Process(ctx, cdrs, 3)

	if err != context.DeadlineExceeded {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}

	if got.TotalRecords != 3 {
		t.Errorf("expected TotalRecords=3, got %d", got.TotalRecords)
	}

	if got.TotalDuration != 360 {
		t.Errorf("expected TotalDuration=360, got %d", got.TotalDuration)
	}

	if got.ShortCalls != 1 {
		t.Errorf("expected ShortCalls=1, got %d", got.ShortCalls)
	}

	if got.LongCalls != 2 {
		t.Errorf("expected LongCalls=2, got %d", got.LongCalls)
	}
}
