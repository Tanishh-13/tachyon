package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/Tanishh-13/tachyon/internal/event"
	"github.com/Tanishh-13/tachyon/internal/generator"
)

func main() {
	fmt.Println("Starting Tachyon Event Generator...")

	gen := generator.New()

	const totalEvents = 1000

	events := make([]event.Event, 0, totalEvents)

	for i := 0; i < totalEvents; i++ {
		event, err := gen.Generate()
		if err != nil {
			fmt.Printf("Error generating event: %v\n", err)
			os.Exit(1)
		}

		events = append(events, event)
	}

	data, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		fmt.Printf("Error serializing events: %v\n", err)
		os.Exit(1)
	}

	err = os.WriteFile("events.json", data, 0644)
	if err != nil {
		fmt.Printf("Error writing events: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated %d events.\n", totalEvents)
	fmt.Println("Output: events.json")
}