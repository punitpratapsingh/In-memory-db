package storage

import (
	"bytes"
	"encoding/binary"
)

const (
	OpPut    = byte(1)
	OpDelete = byte(2)
)

func EncodeRecord(op byte, key, value []byte) []byte {
	var buf bytes.Buffer

	keyLen := uint32(len(key))
	valueLen := uint32(len(value))

	buf.WriteByte(op)

	tmp := make([]byte, 4)
	binary.BigEndian.PutUint32(tmp, keyLen)
	buf.Write(tmp)

	binary.BigEndian.PutUint32(tmp, valueLen)
	buf.Write(tmp)

	buf.Write(key)
	buf.Write(value)

	return buf.Bytes()
}
