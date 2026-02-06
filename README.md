# Go Secret Manager GCP Adapter

A Go library for retrieving secrets from Google Cloud Secret Manager and loading them as environment variables.

## Features

- Retrieve secrets from Google Cloud Secret Manager
- Automatically detect GCP project ID from compute metadata
- Load JSON secrets as environment variables
- Support for custom project ID and secret ID

## Installation

```bash
go get cloud.google.com/go/secretmanager
```

## Usage

### Environment Variables

Set the following environment variables:
- `SECRET_NAME`: Name of the secret in Secret Manager
- `PROJECT_ID`: (Optional) GCP project ID. If not set, will auto-detect from compute metadata

### Basic Usage

```go
package main

import (
    "log"
    "your-module/secret"
)

func main() {
    // Load secret using environment variable SECRET_NAME
    err := secret.LoadSecretToEnv()
    if err != nil {
        log.Fatal(err)
    }
    
    // Or load a specific secret by ID
    err = secret.LoadSecretToEnvBySecretId("my-secret-name")
    if err != nil {
        log.Fatal(err)
    }
}
```

### Get Raw Secret Data

```go
// Get secret by name (uses PROJECT_ID env var or auto-detect)
secretData, err := secret.GetSecret("my-secret-name")
if err != nil {
    log.Fatal(err)
}

// Get secret with explicit project ID
secretData, err := secret.GetSecretByProjectIdAndSecretId("my-project", "my-secret")
if err != nil {
    log.Fatal(err)
}
```

## Secret Format

Secrets should be stored as JSON in Google Secret Manager:

```json
{
    "DATABASE_URL": "postgres://user:pass@host:5432/db",
    "API_KEY": "your-api-key",
    "DEBUG": "true"
}
```

## Authentication

This library uses Google Cloud's default authentication. Ensure your environment has proper credentials:

- Service account key file
- Application Default Credentials (ADC)
- Compute Engine service account (when running on GCP)

## Functions

- `LoadSecretToEnv()`: Load secret using `SECRET_NAME` environment variable
- `LoadSecretToEnvBySecretId(secretId string)`: Load specific secret by ID
- `GetSecret(secretId string)`: Get raw secret data by ID
- `GetSecretByProjectIdAndSecretId(projectId, secretId string)`: Get secret with explicit project ID
- `GetComputeProjectId()`: Get project ID from compute metadata or environment

## Requirements

- Go 1.16+
- Google Cloud Secret Manager API enabled
- Proper GCP authentication configured
