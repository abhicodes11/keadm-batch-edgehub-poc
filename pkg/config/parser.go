package config

import (
	"fmt"
	"os"
	"time"
	"gopkg.in/yaml.v3"
)

// ParseConfig reads and parses the batch configuration file
func ParseConfig(filepath string) (*BatchConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config BatchConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Set defaults
	if config.KeadmBinDir == "" {
		config.KeadmBinDir = "/usr/local/bin"
	}

	if config.BatchSettings.MaxParallelNodes == 0 {
		config.BatchSettings.MaxParallelNodes = 3
	}

	if config.BatchSettings.Timeout == 0 {
		config.BatchSettings.Timeout = 60 * time.Second
	}

	// Validate
	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// validateConfig performs validation on the parsed config
func validateConfig(config *BatchConfig) error {
	if len(config.Nodes) == 0 {
		return fmt.Errorf("no nodes specified in configuration")
	}

	if len(config.ConfigUpdates) == 0 {
		return fmt.Errorf("no config updates specified")
	}

	// Validate each node
	for i, node := range config.Nodes {
		if node.NodeName == "" {
			return fmt.Errorf("node %d: nodeName is required", i)
		}
		if node.IP == "" {
			return fmt.Errorf("node %s: ip is required", node.NodeName)
		}
		if node.SSHPort == 0 {
			config.Nodes[i].SSHPort = 22 // Default SSH port
		}
		if node.SSHUser == "" {
			return fmt.Errorf("node %s: sshUser is required", node.NodeName)
		}
	}

	return nil
}
