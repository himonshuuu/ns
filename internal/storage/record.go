package storage

import (
	"encoding/json"
	"fmt"
)

type RecordType string

const (
	TypeA     RecordType = "A"
	TypeAAAA  RecordType = "AAAA"
	TypeCNAME RecordType = "CNAME"
	TypeMX    RecordType = "MX"
	TypeNS    RecordType = "NS"
	TypeTXT   RecordType = "TXT"
	TypeSOA   RecordType = "SOA"
)

type Record struct {
	Name string     `json:"name"`
	Type RecordType `json:"type"`
	TTL  uint32     `json:"ttl"`
	Data string     `json:"data"`
	Zone string     `json:"zone,omitempty"`
}

type RecordStore struct {
	db *DB
}

func NewRecordStore(db *DB) *RecordStore {
	return &RecordStore{db: db}
}

func (rs *RecordStore) Put(rec Record) error {
	key := fmt.Sprintf("zone:%s:%s:%s", rec.Zone, rec.Name, rec.Type)
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return rs.db.Put([]byte(key), data)
}

func (rs *RecordStore) Get(zone, name string, rtype RecordType) (Record, bool, error) {
	key := fmt.Sprintf("zone:%s:%s:%s", zone, name, rtype)
	data, err := rs.db.Get([]byte(key))
	if err == ErrNotFound {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	var rec Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return Record{}, false, err
	}
	return rec, true, nil
}

func (rs *RecordStore) List(zone string) ([]Record, error) {
	prefix := fmt.Sprintf("zone:%s:", zone)
	keys := rs.db.Keys(prefix)
	records := make([]Record, 0, len(keys))
	for _, k := range keys {
		data, err := rs.db.Get([]byte(k))
		if err != nil {
			continue
		}
		var rec Record
		if err := json.Unmarshal(data, &rec); err != nil {
			continue
		}
		records = append(records, rec)
	}
	return records, nil
}

func (rs *RecordStore) Delete(zone, name string, rtype RecordType) error {
	key := fmt.Sprintf("zone:%s:%s:%s", zone, name, rtype)
	return rs.db.Delete([]byte(key))
}

func (rs *RecordStore) Zones() ([]string, error) {
	keys := rs.db.Keys("zone:")
	seen := make(map[string]bool)
	for _, k := range keys {
		parts := splitN(k, ':', 3)
		if len(parts) >= 2 {
			seen[parts[1]] = true
		}
	}
	out := make([]string, 0, len(seen))
	for z := range seen {
		out = append(out, z)
	}
	return out, nil
}

func splitN(s string, sep byte, n int) []string {
	var out []string
	start := 0
	for i := 0; i < len(s) && len(out) < n-1; i++ {
		if s[i] == sep {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}
