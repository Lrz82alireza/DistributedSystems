package main

import (
	"log"
	"sync"
	"time"
)

type Value struct {
	Key            string         `json:"key"`
	Value          string         `json:"value"`
	Version        int            `json:"version"`
	UpdatedBy      string         `json:"updatedBy"`
	OriginTS       int64          `json:"originTS"`
	LocalTimestamp int64          `json:"localTimestamp"`
	VectorClock    map[string]int `json:"vectorClock"`
}

func (v Value) equals(r Value) bool {
	return v.Key == r.Key &&
		v.Value == r.Value &&
		v.Version == r.Version &&
		v.OriginTS == r.OriginTS
}

type Store struct {
	mu        sync.RWMutex
	data      map[string]Value
	snapshots map[string]Snapshot
}

type Snapshot struct {
	oldValue Value
	existed  bool
}

func NewStore() *Store {
	return &Store{
		data:      make(map[string]Value),
		snapshots: make(map[string]Snapshot),
	}
}
func (s *Store) Get(key string) (Value, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[key]
	if !ok {
		log.Println("The key is not found")
	}
	return val, ok
}

func (s *Store) Put(key string, value string, updatedBy string) Value {
	s.mu.Lock()
	defer s.mu.Unlock()

	old, exists := s.data[key]
	newVersion := 1
	if exists {
		newVersion = old.Version + 1
	}
	vc := make(map[string]int)

	if exists {
		for k, v := range old.VectorClock {
			vc[k] = v
		}
	}

	vc[updatedBy]++

	now := time.Now().UnixMicro()
	v := Value{
		Key:            key,
		Value:          value,
		Version:        newVersion,
		UpdatedBy:      updatedBy,
		OriginTS:       now,
		LocalTimestamp: now,
		VectorClock:    vc,
	}

	s.data[key] = v
	s.snapshots[key] = Snapshot{
		oldValue: old,
		existed:  exists,
	}
	return v
}

func (s *Store) Rollback(key string) Value {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, exists := s.snapshots[key]
	if !exists || !snapshot.existed {
		delete(s.data, key)
		return Value{}
	} else {
		s.data[key] = snapshot.oldValue
	}
	return s.data[key]

}

func (s *Store) ApplyReplication(in Value) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, exists := s.data[in.Key]

	if !exists || isNewer(in, current) {
		in.LocalTimestamp = time.Now().UnixMicro()
		s.data[in.Key] = in
		return true
	}
	return false
}

func isNewer(in, cur Value) bool {
	inDominates := vectorClockDominates(in.VectorClock, cur.VectorClock)
	curDominates := vectorClockDominates(cur.VectorClock, in.VectorClock)

	if inDominates && !curDominates {
		return true
	}

	if curDominates && !inDominates {
		return false
	}

	if in.OriginTS != cur.OriginTS {
		return in.OriginTS > cur.OriginTS
	}

	return in.UpdatedBy > cur.UpdatedBy
}

func vectorClockDominates(vc1, vc2 map[string]int) bool {
	if len(vc1) == 0 && len(vc2) == 0 {
		return false
	}

	hasStrictGreater := false

	allReplicas := make(map[string]bool)
	for id := range vc1 {
		allReplicas[id] = true
	}
	for id := range vc2 {
		allReplicas[id] = true
	}

	for id := range allReplicas {
		v1 := vc1[id]
		v2 := vc2[id]

		if v1 < v2 {
			return false
		}

		if v1 > v2 {
			hasStrictGreater = true
		}
	}

	return hasStrictGreater
}
