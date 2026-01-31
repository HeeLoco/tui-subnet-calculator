package subnet

import (
	"testing"
)

func TestNewSubnet(t *testing.T) {
	tests := []struct {
		name    string
		cidr    string
		wantErr bool
	}{
		{"valid /24", "10.0.0.0/24", false},
		{"valid /16", "192.168.0.0/16", false},
		{"valid /32", "10.0.0.1/32", false},
		{"valid /0", "0.0.0.0/0", false},
		{"invalid IP", "999.999.999.999/24", true},
		{"invalid mask", "10.0.0.0/33", true},
		{"empty string", "", true},
		{"no mask", "10.0.0.0", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSubnet(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSubnet(%q) error = %v, wantErr %v", tt.cidr, err, tt.wantErr)
			}
		})
	}
}

func TestSubnetCIDR(t *testing.T) {
	s, err := NewSubnet("10.0.0.0/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := s.CIDR(); got != "10.0.0.0/24" {
		t.Errorf("CIDR() = %q, want %q", got, "10.0.0.0/24")
	}
}

func TestSubnetNetmask(t *testing.T) {
	tests := []struct {
		cidr     string
		wantMask string
	}{
		{"10.0.0.0/24", "255.255.255.0"},
		{"10.0.0.0/16", "255.255.0.0"},
		{"10.0.0.0/8", "255.0.0.0"},
		{"10.0.0.0/32", "255.255.255.255"},
		{"10.0.0.0/0", "0.0.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.cidr, func(t *testing.T) {
			s, _ := NewSubnet(tt.cidr)
			if got := s.Netmask(); got != tt.wantMask {
				t.Errorf("Netmask() = %q, want %q", got, tt.wantMask)
			}
		})
	}
}

func TestSubnetAddresses(t *testing.T) {
	s, _ := NewSubnet("192.168.1.0/24")

	if got := s.FirstIP(); got != "192.168.1.0" {
		t.Errorf("FirstIP() = %q, want %q", got, "192.168.1.0")
	}

	if got := s.LastIP(); got != "192.168.1.255" {
		t.Errorf("LastIP() = %q, want %q", got, "192.168.1.255")
	}

	if got := s.FirstUsable(); got != "192.168.1.1" {
		t.Errorf("FirstUsable() = %q, want %q", got, "192.168.1.1")
	}

	if got := s.LastUsable(); got != "192.168.1.254" {
		t.Errorf("LastUsable() = %q, want %q", got, "192.168.1.254")
	}
}

func TestSubnetHostCount(t *testing.T) {
	tests := []struct {
		cidr      string
		wantHosts uint32
		wantTotal uint32
	}{
		{"10.0.0.0/24", 254, 256},
		{"10.0.0.0/25", 126, 128},
		{"10.0.0.0/30", 2, 4},
		{"10.0.0.0/31", 2, 2},   // Point-to-point
		{"10.0.0.0/32", 1, 1},   // Single host
		{"10.0.0.0/16", 65534, 65536},
	}

	for _, tt := range tests {
		t.Run(tt.cidr, func(t *testing.T) {
			s, _ := NewSubnet(tt.cidr)
			if got := s.HostCount(); got != tt.wantHosts {
				t.Errorf("HostCount() = %d, want %d", got, tt.wantHosts)
			}
			if got := s.TotalAddresses(); got != tt.wantTotal {
				t.Errorf("TotalAddresses() = %d, want %d", got, tt.wantTotal)
			}
		})
	}
}

func TestSubnetDivide(t *testing.T) {
	s, _ := NewSubnet("10.0.0.0/24")

	// Initially not divided
	if s.IsDivided() {
		t.Error("new subnet should not be divided")
	}
	if !s.CanDivide() {
		t.Error("should be able to divide /24")
	}

	// Divide
	err := s.Divide()
	if err != nil {
		t.Fatalf("Divide() error = %v", err)
	}

	if !s.IsDivided() {
		t.Error("subnet should be divided after Divide()")
	}
	if s.CanDivide() {
		t.Error("divided subnet should not be dividable again")
	}

	// Check children
	if s.Left == nil || s.Right == nil {
		t.Fatal("children should not be nil after divide")
	}

	if s.Left.CIDR() != "10.0.0.0/25" {
		t.Errorf("Left.CIDR() = %q, want %q", s.Left.CIDR(), "10.0.0.0/25")
	}
	if s.Right.CIDR() != "10.0.0.128/25" {
		t.Errorf("Right.CIDR() = %q, want %q", s.Right.CIDR(), "10.0.0.128/25")
	}

	// Children should have parent set
	if s.Left.Parent != s {
		t.Error("Left child should have parent set")
	}
	if s.Right.Parent != s {
		t.Error("Right child should have parent set")
	}
}

func TestSubnetDivideMultiple(t *testing.T) {
	s, _ := NewSubnet("10.0.0.0/24")

	// Divide twice on left branch
	s.Divide()
	s.Left.Divide()

	leaves := s.GetLeaves()
	if len(leaves) != 3 {
		t.Errorf("GetLeaves() returned %d leaves, want 3", len(leaves))
	}

	expectedCIDRs := []string{"10.0.0.0/26", "10.0.0.64/26", "10.0.0.128/25"}
	for i, leaf := range leaves {
		if leaf.CIDR() != expectedCIDRs[i] {
			t.Errorf("leaf[%d].CIDR() = %q, want %q", i, leaf.CIDR(), expectedCIDRs[i])
		}
	}
}

func TestSubnetJoin(t *testing.T) {
	s, _ := NewSubnet("10.0.0.0/24")
	s.Divide()

	if len(s.GetLeaves()) != 2 {
		t.Error("should have 2 leaves after divide")
	}

	s.Join()

	if s.IsDivided() {
		t.Error("should not be divided after join")
	}
	if len(s.GetLeaves()) != 1 {
		t.Error("should have 1 leaf after join")
	}
}

func TestSubnetCannotDivide32(t *testing.T) {
	s, _ := NewSubnet("10.0.0.1/32")

	if s.CanDivide() {
		t.Error("/32 should not be dividable")
	}

	err := s.Divide()
	if err == nil {
		t.Error("Divide() on /32 should return error")
	}
}

func TestParseNetwork(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		mask     int
		wantCIDR string
		wantErr  bool
	}{
		{"basic", "10.0.0.0", 24, "10.0.0.0/24", false},
		{"with spaces", "  192.168.1.0  ", 16, "192.168.0.0/16", false},
		{"cidr in address", "10.0.0.0/8", 24, "10.0.0.0/8", false}, // CIDR in address takes precedence
		{"invalid mask", "10.0.0.0", 33, "", true},
		{"negative mask", "10.0.0.0", -1, "", true},
		{"invalid IP", "not.an.ip", 24, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := ParseNetwork(tt.address, tt.mask)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseNetwork() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && s.CIDR() != tt.wantCIDR {
				t.Errorf("ParseNetwork() CIDR = %q, want %q", s.CIDR(), tt.wantCIDR)
			}
		})
	}
}

func TestAddressRange(t *testing.T) {
	s, _ := NewSubnet("192.168.1.0/24")

	got := s.AddressRange()
	want := "192.168.1.0 - 192.168.1.255"
	if got != want {
		t.Errorf("AddressRange() = %q, want %q", got, want)
	}
}

func TestUsableRange(t *testing.T) {
	tests := []struct {
		cidr string
		want string
	}{
		{"192.168.1.0/24", "192.168.1.1 - 192.168.1.254"},
		{"10.0.0.0/30", "10.0.0.1 - 10.0.0.2"},
		{"10.0.0.0/31", "10.0.0.0 - 10.0.0.1"}, // Point-to-point
		{"10.0.0.1/32", "10.0.0.1"},             // Single host
	}

	for _, tt := range tests {
		t.Run(tt.cidr, func(t *testing.T) {
			s, _ := NewSubnet(tt.cidr)
			if got := s.UsableRange(); got != tt.want {
				t.Errorf("UsableRange() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatHosts(t *testing.T) {
	tests := []struct {
		cidr string
		want string
	}{
		{"10.0.0.0/24", "254"},
		{"10.0.0.0/16", "65.5K"},
		{"10.0.0.0/8", "16.8M"},
		{"10.0.0.0/32", "1"},
	}

	for _, tt := range tests {
		t.Run(tt.cidr, func(t *testing.T) {
			s, _ := NewSubnet(tt.cidr)
			if got := s.FormatHosts(); got != tt.want {
				t.Errorf("FormatHosts() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDepthAndPosition(t *testing.T) {
	s, _ := NewSubnet("10.0.0.0/24")
	s.Divide()
	s.Left.Divide()

	// Root should be depth 0
	if s.Depth != 0 {
		t.Errorf("root Depth = %d, want 0", s.Depth)
	}

	// First level children should be depth 1
	if s.Left.Depth != 1 || s.Right.Depth != 1 {
		t.Error("first level children should have depth 1")
	}

	// Second level should be depth 2
	if s.Left.Left.Depth != 2 || s.Left.Right.Depth != 2 {
		t.Error("second level children should have depth 2")
	}

	// Check positions
	if s.Left.Position != 0 || s.Right.Position != 1 {
		t.Error("first level positions should be 0 and 1")
	}
	if s.Left.Left.Position != 0 || s.Left.Right.Position != 1 {
		t.Error("second level positions should be 0 and 1")
	}
}
