package sessioncache

import "sync"

type Session struct {
	ID      string
	Address string
	Steps   []string
}

type Cache struct {
	mu    sync.RWMutex
	items map[string]*Session
}

func New() *Cache { return &Cache{items: make(map[string]*Session)} }

func (c *Cache) Store(s *Session) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[s.ID] = s
	return true
}

func (c *Cache) Load(id string) (*Session, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.items[id]
	return s, ok
}
