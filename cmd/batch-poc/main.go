package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/abhicodes11/keadm-batch-edgehub-poc/pkg/batch"
	"github.com/abhicodes11/keadm-batch-edgehub-poc/pkg/config"
)

func main() {
	configFile := flag.String("config", "", "Path to batch configuration file")
	flag.Parse()

	if *configFile == "" {
		fmt.Fprintf(os.Stderr, "Error: --config flag is required\n\n")
		fmt.Fprintf(os.Stderr, "Usage: batch-poc --config <config-file>\n")
		fmt.Fprintf(os.Stderr, "Example: batch-poc --config examples/disable-edgehub.yaml\n")
		os.Exit(1)
	}

	// Parse configuration
	cfg, err := config.ParseConfig(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing config: %v\n", err)
		os.Exit(1)
	}

	// Create and execute batch processor
	processor := batch.NewProcessor(cfg)
	if err := processor.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing batch: %v\n", err)
		os.Exit(1)
	}
}
