package storage

import (
	"os"
	"sync"
)

type WAL struct {
	File *os.File
	Mu   sync.Mutex
}

func NewWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{File: f}, nil
}

func (w *WAL) Append(rec []byte) (int64, error) {
	w.Mu.Lock()
	defer w.Mu.Unlock()

	offset, err := w.File.Seek(0, os.SEEK_END)
	if err != nil {
		return 0, err
	}

	_, err = w.File.Write(rec)
	if err != nil {
		return 0, err
	}

	err = w.File.Sync()
	return offset, err
}
