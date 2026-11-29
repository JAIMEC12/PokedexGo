package pokecache

type Cache struct {
	data map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	data, ok := c.data[key]
	if ok {
		return data, true
	} else {
		return nil, false
	}
}

func (c *Cache) Add(key string, data []byte) {
	c.data[key] = data
}
