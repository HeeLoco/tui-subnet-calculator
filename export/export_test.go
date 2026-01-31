package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tui-calc/subnet"

	"github.com/xuri/excelize/v2"
)

func TestToMarkdown(t *testing.T) {
	// Create a test subnet and divide it
	s, err := subnet.NewSubnet("10.0.0.0/24")
	if err != nil {
		t.Fatalf("failed to create subnet: %v", err)
	}
	s.Divide()
	s.Left.Divide()

	// Export to a temp file
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test-subnets.md")

	result := ToMarkdown(s, filename)
	if result.Err != nil {
		t.Fatalf("ToMarkdown() error = %v", result.Err)
	}

	if result.Filename != filename {
		t.Errorf("ToMarkdown() filename = %q, want %q", result.Filename, filename)
	}

	if result.Format != "markdown" {
		t.Errorf("ToMarkdown() format = %q, want %q", result.Format, "markdown")
	}

	// Read and verify content
	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	contentStr := string(content)

	// Check for expected content
	expectedStrings := []string{
		"# Subnet Calculator Export",
		"**Network:** 10.0.0.0/24",
		"## Summary",
		"**Total Subnets:** 3",
		"## Subnets",
		"| # | Subnet | Netmask | Range | Usable IPs | Hosts |",
		"10.0.0.0/26",
		"10.0.0.64/26",
		"10.0.0.128/25",
		"255.255.255.192",
		"255.255.255.128",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(contentStr, expected) {
			t.Errorf("markdown output missing expected string: %q", expected)
		}
	}
}

func TestToMarkdownAutoFilename(t *testing.T) {
	s, _ := subnet.NewSubnet("192.168.1.0/24")

	// Use empty filename to trigger auto-generation
	result := ToMarkdown(s, "")

	if result.Err != nil {
		t.Fatalf("ToMarkdown() error = %v", result.Err)
	}

	// Should have generated a filename
	if !strings.HasPrefix(result.Filename, "subnets-") {
		t.Errorf("auto-generated filename should start with 'subnets-', got %q", result.Filename)
	}
	if !strings.HasSuffix(result.Filename, ".md") {
		t.Errorf("auto-generated filename should end with '.md', got %q", result.Filename)
	}

	// Cleanup
	os.Remove(result.Filename)
}

func TestToExcel(t *testing.T) {
	// Create a test subnet and divide it
	s, err := subnet.NewSubnet("10.0.0.0/24")
	if err != nil {
		t.Fatalf("failed to create subnet: %v", err)
	}
	s.Divide()

	// Export to a temp file
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test-subnets.xlsx")

	result := ToExcel(s, filename)
	if result.Err != nil {
		t.Fatalf("ToExcel() error = %v", result.Err)
	}

	if result.Filename != filename {
		t.Errorf("ToExcel() filename = %q, want %q", result.Filename, filename)
	}

	if result.Format != "excel" {
		t.Errorf("ToExcel() format = %q, want %q", result.Format, "excel")
	}

	// Read and verify the Excel file
	f, err := excelize.OpenFile(filename)
	if err != nil {
		t.Fatalf("failed to open Excel file: %v", err)
	}
	defer f.Close()

	// Check sheet exists
	sheetList := f.GetSheetList()
	if len(sheetList) == 0 || sheetList[0] != "Subnets" {
		t.Errorf("expected sheet 'Subnets', got %v", sheetList)
	}

	// Check title cell
	title, _ := f.GetCellValue("Subnets", "A1")
	if title != "Subnet Calculator Export" {
		t.Errorf("A1 = %q, want %q", title, "Subnet Calculator Export")
	}

	// Check network info
	network, _ := f.GetCellValue("Subnets", "B2")
	if network != "10.0.0.0/24" {
		t.Errorf("B2 (network) = %q, want %q", network, "10.0.0.0/24")
	}

	// Check total subnets
	totalSubnets, _ := f.GetCellValue("Subnets", "B4")
	if totalSubnets != "2" {
		t.Errorf("B4 (total subnets) = %q, want %q", totalSubnets, "2")
	}

	// Check header row
	headers := []struct {
		cell string
		want string
	}{
		{"A6", "#"},
		{"B6", "Subnet"},
		{"C6", "Netmask"},
		{"D6", "First IP"},
		{"E6", "Last IP"},
		{"F6", "First Usable"},
		{"G6", "Last Usable"},
		{"H6", "Hosts"},
		{"I6", "Total Addresses"},
	}
	for _, h := range headers {
		val, _ := f.GetCellValue("Subnets", h.cell)
		if val != h.want {
			t.Errorf("header %s = %q, want %q", h.cell, val, h.want)
		}
	}

	// Check first data row
	subnet1, _ := f.GetCellValue("Subnets", "B7")
	if subnet1 != "10.0.0.0/25" {
		t.Errorf("B7 (first subnet) = %q, want %q", subnet1, "10.0.0.0/25")
	}

	// Check second data row
	subnet2, _ := f.GetCellValue("Subnets", "B8")
	if subnet2 != "10.0.0.128/25" {
		t.Errorf("B8 (second subnet) = %q, want %q", subnet2, "10.0.0.128/25")
	}
}

func TestToExcelAutoFilename(t *testing.T) {
	s, _ := subnet.NewSubnet("192.168.1.0/24")

	// Use empty filename to trigger auto-generation
	result := ToExcel(s, "")

	if result.Err != nil {
		t.Fatalf("ToExcel() error = %v", result.Err)
	}

	// Should have generated a filename
	if !strings.HasPrefix(result.Filename, "subnets-") {
		t.Errorf("auto-generated filename should start with 'subnets-', got %q", result.Filename)
	}
	if !strings.HasSuffix(result.Filename, ".xlsx") {
		t.Errorf("auto-generated filename should end with '.xlsx', got %q", result.Filename)
	}

	// Cleanup
	os.Remove(result.Filename)
}

func TestToExcelHostCount(t *testing.T) {
	// Test that host counts are correct in Excel
	s, _ := subnet.NewSubnet("10.0.0.0/30")

	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test-hosts.xlsx")

	result := ToExcel(s, filename)
	if result.Err != nil {
		t.Fatalf("ToExcel() error = %v", result.Err)
	}

	f, _ := excelize.OpenFile(filename)
	defer f.Close()

	// /30 should have 2 usable hosts
	hosts, _ := f.GetCellValue("Subnets", "H7")
	if hosts != "2" {
		t.Errorf("H7 (hosts) = %q, want %q", hosts, "2")
	}

	// /30 should have 4 total addresses
	total, _ := f.GetCellValue("Subnets", "I7")
	if total != "4" {
		t.Errorf("I7 (total addresses) = %q, want %q", total, "4")
	}
}

func TestMarkdownTableFormat(t *testing.T) {
	s, _ := subnet.NewSubnet("172.16.0.0/16")
	s.Divide()

	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test-table.md")

	result := ToMarkdown(s, filename)
	if result.Err != nil {
		t.Fatalf("ToMarkdown() error = %v", result.Err)
	}

	content, _ := os.ReadFile(filename)
	contentStr := string(content)

	// Check table structure
	lines := strings.Split(contentStr, "\n")
	var tableLines []string
	inTable := false
	for _, line := range lines {
		if strings.HasPrefix(line, "| #") {
			inTable = true
		}
		if inTable && strings.HasPrefix(line, "|") {
			tableLines = append(tableLines, line)
		}
		if inTable && !strings.HasPrefix(line, "|") && line != "" {
			break
		}
	}

	// Should have header + separator + 2 data rows
	if len(tableLines) != 4 {
		t.Errorf("expected 4 table lines, got %d", len(tableLines))
	}

	// Check separator line
	if !strings.Contains(tableLines[1], "---|") {
		t.Errorf("missing table separator, got: %s", tableLines[1])
	}

	// Check data rows contain expected subnets
	if !strings.Contains(tableLines[2], "172.16.0.0/17") {
		t.Errorf("missing first subnet in table")
	}
	if !strings.Contains(tableLines[3], "172.16.128.0/17") {
		t.Errorf("missing second subnet in table")
	}
}
