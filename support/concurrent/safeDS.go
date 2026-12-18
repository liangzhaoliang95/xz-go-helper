package concurrent

import (
	"slices"
	"sync"
)

type SafeStringSlice struct {
	s []string
	m sync.Mutex
}

func (s *SafeStringSlice) Append(str string) {
	s.m.Lock()
	defer s.m.Unlock()
	s.s = append(s.s, str)
}

// GetSlice 返回独立快照，调用方可以安全地修改结果。
func (s *SafeStringSlice) GetSlice() []string {
	s.m.Lock()
	defer s.m.Unlock()
	return slices.Clone(s.s)
}
