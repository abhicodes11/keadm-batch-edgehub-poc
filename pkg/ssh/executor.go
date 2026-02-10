package ssh

import (
	"fmt"
	"time"
)

// Executor handles SSH command execution (SIMULATED for PoC)
type Executor struct {
	node string
	ip   string
	user string
}

// NewExecutor creates a new SSH executor
func NewExecutor(node, ip, user string) *Executor {
	return &Executor{
		node: node,
		ip:   ip,
		user: user,
	}
}

// Connect simulates SSH connection
func (e *Executor) Connect() error {
	// Simulate connection delay
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("    ✓ Connected to %s@%s\n", e.user, e.ip)
	return nil
}

// ExecuteCommand simulates command execution via SSH
func (e *Executor) ExecuteCommand(cmd string) (string, error) {
	// Simulate command execution delay
	time.Sleep(300 * time.Millisecond)

	output := fmt.Sprintf("Command executed successfully: %s", cmd)
	return output, nil
}

// Close simulates closing SSH connection
func (e *Executor) Close() error {
	return nil
}
