package transport

import (
	"encoding/binary"
	"io"
)

func EncodeFrame(writer io.Writer, frame *Frame) error {
	if !validOpcode(frame.Opcode) {
		return ErrInvalidFrame
	}

	if isControlFrame(frame.Opcode) {
		if !frame.FIN || len(frame.Payload) > 125 {
			return ErrInvalidFrame
		}
	}

	if len(frame.Payload) > maxFrameSize {
		return ErrInvalidFrame
	}

	// Server frames must not be masked.
	var firstByte byte

	if frame.FIN {
		firstByte |= 0x80
	}

	firstByte |= byte(frame.Opcode)

	var header []byte

	header = append(header, firstByte)

	payloadLength := len(frame.Payload)

	switch {
	case payloadLength <= 125:
		header = append(header, byte(payloadLength))

	case payloadLength <= 65535:
		header = append(header, 126)

		var extended [2]byte
		binary.BigEndian.PutUint16(
			extended[:],
			uint16(payloadLength),
		)

		header = append(header, extended[:]...)

	default:
		header = append(header, 127)

		var extended [8]byte
		binary.BigEndian.PutUint64(
			extended[:],
			uint64(payloadLength),
		)

		header = append(header, extended[:]...)
	}

	if err := writeAll(writer, header); err != nil {
		return err
	}

	return writeAll(writer, frame.Payload)
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)

		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}
