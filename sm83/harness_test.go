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

func TestStep_FetchesAndAdvancesPC(t *testing.T) {
	var mem flatMemory
	cpu := NewCPU(&mem)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected Step() to panic on unimplemented opcode 0x00")
		}
		if cpu.Reg.PC != 1 {
			t.Fatalf("PC after fetch = %d, want 1", cpu.Reg.PC)
		}
	}()

	cpu.Step()
}
