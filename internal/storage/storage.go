package storage

import "sync"

type Storage struct {
	store sync.Map
}

func (s *Storage) LoadUserData(key string) (value interface{}, ok bool) {
	return s.store.Load(key)
}

func (s *Storage) LoadString(key string) (string, bool) {
	v, find := s.store.Load(key)
	if !find {
		return "", find
	}
	if str, ok := v.(string); ok {
		return str, true
	}
	return "", false
}

func (s *Storage) LoadInt64(key string) (int64, bool) {
	v, find := s.store.Load(key)
	if !find {
		return 0, find
	}
	if i, ok := v.(int64); ok {
		return i, true
	}
	return 0, false
}

func (s *Storage) LoadInt(key string) (int, bool) {
	v, find := s.store.Load(key)
	if !find {
		return 0, find
	}
	if i, ok := v.(int); ok {
		return i, true
	}
	return 0, false
}

func (s *Storage) LoadInt32(key string) (int32, bool) {
	v, find := s.store.Load(key)
	if !find {
		return 0, find
	}
	if i, ok := v.(int32); ok {
		return i, true
	}
	return 0, false
}

func (s *Storage) LoadUInt32(key string) (uint32, bool) {
	v, find := s.store.Load(key)
	if !find {
		return 0, find
	}
	if i, ok := v.(uint32); ok {
		return i, true
	}
	return 0, false
}

func (s *Storage) AddUserData(key string, value interface{}) (oldvalue interface{}, hasold bool) {
	oldvalue, hasold = s.store.Load(key)
	s.store.Store(key, value)
	return
}

func (s *Storage) DelUserData(key string) {
	s.store.Delete(key)
}

func (s *Storage) Clear() {
	s.store.Range(func(k, _ interface{}) bool {
		s.store.Delete(k)
		return true
	})
}
