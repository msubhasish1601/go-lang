# Go Language Learning & Practice Workspace

<p align="center">
  <img src="https://go.dev/blog/go-brand/Go-Logo/PNG/Go-Logo_Blue.png" width="220" alt="Go Programming Language Logo">
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.20%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version"></a>
  <a href="https://github.com/msubhasish1601/go-lang/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.style=for-the-badge" alt="License"></a>
  <a href="https://github.com/msubhasish1601/go-lang"><img src="https://img.shields.io/badge/Repository-go--lang-black?style=for-the-badge&logo=github" alt="GitHub Repo"></a>
</p>

---

## 📌 Overview

Welcome to the **Go Language Workspace** repository! This repository serves as a structured environment for learning, practicing, and building production-grade software using **Go (Golang)**. It covers core syntax, data structures, concurrency paradigms, standard library modules, and software design patterns.

---

## 📂 Repository Structure

```text
go-lang/
├── .gitignore          # Rules for ignoring built binaries (*.exe, *.out), IDE configs
├── README.md           # Documentation for the repository
├── LICENSE             # MIT License details
├── go.mod              # Go module declaration and dependency tracking
├── 01-basics/          # Core syntax, variables, data types, control flow
├── 02-collections/     # Arrays, slices, maps, and iteration
├── 03-functions/       # Variadic functions, closures, multi-return values, defer
├── 04-structs-methods/ # Structs, custom methods, and interface composition
├── 05-concurrency/     # Goroutines, channels, select, WaitGroups, Mutexes
├── 06-standard-lib/    # net/http, encoding/json, io, os, time, context
└── 07-projects/        # Complete sample microservices and CLI tools
```

---

## 🛠️ Prerequisites & Environment Setup

Before running code from this repository, set up your development environment:

1. **Go SDK:** Download and install [Go 1.20 or later](https://go.dev/dl/).
2. **Git:** Install [Git](https://git-scm.com/downloads).
3. **Editor:** [VS Code](https://code.visualstudio.com/) with the official [Go Extension](https://marketplace.visualstudio.com/items?itemName=golang.Go) or [JetBrains GoLand](https://www.jetbrains.com/go/).

---

## 🚀 Quick Start Guide

### 1. Resolve Ownership Warning (Windows Multi-User Setup)
If working across multiple Windows user accounts (e.g., `user3` accessing files owned by `subhasish_m`), mark the repository as a safe directory:

```bash
git config --global --add safe.directory C:/Users/subhasish_m/go_tutorials
```

### 2. Clone the Repository

```bash
git clone https://github.com/msubhasish1601/go-lang.git
cd go-lang
```

### 3. Initialize Go Module

```bash
go mod init github.com/msubhasish1601/go-lang
```

### 4. Configure `.gitignore`
Ensure compiled binaries and executables are excluded from version control:

```bash
cat << 'EOF' > .gitignore
# Binaries and executables
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
*.prof

# Build output directories
bin/
dist/

# IDE and OS configurations
.DS_Store
.idea/
.vscode/
*.swp
EOF
```

---

## 💻 Running & Building Code

### Run a Single File

```bash
go run main.go
```

### Build an Executable Binary

```bash
# Windows
go build -o app.exe main.go

# Linux / macOS
go build -o app main.go
```

### Run Unit Tests & Benchmarks

```bash
# Run all tests in current directory and subpackages
go test ./...

# Run tests with detailed verbose output
go test -v ./...

# Run race detector for concurrency testing
go test -race ./...

# Run benchmarks
go test -bench=. ./...
```

---

## 🛠️ Essential Go Tooling & Commands Reference

| Task | Command |
| :--- | :--- |
| **Format Code** | `go fmt ./...` |
| **Code Vetting / Linting** | `go vet ./...` |
| **Tidy Dependencies** | `go mod tidy` |
| **Download Dependencies** | `go mod download` |
| **Vendor Dependencies** | `go mod vendor` |
| **Document Viewing** | `go doc net/http` |
| **Profile CPU/Memory** | `go tool pprof` |

---

## 📜 Complete License Agreement

This project is licensed under the **MIT License**.

```text
MIT License

Copyright (c) 2026 Subhasish Mukherjee

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM人材 OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

---

## 🤝 Contributing

1. Fork the project repository.
2. Create your feature branch (`git checkout -b feature/amazing-feature`).
3. Commit your changes (`git commit -m 'Add amazing feature'`).
4. Push to the branch (`git push origin feature/amazing-feature`).
5. Open a Pull Request.

---

## 📬 Author & Links

* **Author:** Subhasish Mukherjee
* **GitHub:** [@msubhasish1601](https://github.com/msubhasish1601)
* **Repository:** [https://github.com/msubhasish1601/go-lang](https://github.com/msubhasish1601/go-lang)
