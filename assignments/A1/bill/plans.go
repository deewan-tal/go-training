package bill

var Plans = map[string]Plan{
	"basic": {
		Name:            "Basic",
		MonthlyFee:      299,
		IncludedDataGB:  2,
		DataRate:        50,
		IncludedMinutes: 200,
		VoiceRate:       1,
	},
	"standard": {
		Name:            "Standard",
		MonthlyFee:      499,
		IncludedDataGB:  5,
		DataRate:        40,
		IncludedMinutes: 500,
		VoiceRate:       0.75,
	},
	"premium": {
		Name:            "Premium",
		MonthlyFee:      799,
		IncludedDataGB:  10,
		DataRate:        25,
		IncludedMinutes: 1000,
		VoiceRate:       0.50,
	},
}
