package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

var (
	ErrNotFound  = errors.New("key not found")
	ErrEmptyKey  = errors.New("empty key")
	ErrCorrupted = errors.New("corrupted entry")
)

const entryOverhead = 4 + 4 + 4

type DB struct {
	mu       sync.RWMutex
	f        *os.File
	path     string
	index    map[string]int64
	writePos int64
}

func Open(path string) (*DB, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	db := &DB{f: f, path: path, index: make(map[string]int64)}
	if err := db.rebuild(); err != nil {
		f.Close()
		return nil, fmt.Errorf("rebuild: %w", err)
	}
	return db, nil
}

func (db *DB) rebuild() error {
	info, err := db.f.Stat()
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return nil
	}
	var pos int64
	for {
		var keyLen, valLen uint32
		if err := binary.Read(db.f, binary.BigEndian, &keyLen); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if err := binary.Read(db.f, binary.BigEndian, &valLen); err != nil {
			return err
		}
		key := make([]byte, keyLen)
		if _, err := io.ReadFull(db.f, key); err != nil {
			return err
		}
		val := make([]byte, valLen)
		if _, err := io.ReadFull(db.f, val); err != nil {
			return err
		}
		var storedCRC uint32
		if err := binary.Read(db.f, binary.BigEndian, &storedCRC); err != nil {
			return err
		}
		if crc32.ChecksumIEEE(append(key, val...)) != storedCRC {
			pos += int64(entryOverhead) + int64(keyLen) + int64(valLen)
			continue
		}
		if valLen == 0 {
			delete(db.index, string(key))
		} else {
			db.index[string(key)] = pos
		}
		pos += int64(entryOverhead) + int64(keyLen) + int64(valLen)
	}
	db.writePos = pos
	return nil
}

func (db *DB) Put(key, value []byte) error {
	if len(key) == 0 {
		return ErrEmptyKey
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	kl := uint32(len(key))
	vl := uint32(len(value))
	total := entryOverhead + kl + vl
	buf := make([]byte, 0, total)
	buf = binary.BigEndian.AppendUint32(buf, kl)
	buf = binary.BigEndian.AppendUint32(buf, vl)
	buf = append(buf, key...)
	buf = append(buf, value...)
	buf = binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(append(key, value...)))
	pos := db.writePos
	if _, err := db.f.WriteAt(buf, pos); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	db.index[string(key)] = pos
	db.writePos += int64(len(buf))
	return nil
}

func (db *DB) Get(key []byte) ([]byte, error) {
	if len(key) == 0 {
		return nil, ErrEmptyKey
	}
	db.mu.RLock()
	pos, ok := db.index[string(key)]
	db.mu.RUnlock()
	if !ok {
		return nil, ErrNotFound
	}
	db.mu.RLock()
	defer db.mu.RUnlock()
	var kl, vl uint32
	header := make([]byte, 8)
	if _, err := db.f.ReadAt(header, pos); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	kl = binary.BigEndian.Uint32(header[0:4])
	vl = binary.BigEndian.Uint32(header[4:8])
	val := make([]byte, vl)
	if _, err := db.f.ReadAt(val, pos+8+int64(kl)); err != nil {
		return nil, fmt.Errorf("read value: %w", err)
	}
	return val, nil
}

func (db *DB) Delete(key []byte) error {
	return db.Put(key, nil)
}

func (db *DB) Has(key []byte) bool {
	db.mu.RLock()
	defer db.mu.RUnlock()
	_, ok := db.index[string(key)]
	return ok
}

func (db *DB) Keys(prefix string) []string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	var out []string
	for k := range db.index {
		if prefix == "" || len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			out = append(out, k)
		}
	}
	return out
}

func (db *DB) Compact() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	tmp := db.path + ".compact"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer f.Close()
	var pos int64
	for rawKey, oldPos := range db.index {
		var kl, vl uint32
		header := make([]byte, 8)
		if _, err := db.f.ReadAt(header, oldPos); err != nil {
			continue
		}
		kl = binary.BigEndian.Uint32(header[0:4])
		vl = binary.BigEndian.Uint32(header[4:8])
		raw := make([]byte, kl+vl)
		if _, err := db.f.ReadAt(raw, oldPos+8); err != nil {
			continue
		}
		buf := make([]byte, 0, entryOverhead+kl+vl)
		buf = binary.BigEndian.AppendUint32(buf, kl)
		buf = binary.BigEndian.AppendUint32(buf, vl)
		buf = append(buf, raw...)
		buf = binary.BigEndian.AppendUint32(buf, crc32.ChecksumIEEE(raw))
		if _, err := f.Write(buf); err != nil {
			return err
		}
		db.index[rawKey] = pos
		pos += int64(len(buf))
	}
	db.f.Close()
	if err := os.Rename(tmp, db.path); err != nil {
		return err
	}
	nf, err := os.OpenFile(db.path, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	db.f = nf
	db.writePos = pos
	return nil
}

func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.f.Close()
}
