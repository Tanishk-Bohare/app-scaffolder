# K8s App-Scaffolder

A Go-based CLI tool designed to standardize Kubernetes manifest creation. This tool reduces configuration drift by enforcing organizational standards through template-driven scaffolding.

## Problem Statement
In cloud-native environments, manual manifest creation often leads to inconsistent deployment patterns and security misconfigurations. This tool addresses these issues by automating the generation of standardized Kubernetes manifests.

## Solution
This tool provides a standardized path for bootstrapping new microservices. By leveraging Go's `embed` and `text/template` packages, it ensures that every generated manifest adheres to pre-defined organizational requirements.

## Features
* **Template-Driven:** Standardizes manifest structure via local templates.
* **Pipeline Ready:** Designed for integration into CI/CD workflows.
* **Portable:** Uses Go `embed` to package templates directly into the binary, removing external dependencies.
* **Configuration:** Supports custom inputs via CLI flags.

## Usage

### Build
```bash
go build -o scaffolder main.go
```

### Execution
```bash
./scaffolder --appName=auth-service --replicas=3
```

This generates a directory auth-service/ containing a standardized deployment.yaml.

Roadmap
 CLI flag support
 Template-driven manifest generation
 Binary embedding for portability
 GitOps integration (Automated git initialization)
 Manifest validation (Pre-flight checks for Kubernetes resource naming)

Engineering Notes
Templating: Implemented to ensure structural consistency across services.
Distribution: Utilized embed to simplify deployment of the CLI tool across different environments.
Standardization: Focused on reducing manual intervention to prevent configuration drift.