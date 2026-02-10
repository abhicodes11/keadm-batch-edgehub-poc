package config

import "time"

// BatchConfig represents the batch configuration file
type BatchConfig struct {
	APIVersion     string                    `yaml:"apiVersion"`
	Kind           string                    `yaml:"kind"`
	Nodes          []NodeConfig              `yaml:"nodes"`
	ConfigUpdates  map[string]interface{}    `yaml:"configUpdates"`
	KeadmBinDir    string                    `yaml:"keadmBinDir"`
	AutoRestart    bool                      `yaml:"autoRestart"`
	BatchSettings  BatchSettings             `yaml:"batchSettings"`
}

// NodeConfig represents configuration for a single edge node
type NodeConfig struct {
	NodeName   string `yaml:"nodeName"`
	IP         string `yaml:"ip"`
	SSHPort    int    `yaml:"sshPort"`
	SSHUser    string `yaml:"sshUser"`
	SSHKeyPath string `yaml:"sshKeyPath"`
}

// BatchSettings controls batch execution behavior
type BatchSettings struct {
	MaxParallelNodes int           `yaml:"maxParallelNodes"`
	Timeout          time.Duration `yaml:"timeout"`
	ContinueOnError  bool          `yaml:"continueOnError"`
}

// NodeResult represents the result of processing a single node
type NodeResult struct {
	NodeName string
	Success  bool
	Error    error
	Duration time.Duration
	Steps    []StepResult
}

// StepResult represents result of a single step (SSH, config-update, restart)
type StepResult struct {
	Name     string
	Success  bool
	Output   string
	Error    error
	Duration time.Duration
}
