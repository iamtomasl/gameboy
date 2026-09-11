package sm83

import "fmt"

type CPU struct {
	Reg         Registers
	Bus         Bus
	Halted      bool
	Stopped     bool // set by Stop; full wake/speed-switch behavior not yet implemented
	IME         bool // Interrupt Master Enable
	eiCountdown int  // ticks remaining until a pending EI takes effect; see EI's case.
}

func NewCPU(bus Bus) *CPU {
	return &CPU{Bus: bus}
}

func (c *CPU) Step() int {
	if c.eiCountdown > 0 {
		c.eiCountdown--
		if c.eiCountdown == 0 {
			c.IME = true
		}
	}

	if c.Halted {
		// TODO(interrupts): a pending interrupt should wake the CPU here.
		// Until interrupts exist, a halted CPU just idles forever.
		return 4
	}

	opcode := c.Bus.ReadByte(c.Reg.PC)
	c.Reg.PC++

	switch opcode {
	case 0x00: // NOP
		return 4
	case 0x01: // LD BC,d16
		c.Reg.SetBC(c.read16Immediate())
		return 12
	case 0x02: // LD (BC),A
		return c.ld8ToMem(c.Reg.BC(), c.Reg.A)
	case 0x03: // INC BC
		c.Reg.SetBC(c.Reg.BC() + 1)
		return 8
	case 0x04: // INC B
		c.Reg.B = c.inc8(c.Reg.B)
		return 4
	case 0x05: // DEC B
		c.Reg.B = c.dec8(c.Reg.B)
		return 4
	case 0x06: // LD B,d8
		c.Reg.B = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x07: // RLCA
		carryOut := c.Reg.A>>7 == 1
		c.Reg.A = c.Reg.A<<1 | c.Reg.A>>7
		c.Reg.SetFlag(FlagZ, false)
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, carryOut)
		return 4
	case 0x08: // LD (a16), SP
		addr := c.read16Immediate()
		c.Bus.WriteByte(addr, uint8(c.Reg.SP))
		c.Bus.WriteByte(addr+1, uint8(c.Reg.SP>>8))
		return 20
	case 0x09: // ADD HL,BC
		c.addHL(c.Reg.BC())
		return 8
	case 0x0A: // LD A,(BC)
		return c.ld8FromMem(&c.Reg.A, c.Reg.BC())
	case 0x0B: // DEC BC
		c.Reg.SetBC(c.Reg.BC() - 1)
		return 8
	case 0x0C: // INC C
		c.Reg.C = c.inc8(c.Reg.C)
		return 4
	case 0x0D: // DEC C
		c.Reg.C = c.dec8(c.Reg.C)
		return 4
	case 0x0E: // LD C,d8
		c.Reg.C = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x0F: // RRCA
		carryOut := c.Reg.A&1 == 1
		c.Reg.A = c.Reg.A>>1 | c.Reg.A<<7
		c.Reg.SetFlag(FlagZ, false)
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, carryOut)
		return 4
	case 0x10: // STOP
		c.Reg.PC++ // STOP is a 2-byte instruction; the second byte (0x00) is unused
		c.Stopped = true
		// TODO(cgb): on real hardware STOP also commits a pending double-speed
		// switch (KEY1 register) and puts the CPU in a low-power state that
		// wakes on joypad input specifically, not general interrupts like
		// HALT. Neither joypad wake-up nor CGB speed switching exists yet.
		return 4
	case 0x11: // LD DE,d16
		c.Reg.SetDE(c.read16Immediate())
		return 12
	case 0x12: // LD (DE),A
		return c.ld8ToMem(c.Reg.DE(), c.Reg.A)
	case 0x13: // INC DE
		c.Reg.SetDE(c.Reg.DE() + 1)
		return 8
	case 0x14: // INC D
		c.Reg.D = c.inc8(c.Reg.D)
		return 4
	case 0x15: // DEC D
		c.Reg.D = c.dec8(c.Reg.D)
		return 4
	case 0x16: // LD D,d8
		c.Reg.D = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x17: // RLA
		carryOut := c.Reg.A>>7 == 1
		var carryIn uint8
		if c.Reg.Flag(FlagC) {
			carryIn = 1
		}
		c.Reg.A = c.Reg.A<<1 | carryIn
		c.Reg.SetFlag(FlagZ, false)
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, carryOut)
		return 4
	case 0x18: // JR r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		c.Reg.PC = uint16(int16(c.Reg.PC) + int16(offset))
		return 12
	case 0x19: // ADD HL,DE
		c.addHL(c.Reg.DE())
		return 8
	case 0x1A: // LD A,(DE)
		return c.ld8FromMem(&c.Reg.A, c.Reg.DE())
	case 0x1B: // DEC DE
		c.Reg.SetDE(c.Reg.DE() - 1)
		return 8
	case 0x1C: // INC E
		c.Reg.E = c.inc8(c.Reg.E)
		return 4
	case 0x1D: // DEC E
		c.Reg.E = c.dec8(c.Reg.E)
		return 4
	case 0x1E: // LD E,d8
		c.Reg.E = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x1F: // RCA
		carryOut := c.Reg.A&1 == 1
		var carryIn uint8
		if c.Reg.Flag(FlagC) {
			carryIn = 1
		}
		c.Reg.A = c.Reg.A>>1 | carryIn<<7
		c.Reg.SetFlag(FlagZ, false)
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, carryOut)
		return 4
	case 0x20: // JR NZ,r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		if !c.Reg.Flag(FlagZ) {
			c.Reg.PC = uint16(int16(c.Reg.PC) + int16(offset))
			return 12
		}
		return 8
	case 0x21: // LD HL,d16
		c.Reg.SetHL(c.read16Immediate())
		return 12
	case 0x22: // LD (HL+),A
		c.Bus.WriteByte(c.Reg.HL(), c.Reg.A)
		c.Reg.SetHL(c.Reg.HL() + 1)
		return 8
	case 0x23: // INC HL
		c.Reg.SetHL(c.Reg.HL() + 1)
		return 8
	case 0x24: // INC H
		c.Reg.H = c.inc8(c.Reg.H)
		return 4
	case 0x25: // DEC H
		c.Reg.H = c.dec8(c.Reg.H)
		return 4
	case 0x26: // LD H,d8
		c.Reg.H = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x27: // DAA
		a := c.Reg.A
		if !c.Reg.Flag(FlagN) {
			// Last operation was addition.
			if c.Reg.Flag(FlagC) || a > 0x99 {
				a += 0x60
				c.Reg.SetFlag(FlagC, true)
			}
			if c.Reg.Flag(FlagH) || a&0x0F > 0x09 {
				a += 0x06
			}
		} else {
			// Last operation was subtraction.
			if c.Reg.Flag(FlagC) {
				a -= 0x60
			}
			if c.Reg.Flag(FlagH) {
				a -= 0x06
			}
		}
		c.Reg.A = a
		c.Reg.SetFlag(FlagZ, a == 0)
		c.Reg.SetFlag(FlagH, false)
		return 4
	case 0x28: // JR Z,r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		if c.Reg.Flag(FlagZ) {
			c.Reg.PC = uint16(int16(c.Reg.PC) + int16(offset))
			return 12
		}
		return 8
	case 0x29: // ADD HL,HL
		c.addHL(c.Reg.HL())
		return 8
	case 0x2A: // LD A,(HL+)
		c.Reg.A = c.Bus.ReadByte(c.Reg.HL())
		c.Reg.SetHL(c.Reg.HL() + 1)
		return 8
	case 0x2B: // DEC HL
		c.Reg.SetHL(c.Reg.HL() - 1)
		return 8
	case 0x2C: // INC L
		c.Reg.L = c.inc8(c.Reg.L)
		return 4
	case 0x2D: // DEC L
		c.Reg.L = c.dec8(c.Reg.L)
		return 4
	case 0x2E: // LD L,d8
		c.Reg.L = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x2F: // CPL
		c.Reg.A = ^c.Reg.A
		c.Reg.SetFlag(FlagN, true)
		c.Reg.SetFlag(FlagH, true)
		return 4
	case 0x30: // JR NC,r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		if !c.Reg.Flag(FlagC) {
			c.Reg.PC = uint16(int16(c.Reg.PC) + int16(offset))
			return 12
		}
		return 8
	case 0x31: // LD SP,d16
		c.Reg.SP = c.read16Immediate()
		return 12
	case 0x32: // LD (HL-),A
		c.Bus.WriteByte(c.Reg.HL(), c.Reg.A)
		c.Reg.SetHL(c.Reg.HL() - 1)
		return 8
	case 0x33: // INC SP
		c.Reg.SP++
		return 8
	case 0x34: // INC (HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.Bus.WriteByte(c.Reg.HL(), c.inc8(val))
		return 12
	case 0x35: // DEC (HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.Bus.WriteByte(c.Reg.HL(), c.dec8(val))
		return 12
	case 0x36: // LD (HL),d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.Bus.WriteByte(c.Reg.HL(), val)
		return 12
	case 0x37: // SCF
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, true)
		return 4
	case 0x38: // JR C,r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		if c.Reg.Flag(FlagC) {
			c.Reg.PC = uint16(int16(c.Reg.PC) + int16(offset))
			return 12
		}
		return 8
	case 0x39: // ADD HL,SP
		c.addHL(c.Reg.SP)
		return 8
	case 0x3A: // LD A,(HL-)
		c.Reg.A = c.Bus.ReadByte(c.Reg.HL())
		c.Reg.SetHL(c.Reg.HL() - 1)
		return 8
	case 0x3B: // DEC SP
		c.Reg.SP--
		return 8
	case 0x3C: // INC A
		c.Reg.A = c.inc8(c.Reg.A)
		return 4
	case 0x3D: // DEC A
		c.Reg.A = c.dec8(c.Reg.A)
		return 4
	case 0x3E: // LD A,d8
		c.Reg.A = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	case 0x3F: // CCF
		c.Reg.SetFlag(FlagN, false)
		c.Reg.SetFlag(FlagH, false)
		c.Reg.SetFlag(FlagC, !c.Reg.Flag(FlagC))
		return 4
	case 0x40: // LD B,B
		return c.ld8(&c.Reg.B, c.Reg.B)
	case 0x41: // LD B,C
		return c.ld8(&c.Reg.B, c.Reg.C)
	case 0x42: // LD B,D
		return c.ld8(&c.Reg.B, c.Reg.D)
	case 0x43: // LD B,E
		return c.ld8(&c.Reg.B, c.Reg.E)
	case 0x44: // LD B,H
		return c.ld8(&c.Reg.B, c.Reg.H)
	case 0x45: // LD B,L
		return c.ld8(&c.Reg.B, c.Reg.L)
	case 0x46: // LD B,(HL)
		return c.ld8FromMem(&c.Reg.B, c.Reg.HL())
	case 0x47: // LD B,A
		return c.ld8(&c.Reg.B, c.Reg.A)
	case 0x48: // LD C,B
		return c.ld8(&c.Reg.C, c.Reg.B)
	case 0x49: // LD C,C
		return c.ld8(&c.Reg.C, c.Reg.C)
	case 0x4A: // LD C,D
		return c.ld8(&c.Reg.C, c.Reg.D)
	case 0x4B: // LD C,E
		return c.ld8(&c.Reg.C, c.Reg.E)
	case 0x4C: // LD C,H
		return c.ld8(&c.Reg.C, c.Reg.H)
	case 0x4D: // LD C,L
		return c.ld8(&c.Reg.C, c.Reg.L)
	case 0x4E: // LD C,(HL)
		return c.ld8FromMem(&c.Reg.C, c.Reg.HL())
	case 0x4F: // LD C,A
		return c.ld8(&c.Reg.C, c.Reg.A)
	case 0x50: // LD D,B
		return c.ld8(&c.Reg.D, c.Reg.B)
	case 0x51: // LD D,C
		return c.ld8(&c.Reg.D, c.Reg.C)
	case 0x52: // LD D,D
		return c.ld8(&c.Reg.D, c.Reg.D)
	case 0x53: // LD D,E
		return c.ld8(&c.Reg.D, c.Reg.E)
	case 0x54: // LD D,H
		return c.ld8(&c.Reg.D, c.Reg.H)
	case 0x55: // LD D,L
		return c.ld8(&c.Reg.D, c.Reg.L)
	case 0x56: // LD D,(HL)
		return c.ld8FromMem(&c.Reg.D, c.Reg.HL())
	case 0x57: // LD D,A
		return c.ld8(&c.Reg.D, c.Reg.A)
	case 0x58: // LD E,B
		return c.ld8(&c.Reg.E, c.Reg.B)
	case 0x59: // LD E,C
		return c.ld8(&c.Reg.E, c.Reg.C)
	case 0x5A: // LD E,D
		return c.ld8(&c.Reg.E, c.Reg.D)
	case 0x5B: // LD E,E
		return c.ld8(&c.Reg.E, c.Reg.E)
	case 0x5C: // LD E,H
		return c.ld8(&c.Reg.E, c.Reg.H)
	case 0x5D: // LD E,L
		return c.ld8(&c.Reg.E, c.Reg.L)
	case 0x5E: // LD E,(HL)
		return c.ld8FromMem(&c.Reg.E, c.Reg.HL())
	case 0x5F: // LD E,A
		return c.ld8(&c.Reg.E, c.Reg.A)
	case 0x60: // LD H,B
		return c.ld8(&c.Reg.H, c.Reg.B)
	case 0x61: // LD H,C
		return c.ld8(&c.Reg.H, c.Reg.C)
	case 0x62: // LD H,D
		return c.ld8(&c.Reg.H, c.Reg.D)
	case 0x63: // LD H,E
		return c.ld8(&c.Reg.H, c.Reg.E)
	case 0x64: // LD H,H
		return c.ld8(&c.Reg.H, c.Reg.H)
	case 0x65: // LD H,L
		return c.ld8(&c.Reg.H, c.Reg.L)
	case 0x66: // LD H,(HL)
		return c.ld8FromMem(&c.Reg.H, c.Reg.HL())
	case 0x67: // LD H,A
		return c.ld8(&c.Reg.H, c.Reg.A)
	case 0x68: // LD L,B
		return c.ld8(&c.Reg.L, c.Reg.B)
	case 0x69: // LD L,C
		return c.ld8(&c.Reg.L, c.Reg.C)
	case 0x6A: // LD L,D
		return c.ld8(&c.Reg.L, c.Reg.D)
	case 0x6B: // LD L,E
		return c.ld8(&c.Reg.L, c.Reg.E)
	case 0x6C: // LD L,H
		return c.ld8(&c.Reg.L, c.Reg.H)
	case 0x6D: // LD L,L
		return c.ld8(&c.Reg.L, c.Reg.L)
	case 0x6E: // LD L,(HL)
		return c.ld8FromMem(&c.Reg.L, c.Reg.HL())
	case 0x6F: // LD L,A
		return c.ld8(&c.Reg.L, c.Reg.A)
	case 0x70: // LD (HL),B
		return c.ld8ToMem(c.Reg.HL(), c.Reg.B)
	case 0x71: // LD (HL),C
		return c.ld8ToMem(c.Reg.HL(), c.Reg.C)
	case 0x72: // LD (HL),D
		return c.ld8ToMem(c.Reg.HL(), c.Reg.D)
	case 0x73: // LD (HL),E
		return c.ld8ToMem(c.Reg.HL(), c.Reg.E)
	case 0x74: // LD (HL),H
		return c.ld8ToMem(c.Reg.HL(), c.Reg.H)
	case 0x75: // LD (HL),L
		return c.ld8ToMem(c.Reg.HL(), c.Reg.L)
	case 0x76: // HALT
		c.Halted = true
		return 4
	case 0x77: // LD (HL),A
		return c.ld8ToMem(c.Reg.HL(), c.Reg.A)
	case 0x78: // LD A,B
		return c.ld8(&c.Reg.A, c.Reg.B)
	case 0x79: // LD A,C
		return c.ld8(&c.Reg.A, c.Reg.C)
	case 0x7A: // LD A,D
		return c.ld8(&c.Reg.A, c.Reg.D)
	case 0x7B: // LD A,E
		return c.ld8(&c.Reg.A, c.Reg.E)
	case 0x7C: // LD A,H
		return c.ld8(&c.Reg.A, c.Reg.H)
	case 0x7D: // LD A,L
		return c.ld8(&c.Reg.A, c.Reg.L)
	case 0x7E: // LD A,(HL)
		return c.ld8FromMem(&c.Reg.A, c.Reg.HL())
	case 0x7F: // LD A,A
		return c.ld8(&c.Reg.A, c.Reg.A)
	case 0x80: // ADD A,B
		c.add8(c.Reg.B)
		return 4
	case 0x81: // ADD A,C
		c.add8(c.Reg.C)
		return 4
	case 0x82: // ADD A,D
		c.add8(c.Reg.D)
		return 4
	case 0x83: // ADD A,E
		c.add8(c.Reg.E)
		return 4
	case 0x84: // ADD A,H
		c.add8(c.Reg.H)
		return 4
	case 0x85: // ADD A,L
		c.add8(c.Reg.L)
		return 4
	case 0x86: // ADD A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.add8(val)
		return 8
	case 0x87: // ADD A,A
		c.add8(c.Reg.A)
		return 4
	case 0x88: // ADC A,B
		c.adc8(c.Reg.B)
		return 4
	case 0x89: // ADC A,C
		c.adc8(c.Reg.C)
		return 4
	case 0x8A: // ADC A,D
		c.adc8(c.Reg.D)
		return 4
	case 0x8B: // ADC A,E
		c.adc8(c.Reg.E)
		return 4
	case 0x8C: // ADC A,H
		c.adc8(c.Reg.H)
		return 4
	case 0x8D: // ADC A,L
		c.adc8(c.Reg.L)
		return 4
	case 0x8E: // ADC A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.adc8(val)
		return 8
	case 0x8F: // ADC A,A
		c.adc8(c.Reg.A)
		return 4
	case 0x90: // SUB A,B
		c.sub8(c.Reg.B)
		return 4
	case 0x91: // SUB A,C
		c.sub8(c.Reg.C)
		return 4
	case 0x92: // SUB A,D
		c.sub8(c.Reg.D)
		return 4
	case 0x93: // SUB A,E
		c.sub8(c.Reg.E)
		return 4
	case 0x94: // SUB A,H
		c.sub8(c.Reg.H)
		return 4
	case 0x95: // SUB A,L
		c.sub8(c.Reg.L)
		return 4
	case 0x96: // SUB A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.sub8(val)
		return 8
	case 0x97: // SUB A,A
		c.sub8(c.Reg.A)
		return 4
	case 0x98: // SBC A,B
		c.sbc8(c.Reg.B)
		return 4
	case 0x99: // SBC A,C
		c.sbc8(c.Reg.C)
		return 4
	case 0x9A: // SBC A,D
		c.sbc8(c.Reg.D)
		return 4
	case 0x9B: // SBC A,E
		c.sbc8(c.Reg.E)
		return 4
	case 0x9C: // SBC A,H
		c.sbc8(c.Reg.H)
		return 4
	case 0x9D: // SBC A,L
		c.sbc8(c.Reg.L)
		return 4
	case 0x9E: // SBC A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.sbc8(val)
		return 8
	case 0x9F: // SBC A,A
		c.sbc8(c.Reg.A)
		return 4
	case 0xA0: // AND A,B
		c.and8(c.Reg.B)
		return 4
	case 0xA1: // AND A,C
		c.and8(c.Reg.C)
		return 4
	case 0xA2: // AND A,D
		c.and8(c.Reg.D)
		return 4
	case 0xA3: // AND A,E
		c.and8(c.Reg.E)
		return 4
	case 0xA4: // AND A,H
		c.and8(c.Reg.H)
		return 4
	case 0xA5: // AND A,L
		c.and8(c.Reg.L)
		return 4
	case 0xA6: // AND A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.and8(val)
		return 8
	case 0xA8: // XOR A,B
		c.xor8(c.Reg.B)
		return 4
	case 0xA9: // XOR A,C
		c.xor8(c.Reg.C)
		return 4
	case 0xAA: // XOR A,D
		c.xor8(c.Reg.D)
		return 4
	case 0xAB: // XOR A,E
		c.xor8(c.Reg.E)
		return 4
	case 0xAC: // XOR A,H
		c.xor8(c.Reg.H)
		return 4
	case 0xAD: // XOR A,L
		c.xor8(c.Reg.L)
		return 4
	case 0xAE: // XOR A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.xor8(val)
		return 8
	case 0xAF: // XOR A,A
		c.xor8(c.Reg.A)
		return 4
	case 0xA7: // AND A,A
		c.and8(c.Reg.A)
		return 4
	case 0xB0: // OR A,B
		c.or8(c.Reg.B)
		return 4
	case 0xB1: // OR A,C
		c.or8(c.Reg.C)
		return 4
	case 0xB2: // OR A,D
		c.or8(c.Reg.D)
		return 4
	case 0xB3: // OR A,E
		c.or8(c.Reg.E)
		return 4
	case 0xB4: // OR A,H
		c.or8(c.Reg.H)
		return 4
	case 0xB5: // OR A,L
		c.or8(c.Reg.L)
		return 4
	case 0xB6: // OR A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.or8(val)
		return 8
	case 0xB7: // OR A,A
		c.or8(c.Reg.A)
		return 4
	case 0xB8: // CP A,B
		c.cp8(c.Reg.B)
		return 4
	case 0xB9: // CP A,C
		c.cp8(c.Reg.C)
		return 4
	case 0xBA: // CP A,D
		c.cp8(c.Reg.D)
		return 4
	case 0xBB: // CP A,E
		c.cp8(c.Reg.E)
		return 4
	case 0xBC: // CP A,H
		c.cp8(c.Reg.H)
		return 4
	case 0xBD: // CP A,L
		c.cp8(c.Reg.L)
		return 4
	case 0xBE: // CP A,(HL)
		val := c.Bus.ReadByte(c.Reg.HL())
		c.cp8(val)
		return 8
	case 0xBF: // CP A,A
		c.cp8(c.Reg.A)
		return 4
	case 0xC0: // RET NZ
		if !c.Reg.Flag(FlagZ) {
			c.Reg.PC = c.pop16()
			return 20
		}
		return 8
	case 0xC1: // POP BC
		c.Reg.SetBC(c.pop16())
		return 12
	case 0xC2: // JP NZ,a16
		addr := c.read16Immediate()
		if !c.Reg.Flag(FlagZ) {
			c.Reg.PC = addr
			return 16
		}
		return 12
	case 0xC3: // JP a16
		c.Reg.PC = c.read16Immediate()
		return 16
	case 0xC4: // CALL NZ,a16
		addr := c.read16Immediate()
		if !c.Reg.Flag(FlagZ) {
			c.push16(c.Reg.PC)
			c.Reg.PC = addr
			return 24
		}
		return 12
	case 0xC5: // PUSH BC
		c.push16(c.Reg.BC())
		return 16
	case 0xC6: // ADD A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.add8(val)
		return 8
	case 0xC7: // RST 00H
		c.rst(0x00)
		return 16
	case 0xC8: // RET Z
		if c.Reg.Flag(FlagZ) {
			c.Reg.PC = c.pop16()
			return 20
		}
		return 8
	case 0xC9: // RET
		c.Reg.PC = c.pop16()
		return 16
	case 0xCA: // JP Z,a16
		addr := c.read16Immediate()
		if c.Reg.Flag(FlagZ) {
			c.Reg.PC = addr
			return 16
		}
		return 12
	case 0xCC: // CALL Z,a16
		addr := c.read16Immediate()
		if c.Reg.Flag(FlagZ) {
			c.push16(c.Reg.PC)
			c.Reg.PC = addr
			return 24
		}
		return 12
	case 0xCD: // CALL a16
		addr := c.read16Immediate()
		c.push16(c.Reg.PC)
		c.Reg.PC = addr
		return 24
	case 0xCE: // ADC A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.adc8(val)
		return 8
	case 0xCF: // RST 08H
		c.rst(0x08)
		return 16
	case 0xD0: // RET NC
		if !c.Reg.Flag(FlagC) {
			c.Reg.PC = c.pop16()
			return 20
		}
		return 8
	case 0xD1: // POP DE
		c.Reg.SetDE(c.pop16())
		return 12
	case 0xD2: // JP NC,a16
		addr := c.read16Immediate()
		if !c.Reg.Flag(FlagC) {
			c.Reg.PC = addr
			return 16
		}
		return 12
	case 0xD4: // CALL NC,a16
		addr := c.read16Immediate()
		if !c.Reg.Flag(FlagC) {
			c.push16(c.Reg.PC)
			c.Reg.PC = addr
			return 24
		}
		return 12
	case 0xD5: // PUSH DE
		c.push16(c.Reg.DE())
		return 16
	case 0xD6: // SUB A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.sub8(val)
		return 8
	case 0xD7: // RST 10H
		c.rst(0x10)
		return 16
	case 0xD8: // RET C
		if c.Reg.Flag(FlagC) {
			c.Reg.PC = c.pop16()
			return 20
		}
		return 8
	case 0xD9: // RETI
		c.Reg.PC = c.pop16()
		c.IME = true
		// TODO(interrupts): this correctly sets IME, but nothing yet checks
		// it to actually dispatch pending interrupts - that's phase 4.
		return 16
	case 0xDA: // JP C,a16
		addr := c.read16Immediate()
		if c.Reg.Flag(FlagC) {
			c.Reg.PC = addr
			return 16
		}
		return 12
	case 0xDC: // CALL C,a16
		addr := c.read16Immediate()
		if c.Reg.Flag(FlagC) {
			c.push16(c.Reg.PC)
			c.Reg.PC = addr
			return 24
		}
		return 12
	case 0xDE: // SBC A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.sbc8(val)
		return 8
	case 0xDF: // RST 18H
		c.rst(0x18)
		return 16
	case 0xE0: // LDH (a8),A
		offset := uint16(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		c.Bus.WriteByte(0xFF00+offset, c.Reg.A)
		return 12
	case 0xE1: // POP HL
		c.Reg.SetHL(c.pop16())
		return 12
	case 0xE2: // LD (C),A
		c.Bus.WriteByte(0xFF00+uint16(c.Reg.C), c.Reg.A)
		return 8
	case 0xE5: // PUSH HL
		c.push16(c.Reg.HL())
		return 16
	case 0xE6: // AND A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.and8(val)
		return 8
	case 0xE7: // RST 20H
		c.rst(0x20)
		return 16
	case 0xE8: // ADD SP,r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++

		sp := c.Reg.SP
		result := uint16(int16(sp) + int16(offset))
		c.spOffsetFlags(uint8(offset))

		c.Reg.SP = result
		return 16
	case 0xE9: // JP HL
		c.Reg.PC = c.Reg.HL()
		return 4
	case 0xEA: // LD (a16),A
		addr := c.read16Immediate()
		c.Bus.WriteByte(addr, c.Reg.A)
		return 16
	case 0xEE: // XOR A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.xor8(val)
		return 8
	case 0xEF: // RST 28H
		c.rst(0x28)
		return 16
	case 0xF0: // LDH A,(a8)
		offset := uint16(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++
		c.Reg.A = c.Bus.ReadByte(0xFF00 + offset)
		return 12
	case 0xF1: // POP AF
		c.Reg.SetAF(c.pop16())
		return 12
	case 0xF2: // LD A,(C)
		c.Reg.A = c.Bus.ReadByte(0xFF00 + uint16(c.Reg.C))
		return 8
	case 0xF3: // DI
		c.IME = false
		c.eiCountdown = 0 // also cancels any pending EI that hasn't taken effect yet
		return 4
	case 0xF5: // PUSH AF
		c.push16(c.Reg.AF())
		return 16
	case 0xF6: // OR A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.or8(val)
		return 8
	case 0xF7: // RST 30H
		c.rst(0x30)
		return 16
	case 0xF8: // LD HL,SP+r8
		offset := int8(c.Bus.ReadByte(c.Reg.PC))
		c.Reg.PC++

		sp := c.Reg.SP
		result := uint16(int16(sp) + int16(offset))
		c.spOffsetFlags(uint8(offset))

		c.Reg.SetHL(result)
		return 12
	case 0xF9: // LD SP,HL
		c.Reg.SP = c.Reg.HL()
		return 8
	case 0xFA: // LD A,(a16)
		addr := c.read16Immediate()
		c.Reg.A = c.Bus.ReadByte(addr)
		return 16
	case 0xFB: // EI
		c.eiCountdown = 2
		return 4
	case 0xFE: // CP A,d8
		val := c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		c.cp8(val)
		return 8
	case 0xFF: // RST 38H
		c.rst(0x38)
		return 16
	case 0xD3, 0xDB, 0xDD, 0xE3, 0xE4, 0xEB, 0xEC, 0xED, 0xF4, 0xFC, 0xFD:
		panic(fmt.Sprintf("sm83: illegal opcode 0x%02X - this locks up real hardware", opcode))
	default:
		panic("sm83: unimplemented opcode")
	}
}

// ld8 copies src into *dst and returns the cycle cost of a register-to-
// register load (always 4 - no bus access beyond the opcode fetch itself).
func (c *CPU) ld8(dst *uint8, src uint8) int {
	*dst = src
	return 4
}

// ld8FromMem reads a byte from the bus at addr into *dst and returns the
// cycle cost - 8, since it's a register-to-register-like load plus one bus
// access.
func (c *CPU) ld8FromMem(dst *uint8, addr uint16) int {
	*dst = c.Bus.ReadByte(addr)
	return 8
}

// ld8ToMem writes src to the bus at addr and returns the cycle cost - 8,
// same reasoning as ld8FromMem but in the write direction.
func (c *CPU) ld8ToMem(addr uint16, src uint8) int {
	c.Bus.WriteByte(addr, src)
	return 8
}

// add8 adds val to A, sets flags accordingly, and returns the cycle cost of
// a register-to-register ALU op (4 - no bus access beyond the opcode fetch).
func (c *CPU) add8(val uint8) {
	a := c.Reg.A
	result := a + val

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, (a&0x0F)+(val&0x0F) > 0x0F)
	c.Reg.SetFlag(FlagC, uint16(a)+uint16(val) > 0xFF)

	c.Reg.A = result
}

// adc8 adds val plus the current carry flag to A and sets flags accordingly.
func (c *CPU) adc8(val uint8) {
	a := c.Reg.A
	var carryIn uint8
	if c.Reg.Flag(FlagC) {
		carryIn = 1
	}
	result := a + val + carryIn

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, (a&0x0F)+(val&0x0F)+carryIn > 0x0F)
	c.Reg.SetFlag(FlagC, uint16(a)+uint16(val)+uint16(carryIn) > 0xFF)

	c.Reg.A = result
}

// sub8 subtracts val from A and sets flags accordingly.
func (c *CPU) sub8(val uint8) {
	a := c.Reg.A
	result := a - val

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, true)
	c.Reg.SetFlag(FlagH, (a&0x0F) < (val&0x0F))
	c.Reg.SetFlag(FlagC, a < val)

	c.Reg.A = result
}

// sbc8 subtracts val plus the current carry (borrow) flag from A and sets
// flags accordingly.
func (c *CPU) sbc8(val uint8) {
	a := c.Reg.A
	var borrowIn uint8
	if c.Reg.Flag(FlagC) {
		borrowIn = 1
	}
	result := a - val - borrowIn

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, true)
	c.Reg.SetFlag(FlagH, (a&0x0F) < (val&0x0F)+borrowIn)
	c.Reg.SetFlag(FlagC, uint16(a) < uint16(val)+uint16(borrowIn))

	c.Reg.A = result
}

// and8 ANDs val into A and sets flags accordingly. H is always set for
// this instruction - a fixed hardware behavior, not derived from the
// operands.
func (c *CPU) and8(val uint8) {
	c.Reg.A &= val

	c.Reg.SetFlag(FlagZ, c.Reg.A == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, true)
	c.Reg.SetFlag(FlagC, false)
}

// or8 ORs val into A and sets flags accordingly.
func (c *CPU) or8(val uint8) {
	c.Reg.A |= val

	c.Reg.SetFlag(FlagZ, c.Reg.A == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, false)
	c.Reg.SetFlag(FlagC, false)
}

// xor8 XORs val into A and sets flags accordingly.
func (c *CPU) xor8(val uint8) {
	c.Reg.A ^= val

	c.Reg.SetFlag(FlagZ, c.Reg.A == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, false)
	c.Reg.SetFlag(FlagC, false)
}

// cp8 compares A against val by computing A - val for flags only — the
// result is discarded and A is left unmodified.
func (c *CPU) cp8(val uint8) {
	a := c.Reg.A
	result := a - val

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, true)
	c.Reg.SetFlag(FlagH, (a&0x0F) < (val&0x0F))
	c.Reg.SetFlag(FlagC, a < val)
}

// inc8 returns val+1 and sets Z/N/H accordingly. The carry flag is
// deliberately left untouched - this is real SM83 behavior, not an
// oversight, so INC never clobbers carry state from surrounding code.
func (c *CPU) inc8(val uint8) uint8 {
	result := val + 1

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, val&0x0F == 0x0F)

	return result
}

// dec8 returns val-1 and sets Z/N/H accordingly. Like inc8, the carry
// flag is deliberately left untouched.
func (c *CPU) dec8(val uint8) uint8 {
	result := val - 1

	c.Reg.SetFlag(FlagZ, result == 0)
	c.Reg.SetFlag(FlagN, true)
	c.Reg.SetFlag(FlagH, val&0x0F == 0x00)

	return result
}

// read16Immediate reads a little-endian 16-bit value from the two bytes
// following the current PC, advancing PC past both bytes.
func (c *CPU) read16Immediate() uint16 {
	lo := uint16(c.Bus.ReadByte(c.Reg.PC))
	c.Reg.PC++
	hi := uint16(c.Bus.ReadByte(c.Reg.PC))
	c.Reg.PC++
	return hi<<8 | lo
}

// push16 pushes a 16-bit value onto the stack, high byte first, decrementing
// SP by 2 total. The stack grows downward; SP always points at the next
// free slot.
func (c *CPU) push16(val uint16) {
	c.Reg.SP--
	c.Bus.WriteByte(c.Reg.SP, uint8(val>>8))
	c.Reg.SP--
	c.Bus.WriteByte(c.Reg.SP, uint8(val))
}

// pop16 pops a 16-bit value off the stack, low byte first, incrementing SP
// by 2 total - the exact reverse of push16.
func (c *CPU) pop16() uint16 {
	lo := uint16(c.Bus.ReadByte(c.Reg.SP))
	c.Reg.SP++
	hi := uint16(c.Bus.ReadByte(c.Reg.SP))
	c.Reg.SP++
	return hi<<8 | lo
}

// rst pushes the current PC and jumps to one of the 8 fixed low-memory
// addresses (0x00, 0x08, 0x10, ... 0x38) used by the RST instruction and,
// historically, the CPU's interrupt vectors.
func (c *CPU) rst(addr uint16) {
	c.push16(c.Reg.PC)
	c.Reg.PC = addr
}

// addHL adds val into HL and sets N/H/C accordingly. Z is deliberately
// left untouched - real SM83 hardware behavior for this instruction.
func (c *CPU) addHL(val uint16) {
	hl := c.Reg.HL()
	result := hl + val

	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, (hl&0x0FFF)+(val&0x0FFF) > 0x0FFF)
	c.Reg.SetFlag(FlagC, uint32(hl)+uint32(val) > 0xFFFF)

	c.Reg.SetHL(result)
}

// spOffsetFlags computes the Z/N/H/C flags for the "add a signed 8-bit
// offset to SP" family of instructions (LD HL,SP+r8 and ADD SP,r8). Both
// instructions compute H/C from byte-only arithmetic on SP's low byte and
// the raw offset byte, regardless of the offset's sign - a real hardware
// quirk, not a simplification. Z and N are always cleared for both.
func (c *CPU) spOffsetFlags(offset uint8) {
	sp := c.Reg.SP
	c.Reg.SetFlag(FlagZ, false)
	c.Reg.SetFlag(FlagN, false)
	c.Reg.SetFlag(FlagH, (sp&0x0F)+uint16(offset&0x0F) > 0x0F)
	c.Reg.SetFlag(FlagC, (sp&0xFF)+uint16(offset) > 0xFF)
}
