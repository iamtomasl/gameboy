package sm83

import "testing"

// flatMemory is a trivial Bus implementation: a full 64KB address space
// backed by a single byte array. Used to exercise the CPU in isolation
// before any Game Boy specific memory map exists.
type flatMemory [65536]byte

func (m *flatMemory) ReadByte(addr uint16) uint8       { return m[addr] }
func (m *flatMemory) WriteByte(addr uint16, val uint8) { m[addr] = val }

func TestFlatMemory_ReadWrite(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x1234, 0x56)
	if got := mem.ReadByte(0x1234); got != 0x56 {
		t.Fatalf("ReadByte(0x1234) = 0x%02X, want 0x56", got)
	}
}

func TestStep_NOP(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x00)

	cpu := NewCPU(&mem)
	cycles := cpu.Step()

	if cycles != 4 {
		t.Fatalf("Step() returned %d cycles, want 4", cycles)
	}

	if cpu.Reg.PC != 1 {
		t.Fatalf("PC after NOP = %d, want 1", cpu.Reg.PC)
	}
}
