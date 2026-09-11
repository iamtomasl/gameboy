package sm83

import (
	"fmt"
	"testing"
)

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

func TestStep_LD_B_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD B,B", 0x40, func(r *Registers, v uint8) { r.B = v }},
		{"LD B,C", 0x41, func(r *Registers, v uint8) { r.C = v }},
		{"LD B,D", 0x42, func(r *Registers, v uint8) { r.D = v }},
		{"LD B,E", 0x43, func(r *Registers, v uint8) { r.E = v }},
		{"LD B,H", 0x44, func(r *Registers, v uint8) { r.H = v }},
		{"LD B,L", 0x45, func(r *Registers, v uint8) { r.L = v }},
		{"LD B,A", 0x47, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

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
		})
	}
}

func TestStep_LD_C_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD C,B", 0x48, func(r *Registers, v uint8) { r.B = v }},
		{"LD C,C", 0x49, func(r *Registers, v uint8) { r.C = v }},
		{"LD C,D", 0x4A, func(r *Registers, v uint8) { r.D = v }},
		{"LD C,E", 0x4B, func(r *Registers, v uint8) { r.E = v }},
		{"LD C,H", 0x4C, func(r *Registers, v uint8) { r.H = v }},
		{"LD C,L", 0x4D, func(r *Registers, v uint8) { r.L = v }},
		{"LD C,A", 0x4F, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.C != 0x7A {
				t.Fatalf("C = 0x%02X, want 0x7A", cpu.Reg.C)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_D_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD D,B", 0x50, func(r *Registers, v uint8) { r.B = v }},
		{"LD D,C", 0x51, func(r *Registers, v uint8) { r.C = v }},
		{"LD D,D", 0x52, func(r *Registers, v uint8) { r.D = v }},
		{"LD D,E", 0x53, func(r *Registers, v uint8) { r.E = v }},
		{"LD D,H", 0x54, func(r *Registers, v uint8) { r.H = v }},
		{"LD D,L", 0x55, func(r *Registers, v uint8) { r.L = v }},
		{"LD D,A", 0x57, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.D != 0x7A {
				t.Fatalf("D = 0x%02X, want 0x7A", cpu.Reg.D)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_E_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD E,B", 0x58, func(r *Registers, v uint8) { r.B = v }},
		{"LD E,C", 0x59, func(r *Registers, v uint8) { r.C = v }},
		{"LD E,D", 0x5A, func(r *Registers, v uint8) { r.D = v }},
		{"LD E,E", 0x5B, func(r *Registers, v uint8) { r.E = v }},
		{"LD E,H", 0x5C, func(r *Registers, v uint8) { r.H = v }},
		{"LD E,L", 0x5D, func(r *Registers, v uint8) { r.L = v }},
		{"LD E,A", 0x5F, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.E != 0x7A {
				t.Fatalf("E = 0x%02X, want 0x7A", cpu.Reg.E)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_H_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD H,B", 0x60, func(r *Registers, v uint8) { r.B = v }},
		{"LD H,C", 0x61, func(r *Registers, v uint8) { r.C = v }},
		{"LD H,D", 0x62, func(r *Registers, v uint8) { r.D = v }},
		{"LD H,E", 0x63, func(r *Registers, v uint8) { r.E = v }},
		{"LD H,H", 0x64, func(r *Registers, v uint8) { r.H = v }},
		{"LD H,L", 0x65, func(r *Registers, v uint8) { r.L = v }},
		{"LD H,A", 0x67, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.H != 0x7A {
				t.Fatalf("H = 0x%02X, want 0x7A", cpu.Reg.H)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_L_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD L,B", 0x68, func(r *Registers, v uint8) { r.B = v }},
		{"LD L,C", 0x69, func(r *Registers, v uint8) { r.C = v }},
		{"LD L,D", 0x6A, func(r *Registers, v uint8) { r.D = v }},
		{"LD L,E", 0x6B, func(r *Registers, v uint8) { r.E = v }},
		{"LD L,H", 0x6C, func(r *Registers, v uint8) { r.H = v }},
		{"LD L,L", 0x6D, func(r *Registers, v uint8) { r.L = v }},
		{"LD L,A", 0x6F, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.L != 0x7A {
				t.Fatalf("L = 0x%02X, want 0x7A", cpu.Reg.L)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
	}{
		{"LD A,B", 0x78, func(r *Registers, v uint8) { r.B = v }},
		{"LD A,C", 0x79, func(r *Registers, v uint8) { r.C = v }},
		{"LD A,D", 0x7A, func(r *Registers, v uint8) { r.D = v }},
		{"LD A,E", 0x7B, func(r *Registers, v uint8) { r.E = v }},
		{"LD A,H", 0x7C, func(r *Registers, v uint8) { r.H = v }},
		{"LD A,L", 0x7D, func(r *Registers, v uint8) { r.L = v }},
		{"LD A,A", 0x7F, func(r *Registers, v uint8) { r.A = v }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != 0x7A {
				t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after LD B,C = %d, want 1", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_r_HL(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		getDst func(r *Registers) uint8
	}{
		{"LD B,(HL)", 0x46, func(r *Registers) uint8 { return r.B }},
		{"LD C,(HL)", 0x4E, func(r *Registers) uint8 { return r.C }},
		{"LD D,(HL)", 0x56, func(r *Registers) uint8 { return r.D }},
		{"LD E,(HL)", 0x5E, func(r *Registers) uint8 { return r.E }},
		{"LD H,(HL)", 0x66, func(r *Registers) uint8 { return r.H }},
		{"LD L,(HL)", 0x6E, func(r *Registers) uint8 { return r.L }},
		{"LD A,(HL)", 0x7E, func(r *Registers) uint8 { return r.A }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x1000, 0x7A)

			cpu := NewCPU(&mem)
			cpu.Reg.SetHL(0x1000)

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := tt.getDst(&cpu.Reg); got != 0x7A {
				t.Fatalf("dst register = 0x%02X, want 0x7A", got)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after %s = %d, want 1", tt.name, cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_HL_r(t *testing.T) {
	tests := []struct {
		name    string
		opcode  uint8
		setSrc  func(r *Registers, v uint8)
		wantVal uint8
	}{
		{"LD (HL),B", 0x70, func(r *Registers, v uint8) { r.B = v }, 0x7A},
		{"LD (HL),C", 0x71, func(r *Registers, v uint8) { r.C = v }, 0x7A},
		{"LD (HL),D", 0x72, func(r *Registers, v uint8) { r.D = v }, 0x7A},
		{"LD (HL),E", 0x73, func(r *Registers, v uint8) { r.E = v }, 0x7A},
		{"LD (HL),A", 0x77, func(r *Registers, v uint8) { r.A = v }, 0x7A},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory

			cpu := NewCPU(&mem)
			cpu.Reg.SetHL(0x1000)
			mem.WriteByte(0x0000, tt.opcode)
			tt.setSrc(&cpu.Reg, 0x7A)

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := mem.ReadByte(0x1000); got != tt.wantVal {
				t.Fatalf("mem[0x1000] = 0x%02X, want 0x%02X", got, tt.wantVal)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after %s = %d, want 1", tt.name, cpu.Reg.PC)
			}
		})
	}

	// H and L are tested separately since they're also part of the address
	// itself — setting HL to 0x1000 and then writing H or L into memory
	// means the value written is derived from the same address, not an
	// independent value like the other registers above.
	t.Run("LD (HL),H", func(t *testing.T) {
		var mem flatMemory
		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x1000)
		mem.WriteByte(0x0000, 0x74)

		cpu.Step()

		if got := mem.ReadByte(0x1000); got != 0x10 {
			t.Fatalf("mem[0x1000] = 0x%02X, want 0x10", got)
		}
	})

	t.Run("LD (HL),L", func(t *testing.T) {
		var mem flatMemory
		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x1000)
		mem.WriteByte(0x0000, 0x75)

		cpu.Step()

		if got := mem.ReadByte(0x1000); got != 0x00 {
			t.Fatalf("mem[0x1000] = 0x%02X, want 0x00", got)
		}
	})
}

func TestStep_HALT(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x76) // HALT
	mem.WriteByte(0x0001, 0x00) // NOP - should never actually be fetched below

	cpu := NewCPU(&mem)

	cycles := cpu.Step()
	if cycles != 4 {
		t.Fatalf("Step() returned %d cycles, want 4", cycles)
	}
	if !cpu.Halted {
		t.Fatalf("expected Halted to be true after HALT")
	}
	if cpu.Reg.PC != 1 {
		t.Fatalf("PC after HALT = %d, want 1", cpu.Reg.PC)
	}

	// Stepping again while halted should idle, not advance PC or fetch
	// the NOP sitting at 0x0001.
	cycles = cpu.Step()
	if cycles != 4 {
		t.Fatalf("Step() while halted returned %d cycles, want 4", cycles)
	}
	if cpu.Reg.PC != 1 {
		t.Fatalf("PC after idling while halted = %d, want unchanged at 1", cpu.Reg.PC)
	}
}

func TestStep_LD_r_d8(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		getDst func(r *Registers) uint8
	}{
		{"LD C,d8", 0x0E, func(r *Registers) uint8 { return r.C }},
		{"LD D,d8", 0x16, func(r *Registers) uint8 { return r.D }},
		{"LD E,d8", 0x1E, func(r *Registers) uint8 { return r.E }},
		{"LD H,d8", 0x26, func(r *Registers) uint8 { return r.H }},
		{"LD L,d8", 0x2E, func(r *Registers) uint8 { return r.L }},
		{"LD A,d8", 0x3E, func(r *Registers) uint8 { return r.A }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x0001, 0x42)

			cpu := NewCPU(&mem)
			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := tt.getDst(&cpu.Reg); got != 0x42 {
				t.Fatalf("dst register = 0x%02X, want 0x42", got)
			}
			if cpu.Reg.PC != 2 {
				t.Fatalf("PC after %s = %d, want 2", tt.name, cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_HL_d8(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x36) // LD (HL),d8
	mem.WriteByte(0x0001, 0x99) // immediate value

	cpu := NewCPU(&mem)
	cpu.Reg.SetHL(0x1000)

	cycles := cpu.Step()

	if cycles != 12 {
		t.Fatalf("Step() returned %d cycles, want 12", cycles)
	}
	if got := mem.ReadByte(0x1000); got != 0x99 {
		t.Fatalf("mem[0x1000] = 0x%02X, want 0x99", got)
	}
	if cpu.Reg.PC != 2 {
		t.Fatalf("PC after LD (HL),d8 = %d, want 2", cpu.Reg.PC)
	}
}

func TestStep_LD_A_BCDE(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setPtr func(r *Registers, addr uint16)
	}{
		{"LD A,(BC)", 0x0A, func(r *Registers, addr uint16) { r.SetBC(addr) }},
		{"LD A,(DE)", 0x1A, func(r *Registers, addr uint16) { r.SetDE(addr) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x1000, 0x7A)

			cpu := NewCPU(&mem)
			tt.setPtr(&cpu.Reg, 0x1000)

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if cpu.Reg.A != 0x7A {
				t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after %s = %d, want 1", tt.name, cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_BCDE_A(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setPtr func(r *Registers, addr uint16)
	}{
		{"LD (BC),A", 0x02, func(r *Registers, addr uint16) { r.SetBC(addr) }},
		{"LD (DE),A", 0x12, func(r *Registers, addr uint16) { r.SetDE(addr) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setPtr(&cpu.Reg, 0x1000)
			cpu.Reg.A = 0x7A

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := mem.ReadByte(0x1000); got != 0x7A {
				t.Fatalf("mem[0x1000] = 0x%02X, want 0x7A", got)
			}
			if cpu.Reg.PC != 1 {
				t.Fatalf("PC after %s = %d, want 1", tt.name, cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_HLIncDec_A(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		wantHL uint16
	}{
		{"LD (HL+),A", 0x22, 0x1001},
		{"LD (HL-),A", 0x32, 0x0FFF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.SetHL(0x1000)
			cpu.Reg.A = 0x7A

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := mem.ReadByte(0x1000); got != 0x7A {
				t.Fatalf("mem[0x1000] = 0x%02X, want 0x7A", got)
			}
			if cpu.Reg.HL() != tt.wantHL {
				t.Fatalf("HL after %s = 0x%04X, want 0x%04X", tt.name, cpu.Reg.HL(), tt.wantHL)
			}
		})
	}
}

func TestStep_LD_A_HLIncDec(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		wantHL uint16
	}{
		{"LD A,(HL+)", 0x2A, 0x1001},
		{"LD A,(HL-)", 0x3A, 0x0FFF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x1000, 0x7A)

			cpu := NewCPU(&mem)
			cpu.Reg.SetHL(0x1000)

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if cpu.Reg.A != 0x7A {
				t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
			}
			if cpu.Reg.HL() != tt.wantHL {
				t.Fatalf("HL after %s = 0x%04X, want 0x%04X", tt.name, cpu.Reg.HL(), tt.wantHL)
			}
		})
	}
}

func TestStep_LD_a16_A(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xEA) // LD (a16),A
	mem.WriteByte(0x0001, 0x00) // low byte of address
	mem.WriteByte(0x0002, 0x90) // high byte -> address 0x9000

	cpu := NewCPU(&mem)
	cpu.Reg.A = 0x7A

	cycles := cpu.Step()

	if cycles != 16 {
		t.Fatalf("Step() returned %d cycles, want 16", cycles)
	}
	if got := mem.ReadByte(0x9000); got != 0x7A {
		t.Fatalf("mem[0x9000] = 0x%02X, want 0x7A", got)
	}
	if cpu.Reg.PC != 3 {
		t.Fatalf("PC after LD (a16),A = %d, want 3", cpu.Reg.PC)
	}
}

func TestStep_LD_A_a16(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xFA) // LD A,(a16)
	mem.WriteByte(0x0001, 0x00)
	mem.WriteByte(0x0002, 0x90) // address 0x9000
	mem.WriteByte(0x9000, 0x7A)

	cpu := NewCPU(&mem)
	cycles := cpu.Step()

	if cycles != 16 {
		t.Fatalf("Step() returned %d cycles, want 16", cycles)
	}
	if cpu.Reg.A != 0x7A {
		t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
	}
	if cpu.Reg.PC != 3 {
		t.Fatalf("PC after LD A,(a16) = %d, want 3", cpu.Reg.PC)
	}
}

func TestStep_LDH(t *testing.T) {
	t.Run("LDH (a8),A", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xE0)
		mem.WriteByte(0x0001, 0x80) // offset -> 0xFF80

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x7A

		cycles := cpu.Step()
		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		if got := mem.ReadByte(0xFF80); got != 0x7A {
			t.Fatalf("mem[0xFF80] = 0x%02X, want 0x7A", got)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after LDH (a8),A = %d, want 2", cpu.Reg.PC)
		}
	})

	t.Run("LDH A,(a8)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xF0)
		mem.WriteByte(0x0001, 0x80)
		mem.WriteByte(0xFF80, 0x7A)

		cpu := NewCPU(&mem)
		cycles := cpu.Step()
		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		if cpu.Reg.A != 0x7A {
			t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after LDH A,(a8) = %d, want 2", cpu.Reg.PC)
		}
	})

	t.Run("LD (C),A", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xE2)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x7A
		cpu.Reg.C = 0x80 // -> 0xFF80

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if got := mem.ReadByte(0xFF80); got != 0x7A {
			t.Fatalf("mem[0xFF80] = 0x%02X, want 0x7A", got)
		}
		if cpu.Reg.PC != 1 {
			t.Fatalf("PC after LD (C),A = %d, want 1", cpu.Reg.PC)
		}
	})

	t.Run("LD A,(C)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xF2)
		mem.WriteByte(0xFF80, 0x7A)

		cpu := NewCPU(&mem)
		cpu.Reg.C = 0x80

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x7A {
			t.Fatalf("A = 0x%02X, want 0x7A", cpu.Reg.A)
		}
		if cpu.Reg.PC != 1 {
			t.Fatalf("PC after LD A,(C) = %d, want 1", cpu.Reg.PC)
		}
	})
}

func TestStep_LD_rr_d16(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		getVal func(r *Registers) uint16
	}{
		{"LD BC,d16", 0x01, func(r *Registers) uint16 { return r.BC() }},
		{"LD DE,d16", 0x11, func(r *Registers) uint16 { return r.DE() }},
		{"LD HL,d16", 0x21, func(r *Registers) uint16 { return r.HL() }},
		{"LD SP,d16", 0x31, func(r *Registers) uint16 { return r.SP }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x0001, 0x34) // low byte
			mem.WriteByte(0x0002, 0x12) // high byte -> 0x1234

			cpu := NewCPU(&mem)
			cycles := cpu.Step()

			if cycles != 12 {
				t.Fatalf("Step() returned %d cycles, want 12", cycles)
			}
			if got := tt.getVal(&cpu.Reg); got != 0x1234 {
				t.Fatalf("dst = 0x%04X, want 0x1234", got)
			}
			if cpu.Reg.PC != 3 {
				t.Fatalf("PC after %s = %d, want 3", tt.name, cpu.Reg.PC)
			}
		})
	}
}

func TestStep_LD_SP_HL(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xF9) // LD SP,HL

	cpu := NewCPU(&mem)
	cpu.Reg.SetHL(0xBEEF)

	cycles := cpu.Step()

	if cycles != 8 {
		t.Fatalf("Step() returned %d cycles, want 8", cycles)
	}
	if cpu.Reg.SP != 0xBEEF {
		t.Fatalf("SP = 0x%04X, want 0xBEEF", cpu.Reg.SP)
	}
	if cpu.Reg.PC != 1 {
		t.Fatalf("PC after LD SP,HL = %d, want 1", cpu.Reg.PC)
	}
}

func TestStep_LD_a16_SP(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x08) // LD (a16),SP
	mem.WriteByte(0x0001, 0x00)
	mem.WriteByte(0x0002, 0x90) // address 0x9000

	cpu := NewCPU(&mem)
	cpu.Reg.SP = 0xBEEF

	cycles := cpu.Step()

	if cycles != 20 {
		t.Fatalf("Step() returned %d cycles, want 20", cycles)
	}
	if got := mem.ReadByte(0x9000); got != 0xEF {
		t.Fatalf("mem[0x9000] = 0x%02X, want 0xEF (low byte)", got)
	}
	if got := mem.ReadByte(0x9001); got != 0xBE {
		t.Fatalf("mem[0x9001] = 0x%02X, want 0xBE (high byte)", got)
	}
	if cpu.Reg.PC != 3 {
		t.Fatalf("PC after LD (a16),SP = %d, want 3", cpu.Reg.PC)
	}
}

func TestStep_LD_HL_SPr8(t *testing.T) {
	tests := []struct {
		name   string
		sp     uint16
		offset uint8 // raw byte; may represent a negative r8
		wantHL uint16
		wantH  bool
		wantC  bool
	}{
		{"positive, no carry", 0x0005, 0x02, 0x0007, false, false},
		{"positive, wraps with carry+half-carry", 0xFFFF, 0x01, 0x0000, true, true},
		{"negative offset, still sets carry+half-carry", 0x0005, 0xFF /* -1 */, 0x0004, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, 0xF8) // LD HL,SP+r8
			mem.WriteByte(0x0001, tt.offset)

			cpu := NewCPU(&mem)
			cpu.Reg.SP = tt.sp

			cycles := cpu.Step()

			if cycles != 12 {
				t.Fatalf("Step() returned %d cycles, want 12", cycles)
			}
			if cpu.Reg.HL() != tt.wantHL {
				t.Fatalf("HL = 0x%04X, want 0x%04X", cpu.Reg.HL(), tt.wantHL)
			}
			if cpu.Reg.Flag(FlagZ) {
				t.Fatal("Z flag should always be cleared for this instruction")
			}
			if cpu.Reg.Flag(FlagN) {
				t.Fatal("N flag should always be cleared for this instruction")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H flag = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C flag = %v, want %v", got, tt.wantC)
			}
			if cpu.Reg.PC != 2 {
				t.Fatalf("PC after LD HL,SP+r8 = %d, want 2", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_ADD_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8) // no-op for ADD A,A
		a, src uint8
		wantA  uint8
		wantZ  bool
		wantH  bool
		wantC  bool
	}{
		{"ADD A,B no flags", 0x80, func(r *Registers, v uint8) { r.B = v }, 0x10, 0x20, 0x30, false, false, false},
		{"ADD A,C half-carry", 0x81, func(r *Registers, v uint8) { r.C = v }, 0x0F, 0x01, 0x10, false, true, false},
		{"ADD A,D carry", 0x82, func(r *Registers, v uint8) { r.D = v }, 0xFF, 0x01, 0x00, true, true, true},
		{"ADD A,A doubling", 0x87, func(r *Registers, v uint8) { r.A = v }, 0x08, 0x08, 0x10, false, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be cleared after ADD")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
		})
	}
}

func TestStep_ADD_A_HL(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x86) // ADD A,(HL)
	mem.WriteByte(0x1000, 0x22)

	cpu := NewCPU(&mem)
	cpu.Reg.A = 0x10
	cpu.Reg.SetHL(0x1000)

	cycles := cpu.Step()

	if cycles != 8 {
		t.Fatalf("Step() returned %d cycles, want 8", cycles)
	}
	if cpu.Reg.A != 0x32 {
		t.Fatalf("A = 0x%02X, want 0x32", cpu.Reg.A)
	}
}

func TestStep_ADD_A_d8(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xC6) // ADD A,d8
	mem.WriteByte(0x0001, 0x22)

	cpu := NewCPU(&mem)
	cpu.Reg.A = 0x10

	cycles := cpu.Step()

	if cycles != 8 {
		t.Fatalf("Step() returned %d cycles, want 8", cycles)
	}
	if cpu.Reg.A != 0x32 {
		t.Fatalf("A = 0x%02X, want 0x32", cpu.Reg.A)
	}
	if cpu.Reg.PC != 2 {
		t.Fatalf("PC after ADD A,d8 = %d, want 2", cpu.Reg.PC)
	}
}

func TestStep_ADC_A_r(t *testing.T) {
	tests := []struct {
		name    string
		opcode  uint8
		setSrc  func(r *Registers, v uint8)
		a, src  uint8
		carryIn bool
		wantA   uint8
		wantZ   bool
		wantH   bool
		wantC   bool
	}{
		{"ADC A,B no carry-in", 0x88, func(r *Registers, v uint8) { r.B = v }, 0x10, 0x20, false, 0x30, false, false, false},
		{"ADC A,C with carry-in", 0x89, func(r *Registers, v uint8) { r.C = v }, 0x10, 0x20, true, 0x31, false, false, false},
		{"ADC A,D carry-in causes half-carry", 0x8A, func(r *Registers, v uint8) { r.D = v }, 0x0E, 0x01, true, 0x10, false, true, false},
		{"ADC A,E carry-in causes carry", 0x8B, func(r *Registers, v uint8) { r.E = v }, 0xFF, 0x00, true, 0x00, true, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			cpu.Reg.SetFlag(FlagC, tt.carryIn)
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be cleared after ADC")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
		})
	}
}

func TestStep_ADC_A_HL_d8(t *testing.T) {
	t.Run("ADC A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x8E)
		mem.WriteByte(0x1000, 0x01)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x10
		cpu.Reg.SetHL(0x1000)
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x12 {
			t.Fatalf("A = 0x%02X, want 0x12", cpu.Reg.A)
		}
	})

	t.Run("ADC A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xCE)
		mem.WriteByte(0x0001, 0x01)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x10
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x12 {
			t.Fatalf("A = 0x%02X, want 0x12", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after ADC A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_SUB_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
		a, src uint8
		wantA  uint8
		wantZ  bool
		wantH  bool
		wantC  bool
	}{
		{"SUB B no borrow", 0x90, func(r *Registers, v uint8) { r.B = v }, 0x30, 0x10, 0x20, false, false, false},
		{"SUB C exact zero", 0x91, func(r *Registers, v uint8) { r.C = v }, 0x10, 0x10, 0x00, true, false, false},
		{"SUB D half-borrow", 0x92, func(r *Registers, v uint8) { r.D = v }, 0x10, 0x01, 0x0F, false, true, false},
		{"SUB E full borrow", 0x93, func(r *Registers, v uint8) { r.E = v }, 0x00, 0x01, 0xFF, false, true, true},
		{"SUB A always zero", 0x97, func(r *Registers, v uint8) { r.A = v }, 0x42, 0x42, 0x00, true, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if !cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be set after SUB")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
		})
	}
}

func TestStep_SUB_HL_d8(t *testing.T) {
	t.Run("SUB (HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x96)
		mem.WriteByte(0x1000, 0x10)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x30
		cpu.Reg.SetHL(0x1000)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x20 {
			t.Fatalf("A = 0x%02X, want 0x20", cpu.Reg.A)
		}
	})

	t.Run("SUB d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xD6)
		mem.WriteByte(0x0001, 0x10)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x30

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x20 {
			t.Fatalf("A = 0x%02X, want 0x20", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after SUB d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_SBC_A_r(t *testing.T) {
	tests := []struct {
		name     string
		opcode   uint8
		setSrc   func(r *Registers, v uint8)
		a, src   uint8
		borrowIn bool
		wantA    uint8
		wantZ    bool
		wantH    bool
		wantC    bool
	}{
		{"SBC A,B no borrow-in", 0x98, func(r *Registers, v uint8) { r.B = v }, 0x30, 0x10, false, 0x20, false, false, false},
		{"SBC A,C with borrow-in", 0x99, func(r *Registers, v uint8) { r.C = v }, 0x30, 0x10, true, 0x1F, false, true, false},
		{"SBC A,D borrow-in causes half-borrow", 0x9A, func(r *Registers, v uint8) { r.D = v }, 0x10, 0x00, true, 0x0F, false, true, false},
		{"SBC A,E borrow-in causes full borrow", 0x9B, func(r *Registers, v uint8) { r.E = v }, 0x00, 0x00, true, 0xFF, false, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			cpu.Reg.SetFlag(FlagC, tt.borrowIn)
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if !cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be set after SBC")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
		})
	}
}

func TestStep_SBC_A_HL_d8(t *testing.T) {
	t.Run("SBC A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x9E)
		mem.WriteByte(0x1000, 0x01)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x10
		cpu.Reg.SetHL(0x1000)
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x0E {
			t.Fatalf("A = 0x%02X, want 0x0E", cpu.Reg.A)
		}
	})

	t.Run("SBC A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xDE)
		mem.WriteByte(0x0001, 0x01)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x10
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x0E {
			t.Fatalf("A = 0x%02X, want 0x0E", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after SBC A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_AND_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
		a, src uint8
		wantA  uint8
		wantZ  bool
	}{
		{"AND B partial overlap", 0xA0, func(r *Registers, v uint8) { r.B = v }, 0xF0, 0x3C, 0x30, false},
		{"AND C no overlap -> zero", 0xA1, func(r *Registers, v uint8) { r.C = v }, 0xF0, 0x0F, 0x00, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be cleared after AND")
			}
			if !cpu.Reg.Flag(FlagH) {
				t.Fatal("H should always be SET after AND")
			}
			if cpu.Reg.Flag(FlagC) {
				t.Fatal("C should always be cleared after AND")
			}
		})
	}
}

func TestStep_AND_A_HL_d8(t *testing.T) {
	t.Run("AND A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xA6)
		mem.WriteByte(0x1000, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xFF
		cpu.Reg.SetHL(0x1000)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x0F {
			t.Fatalf("A = 0x%02X, want 0x0F", cpu.Reg.A)
		}
	})

	t.Run("AND A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xE6)
		mem.WriteByte(0x0001, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xFF

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x0F {
			t.Fatalf("A = 0x%02X, want 0x0F", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after AND A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_OR_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
		a, src uint8
		wantA  uint8
		wantZ  bool
	}{
		{"OR B combines bits", 0xB0, func(r *Registers, v uint8) { r.B = v }, 0xF0, 0x0F, 0xFF, false},
		{"OR C both zero", 0xB1, func(r *Registers, v uint8) { r.C = v }, 0x00, 0x00, 0x00, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) || cpu.Reg.Flag(FlagH) || cpu.Reg.Flag(FlagC) {
				t.Fatal("N, H, and C should all be cleared after OR")
			}
		})
	}
}

func TestStep_OR_A_HL_d8(t *testing.T) {
	t.Run("OR A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xB6)
		mem.WriteByte(0x1000, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xF0
		cpu.Reg.SetHL(0x1000)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0xFF {
			t.Fatalf("A = 0x%02X, want 0xFF", cpu.Reg.A)
		}
	})

	t.Run("OR A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xF6)
		mem.WriteByte(0x0001, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xF0

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0xFF {
			t.Fatalf("A = 0x%02X, want 0xFF", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after OR A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_XOR_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
		a, src uint8
		wantA  uint8
		wantZ  bool
	}{
		{"XOR B toggles differing bits", 0xA8, func(r *Registers, v uint8) { r.B = v }, 0xFF, 0x0F, 0xF0, false},
		{"XOR A,A always zeroes A", 0xAF, func(r *Registers, v uint8) { r.A = v }, 0x00, 0x7A, 0x00, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) || cpu.Reg.Flag(FlagH) || cpu.Reg.Flag(FlagC) {
				t.Fatal("N, H, and C should all be cleared after XOR")
			}
		})
	}
}

func TestStep_XOR_A_HL_d8(t *testing.T) {
	t.Run("XOR A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xAE)
		mem.WriteByte(0x1000, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xFF
		cpu.Reg.SetHL(0x1000)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0xF0 {
			t.Fatalf("A = 0x%02X, want 0xF0", cpu.Reg.A)
		}
	})

	t.Run("XOR A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xEE)
		mem.WriteByte(0x0001, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0xFF

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0xF0 {
			t.Fatalf("A = 0x%02X, want 0xF0", cpu.Reg.A)
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after XOR A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_CP_A_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		setSrc func(r *Registers, v uint8)
		a, src uint8
		wantZ  bool
		wantH  bool
		wantC  bool
	}{
		{"CP B equal", 0xB8, func(r *Registers, v uint8) { r.B = v }, 0x42, 0x42, true, false, false},
		{"CP C greater, no borrow", 0xB9, func(r *Registers, v uint8) { r.C = v }, 0x30, 0x10, false, false, false},
		{"CP D less, full borrow", 0xBA, func(r *Registers, v uint8) { r.D = v }, 0x00, 0x01, false, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			tt.setSrc(&cpu.Reg, tt.src)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.a {
				t.Fatalf("A = 0x%02X, want unchanged 0x%02X", cpu.Reg.A, tt.a)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if !cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be set after CP")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
		})
	}
}

func TestStep_CP_A_HL_d8(t *testing.T) {
	t.Run("CP A,(HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xBE)
		mem.WriteByte(0x1000, 0x42)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x42
		cpu.Reg.SetHL(0x1000)

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x42 {
			t.Fatalf("A = 0x%02X, want unchanged 0x42", cpu.Reg.A)
		}
		if !cpu.Reg.Flag(FlagZ) {
			t.Fatal("Z should be set when A equals operand")
		}
	})

	t.Run("CP A,d8", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xFE)
		mem.WriteByte(0x0001, 0x10)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0x00

		cycles := cpu.Step()
		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.A != 0x00 {
			t.Fatalf("A = 0x%02X, want unchanged 0x00", cpu.Reg.A)
		}
		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be set when A is less than operand")
		}
		if cpu.Reg.PC != 2 {
			t.Fatalf("PC after CP A,d8 = %d, want 2", cpu.Reg.PC)
		}
	})
}

func TestStep_INC_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		getReg func(r *Registers) uint8
		start  uint8
		wantV  uint8
		wantZ  bool
		wantH  bool
	}{
		{"INC B normal", 0x04, func(r *Registers) uint8 { return r.B }, 0x10, 0x11, false, false},
		{"INC C half-carry", 0x0C, func(r *Registers) uint8 { return r.C }, 0x0F, 0x10, false, true},
		{"INC D wraps to zero", 0x14, func(r *Registers) uint8 { return r.D }, 0xFF, 0x00, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.SetFlag(FlagC, true) // carry must survive INC untouched
			switch tt.opcode {
			case 0x04:
				cpu.Reg.B = tt.start
			case 0x0C:
				cpu.Reg.C = tt.start
			case 0x14:
				cpu.Reg.D = tt.start
			}

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if got := tt.getReg(&cpu.Reg); got != tt.wantV {
				t.Fatalf("register = 0x%02X, want 0x%02X", got, tt.wantV)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be cleared after INC")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if !cpu.Reg.Flag(FlagC) {
				t.Fatal("C should be untouched (still true) after INC")
			}
		})
	}
}

func TestStep_DEC_r(t *testing.T) {
	tests := []struct {
		name   string
		opcode uint8
		getReg func(r *Registers) uint8
		start  uint8
		wantV  uint8
		wantZ  bool
		wantH  bool
	}{
		{"DEC B normal", 0x05, func(r *Registers) uint8 { return r.B }, 0x10, 0x0F, false, true},
		{"DEC C to zero", 0x0D, func(r *Registers) uint8 { return r.C }, 0x01, 0x00, true, false},
		{"DEC D wraps below zero", 0x15, func(r *Registers) uint8 { return r.D }, 0x00, 0xFF, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.SetFlag(FlagC, true) // carry must survive DEC untouched
			switch tt.opcode {
			case 0x05:
				cpu.Reg.B = tt.start
			case 0x0D:
				cpu.Reg.C = tt.start
			case 0x15:
				cpu.Reg.D = tt.start
			}

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if got := tt.getReg(&cpu.Reg); got != tt.wantV {
				t.Fatalf("register = 0x%02X, want 0x%02X", got, tt.wantV)
			}
			if got := cpu.Reg.Flag(FlagZ); got != tt.wantZ {
				t.Fatalf("Z = %v, want %v", got, tt.wantZ)
			}
			if !cpu.Reg.Flag(FlagN) {
				t.Fatal("N should always be set after DEC")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if !cpu.Reg.Flag(FlagC) {
				t.Fatal("C should be untouched (still true) after DEC")
			}
		})
	}
}

func TestStep_INC_DEC_HL(t *testing.T) {
	t.Run("INC (HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x34)
		mem.WriteByte(0x1000, 0x0F)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x1000)
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		if got := mem.ReadByte(0x1000); got != 0x10 {
			t.Fatalf("mem[0x1000] = 0x%02X, want 0x10", got)
		}
		if !cpu.Reg.Flag(FlagH) {
			t.Fatal("H should be set (0x0F -> 0x10)")
		}
		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be untouched (still true) after INC (HL)")
		}
	})

	t.Run("DEC (HL)", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x35)
		mem.WriteByte(0x1000, 0x01)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x1000)
		cpu.Reg.SetFlag(FlagC, true)

		cycles := cpu.Step()
		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		if got := mem.ReadByte(0x1000); got != 0x00 {
			t.Fatalf("mem[0x1000] = 0x%02X, want 0x00", got)
		}
		if !cpu.Reg.Flag(FlagZ) {
			t.Fatal("Z should be set (result is zero)")
		}
		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be untouched (still true) after DEC (HL)")
		}
	})
}

func TestStep_INC_DEC_rr(t *testing.T) {
	tests := []struct {
		name    string
		opcode  uint8
		setup   func(r *Registers)
		getVal  func(r *Registers) uint16
		wantVal uint16
	}{
		{"INC BC", 0x03, func(r *Registers) { r.SetBC(0x00FF) }, func(r *Registers) uint16 { return r.BC() }, 0x0100},
		{"INC SP", 0x33, func(r *Registers) { r.SP = 0xFFFF }, func(r *Registers) uint16 { return r.SP }, 0x0000},
		{"DEC DE", 0x1B, func(r *Registers) { r.SetDE(0x0100) }, func(r *Registers) uint16 { return r.DE() }, 0x00FF},
		{"DEC HL", 0x2B, func(r *Registers) { r.SetHL(0x0000) }, func(r *Registers) uint16 { return r.HL() }, 0xFFFF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			tt.setup(&cpu.Reg)
			// Set every flag beforehand to confirm none of them move.
			cpu.Reg.F = FlagZ | FlagN | FlagH | FlagC

			cycles := cpu.Step()

			if cycles != 8 {
				t.Fatalf("Step() returned %d cycles, want 8", cycles)
			}
			if got := tt.getVal(&cpu.Reg); got != tt.wantVal {
				t.Fatalf("value = 0x%04X, want 0x%04X", got, tt.wantVal)
			}
			if cpu.Reg.F != FlagZ|FlagN|FlagH|FlagC {
				t.Fatalf("flags changed: F = 0x%02X, want unchanged 0x%02X", cpu.Reg.F, FlagZ|FlagN|FlagH|FlagC)
			}
		})
	}
}

func TestStep_JP(t *testing.T) {
	t.Run("JP a16", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xC3)
		mem.WriteByte(0x0001, 0x00)
		mem.WriteByte(0x0002, 0x90) // -> 0x9000

		cpu := NewCPU(&mem)
		cycles := cpu.Step()

		if cycles != 16 {
			t.Fatalf("Step() returned %d cycles, want 16", cycles)
		}
		if cpu.Reg.PC != 0x9000 {
			t.Fatalf("PC = 0x%04X, want 0x9000", cpu.Reg.PC)
		}
	})

	t.Run("JP HL", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xE9)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x9000)

		cycles := cpu.Step()

		if cycles != 4 {
			t.Fatalf("Step() returned %d cycles, want 4", cycles)
		}
		if cpu.Reg.PC != 0x9000 {
			t.Fatalf("PC = 0x%04X, want 0x9000", cpu.Reg.PC)
		}
	})
}

func TestStep_JR(t *testing.T) {
	t.Run("JR forward", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0100, 0x18) // JR r8
		mem.WriteByte(0x0101, 0x05) // +5

		cpu := NewCPU(&mem)
		cpu.Reg.PC = 0x0100

		cycles := cpu.Step()

		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		// PC after fetching opcode+offset is 0x0102; +5 -> 0x0107.
		if cpu.Reg.PC != 0x0107 {
			t.Fatalf("PC = 0x%04X, want 0x0107", cpu.Reg.PC)
		}
	})

	t.Run("JR backward", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0100, 0x18) // JR r8
		mem.WriteByte(0x0101, 0xFA) // -6

		cpu := NewCPU(&mem)
		cpu.Reg.PC = 0x0100

		cycles := cpu.Step()

		if cycles != 12 {
			t.Fatalf("Step() returned %d cycles, want 12", cycles)
		}
		// PC after fetching opcode+offset is 0x0102; -6 -> 0x00FC.
		if cpu.Reg.PC != 0x00FC {
			t.Fatalf("PC = 0x%04X, want 0x00FC", cpu.Reg.PC)
		}
	})

	t.Run("JR zero offset falls through to next instruction", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0100, 0x18) // JR r8
		mem.WriteByte(0x0101, 0x00) // +0

		cpu := NewCPU(&mem)
		cpu.Reg.PC = 0x0100

		cpu.Step()

		if cpu.Reg.PC != 0x0102 {
			t.Fatalf("PC = 0x%04X, want 0x0102 (next instruction, not JR itself)", cpu.Reg.PC)
		}
	})
}

func TestStep_JP_cc(t *testing.T) {
	tests := []struct {
		name      string
		opcode    uint8
		flag      uint8
		flagValue bool
		wantTaken bool
	}{
		{"JP NZ,a16 taken (Z clear)", 0xC2, FlagZ, false, true},
		{"JP NZ,a16 not taken (Z set)", 0xC2, FlagZ, true, false},
		{"JP Z,a16 taken (Z set)", 0xCA, FlagZ, true, true},
		{"JP Z,a16 not taken (Z clear)", 0xCA, FlagZ, false, false},
		{"JP NC,a16 taken (C clear)", 0xD2, FlagC, false, true},
		{"JP NC,a16 not taken (C set)", 0xD2, FlagC, true, false},
		{"JP C,a16 taken (C set)", 0xDA, FlagC, true, true},
		{"JP C,a16 not taken (C clear)", 0xDA, FlagC, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)
			mem.WriteByte(0x0001, 0x00)
			mem.WriteByte(0x0002, 0x90) // -> 0x9000

			cpu := NewCPU(&mem)
			cpu.Reg.SetFlag(tt.flag, tt.flagValue)

			cycles := cpu.Step()

			if tt.wantTaken {
				if cycles != 16 {
					t.Fatalf("Step() returned %d cycles, want 16", cycles)
				}
				if cpu.Reg.PC != 0x9000 {
					t.Fatalf("PC = 0x%04X, want 0x9000 (branch taken)", cpu.Reg.PC)
				}
			} else {
				if cycles != 12 {
					t.Fatalf("Step() returned %d cycles, want 12", cycles)
				}
				if cpu.Reg.PC != 0x0003 {
					t.Fatalf("PC = 0x%04X, want 0x0003 (fell through)", cpu.Reg.PC)
				}
			}
		})
	}
}

func TestStep_JR_cc(t *testing.T) {
	tests := []struct {
		name      string
		opcode    uint8
		flag      uint8
		flagValue bool
		wantTaken bool
	}{
		{"JR NZ,r8 taken (Z clear)", 0x20, FlagZ, false, true},
		{"JR NZ,r8 not taken (Z set)", 0x20, FlagZ, true, false},
		{"JR Z,r8 taken (Z set)", 0x28, FlagZ, true, true},
		{"JR Z,r8 not taken (Z clear)", 0x28, FlagZ, false, false},
		{"JR NC,r8 taken (C clear)", 0x30, FlagC, false, true},
		{"JR NC,r8 not taken (C set)", 0x30, FlagC, true, false},
		{"JR C,r8 taken (C set)", 0x38, FlagC, true, true},
		{"JR C,r8 not taken (C clear)", 0x38, FlagC, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0100, tt.opcode)
			mem.WriteByte(0x0101, 0x05) // +5

			cpu := NewCPU(&mem)
			cpu.Reg.PC = 0x0100
			cpu.Reg.SetFlag(tt.flag, tt.flagValue)

			cycles := cpu.Step()

			if tt.wantTaken {
				if cycles != 12 {
					t.Fatalf("Step() returned %d cycles, want 12", cycles)
				}
				if cpu.Reg.PC != 0x0107 {
					t.Fatalf("PC = 0x%04X, want 0x0107 (branch taken)", cpu.Reg.PC)
				}
			} else {
				if cycles != 8 {
					t.Fatalf("Step() returned %d cycles, want 8", cycles)
				}
				if cpu.Reg.PC != 0x0102 {
					t.Fatalf("PC = 0x%04X, want 0x0102 (fell through)", cpu.Reg.PC)
				}
			}
		})
	}
}

func TestStep_CALL_RET(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0100, 0xCD) // CALL a16
	mem.WriteByte(0x0101, 0x00)
	mem.WriteByte(0x0102, 0x90) // -> 0x9000
	mem.WriteByte(0x9000, 0xC9) // RET, sitting at the call target

	cpu := NewCPU(&mem)
	cpu.Reg.PC = 0x0100
	cpu.Reg.SP = 0xFFFE // typical post-boot stack top

	cycles := cpu.Step() // execute CALL

	if cycles != 24 {
		t.Fatalf("CALL: Step() returned %d cycles, want 24", cycles)
	}
	if cpu.Reg.PC != 0x9000 {
		t.Fatalf("PC after CALL = 0x%04X, want 0x9000", cpu.Reg.PC)
	}
	if cpu.Reg.SP != 0xFFFC {
		t.Fatalf("SP after CALL = 0x%04X, want 0xFFFC (decremented by 2)", cpu.Reg.SP)
	}
	// Return address (0x0103, right after the 3-byte CALL) should be on the stack.
	if got := mem.ReadByte(0xFFFC); got != 0x03 {
		t.Fatalf("mem[0xFFFC] (low byte of return addr) = 0x%02X, want 0x03", got)
	}
	if got := mem.ReadByte(0xFFFD); got != 0x01 {
		t.Fatalf("mem[0xFFFD] (high byte of return addr) = 0x%02X, want 0x01", got)
	}

	cycles = cpu.Step() // execute RET

	if cycles != 16 {
		t.Fatalf("RET: Step() returned %d cycles, want 16", cycles)
	}
	if cpu.Reg.PC != 0x0103 {
		t.Fatalf("PC after RET = 0x%04X, want 0x0103 (back to instruction after CALL)", cpu.Reg.PC)
	}
	if cpu.Reg.SP != 0xFFFE {
		t.Fatalf("SP after RET = 0x%04X, want 0xFFFE (restored)", cpu.Reg.SP)
	}
}

func TestStep_CALL_cc(t *testing.T) {
	tests := []struct {
		name      string
		opcode    uint8
		flag      uint8
		flagValue bool
		wantTaken bool
	}{
		{"CALL NZ,a16 taken", 0xC4, FlagZ, false, true},
		{"CALL NZ,a16 not taken", 0xC4, FlagZ, true, false},
		{"CALL Z,a16 taken", 0xCC, FlagZ, true, true},
		{"CALL Z,a16 not taken", 0xCC, FlagZ, false, false},
		{"CALL NC,a16 taken", 0xD4, FlagC, false, true},
		{"CALL NC,a16 not taken", 0xD4, FlagC, true, false},
		{"CALL C,a16 taken", 0xDC, FlagC, true, true},
		{"CALL C,a16 not taken", 0xDC, FlagC, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0100, tt.opcode)
			mem.WriteByte(0x0101, 0x00)
			mem.WriteByte(0x0102, 0x90) // -> 0x9000

			cpu := NewCPU(&mem)
			cpu.Reg.PC = 0x0100
			cpu.Reg.SP = 0xFFFE
			cpu.Reg.SetFlag(tt.flag, tt.flagValue)

			cycles := cpu.Step()

			if tt.wantTaken {
				if cycles != 24 {
					t.Fatalf("Step() returned %d cycles, want 24", cycles)
				}
				if cpu.Reg.PC != 0x9000 {
					t.Fatalf("PC = 0x%04X, want 0x9000 (call taken)", cpu.Reg.PC)
				}
				if cpu.Reg.SP != 0xFFFC {
					t.Fatalf("SP = 0x%04X, want 0xFFFC (pushed return addr)", cpu.Reg.SP)
				}
			} else {
				if cycles != 12 {
					t.Fatalf("Step() returned %d cycles, want 12", cycles)
				}
				if cpu.Reg.PC != 0x0103 {
					t.Fatalf("PC = 0x%04X, want 0x0103 (fell through)", cpu.Reg.PC)
				}
				if cpu.Reg.SP != 0xFFFE {
					t.Fatalf("SP = 0x%04X, want unchanged 0xFFFE (no push)", cpu.Reg.SP)
				}
			}
		})
	}
}

func TestStep_RET_cc(t *testing.T) {
	tests := []struct {
		name      string
		opcode    uint8
		flag      uint8
		flagValue bool
		wantTaken bool
	}{
		{"RET NZ taken", 0xC0, FlagZ, false, true},
		{"RET NZ not taken", 0xC0, FlagZ, true, false},
		{"RET Z taken", 0xC8, FlagZ, true, true},
		{"RET Z not taken", 0xC8, FlagZ, false, false},
		{"RET NC taken", 0xD0, FlagC, false, true},
		{"RET NC not taken", 0xD0, FlagC, true, false},
		{"RET C taken", 0xD8, FlagC, true, true},
		{"RET C not taken", 0xD8, FlagC, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0100, tt.opcode)
			// Pre-load a return address on the stack, as if a prior CALL pushed it.
			mem.WriteByte(0xFFFC, 0x34) // low byte
			mem.WriteByte(0xFFFD, 0x12) // high byte -> 0x1234

			cpu := NewCPU(&mem)
			cpu.Reg.PC = 0x0100
			cpu.Reg.SP = 0xFFFC
			cpu.Reg.SetFlag(tt.flag, tt.flagValue)

			cycles := cpu.Step()

			if tt.wantTaken {
				if cycles != 20 {
					t.Fatalf("Step() returned %d cycles, want 20", cycles)
				}
				if cpu.Reg.PC != 0x1234 {
					t.Fatalf("PC = 0x%04X, want 0x1234 (return taken)", cpu.Reg.PC)
				}
				if cpu.Reg.SP != 0xFFFE {
					t.Fatalf("SP = 0x%04X, want 0xFFFE (popped)", cpu.Reg.SP)
				}
			} else {
				if cycles != 8 {
					t.Fatalf("Step() returned %d cycles, want 8", cycles)
				}
				if cpu.Reg.PC != 0x0101 {
					t.Fatalf("PC = 0x%04X, want 0x0101 (fell through)", cpu.Reg.PC)
				}
				if cpu.Reg.SP != 0xFFFC {
					t.Fatalf("SP = 0x%04X, want unchanged 0xFFFC (no pop)", cpu.Reg.SP)
				}
			}
		})
	}
}

func TestStep_RETI(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0100, 0xD9) // RETI
	mem.WriteByte(0xFFFC, 0x34)
	mem.WriteByte(0xFFFD, 0x12) // return address 0x1234

	cpu := NewCPU(&mem)
	cpu.Reg.PC = 0x0100
	cpu.Reg.SP = 0xFFFC
	cpu.IME = false // simulate having been cleared on interrupt entry

	cycles := cpu.Step()

	if cycles != 16 {
		t.Fatalf("Step() returned %d cycles, want 16", cycles)
	}
	if cpu.Reg.PC != 0x1234 {
		t.Fatalf("PC = 0x%04X, want 0x1234", cpu.Reg.PC)
	}
	if cpu.Reg.SP != 0xFFFE {
		t.Fatalf("SP = 0x%04X, want 0xFFFE (popped)", cpu.Reg.SP)
	}
	if !cpu.IME {
		t.Fatal("IME should be true after RETI")
	}
}

func TestStep_RST(t *testing.T) {
	tests := []struct {
		name     string
		opcode   uint8
		wantAddr uint16
	}{
		{"RST 00H", 0xC7, 0x0000},
		{"RST 08H", 0xCF, 0x0008},
		{"RST 10H", 0xD7, 0x0010},
		{"RST 18H", 0xDF, 0x0018},
		{"RST 20H", 0xE7, 0x0020},
		{"RST 28H", 0xEF, 0x0028},
		{"RST 30H", 0xF7, 0x0030},
		{"RST 38H", 0xFF, 0x0038},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0100, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.PC = 0x0100
			cpu.Reg.SP = 0xFFFE

			cycles := cpu.Step()

			if cycles != 16 {
				t.Fatalf("Step() returned %d cycles, want 16", cycles)
			}
			if cpu.Reg.PC != tt.wantAddr {
				t.Fatalf("PC = 0x%04X, want 0x%04X", cpu.Reg.PC, tt.wantAddr)
			}
			if cpu.Reg.SP != 0xFFFC {
				t.Fatalf("SP = 0x%04X, want 0xFFFC (pushed return addr)", cpu.Reg.SP)
			}
			if got := mem.ReadByte(0xFFFC); got != 0x01 {
				t.Fatalf("mem[0xFFFC] (low byte of return addr) = 0x%02X, want 0x01", got)
			}
			if got := mem.ReadByte(0xFFFD); got != 0x01 {
				t.Fatalf("mem[0xFFFD] (high byte of return addr) = 0x%02X, want 0x01", got)
			}
		})
	}
}

func TestStep_PUSH_POP(t *testing.T) {
	t.Run("PUSH BC / POP DE round-trip", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xC5) // PUSH BC
		mem.WriteByte(0x0001, 0xD1) // POP DE

		cpu := NewCPU(&mem)
		cpu.Reg.SetBC(0xBEEF)
		cpu.Reg.SP = 0xFFFE

		cycles := cpu.Step() // PUSH BC
		if cycles != 16 {
			t.Fatalf("PUSH: Step() returned %d cycles, want 16", cycles)
		}
		if cpu.Reg.SP != 0xFFFC {
			t.Fatalf("SP after PUSH = 0x%04X, want 0xFFFC", cpu.Reg.SP)
		}

		cycles = cpu.Step() // POP DE
		if cycles != 12 {
			t.Fatalf("POP: Step() returned %d cycles, want 12", cycles)
		}
		if cpu.Reg.DE() != 0xBEEF {
			t.Fatalf("DE = 0x%04X, want 0xBEEF", cpu.Reg.DE())
		}
		if cpu.Reg.SP != 0xFFFE {
			t.Fatalf("SP after POP = 0x%04X, want restored 0xFFFE", cpu.Reg.SP)
		}
	})

	t.Run("POP AF masks low nibble of F", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0xF1) // POP AF
		mem.WriteByte(0xFFFC, 0xFF) // low byte -> would-be F, garbage low nibble
		mem.WriteByte(0xFFFD, 0x12) // high byte -> A

		cpu := NewCPU(&mem)
		cpu.Reg.SP = 0xFFFC

		cpu.Step()

		if cpu.Reg.A != 0x12 {
			t.Fatalf("A = 0x%02X, want 0x12", cpu.Reg.A)
		}
		if cpu.Reg.F != 0xF0 {
			t.Fatalf("F = 0x%02X, want 0xF0 (low nibble masked off)", cpu.Reg.F)
		}
	})
}

func TestStep_ADD_HL_rr(t *testing.T) {
	t.Run("ADD HL,BC no flags", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x09)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x0100)
		cpu.Reg.SetBC(0x0100)
		cpu.Reg.SetFlag(FlagZ, true) // pre-set to confirm it's untouched

		cycles := cpu.Step()

		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.HL() != 0x0200 {
			t.Fatalf("HL = 0x%04X, want 0x0200", cpu.Reg.HL())
		}
		if !cpu.Reg.Flag(FlagZ) {
			t.Fatal("Z should be untouched (still true)")
		}
		if cpu.Reg.Flag(FlagH) || cpu.Reg.Flag(FlagC) {
			t.Fatal("H and C should both be clear for this addition")
		}
	})

	t.Run("ADD HL,DE half-carry at bit 11", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x19)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x0FFF)
		cpu.Reg.SetDE(0x0001)

		cpu.Step()

		if cpu.Reg.HL() != 0x1000 {
			t.Fatalf("HL = 0x%04X, want 0x1000", cpu.Reg.HL())
		}
		if !cpu.Reg.Flag(FlagH) {
			t.Fatal("H should be set (carry out of bit 11)")
		}
		if cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be clear (no carry out of bit 15)")
		}
	})

	t.Run("ADD HL,HL carry at bit 15", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x29)

		cpu := NewCPU(&mem)
		cpu.Reg.SetHL(0x8000)

		cycles := cpu.Step()

		if cycles != 8 {
			t.Fatalf("Step() returned %d cycles, want 8", cycles)
		}
		if cpu.Reg.HL() != 0x0000 {
			t.Fatalf("HL = 0x%04X, want 0x0000 (wrapped)", cpu.Reg.HL())
		}
		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be set (carry out of bit 15)")
		}
	})
}

func TestStep_ADD_SP_r8(t *testing.T) {
	tests := []struct {
		name   string
		sp     uint16
		offset uint8
		wantSP uint16
		wantH  bool
		wantC  bool
	}{
		{"positive, no carry", 0x0005, 0x02, 0x0007, false, false},
		{"wraps with carry+half-carry", 0xFFFF, 0x01, 0x0000, true, true},
		{"negative offset still sets carry+half-carry", 0x0005, 0xFF /* -1 */, 0x0004, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, 0xE8) // ADD SP,r8
			mem.WriteByte(0x0001, tt.offset)

			cpu := NewCPU(&mem)
			cpu.Reg.SP = tt.sp

			cycles := cpu.Step()

			if cycles != 16 {
				t.Fatalf("Step() returned %d cycles, want 16", cycles)
			}
			if cpu.Reg.SP != tt.wantSP {
				t.Fatalf("SP = 0x%04X, want 0x%04X", cpu.Reg.SP, tt.wantSP)
			}
			if cpu.Reg.Flag(FlagZ) || cpu.Reg.Flag(FlagN) {
				t.Fatal("Z and N should always be cleared for ADD SP,r8")
			}
			if got := cpu.Reg.Flag(FlagH); got != tt.wantH {
				t.Fatalf("H = %v, want %v", got, tt.wantH)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
			if cpu.Reg.PC != 2 {
				t.Fatalf("PC after ADD SP,r8 = %d, want 2", cpu.Reg.PC)
			}
		})
	}
}

func TestStep_RotateA(t *testing.T) {
	tests := []struct {
		name        string
		opcode      uint8
		a           uint8
		carryBefore bool
		wantA       uint8
		wantC       bool
	}{
		{"RLCA wraps bit 7 to bit 0 and carry", 0x07, 0x80, false, 0x01, true},
		{"RLCA no wrap", 0x07, 0x01, false, 0x02, false},
		{"RRCA wraps bit 0 to bit 7 and carry", 0x0F, 0x01, false, 0x80, true},
		{"RLA shifts old carry into bit 0", 0x17, 0x80, true, 0x01, true},
		{"RLA with no carry in", 0x17, 0x80, false, 0x00, true},
		{"RRA shifts old carry into bit 7", 0x1F, 0x01, true, 0x80, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, tt.opcode)

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			cpu.Reg.SetFlag(FlagC, tt.carryBefore)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
			if cpu.Reg.Flag(FlagZ) {
				t.Fatal("Z should always be cleared for RLCA/RRCA/RLA/RRA, even if A is zero")
			}
			if cpu.Reg.Flag(FlagN) || cpu.Reg.Flag(FlagH) {
				t.Fatal("N and H should always be cleared")
			}
		})
	}
}

func TestStep_CPL_SCF_CCF(t *testing.T) {
	t.Run("CPL flips all bits", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x2F)

		cpu := NewCPU(&mem)
		cpu.Reg.A = 0b10110010
		cpu.Reg.SetFlag(FlagZ, true) // confirm untouched
		cpu.Reg.SetFlag(FlagC, true) // confirm untouched

		cycles := cpu.Step()

		if cycles != 4 {
			t.Fatalf("Step() returned %d cycles, want 4", cycles)
		}
		if want := uint8(0b01001101); cpu.Reg.A != want {
			t.Fatalf("A = 0b%08b, want 0b%08b", cpu.Reg.A, want)
		}
		if !cpu.Reg.Flag(FlagN) || !cpu.Reg.Flag(FlagH) {
			t.Fatal("N and H should both be set after CPL")
		}
		if !cpu.Reg.Flag(FlagZ) || !cpu.Reg.Flag(FlagC) {
			t.Fatal("Z and C should be untouched by CPL")
		}
	})

	t.Run("SCF sets carry unconditionally", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x37)

		cpu := NewCPU(&mem)
		cpu.Reg.SetFlag(FlagC, false)
		cpu.Reg.SetFlag(FlagZ, true) // confirm untouched

		cpu.Step()

		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be set after SCF")
		}
		if cpu.Reg.Flag(FlagN) || cpu.Reg.Flag(FlagH) {
			t.Fatal("N and H should both be cleared after SCF")
		}
		if !cpu.Reg.Flag(FlagZ) {
			t.Fatal("Z should be untouched by SCF")
		}
	})

	t.Run("CCF toggles carry", func(t *testing.T) {
		var mem flatMemory
		mem.WriteByte(0x0000, 0x3F)
		mem.WriteByte(0x0001, 0x3F) // second CCF to confirm it toggles back

		cpu := NewCPU(&mem)
		cpu.Reg.SetFlag(FlagC, false)

		cpu.Step()
		if !cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be set after first CCF (was false)")
		}

		cpu.Step()
		if cpu.Reg.Flag(FlagC) {
			t.Fatal("C should be cleared after second CCF (was true)")
		}
	})
}

func TestStep_DAA(t *testing.T) {
	tests := []struct {
		name    string
		a       uint8
		n, h, c bool
		wantA   uint8
		wantC   bool
	}{
		{
			name: "after ADD: 0x09 + 0x01 = 0x0A binary -> correct to 0x10 BCD",
			a:    0x0A, n: false, h: false, c: false,
			wantA: 0x10, wantC: false,
		},
		{
			name: "after ADD: 0x45 + 0x38 = 0x7D binary -> correct to 0x83 BCD",
			a:    0x7D, n: false, h: false, c: false,
			wantA: 0x83, wantC: false,
		},
		{
			name: "after ADD with carry set from the add itself",
			a:    0x00, n: false, h: false, c: true,
			wantA: 0x60, wantC: true,
		},
		{
			name: "after SUB: no correction needed when both flags clear",
			a:    0x42, n: true, h: false, c: false,
			wantA: 0x42, wantC: false,
		},
		{
			name: "after SUB with half-borrow",
			a:    0x0A, n: true, h: true, c: false,
			wantA: 0x04, wantC: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, 0x27) // DAA

			cpu := NewCPU(&mem)
			cpu.Reg.A = tt.a
			cpu.Reg.SetFlag(FlagN, tt.n)
			cpu.Reg.SetFlag(FlagH, tt.h)
			cpu.Reg.SetFlag(FlagC, tt.c)

			cycles := cpu.Step()

			if cycles != 4 {
				t.Fatalf("Step() returned %d cycles, want 4", cycles)
			}
			if cpu.Reg.A != tt.wantA {
				t.Fatalf("A = 0x%02X, want 0x%02X", cpu.Reg.A, tt.wantA)
			}
			if got := cpu.Reg.Flag(FlagC); got != tt.wantC {
				t.Fatalf("C = %v, want %v", got, tt.wantC)
			}
			if cpu.Reg.Flag(FlagH) {
				t.Fatal("H should always be cleared after DAA")
			}
			if want := tt.wantA == 0; cpu.Reg.Flag(FlagZ) != want {
				t.Fatalf("Z = %v, want %v", cpu.Reg.Flag(FlagZ), want)
			}
		})
	}
}

func TestStep_DI(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xF3) // DI

	cpu := NewCPU(&mem)
	cpu.IME = true

	cycles := cpu.Step()

	if cycles != 4 {
		t.Fatalf("Step() returned %d cycles, want 4", cycles)
	}
	if cpu.IME {
		t.Fatal("IME should be false immediately after DI")
	}
}

func TestStep_EI_DelayedEnable(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xFB) // EI
	mem.WriteByte(0x0001, 0x00) // NOP (the instruction "protected" by the delay)
	mem.WriteByte(0x0002, 0x00) // NOP

	cpu := NewCPU(&mem)

	cpu.Step() // execute EI
	if cpu.IME {
		t.Fatal("IME should still be false right after EI executes")
	}

	cpu.Step() // execute the NOP immediately after EI
	if cpu.IME {
		t.Fatal("IME should still be false during the instruction immediately following EI")
	}

	cpu.Step() // execute the NOP after that
	if !cpu.IME {
		t.Fatal("IME should be true starting from the second instruction after EI")
	}
}

func TestStep_DI_CancelsPendingEI(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0xFB) // EI
	mem.WriteByte(0x0001, 0xF3) // DI, before EI's delay resolves
	mem.WriteByte(0x0002, 0x00) // NOP

	cpu := NewCPU(&mem)

	cpu.Step() // EI
	cpu.Step() // DI cancels the pending enable
	cpu.Step() // NOP

	if cpu.IME {
		t.Fatal("IME should remain false — DI should cancel EI's pending enable")
	}
}

func TestStep_STOP(t *testing.T) {
	var mem flatMemory
	mem.WriteByte(0x0000, 0x10) // STOP
	mem.WriteByte(0x0001, 0x00) // required second byte

	cpu := NewCPU(&mem)
	cycles := cpu.Step()

	if cycles != 4 {
		t.Fatalf("Step() returned %d cycles, want 4", cycles)
	}
	if !cpu.Stopped {
		t.Fatal("expected Stopped to be true after STOP")
	}
	if cpu.Reg.PC != 2 {
		t.Fatalf("PC after STOP = %d, want 2 (both bytes consumed)", cpu.Reg.PC)
	}
}

func TestStep_IllegalOpcodes(t *testing.T) {
	illegal := []uint8{0xD3, 0xDB, 0xDD, 0xE3, 0xE4, 0xEB, 0xEC, 0xED, 0xF4, 0xFC, 0xFD}

	for _, op := range illegal {
		t.Run(fmt.Sprintf("0x%02X", op), func(t *testing.T) {
			var mem flatMemory
			mem.WriteByte(0x0000, op)

			cpu := NewCPU(&mem)

			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected Step() to panic on illegal opcode 0x%02X", op)
				}
			}()

			cpu.Step()
		})
	}
}
