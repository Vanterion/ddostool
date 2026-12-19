// Cr. Vanterion
package stats

import "sync/atomic"

type Job struct {
	Sent   atomic.Int64
	Errors atomic.Int64
	Bytes  atomic.Int64
	extra  atomic.Value
}

func (s *Job) SetExtra(e string) { s.extra.Store(e) }
func (s *Job) GetExtra() string {
	if v := s.extra.Load(); v != nil {
		return v.(string)
	}
	return ""
}
