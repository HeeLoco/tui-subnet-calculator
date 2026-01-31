# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

TUI Subnet Calculator is a terminal-based visual subnet calculator written in Go. It allows users to interactively divide and join IP subnets with a keyboard-driven interface, and export results to Markdown or Excel formats.

## Build and Run Commands

```bash
# Build the application
go build -o tui-calc .

# Run the application
./tui-calc

# Run all tests
go test ./...

# Run tests with verbose output
go test ./... -v

# Run specific package tests
go test ./subnet/... -v
go test ./export/... -v
```

## Project Structure

```
tui-calc/
├── main.go              # TUI application entry point (bubbletea framework)
├── subnet/
│   ├── subnet.go        # Subnet calculation logic and tree structure
│   └── subnet_test.go   # Subnet unit tests
├── export/
│   ├── export.go        # Markdown and Excel export functionality
│   └── export_test.go   # Export unit tests
├── go.mod               # Go module definition
└── go.sum               # Dependency checksums
```

## Key Architecture Patterns

- **Bubbletea TUI Framework**: The application uses the Elm architecture via bubbletea. The `model` struct holds all application state, `Update()` handles messages/events, and `View()` renders the UI.
- **Subnet Tree Structure**: Subnets are organized in a binary tree where each subnet can be divided into two children. The `Subnet` struct has `Parent`, `Left`, and `Right` pointers. `GetLeaves()` returns all leaf nodes for display.
- **Two View Modes**: The app has `inputMode` for entering network address/mask and `tableMode` for viewing/manipulating the subnet tree.

## Dependencies

- `github.com/charmbracelet/bubbletea` - TUI framework
- `github.com/charmbracelet/lipgloss` - Terminal styling
- `github.com/charmbracelet/bubbles` - TUI components (text inputs)
- `github.com/xuri/excelize/v2` - Excel file generation
