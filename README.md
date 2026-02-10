# KubeEdge Batch EdgeHub Control - Proof of Concept

A proof-of-concept demonstrating batch enable/disable of EdgeHub on KubeEdge edge nodes 
using configuration files and SSH-based execution.

## Overview

This PoC implements the approach recommended by KubeEdge maintainers:
- Extends existing `keadm batch` framework concept
- Uses `keadm config-update` for EdgeHub control
- Configuration file with explicit node lists
- SSH-based command execution
- Best-effort execution (continues on failures)

## Features

✅ Batch configuration via YAML files  
✅ SSH-based command execution (simulated)  
✅ Integration with `keadm config-update`  
✅ Progress tracking and detailed reporting  
✅ Best-effort execution model  
✅ Configurable parallelism and timeouts  

## Installation
```bash
# Clone the repository
git clone https://github.com/abhicodes11/keadm-batch-edgehub-poc
cd keadm-batch-edgehub-poc

# Build
make build

# Or install globally
make install
```

## Usage

### Basic Usage
```bash
# Disable EdgeHub on multiple nodes
./bin/batch-poc --config examples/disable-edgehub.yaml

# Enable EdgeHub on multiple nodes
./bin/batch-poc --config examples/enable-edgehub.yaml
```

### Run Full Demo
```bash
make demo
```

## Configuration File Format
```yaml
apiVersion: batch.kubeedge.io/v1alpha1
kind: BatchConfig

# List of edge nodes
nodes:
  - nodeName: edge-node-1
    ip: 192.168.1.10
    sshPort: 22
    sshUser: root
    sshKeyPath: ~/.ssh/id_rsa

# Configuration to apply
configUpdates:
  modules.edgeHub.enable: false  # or true

# keadm binary path on edge nodes
keadmBinDir: /usr/local/bin

# Restart edgecore after update
autoRestart: true

# Execution settings
batchSettings:
  maxParallelNodes: 3
  timeout: 60s
  continueOnError: true
```

## Architecture
```
┌─────────────────────────────────────────┐
│  Batch Configuration File (YAML)        │
│  • Node list with SSH credentials       │
│  • Config updates to apply               │
│  • Execution settings                    │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│  Batch Processor                         │
│  • Parse configuration                   │
│  • Validate nodes and settings           │
│  • Execute in parallel/sequential        │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│  SSH Executor (per node)                 │
│  1. Connect via SSH                      │
│  2. Execute: keadm config-update         │
│  3. Restart edgecore (if enabled)        │
│  4. Report result                        │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│  Results Reporter                        │
│  • Show progress during execution        │
│  • Display summary (X/Y succeeded)       │
│  • List failed nodes with errors         │
└─────────────────────────────────────────┘
```

## Implementation Notes

### For the PoC:
- SSH execution is simulated (no actual SSH connections)
- Config-update commands are simulated
- Demonstrates the workflow and user experience

### For production implementation:
- Will integrate with actual keadm batch framework
- Real SSH connections to edge nodes
- Actual keadm config-update execution
- State verification and health checks

## Extending to Full Implementation

This PoC will evolve into the full implementation by:

### Integration with keadm:
- Merge into keadm/cmd/keadm/app/cmd/edge/batch.go
- Use existing SSH client implementation
- Leverage existing batch framework utilities

### Real SSH Execution:
- Use actual SSH client library
- Handle authentication (keys, passwords)
- Manage connections and timeouts

### Enhanced Error Handling:
- Retry mechanisms for transient failures
- Detailed error categorization
- Recovery suggestions

### State Management:
- Verify config was applied (check edgecore.yaml)
- Confirm EdgeHub actually disabled/enabled
- Health checks post-operation

### Advanced Features:
- Support for different config update types
- Rollback on critical failures
- Dry-run mode
- Progress persistence

## Related

- Upstream Issue: kubeedge/kubeedge#6609
- LFX Mentorship: Term 1 2026

## Author

Abhi - LFX Mentorship Applicant

## License

Apache 2.0 (same as KubeEdge)
