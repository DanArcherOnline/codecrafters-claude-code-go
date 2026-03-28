package main

import (
	"context"
	"flag"
	"fmt"
	"os"
)

func main() {
	prompt := parsePrompt()

	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := run(context.Background(), cfg, prompt); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parsePrompt() string {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to the LLM")
	flag.Parse()

	if prompt == "" {
		fmt.Fprintln(os.Stderr, "flag -p is required")
		os.Exit(1)
	}

	return prompt
}
