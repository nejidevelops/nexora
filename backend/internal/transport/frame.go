package transport

type Opcode byte

const (
	Continuation Opcode = 0x0
	TextFrame    Opcode = 0x1
	BinaryFrame  Opcode = 0x2
	CloseFrame   Opcode = 0x8
	PingFrame    Opcode = 0x9
	PongFrame    Opcode = 0xA
)

type Frame struct {
	FIN     bool
	Opcode  Opcode
	Masked  bool
	Payload []byte
}
