package snapshot

type Cache struct{ items map[string][]byte }

func New() *Cache                               { return &Cache{items: make(map[string][]byte)} }
func (c *Cache) Save(id string, address []byte) { c.items[id] = address }
func (c *Cache) Get(id string) []byte           { return c.items[id] }
