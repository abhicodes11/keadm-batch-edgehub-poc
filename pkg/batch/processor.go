package batch

import (
	"fmt"
	"sync"
	"time"

	"github.com/abhicodes11/keadm-batch-edgehub-poc/pkg/config"
	"github.com/abhicodes11/keadm-batch-edgehub-poc/pkg/ssh"
)

// Processor handles batch processing of nodes
type Processor struct {
	config  *config.BatchConfig
	results []*config.NodeResult
	mu      sync.Mutex
}

// NewProcessor creates a new batch processor
func NewProcessor(cfg *config.BatchConfig) *Processor {
	return &Processor{
		config:  cfg,
		results: make([]*config.NodeResult, 0),
	}
}

// Execute runs the batch operation
func (p *Processor) Execute() error {
	fmt.Printf("╔════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║   Batch EdgeHub Control - Proof of Concept            ║\n")
	fmt.Printf("╚════════════════════════════════════════════════════════╝\n\n")

	fmt.Printf("Configuration:\n")
	fmt.Printf("  • Nodes: %d\n", len(p.config.Nodes))
	fmt.Printf("  • Max Parallel: %d\n", p.config.BatchSettings.MaxParallelNodes)
	fmt.Printf("  • Auto Restart: %v\n", p.config.AutoRestart)
	fmt.Printf("  • EdgeHub Setting: %v\n\n", p.config.ConfigUpdates["modules.edgeHub.enable"])

	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	// Process nodes (for PoC, do sequentially for clear output)
	for i, node := range p.config.Nodes {
		fmt.Printf("[%d/%d] Processing Node: %s (%s)\n",
			i+1, len(p.config.Nodes), node.NodeName, node.IP)

		result := p.processNode(node)

		p.mu.Lock()
		p.results = append(p.results, result)
		p.mu.Unlock()

		fmt.Println()
	}

	// Print summary
	p.printSummary()

	return nil
}

// processNode processes a single node
func (p *Processor) processNode(node config.NodeConfig) *config.NodeResult {
	startTime := time.Now()
	result := &config.NodeResult{
		NodeName: node.NodeName,
		Success:  true,
		Steps:    make([]config.StepResult, 0),
	}

	// Step 1: SSH Connection
	step1 := p.sshConnect(node)
	result.Steps = append(result.Steps, step1)
	if !step1.Success {
		result.Success = false
		result.Error = step1.Error
		result.Duration = time.Since(startTime)
		return result
	}

	// Step 2: Execute config-update
	step2 := p.executeConfigUpdate(node)
	result.Steps = append(result.Steps, step2)
	if !step2.Success {
		result.Success = false
		result.Error = step2.Error
		result.Duration = time.Since(startTime)
		return result
	}

	// Step 3: Restart edgecore (if enabled)
	if p.config.AutoRestart {
		step3 := p.restartEdgeCore(node)
		result.Steps = append(result.Steps, step3)
		if !step3.Success {
			result.Success = false
			result.Error = step3.Error
		}
	}

	result.Duration = time.Since(startTime)
	return result
}

// sshConnect simulates SSH connection
func (p *Processor) sshConnect(node config.NodeConfig) config.StepResult {
	fmt.Printf("  [1/3] SSH Connection...")

	executor := ssh.NewExecutor(node.NodeName, node.IP, node.SSHUser)
	err := executor.Connect()

	if err != nil {
		fmt.Printf(" ✗ Failed\n")
		return config.StepResult{
			Name:    "SSH Connect",
			Success: false,
			Error:   err,
		}
	}

	return config.StepResult{
		Name:    "SSH Connect",
		Success: true,
	}
}

// executeConfigUpdate simulates config-update command
func (p *Processor) executeConfigUpdate(node config.NodeConfig) config.StepResult {
	enableValue := p.config.ConfigUpdates["modules.edgeHub.enable"]

	fmt.Printf("  [2/3] Config Update (EdgeHub=%v)...", enableValue)

	executor := ssh.NewExecutor(node.NodeName, node.IP, node.SSHUser)
	cmd := fmt.Sprintf("%s/keadm config-update --set modules.edgeHub.enable=%v",
		p.config.KeadmBinDir, enableValue)

	output, err := executor.ExecuteCommand(cmd)

	if err != nil {
		fmt.Printf(" ✗ Failed\n")
		return config.StepResult{
			Name:    "Config Update",
			Success: false,
			Error:   err,
		}
	}

	fmt.Printf(" ✓ Success\n")
	return config.StepResult{
		Name:    "Config Update",
		Success: true,
		Output:  output,
	}
}

// restartEdgeCore simulates edgecore restart
func (p *Processor) restartEdgeCore(node config.NodeConfig) config.StepResult {
	fmt.Printf("  [3/3] Restart EdgeCore...")

	executor := ssh.NewExecutor(node.NodeName, node.IP, node.SSHUser)
	_, err := executor.ExecuteCommand("systemctl restart edgecore")

	if err != nil {
		fmt.Printf(" ✗ Failed\n")
		return config.StepResult{
			Name:    "Restart EdgeCore",
			Success: false,
			Error:   err,
		}
	}

	fmt.Printf(" ✓ Success\n")
	return config.StepResult{
		Name:    "Restart EdgeCore",
		Success: true,
	}
}

// printSummary prints execution summary
func (p *Processor) printSummary() {
	succeeded := 0
	failed := 0

	for _, result := range p.results {
		if result.Success {
			succeeded++
		} else {
			failed++
		}
	}

	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("Batch Operation Complete\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

	fmt.Printf("Results Summary:\n")
	fmt.Printf("  ✓ Succeeded: %d/%d nodes\n", succeeded, len(p.results))
	if failed > 0 {
		fmt.Printf("  ✗ Failed: %d/%d nodes\n", failed, len(p.results))
	}
	fmt.Println()

	// Show failed nodes if any
	if failed > 0 {
		fmt.Printf("Failed Nodes:\n")
		for _, result := range p.results {
			if !result.Success {
				fmt.Printf("  • %s: %v\n", result.NodeName, result.Error)
			}
		}
		fmt.Println()
	}
}
