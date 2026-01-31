# TUI Subnet Calculator

A terminal-based visual subnet calculator written in Go. Inspired by [David C's Visual Subnet Calculator](https://www.davidc.net/sites/default/subnets/subnets.html).

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green)

## Features

- **Interactive subnet division** - Split subnets in half with a single keypress
- **Join subnets** - Merge divided subnets back together
- **Color-coded depth** - Visual hierarchy through color coding
- **Export to Markdown** - Generate documentation-ready tables
- **Export to Excel** - Create spreadsheets with styled formatting
- **Keyboard-driven** - Fast navigation with vim-style keybindings

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/tui-calc.git
cd tui-calc

# Build
go build -o tui-calc .

# Run
./tui-calc
```

## Usage

### Input Mode

Enter a network address and mask bits to start:

```
Network Address: 10.0.0.0
Mask Bits (/):   24
```

Press `Enter` to calculate and view subnets.

### Table Mode

Once calculated, you'll see a table of subnets:

```
Network: 10.0.0.0/24

#   Subnet              Netmask          Range                             Usable IPs                        Hosts
1   10.0.0.0/25         255.255.255.128  10.0.0.0 - 10.0.0.127             10.0.0.1 - 10.0.0.126             126
2   10.0.0.128/25       255.255.255.128  10.0.0.128 - 10.0.0.255           10.0.0.129 - 10.0.0.254           126
```

### Keybindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `d` | Divide selected subnet |
| `x` | Join subnet (merge with sibling) |
| `u` | Toggle usable IP display |
| `m` | Export to Markdown |
| `e` | Export to Excel |
| `n` / `Esc` | New network (back to input) |
| `q` | Quit |

## Export Formats

### Markdown

Press `m` to export. Creates a file like `subnets-20240131-143052.md`:

```markdown
# Subnet Calculator Export

**Network:** 10.0.0.0/24
**Generated:** 2024-01-31 14:30:52

## Summary

- **Total Subnets:** 3
- **Base Network:** 10.0.0.0/24
- **Netmask:** 255.255.255.0
- **Total Addresses:** 256

## Subnets

| # | Subnet | Netmask | Range | Usable IPs | Hosts |
|---|--------|---------|-------|------------|-------|
| 1 | 10.0.0.0/26 | 255.255.255.192 | 10.0.0.0 - 10.0.0.63 | 10.0.0.1 - 10.0.0.62 | 62 |
| 2 | 10.0.0.64/26 | 255.255.255.192 | 10.0.0.64 - 10.0.0.127 | 10.0.0.65 - 10.0.0.126 | 62 |
| 3 | 10.0.0.128/25 | 255.255.255.128 | 10.0.0.128 - 10.0.0.255 | 10.0.0.129 - 10.0.0.254 | 126 |
```

### Excel

Press `e` to export. Creates a file like `subnets-20240131-143052.xlsx` with:

- Styled header row
- Separate columns for first/last IP addresses
- Numeric host counts for calculations
- Frozen header row
- Auto-sized columns

## Project Structure

```
tui-calc/
├── main.go              # TUI application (bubbletea)
├── subnet/
│   ├── subnet.go        # Subnet calculation logic
│   └── subnet_test.go   # Subnet tests
├── export/
│   ├── export.go        # Markdown and Excel export
│   └── export_test.go   # Export tests
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) - Styling
- [bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [excelize](https://github.com/xuri/excelize) - Excel file generation

## Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific package tests
go test ./subnet/... -v
go test ./export/... -v
```

## License

MIT License - feel free to use this project however you like.
