package repository

import "sync/atomic"

// Stats 用原子操作统计在线人数。
//
// 为什么不用「加锁 map 再 len()」：
//   - 加锁读 len 每次都要抢锁，在线数只增只减，没有任何读取一致性要求
//   - atomic 是 CPU 单条指令（ADD/LDX），比 Mutex 快一个量级
//
// 注意：atomic.Int64 的方法都是指针接收者，所以 Stats 必须用指针传，
// 值拷贝会让计数分裂成两份。
type Stats struct {
	online atomic.Int64
	peak   atomic.Int64
}

func NewStats() *Stats { return &Stats{} }

func (s *Stats) Inc() int64 {
	n := s.online.Add(1)
	// CAS 循环更新峰值：只有比当前峰值大才写
	for {
		old := s.peak.Load()
		if n <= old {
			break
		}
		if s.peak.CompareAndSwap(old, n) {
			break
		}
	}
	return n
}

func (s *Stats) Dec() int64 { return s.online.Add(-1) }

func (s *Stats) Online() int64 { return s.online.Load() }

func (s *Stats) Peak() int64 { return s.peak.Load() }
