package bill

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	const epsilon = 0.000001
	return math.Abs(a-b) < epsilon
}

func TestCalculateBill(t *testing.T) {
	tests := []struct {
		name     string
		plan     Plan
		usage    Usage
		taxRate  float64
		expected Bill
	}{
		{
			name: "basic plan with no overage",
			plan: Plans["basic"],
			usage: Usage{
				DataGB:    1,
				VoiceMins: 100,
			},
			taxRate: 0.18,
			expected: Bill{
				PlanFee:     299,
				DataCharge:  0,
				VoiceCharge: 0,
				Subtotal:    299,
				Tax:         53.82,
				Total:       352.82,
			},
		},
		{
			name: "basic plan with data overage",
			plan: Plans["basic"],
			usage: Usage{
				DataGB:    5,
				VoiceMins: 100,
			},
			taxRate: 0.18,
			expected: Bill{
				PlanFee:     299,
				DataCharge:  150,
				VoiceCharge: 0,
				Subtotal:    449,
				Tax:         80.82,
				Total:       529.82,
			},
		},
		{
			name: "basic plan with voice overage",
			plan: Plans["basic"],
			usage: Usage{
				DataGB:    1,
				VoiceMins: 500,
			},
			taxRate: 0.18,
			expected: Bill{
				PlanFee:     299,
				DataCharge:  0,
				VoiceCharge: 300,
				Subtotal:    599,
				Tax:         107.82,
				Total:       706.82,
			},
		},
		{
			name: "standard plan with both overages",
			plan: Plans["standard"],
			usage: Usage{
				DataGB:    7,
				VoiceMins: 600,
			},
			taxRate: 0.18,
			expected: Bill{
				PlanFee:     499,
				DataCharge:  80,
				VoiceCharge: 75,
				Subtotal:    654,
				Tax:         117.72,
				Total:       771.72,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateBill(tt.plan, tt.usage, tt.taxRate)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !almostEqual(got.PlanFee, tt.expected.PlanFee) {
				t.Errorf("PlanFee: expected %.2f, got %.2f", tt.expected.PlanFee, got.PlanFee)
			}

			if !almostEqual(got.DataCharge, tt.expected.DataCharge) {
				t.Errorf("DataCharge: expected %.2f, got %.2f", tt.expected.DataCharge, got.DataCharge)
			}

			if !almostEqual(got.VoiceCharge, tt.expected.VoiceCharge) {
				t.Errorf("VoiceCharge: expected %.2f, got %.2f", tt.expected.VoiceCharge, got.VoiceCharge)
			}

			if !almostEqual(got.Subtotal, tt.expected.Subtotal) {
				t.Errorf("Subtotal: expected %.2f, got %.2f", tt.expected.Subtotal, got.Subtotal)
			}

			if !almostEqual(got.Tax, tt.expected.Tax) {
				t.Errorf("Tax: expected %.2f, got %.2f", tt.expected.Tax, got.Tax)
			}

			if !almostEqual(got.Total, tt.expected.Total) {
				t.Errorf("Total: expected %.2f, got %.2f", tt.expected.Total, got.Total)
			}
		})
	}
}

func TestCalculateBillErrors(t *testing.T) {
	tests := []struct {
		name    string
		usage   Usage
		taxRate float64
	}{
		{
			name: "negative data usage",
			usage: Usage{
				DataGB:    -1,
				VoiceMins: 100,
			},
			taxRate: 0.18,
		},
		{
			name: "negative voice usage",
			usage: Usage{
				DataGB:    1,
				VoiceMins: -100,
			},
			taxRate: 0.18,
		},
		{
			name: "negative tax rate",
			usage: Usage{
				DataGB:    1,
				VoiceMins: 100,
			},
			taxRate: -0.18,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CalculateBill(Plans["basic"], tt.usage, tt.taxRate)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}
