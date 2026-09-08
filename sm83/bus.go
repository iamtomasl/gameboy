package sm83

// Bus is the memory interface the CPU reads and writes through. The CPU
// has no knowledge of what implements it - RAM, memory-mapped I/O
// registers, a cartridge, or (in tests) a flat byte array.
type Bus interface {
	ReadByte(addr uint16) uint8
	WriteByte(addr uint16, val uint8)
}
