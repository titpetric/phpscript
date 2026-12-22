package ps

import (
	"time"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/modelutil"
	"github.com/titpetric/phpscript/runner"
)

type cacheEntry struct {
	value    any
	ttl      int64
	created  time.Time
	accessed time.Time
	expires  time.Time
	hits     int64
}

func (e cacheEntry) expired(now time.Time) bool {
	return !e.expires.IsZero() && !now.Before(e.expires)
}

func (s *SharedMemory) apcuInitLocked() {
	if s.cache == nil {
		s.cache = make(map[string]cacheEntry)
	}
	if s.cacheStart.IsZero() {
		s.cacheStart = time.Now()
	}
}

func (s *SharedMemory) apcuLookupLocked(key string, now time.Time) (cacheEntry, bool) {
	s.apcuInitLocked()
	entry, ok := s.cache[key]
	if !ok {
		s.cacheMiss++
		return cacheEntry{}, false
	}
	if entry.expired(now) {
		delete(s.cache, key)
		s.cacheMiss++
		return cacheEntry{}, false
	}
	return entry, true
}

func (s *SharedMemory) apcuStoreValue(key string, value any, ttl int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	now := time.Now()
	if ttl < 0 {
		ttl = 0
	}
	var expires time.Time
	if ttl > 0 {
		expires = now.Add(time.Duration(ttl) * time.Second)
	}
	s.cache[key] = cacheEntry{
		value:    cloneSharedValue(value),
		ttl:      ttl,
		created:  now,
		accessed: now,
		expires:  expires,
	}
	return true
}

func (s *SharedMemory) apcuAddValue(key string, value any, ttl int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	now := time.Now()
	if entry, ok := s.cache[key]; ok && !entry.expired(now) {
		return false
	}
	if ttl < 0 {
		ttl = 0
	}
	var expires time.Time
	if ttl > 0 {
		expires = now.Add(time.Duration(ttl) * time.Second)
	}
	s.cache[key] = cacheEntry{
		value:    cloneSharedValue(value),
		ttl:      ttl,
		created:  now,
		accessed: now,
		expires:  expires,
	}
	return true
}

func (s *SharedMemory) apcuFetchValue(key string) (any, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	entry, ok := s.apcuLookupLocked(key, now)
	if !ok {
		return nil, false
	}
	entry.hits++
	entry.accessed = now
	s.cache[key] = entry
	s.cacheHits++
	return cloneSharedValue(entry.value), true
}

func (s *SharedMemory) apcuExistsValue(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	_, ok := s.apcuLookupLocked(key, now)
	return ok
}

func (s *SharedMemory) apcuDeleteValue(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	now := time.Now()
	entry, ok := s.cache[key]
	if !ok {
		return false
	}
	delete(s.cache, key)
	return !entry.expired(now)
}

func (s *SharedMemory) apcuClearValues() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]cacheEntry)
	s.cacheHits = 0
	s.cacheMiss = 0
	s.cacheStart = time.Now()
}

func (s *SharedMemory) apcuIncrement(key string, step int64, ttl int64) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	now := time.Now()
	if entry, ok := s.cache[key]; ok && !entry.expired(now) {
		value, ok := cacheInteger(entry.value)
		if !ok {
			return 0, false
		}
		value += step
		entry.value = value
		entry.accessed = now
		s.cache[key] = entry
		s.cacheHits++
		return value, true
	}
	if ttl < 0 {
		ttl = 0
	}
	var expires time.Time
	if ttl > 0 {
		expires = now.Add(time.Duration(ttl) * time.Second)
	}
	value := step
	s.cache[key] = cacheEntry{
		value:    value,
		ttl:      ttl,
		created:  now,
		accessed: now,
		expires:  expires,
	}
	return value, true
}

func (s *SharedMemory) apcuCAS(key string, old, next int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	entry, ok := s.apcuLookupLocked(key, now)
	if !ok {
		return false
	}
	value, ok := cacheInteger(entry.value)
	if !ok || value != old {
		return false
	}
	entry.value = next
	entry.accessed = now
	s.cache[key] = entry
	return true
}

func (s *SharedMemory) apcuKeyInfo(key string) any {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	entry, ok := s.apcuLookupLocked(key, now)
	if !ok {
		return nil
	}
	out := model.NewArraySize(7)
	out.Set("key", key)
	out.Set("ttl", entry.ttl)
	out.Set("creation_time", entry.created.Unix())
	out.Set("access_time", entry.accessed.Unix())
	out.Set("deletion_time", int64(0))
	out.Set("size", int64(runner.EstimateValueSize(entry.value)))
	out.Set("hits", entry.hits)
	return out
}

func (s *SharedMemory) apcuCacheInfo() *model.Array {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	now := time.Now()
	var bytes int64
	for _, entry := range s.cache {
		if !entry.expired(now) {
			bytes += int64(runner.EstimateValueSize(entry.value))
		}
	}
	out := model.NewArraySize(11)
	out.Set("num_slots", int64(4096))
	out.Set("ttl", int64(0))
	out.Set("num_hits", s.cacheHits)
	out.Set("num_misses", s.cacheMiss)
	out.Set("num_entries", int64(len(s.cache)))
	out.Set("expunges", int64(0))
	out.Set("start_time", s.cacheStart.Unix())
	out.Set("mem_size", int64(bytes))
	out.Set("memory_usage", int64(bytes))
	out.Set("num_seg", int64(1))
	out.Set("seg_size", int64(bytes))
	return out
}

func (s *SharedMemory) apcuSMAInfo() *model.Array {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apcuInitLocked()
	var bytes int64
	for _, entry := range s.cache {
		bytes += int64(runner.EstimateValueSize(entry.value))
	}
	out := model.NewArraySize(4)
	out.Set("num_seg", int64(1))
	out.Set("seg_size", int64(33554432))
	out.Set("avail_mem", int64(33554432)-bytes)
	out.Set("block_lists", model.NewArray())
	return out
}

func cacheInteger(value any) (int64, bool) {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return phpval.Int(value), true
	}
	if width, ok := model.GoWidthOf(value); ok && !width.Float {
		return phpval.Int(value), true
	}
	return 0, false
}

func cloneSharedValue(value any) any {
	switch x := value.(type) {
	case nil, bool, string, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return x
	case []byte:
		return append([]byte(nil), x...)
	case *model.Array:
		if x == nil {
			return nil
		}
		out := model.NewArraySize(x.Len())
		x.Range(func(key, val any) bool {
			out.Set(key, cloneSharedValue(val))
			return true
		})
		return out
	case *model.Object:
		if x == nil {
			return nil
		}
		out := model.NewObject(x.Class)
		x.Range(func(name string, val any) bool {
			out.SetProp(name, cloneSharedValue(val))
			return true
		})
		return out
	}
	if modelutil.IsCollection(value) {
		out := model.NewArray()
		modelutil.RangeValues(value, func(key, val any) bool {
			out.Set(key, cloneSharedValue(val))
			return true
		})
		return out
	}
	return value
}
