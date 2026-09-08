package sm83

// Flag bit positions within the F register. Only the top 4 bits of F are
// meaningful on real hardware; the lower 4 always read as zero.
const (
	FlagZ = 1 << 7 // Zero
	FlagN = 1 << 6 // Subtract
	FlagH = 1 << 5 // Half-carry
	FlagC = 1 << 4 // Carry
)

// Registers holds the SM83's register file: eight 8-bit registers
// (addressable individually or as four 16-bit pairs), the stack pointer,
// and the program counter.
type Registers struct {
	A, F uint8
	B, C uint8
	D, E uint8
	H, L uint8

	SP uint16
	PC uint16
}

func (r *Registers) AF() uint16 { return uint16(r.A)<<8 | uint16(r.F) }
func (r *Registers) BC() uint16 { return uint16(r.B)<<8 | uint16(r.C) }
func (r *Registers) DE() uint16 { return uint16(r.D)<<8 | uint16(r.E) }
func (r *Registers) HL() uint16 { return uint16(r.H)<<8 | uint16(r.L) }

func (r *Registers) SetAF(v uint16) {
	r.A = uint8(v >> 8)
	r.F = uint8(v) & 0xF0
}
func (r *Registers) SetBC(v uint16) { r.B = uint8(v >> 8); r.C = uint8(v) }
func (r *Registers) SetDE(v uint16) { r.D = uint8(v >> 8); r.E = uint8(v) }
func (r *Registers) SetHL(v uint16) { r.H = uint8(v >> 8); r.L = uint8(v) }

// Flag returns whether the given flag bit is set in F.
func (r *Registers) Flag(flag uint8) bool { return r.F&flag != 0 }

// SetFlag sets or clears the given flag bit in F.
func (r *Registers) SetFlag(flag uint8, on bool) {
	if on {
		r.F |= flag
	} else {
		r.F &^= flag
	}
}
