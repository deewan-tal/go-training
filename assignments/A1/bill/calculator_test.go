package bill

import "testing"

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

			if got != tt.expected {
				t.Errorf("expected %+v, got %+v", tt.expected, got)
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
