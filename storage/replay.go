package storage

import (
	"encoding/binary"
	"errors"
	"os"
)

func ReplayLog(path string, idx *Index) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}

	info, _ := f.Stat()
	size := info.Size()
	var offset int64 = 0

	for offset < size {
		header := make([]byte, 9)
		_, err := f.ReadAt(header, offset)
		if err != nil {
			return nil, err
		}

		op := header[0]
		keyLen := binary.BigEndian.Uint32(header[1:5])
		valLen := binary.BigEndian.Uint32(header[5:9])

		recordLen := int64(9 + keyLen + valLen)

		key := make([]byte, keyLen)
		f.ReadAt(key, offset+9)

		meta := RecordMeta{
			Offset:   offset,
			ValueLen: valLen,
			Deleted:  op == OpDelete,
		}

		idx.Upsert(string(key), meta)

		offset += recordLen
	}
	return f, nil
}
