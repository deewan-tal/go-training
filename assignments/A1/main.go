package main

import (
	"flag"
	"fmt"
	"os"

	"usage-bill/bill"
)

func main() {
	fmt.Println("Usage Bill Calculator")

	planName := flag.String("plan", "", "plan name")
	data := flag.Float64("data", 0, "data usage in GB")
	voice := flag.Float64("voice", 0, "voice usage in minutes")
	tax := flag.Float64("tax", 18, "tax percentage")

	flag.Parse()

	plan, ok := bill.Plans[*planName]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown plan: %s\n", *planName)
		os.Exit(1)
	}

	usage := bill.Usage{
		DataGB:    *data,
		VoiceMins: *voice,
	}

	taxRate := *tax / 100

	result, err := bill.CalculateBill(plan, usage, taxRate)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("Bill: %+v\n", result)

	fmt.Println("Usage Bill")
	fmt.Println("-----------")
	fmt.Printf("Plan: %s\n\n", plan.Name)

	fmt.Printf("Plan fee:     ₹%.2f\n", result.PlanFee)
	fmt.Printf("Data charge:  ₹%.2f\n", result.DataCharge)
	fmt.Printf("Voice charge: ₹%.2f\n", result.VoiceCharge)
	fmt.Printf("Subtotal:     ₹%.2f\n", result.Subtotal)
	fmt.Printf("Tax (%.0f%%):  ₹%.2f\n", *tax, result.Tax)
	fmt.Println("-----------------------")
	fmt.Printf("Total:        ₹%.2f\n", result.Total)
}
