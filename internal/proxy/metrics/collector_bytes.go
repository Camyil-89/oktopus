package metrics

import (
	"sync/atomic"
	"time"
)

func (c *Collector) recordBytesUp(n int, denied bool) {
	if n <= 0 {
		return
	}
	c.addLiveBytes(n, denied, true)
}

func (c *Collector) recordBytesDown(n int, denied bool) {
	if n <= 0 {
		return
	}
	c.addLiveBytes(n, denied, false)
}

func (c *Collector) addLiveBytes(n int, denied, up bool) {
	for {
		sec := time.Now().Unix()
		c.ensureLiveByteSec(sec)
		if atomic.LoadInt64(&c.liveByteSec) != sec {
			continue
		}
		if up {
			if denied {
				atomic.AddInt64(&c.liveUpDeny, int64(n))
				atomic.AddUint64(&c.totalUpDeny, uint64(n))
			} else {
				atomic.AddInt64(&c.liveUpAllow, int64(n))
				atomic.AddUint64(&c.totalUpAllow, uint64(n))
			}
		} else {
			if denied {
				atomic.AddInt64(&c.liveDownDeny, int64(n))
				atomic.AddUint64(&c.totalDownDeny, uint64(n))
			} else {
				atomic.AddInt64(&c.liveDownAllow, int64(n))
				atomic.AddUint64(&c.totalDownAllow, uint64(n))
			}
		}
		return
	}
}

func (c *Collector) ensureLiveByteSec(sec int64) {
	if cur := atomic.LoadInt64(&c.liveByteSec); cur == sec || (cur != 0 && sec < cur) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.advanceByteSecLocked(sec)
}

func (c *Collector) advanceByteSecLocked(sec int64) {
	cur := atomic.LoadInt64(&c.liveByteSec)
	if cur == 0 {
		atomic.StoreInt64(&c.liveByteSec, sec)
		return
	}
	if sec <= cur {
		return
	}
	c.flushLiveBytesToSecLocked(cur)
	atomic.StoreInt64(&c.liveByteSec, sec)
}

func (c *Collector) flushLiveBytesToSecLocked(sec int64) {
	upA := atomic.SwapInt64(&c.liveUpAllow, 0)
	upD := atomic.SwapInt64(&c.liveUpDeny, 0)
	downA := atomic.SwapInt64(&c.liveDownAllow, 0)
	downD := atomic.SwapInt64(&c.liveDownDeny, 0)
	if upA == 0 && upD == 0 && downA == 0 && downD == 0 {
		return
	}
	bt := c.bytesBySec[sec]
	bt.upAllow += upA
	bt.upDeny += upD
	bt.downAllow += downA
	bt.downDeny += downD
	c.bytesBySec[sec] = bt
}