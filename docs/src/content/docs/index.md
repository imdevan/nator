---
title: go-cli-simple
description: A simple generic CLI tool template built with Go, Cobra, and Bubble Tea. This simple provides a foundation for building interactive command-line applications with a clean architecture and modern UI components.
---


A simple Go CLI application package built with Go and Cobra. It has a single root command that prints `"Hello there!"`.

## Features

- **Cobra CLI Integration**: Built using the industry-standard [Cobra](https://github.com/spf13/cobra) CLI library.
- **Justfile Integration**: Out-of-the-box support for building, running, and testing commands using [Just](https://just.systems/).
- **Fully Tested**: Includes unit tests for the root command.

## Requirements

- [Go](https://go.dev/) 1.25+
- [Just](https://just.systems/) runner

## Getting Started

### Build and Run

To compile and run the CLI application:

```bash
just build-run
```

### Running Tests

To run the unit tests:

```bash
just test
```

## CLI Usage

Running the built binary executes the root command:

```bash
$ ./bin/go-cli-simple
Hello there!
```

## Project Structure

```
.
├── cmd/
│   └── go-cli-simple/
│       ├── main.go         # Entry point for the application
│       ├── main_test.go    # Tests verifying CLI runs
│       ├── root.go         # CLI command definitions
│       └── root_test.go    # Tests verifying CLI command outputs
├── go.mod                  # Go module definition
├── go.sum                  # Go module dependency checksums
└── justfile                # Automation tasks (build, test, run)
## Installation

See [INSTALL.md](file:///home/devy/Projects/clis/go-cli-simple/INSTALL.md) for installation options.


