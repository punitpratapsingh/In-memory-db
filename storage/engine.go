package storage

import (
	"encoding/binary"
	"errors"
)

type Engine struct {
	WAL   *WAL
	Index *Index
}

func NewEngine(path string) (*Engine, error) {
	idx := NewIndex()

	f, err := ReplayLog(path, idx)
	if err != nil {
		return nil, err
	}

	wal := &WAL{File: f}
	return &Engine{WAL: wal, Index: idx}, nil
}

func (db *Engine) Put(key, value string) error {
	rec := EncodeRecord(OpPut, []byte(key), []byte(value))
	offset, err := db.WAL.Append(rec)
	if err != nil {
		return err
	}

	db.Index.Upsert(key, RecordMeta{
		Offset:   offset,
		ValueLen: uint32(len(value)),
		Deleted:  false,
	})
	return nil
}

func (db *Engine) Delete(key string) error {
	rec := EncodeRecord(OpDelete, []byte(key), nil)
	offset, err := db.WAL.Append(rec)
	if err != nil {
		return err
	}

	db.Index.Upsert(key, RecordMeta{
		Offset:   offset,
		ValueLen: 0,
		Deleted:  true,
	})
	return nil
}

func (db *Engine) Read(key string) ([]byte, bool, error) {
	meta, ok := db.Index.Get(key)
	if !ok || meta.Deleted {
		return nil, false, nil
	}

	header := make([]byte, 9)
	_, err := db.WAL.File.ReadAt(header, meta.Offset)
	if err != nil {
		return nil, false, err
	}

	keyLen := binary.BigEndian.Uint32(header[1:5])

	val := make([]byte, meta.ValueLen)
	valOffset := meta.Offset + int64(9+keyLen)
	_, err = db.WAL.File.ReadAt(val, valOffset)
	return val, true, err
}

func (db *Engine) Range(start, end string) (map[string][]byte, error) {
	keys := db.Index.Range(start, end)
	out := make(map[string][]byte)

	for _, k := range keys {
		val, ok, err := db.Read(k)
		if err != nil {
			return nil, err
		}
		if ok {
			out[k] = val
		}
	}
	return out, nil
}
