package storage

import (
	"sort"
	"sync"
)

type RecordMeta struct {
	Offset   int64
	ValueLen uint32
	Deleted  bool
}

// in-memory sorted index
type Index struct {
	Mu    sync.RWMutex
	Items map[string]RecordMeta
	Keys  []string
}

func NewIndex() *Index {
	return &Index{
		Items: make(map[string]RecordMeta),
		Keys:  make([]string, 0),
	}
}

func (idx *Index) Upsert(key string, meta RecordMeta) {
	idx.Mu.Lock()
	defer idx.Mu.Unlock()

	if _, exists := idx.Items[key]; !exists {
		i := sort.SearchStrings(idx.Keys, key)
		if i == len(idx.Keys) {
			idx.Keys = append(idx.Keys, key)
		} else if idx.Keys[i] != key {
			idx.Keys = append(idx.Keys, "")
			copy(idx.Keys[i+1:], idx.Keys[i:])
			idx.Keys[i] = key
		}
	}

	idx.Items[key] = meta
}

func (idx *Index) Get(key string) (RecordMeta, bool) {
	idx.Mu.RLock()
	defer idx.Mu.RUnlock()
	meta, ok := idx.Items[key]
	return meta, ok
}

func (idx *Index) Range(start, end string) []string {
	idx.Mu.RLock()
	defer idx.Mu.RUnlock()

	keys := idx.Keys
	startIdx := sort.Search(len(keys), func(i int) bool { return keys[i] >= start })

	res := []string{}
	for i := startIdx; i < len(keys); i++ {
		if keys[i] > end {
			break
		}
		res = append(res, keys[i])
	}
	return res
}
