# Terrarium

A powerful CLI tool for defining, provisioning, and managing isolated, ephemeral development environments.

## Installation

```bash
go mod download
```

## Usage

```bash
go run .
```

## Features

- Declarative Environment Definitions: Define complex, multi-service environments using YAML or CUE, specifying dependencies, configurations, and resource requirements.
- On-Demand Provisioning & Teardown: Commands to quickly spin up, update, and tear down entire isolated environments with automatic resource allocation and network segregation.
- Extensible Provider Model: Support for various backend providers (e.g., Docker Compose, Kubernetes, AWS LocalStack, local processes) via a plugin architecture.
- Integrated Tooling & Access: Automatic configuration for common developer tools (IDE, debuggers, CLI clients) and secure tunneling/proxying to services within the isolated environment.
- Environment Snapshots & Sharing: Ability to bundle environment definitions and necessary assets for easy sharing and onboarding, ensuring reproducible setups.
- Resource Monitoring & Cleanup: Real-time monitoring of environment resource usage and intelligent cleanup of orphaned or unused resources.
