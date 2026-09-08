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

func TestStep_LD_B_d8(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x06) // LD B,d8
	mem.WriteByte(0x0001, 0x42) // immediate value

	cpu := NewCPU(&mem)
	cycles := cpu.Step()

	if cycles != 8 {
		t.Fatalf("Step() returned %d cycles, want 8", cycles)
	}
	if cpu.Reg.B != 0x42 {
		t.Fatalf("B = 0x%02X, want 0x42", cpu.Reg.B)
	}
	if cpu.Reg.PC != 2 {
		t.Fatalf("PC after LD B,d8 = %d, want 2", cpu.Reg.PC)
	}
}

func TestStep_LD_B_C(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x41) // LD B,C

	cpu := NewCPU(&mem)
	cpu.Reg.C = 0x7A

	cycles := cpu.Step()

	if cycles != 4 {
		t.Fatalf("Step() returned %d cycles, want 4", cycles)
	}
	if cpu.Reg.B != 0x7A {
		t.Fatalf("B = 0x%02X, want 0x7A", cpu.Reg.B)
	}
	if cpu.Reg.PC != 1 {
		t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
	}
}
