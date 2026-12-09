package bill

import "fmt"

func CalculateBill(plan Plan, usage Usage, taxRate float64) (Bill, error) {
	if usage.DataGB < 0 {
		return Bill{}, fmt.Errorf("data usage cannot be negative")
	}

	if usage.VoiceMins < 0 {
		return Bill{}, fmt.Errorf("voice usage cannot be negative")
	}

	if taxRate < 0 {
		return Bill{}, fmt.Errorf("tax rate cannot be negative")
	}

	dataOverage := usage.DataGB - plan.IncludedDataGB
	if dataOverage < 0 {
		dataOverage = 0
	}

	voiceOverage := usage.VoiceMins - plan.IncludedMinutes
	if voiceOverage < 0 {
		voiceOverage = 0
	}

	dataCharge := dataOverage * plan.DataRate
	voiceCharge := voiceOverage * plan.VoiceRate

	subtotal := plan.MonthlyFee + dataCharge + voiceCharge
	tax := subtotal * taxRate
	total := subtotal + tax

	return Bill{
		PlanFee:     plan.MonthlyFee,
		DataCharge:  dataCharge,
		VoiceCharge: voiceCharge,
		Subtotal:    subtotal,
		Tax:         tax,
		Total:       total,
	}, nil
}
