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
	default:
		panic("sm83: unimplemented opcode")
	}
}
