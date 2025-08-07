# git-submodule-poc

PoC demonstrating how to integrate a private repo into a public repository while maintaining separation for private logic and enabling secure access.

## Table of Contents

- [What is git submodule?](#what-is-git-submodule)
- [Common Git submodule commands](#common-git-submodule-commands)
- [Resources](#resources)
- [Steps to build similar PoC yourself](#steps-to-build-similar-poc-yourself)
  - [Option 1: Using Your Own Public Repository](#option-1-using-your-own-public-repository)
  - [Option 2: Using a Forked Public Repository](#option-2-using-a-forked-public-repository)
- [How I built this PoC](#how-i-built-this-poc)
  - [Private Repo Structure](#private-repo-structure-git-submodule-poc-private)
  - [Public Repo Structure](#public-this-repo-gin-api-structure)
- [Building and Running this Project](#building-and-running-this-project)
- [How to Handle Private Dependencies in Different Languages](#how-to-handle-private-dependencies-in-different-languages)
  - [Go - Multiple Approaches](#go---multiple-approaches)
  - [Java/Spring Boot - High Level Overview](#javaspring-boot---high-level-overview)
- [Docker Considerations with Git Submodules](#docker-considerations-with-git-submodules)
- [CI/CD Considerations](#cicd-considerations)
  - [GitHub Actions Example](#github-actions-example)
  - [Setting up CI/CD Access](#setting-up-cicd-access)
- [Troubleshooting](#troubleshooting)
  - [Common Issues and Solutions](#common-issues-and-solutions)
  - [Access Control Matrix](#access-control-matrix)
- [Conclusion](#conclusion)

## What is git submodule?

Git submodules allow you to include one Git repository as a subdirectory of another Git repository. This means a "superproject" can track the state of an external "submodule" repository at a specific commit. This is particularly useful when:

- You want to keep proprietary code separate from open-source code
- You need to share private functionality across multiple public projects
- You want to control access to certain parts of your codebase

Key concepts:

- **Public Repository**: Visible to everyone, contains references to private submodules
- **Private Repository**: Only accessible to authorized users, contains proprietary code
- **Submodule Reference**: A pointer in the public repo to a specific commit in the private repo

## Common Git submodule commands

- Adding a submodule:

```bash
git submodule add <repository_url> <path_to_submodule>
```

- Cloning a repository with submodules.

```bash
git clone --recurse-submodules <repository_url>
```

- Initializing and updating submodules.

```bash
git submodule init
git submodule update
```

- to update all submodules to their latest tracked commit:

```bash
git submodule update --remote
```

- Removing a submodule.

```bash
git submodule deinit <path_to_submodule>
git rm <path_to_submodule>
```

> (Manual removal of the submodule's directory under .git/modules and potentially from .git/config may also be required).

> While powerful, submodules can add complexity to workflows, particularly when dealing with frequent updates to the submodule or managing changes across multiple repositories. Alternatives like Git subtree or package managers may be more suitable depending on the specific use case.

## Resources

- https://git-scm.com/docs/git-submodule

## Steps to build similar PoC yourself

### Option 1: Using Your Own Public Repository

#### Step 1: Create Private Repository

```bash
# Create private repo on GitHub/GitLab/Bitbucket
# Repository name: my-private-module
# Visibility: Private

# Clone and add initial code
git clone https://github.com/yourusername/my-private-module.git
cd my-private-module
# Add your private code
git add .
git commit -m "Initial private module"
git push origin main
```

#### Step 2: Create Public Repository

```bash
# Create public repo on GitHub/GitLab/Bitbucket
# Repository name: my-public-app
# Visibility: Public

# Clone the public repo
git clone https://github.com/yourusername/my-public-app.git
cd my-public-app
```

#### Step 3: Add Submodule

```bash
# Add private repo as submodule
git submodule add https://github.com/yourusername/my-private-module.git private-module # git submodule add <repository_url> <path_to_submodule>
git commit -m "Add private module as submodule"
git push origin main
```

### Option 2: Using a Forked Public Repository

#### Step 1: Fork the Public Repository

1. Go to the original repository on GitHub
2. Click "Fork" button
3. The fork will be created under your account

#### Step 2: Clone Your Fork

```bash
# Clone YOUR fork (not the original)
git clone https://github.com/yourusername/forked-repo.git
cd forked-repo

# Add original repo as upstream for syncing
git remote add upstream https://github.com/original-owner/original-repo.git
```

#### Step 3: Add Private Submodule to Fork

```bash
# Add your private repo as submodule
git submodule add https://github.com/yourusername/my-private-module.git private-module
git commit -m "Add private module integration"
git push origin main
```

#### Step 4: Keep Fork Updated

```bash
# Fetch updates from original repo
git fetch upstream
git checkout main
git merge upstream/main

# Resolve any conflicts with your submodule additions
git push origin main
```

## How I built this PoC

In this PoC I've used Go/Gin Implementation with the replace directive approach for simplicity.

### Private Repo Structure (git-submodule-poc-private)

```
git-submodule-poc-private/
├── go.mod
├── auth/
│   └── middleware.go
└── services/
    └── secret_service.go
```

#### git-submodule-poc-private/go.mod

```go
module github.com/shahincsejnu/git-submodule-poc-private

go 1.23.2

require github.com/gin-gonic/gin v1.9.1
```

#### git-submodule-poc-private/auth/middleware.go

```go
package auth

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func ValidateAPIKey() gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("X-API-Key")

        // Simple private validation
        if apiKey != "secret-key-123" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
            c.Abort()
            return
        }

        c.Next()
    }
}
```

#### git-submodule-poc-private/services/secret_service.go

```go
package services

type SecretData struct {
    ID     string `json:"id"`
    Secret string `json:"secret"`
}

func GetSecretData(userID string) (*SecretData, error) {
    // Simple private business logic
    return &SecretData{
        ID:     userID,
        Secret: "private-data-for-" + userID,
    }, nil
}
```

### Public (this repo) Gin API Structure

```
git-submodule-poc/
├── go.mod
├── go.sum
├── main.go
├── handlers/
│   └── public_handlers.go
├── private-auth-module/     # Submodule
└── .gitmodules
```

### Building and Running this Project

```bash
# Initial setup
cd git-submodule-poc
git submodule add https://github.com/shahincsejnu/git-submodule-poc-private.git private-auth-module
git submodule init
git submodule update

# Download dependencies
go mod download
go mod tidy; go mod vendor

# Run the application
go run main.go # run this in one terminal and curl to test from other

# testing the endpoints
curl -s http://localhost:8080/health | jq . # to test the /health api, it should return healthy

# this will return Invalid API key
curl -s http://localhost:8080/api/secret/user123 | jq .

# test protected endpoint with valid api key
# this will return id and secret properly
curl -s -H "X-API-Key: secret-key-123" http://localhost:8080/api/secret/user123 | jq .
```

> The POC is working perfectly! The private submodule is integrated and the API is responding as expected.

## How to Handle Private Dependencies in Different Languages

### Go - Multiple Approaches

#### 1. Using Replace Directive

The `replace` directive in go.mod redirects module imports to local paths:

```go
replace github.com/yourusername/private-module => ./private-auth-module
```

This tells Go to use the local submodule directory instead of fetching from GitHub.

#### 2. Using GOPRIVATE Environment Variable

Set up Go to handle private repositories:

```bash
# Tell Go which repos are private
export GOPRIVATE=github.com/yourusername/*

# Configure git to use authentication
git config --global url."https://YOUR_GITHUB_TOKEN@github.com/".insteadOf "https://github.com/"
```

#### 3. Using SSH Instead of HTTPS

Configure Git to use SSH for private repos:

```bash
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

### Java/Spring Boot - High Level Overview

Java handles private dependencies through repository authentication:

- **Maven**: Configure credentials in `~/.m2/settings.xml`
- **Gradle**: Set credentials in `gradle.properties` or build.gradle
- No need for replace directives - authentication is built into the build tools
- Submodules work seamlessly once authentication is configured

Example Maven repository configuration:

```xml
<repository>
    <id>github</id>
    <url>https://maven.pkg.github.com/OWNER/REPOSITORY</url>
</repository>
```

## Docker Considerations with Git Submodules

When using git submodules with Docker, you need to ensure:

1. **Clone submodules before building**:

```bash
git clone --recurse-submodules https://github.com/shahincsejnu/git-submodule-poc.git
# OR if already cloned:
git submodule init
git submodule update
```

2. **Dockerfile example**:

```dockerfile
# Build stage
FROM golang:1.23.2-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Copy the submodule directory (must be cloned first!)
COPY private-auth-module ./private-auth-module

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o main .

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

3. **Build and run**:

```bash
docker build -t git-submodule-poc .
docker run -p 8080:8080 git-submodule-poc
```

## CI/CD Considerations

### GitHub Actions Example

```yaml
# .github/workflows/build.yml
name: Build and Test

on: [push, pull_request]

jobs:
  build:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v3
        with:
          submodules: recursive
          token: ${{ secrets.PERSONAL_ACCESS_TOKEN }}

      # For Go projects
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: "1.23"

      - name: Build Go
        run: |
          go mod download
          go build -v ./...
```

### Setting up CI/CD Access

1. Create a Personal Access Token (PAT) with repo read access
2. Add it as a secret in your repository settings
3. Use it in checkout action for submodule access

## Troubleshooting

### Common Issues and Solutions

#### 1. Submodule Authentication Errors

```bash
# Error: Permission denied (publickey)
# Solution: Ensure you have access to private repo and correct SSH keys

# Use HTTPS with credentials
git config --global credential.helper cache
git submodule update --init
```

#### 2. Missing Submodule Content

```bash
# Initialize and update submodules
git submodule init
git submodule update

# Or clone with submodules
git clone --recurse-submodules <repo-url>
```

#### 3. Updating Submodule to Latest

```bash
cd private-module
git checkout main
git pull origin main
cd ..
git add private-module
git commit -m "Update private module to latest"
```

### Access Control Matrix

| User Type | Public Repo | Private Repo | Can Build | Can Run |
| --------- | ----------- | ------------ | --------- | ------- |
| Public    | ✓ View      | ✗ No Access  | ✗ No      | ✗ No    |
| Developer | ✓ Full      | ✓ Full       | ✓ Yes     | ✓ Yes   |
| CI/CD     | ✓ Read      | ✓ Read       | ✓ Yes     | ✓ Yes   |

## Conclusion

This approach allows you to:

- Maintain proprietary code separately from open-source code
- Share private functionality across multiple projects
- Control access at a granular level
- Keep a clean separation of concerns

Remember to always check your organization's policies regarding code sharing and submodule usage.
