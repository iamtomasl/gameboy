package sm83

type CPU struct {
	Reg Registers
	Bus Bus
}

func NewCPU(bus Bus) *CPU {
	return &CPU{Bus: bus}
}

func (c *CPU) Step() int {
	opcode := c.Bus.ReadByte(c.Reg.PC)
	c.Reg.PC++

	switch opcode {
	case 0x00: // NOP
		return 4
	case 0x06: // LD B,d8
		c.Reg.B = c.Bus.ReadByte(c.Reg.PC)
		c.Reg.PC++
		return 8
	default:
		panic("sm83: unimplemented opcode")
	}
}
