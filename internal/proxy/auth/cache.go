package auth

import (
	"crypto/sha256"
	"sync"
	"time"
)

// AuthCache хранит успешные Identity по ключу login+password (хеш).
type AuthCache struct {
	ttl     time.Duration
	mu      sync.RWMutex
	entries map[[sha256.Size]byte]cacheEntry
	byHdr   map[[sha256.Size]byte]cacheEntry
}

type cacheEntry struct {
	id      Identity
	expires time.Time
}

// NewAuthCache создаёт кеш. ttl <= 0 — 5 минут.
func NewAuthCache(ttl time.Duration) *AuthCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &AuthCache{
		ttl:     ttl,
		entries: make(map[[sha256.Size]byte]cacheEntry),
		byHdr:   make(map[[sha256.Size]byte]cacheEntry),
	}
}

func (c *AuthCache) TTL() time.Duration {
	if c == nil {
		return 0
	}
	return c.ttl
}

func (c *AuthCache) Get(username, password string) (Identity, bool) {
	if c == nil {
		return Identity{}, false
	}
	return c.getEntry(cacheKey(username, password), c.entries)
}

// GetByProxyAuthHeader — hot path: тот же Proxy-Authorization без base64 decode.
func (c *AuthCache) GetByProxyAuthHeader(proxyAuth string) (Identity, bool) {
	if c == nil || proxyAuth == "" {
		return Identity{}, false
	}
	return c.getEntry(headerCacheKey(proxyAuth), c.byHdr)
}

func (c *AuthCache) getEntry(key [sha256.Size]byte, m map[[sha256.Size]byte]cacheEntry) (Identity, bool) {
	c.mu.RLock()
	e, ok := m[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		if ok {
			c.mu.Lock()
			delete(m, key)
			c.mu.Unlock()
		}
		return Identity{}, false
	}
	return e.id, true
}

func (c *AuthCache) Set(username, password string, id Identity) {
	c.set(cacheKey(username, password), "", id)
}

// SetWithProxyAuthHeader сохраняет identity и по ключу заголовка (для повторных запросов).
func (c *AuthCache) SetWithProxyAuthHeader(username, password, proxyAuth string, id Identity) {
	c.set(cacheKey(username, password), proxyAuth, id)
}

func (c *AuthCache) set(key [sha256.Size]byte, proxyAuth string, id Identity) {
	if c == nil {
		return
	}
	e := cacheEntry{id: id, expires: time.Now().Add(c.ttl)}
	c.mu.Lock()
	c.entries[key] = e
	if proxyAuth != "" {
		c.byHdr[headerCacheKey(proxyAuth)] = e
	}
	c.mu.Unlock()
}

// Clear удаляет все записи (например после смены настроек прокси).
func (c *AuthCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries = make(map[[sha256.Size]byte]cacheEntry)
	c.byHdr = make(map[[sha256.Size]byte]cacheEntry)
	c.mu.Unlock()
}

// Reconfigure сбрасывает записи и обновляет TTL.
func (c *AuthCache) Reconfigure(ttl time.Duration) {
	if c == nil {
		return
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	c.mu.Lock()
	c.ttl = ttl
	c.entries = make(map[[sha256.Size]byte]cacheEntry)
	c.byHdr = make(map[[sha256.Size]byte]cacheEntry)
	c.mu.Unlock()
}

func cacheKey(username, password string) [sha256.Size]byte {
	const stackBufferSize = 256
	var stack [stackBufferSize]byte
	inputLen := len(username) + 1 + len(password)
	var input []byte
	if inputLen <= len(stack) {
		input = stack[:0:inputLen]
	} else {
		input = make([]byte, 0, inputLen)
	}
	input = append(input, username...)
	input = append(input, 0)
	input = append(input, password...)
	return sha256.Sum256(input)
}

func headerCacheKey(proxyAuth string) [sha256.Size]byte {
	return sha256.Sum256([]byte(proxyAuth))
}
