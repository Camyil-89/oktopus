package metrics

import (
	"sync"
	"time"
)

const trafficShardCount = 64

type trafficShard struct {
	mu    sync.Mutex
	bySec map[int64]*secondBucket
}

func (c *Collector) trafficShard(sec int64) *trafficShard {
	idx := sec % trafficShardCount
	if idx < 0 {
		idx += trafficShardCount
	}
	return &c.traffic[idx]
}

func (c *Collector) noteTraffic(sec int64, allow bool, user, source string) {
	sh := c.trafficShard(sec)
	sh.mu.Lock()
	b := sh.bySec[sec]
	if b == nil {
		b = &secondBucket{}
		sh.bySec[sec] = b
	}
	b.requests++
	if allow {
		b.allow++
	} else {
		b.deny++
	}
	if user != "" && b.lastUser != user {
		b.lastUser = user
		if b.users == nil {
			b.users = make(map[string]struct{})
		}
		b.users[user] = struct{}{}
	}
	if ip := SourceIP(source); ip != "" && b.lastSourceIP != ip {
		b.lastSourceIP = ip
		if b.sources == nil {
			b.sources = make(map[string]struct{})
		}
		b.sources[ip] = struct{}{}
	}
	sh.mu.Unlock()
}

func (c *Collector) reclassifyTrafficAllowAsDeny(sec int64) {
	sh := c.trafficShard(sec)
	sh.mu.Lock()
	b := sh.bySec[sec]
	if b == nil {
		b = &secondBucket{}
		sh.bySec[sec] = b
	}
	if b.allow > 0 {
		b.allow--
	}
	b.deny++
	sh.mu.Unlock()
}

func (c *Collector) pruneTrafficShards(cutoffSec int64) {
	for i := range c.traffic {
		sh := &c.traffic[i]
		sh.mu.Lock()
		for k := range sh.bySec {
			if k < cutoffSec {
				delete(sh.bySec, k)
			}
		}
		sh.mu.Unlock()
	}
}

func (c *Collector) recentRequestCount(nowSec, win int64) int64 {
	var requests int64
	for sec := nowSec - win; sec < nowSec; sec++ {
		sh := c.trafficShard(sec)
		sh.mu.Lock()
		if b := sh.bySec[sec]; b != nil {
			requests += b.requests
		}
		sh.mu.Unlock()
	}
	return requests
}

func (c *Collector) aggregateTraffic(cutoffSec, nowSec int64) (
	totalReq, totalAllow, totalDeny, last5SecReq, last60SecReq int64,
	users, sources map[string]struct{},
) {
	users = make(map[string]struct{})
	sources = make(map[string]struct{})
	for i := range c.traffic {
		sh := &c.traffic[i]
		sh.mu.Lock()
		for sec, b := range sh.bySec {
			if sec < cutoffSec {
				continue
			}
			totalReq += b.requests
			totalAllow += b.allow
			totalDeny += b.deny
			if nowSec-sec < 5 {
				last5SecReq += b.requests
			}
			if nowSec-sec < 60 {
				last60SecReq += b.requests
			}
			for u := range b.users {
				users[u] = struct{}{}
			}
			for s := range b.sources {
				sources[s] = struct{}{}
			}
		}
		sh.mu.Unlock()
	}
	return totalReq, totalAllow, totalDeny, last5SecReq, last60SecReq, users, sources
}

func (c *Collector) mergeTrafficIntoBuckets(out []TrafficBucket, startBucket, endBucket int64) {
	for i := range c.traffic {
		sh := &c.traffic[i]
		sh.mu.Lock()
		for sec, b := range sh.bySec {
			bucketIdx := sec / seriesBucketSec
			if bucketIdx < startBucket || bucketIdx > endBucket {
				continue
			}
			idx := int(bucketIdx - startBucket)
			if idx < 0 || idx >= seriesBucketCount {
				continue
			}
			out[idx].Requests += b.requests
			out[idx].Allow += b.allow
			out[idx].Deny += b.deny
		}
		sh.mu.Unlock()
	}
}

func (c *Collector) tryPruneTraffic(now time.Time) {
	sec := now.Unix()
	for {
		old := c.pruneSec.Load()
		if old == sec {
			return
		}
		if c.pruneSec.CompareAndSwap(old, sec) {
			cutoffSec := now.Add(-window).Unix()
			c.pruneTrafficShards(cutoffSec)
			c.mu.Lock()
			c.pruneBytesLocked(now)
			c.mu.Unlock()
			return
		}
	}
}

// RecentRequestsInWindow — решения за полуинтервал [now-win, now).
func (c *Collector) RecentRequestsInWindow(nowSec, win int64) int64 {
	return c.recentRequestCount(nowSec, win)
}