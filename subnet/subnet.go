package subnet

import (
	"fmt"
	"net"
	"strings"
)

// Subnet represents a network subnet that can be divided
type Subnet struct {
	Network  net.IPNet
	Left     *Subnet // First half when divided
	Right    *Subnet // Second half when divided
	Parent   *Subnet
	Depth    int
	Position int // Position in the tree for coloring
}

// NewSubnet creates a new subnet from CIDR notation
func NewSubnet(cidr string) (*Subnet, error) {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR: %w", err)
	}
	return &Subnet{
		Network:  *network,
		Depth:    0,
		Position: 0,
	}, nil
}

// IsDivided returns true if this subnet has been split
func (s *Subnet) IsDivided() bool {
	return s.Left != nil && s.Right != nil
}

// CanDivide returns true if this subnet can be further divided
func (s *Subnet) CanDivide() bool {
	ones, _ := s.Network.Mask.Size()
	return ones < 32 && !s.IsDivided()
}

// Divide splits the subnet into two equal halves
func (s *Subnet) Divide() error {
	ones, bits := s.Network.Mask.Size()
	if ones >= bits {
		return fmt.Errorf("cannot divide /%d further", ones)
	}
	if s.IsDivided() {
		return fmt.Errorf("subnet already divided")
	}

	newMask := net.CIDRMask(ones+1, bits)

	// First half keeps the same network address
	leftNet := net.IPNet{
		IP:   s.Network.IP,
		Mask: newMask,
	}

	// Second half starts at the midpoint
	rightIP := make(net.IP, len(s.Network.IP))
	copy(rightIP, s.Network.IP)

	// Add half the size to get the second network
	size := uint32(1) << (32 - ones - 1)
	ip32 := ipToUint32(rightIP)
	ip32 += size
	rightIP = uint32ToIP(ip32)

	rightNet := net.IPNet{
		IP:   rightIP,
		Mask: newMask,
	}

	s.Left = &Subnet{
		Network:  leftNet,
		Parent:   s,
		Depth:    s.Depth + 1,
		Position: s.Position * 2,
	}
	s.Right = &Subnet{
		Network:  rightNet,
		Parent:   s,
		Depth:    s.Depth + 1,
		Position: s.Position*2 + 1,
	}

	return nil
}

// Join merges the two child subnets back into this one
func (s *Subnet) Join() {
	s.Left = nil
	s.Right = nil
}

// GetLeaves returns all leaf subnets (undivided) in order
func (s *Subnet) GetLeaves() []*Subnet {
	if !s.IsDivided() {
		return []*Subnet{s}
	}
	leaves := s.Left.GetLeaves()
	leaves = append(leaves, s.Right.GetLeaves()...)
	return leaves
}

// CIDR returns the CIDR notation string
func (s *Subnet) CIDR() string {
	ones, _ := s.Network.Mask.Size()
	return fmt.Sprintf("%s/%d", s.Network.IP.String(), ones)
}

// Netmask returns the dotted decimal netmask
func (s *Subnet) Netmask() string {
	return net.IP(s.Network.Mask).String()
}

// FirstIP returns the network address
func (s *Subnet) FirstIP() string {
	return s.Network.IP.String()
}

// LastIP returns the broadcast address
func (s *Subnet) LastIP() string {
	ones, bits := s.Network.Mask.Size()
	size := uint32(1) << (bits - ones)
	ip32 := ipToUint32(s.Network.IP)
	return uint32ToIP(ip32 + size - 1).String()
}

// FirstUsable returns the first usable host IP
func (s *Subnet) FirstUsable() string {
	ones, _ := s.Network.Mask.Size()
	if ones >= 31 {
		return s.Network.IP.String()
	}
	ip32 := ipToUint32(s.Network.IP)
	return uint32ToIP(ip32 + 1).String()
}

// LastUsable returns the last usable host IP
func (s *Subnet) LastUsable() string {
	ones, bits := s.Network.Mask.Size()
	if ones >= 31 {
		return s.LastIP()
	}
	size := uint32(1) << (bits - ones)
	ip32 := ipToUint32(s.Network.IP)
	return uint32ToIP(ip32 + size - 2).String()
}

// HostCount returns the number of usable hosts
func (s *Subnet) HostCount() uint32 {
	ones, bits := s.Network.Mask.Size()
	size := uint32(1) << (bits - ones)
	if ones == 32 {
		return 1
	}
	if ones == 31 {
		return 2
	}
	return size - 2
}

// TotalAddresses returns the total number of addresses
func (s *Subnet) TotalAddresses() uint32 {
	ones, bits := s.Network.Mask.Size()
	return uint32(1) << (bits - ones)
}

// MaskBits returns the CIDR prefix length
func (s *Subnet) MaskBits() int {
	ones, _ := s.Network.Mask.Size()
	return ones
}

// AddressRange returns a formatted range string
func (s *Subnet) AddressRange() string {
	return fmt.Sprintf("%s - %s", s.FirstIP(), s.LastIP())
}

// UsableRange returns a formatted usable range string
func (s *Subnet) UsableRange() string {
	ones, _ := s.Network.Mask.Size()
	if ones == 32 {
		return s.FirstIP()
	}
	return fmt.Sprintf("%s - %s", s.FirstUsable(), s.LastUsable())
}

// FormatHosts returns a human-readable host count
func (s *Subnet) FormatHosts() string {
	count := s.HostCount()
	if count >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(count)/1000000)
	}
	if count >= 1000 {
		return fmt.Sprintf("%.1fK", float64(count)/1000)
	}
	return fmt.Sprintf("%d", count)
}

// Helper functions for IP manipulation
func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIP(n uint32) net.IP {
	return net.IPv4(byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
}

// ParseNetwork parses a network address and mask bits
func ParseNetwork(address string, maskBits int) (*Subnet, error) {
	// Clean up the address
	address = strings.TrimSpace(address)

	// If address contains /, parse as CIDR
	if strings.Contains(address, "/") {
		return NewSubnet(address)
	}

	// Otherwise combine address and mask bits
	if maskBits < 0 || maskBits > 32 {
		return nil, fmt.Errorf("mask bits must be between 0 and 32")
	}

	ip := net.ParseIP(address)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP address: %s", address)
	}

	cidr := fmt.Sprintf("%s/%d", address, maskBits)
	return NewSubnet(cidr)
}
