package bill

type Plan struct {
	Name            string
	MonthlyFee      float64
	IncludedDataGB  float64
	DataRate        float64
	IncludedMinutes float64
	VoiceRate       float64
}

type Usage struct {
	DataGB    float64
	VoiceMins float64
}

type Bill struct {
	PlanFee     float64
	DataCharge  float64
	VoiceCharge float64
	Subtotal    float64
	Tax         float64
	Total       float64
}
