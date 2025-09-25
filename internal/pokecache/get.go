package pokecache

func (c *Cache) Get(key string)([]byte, bool){
	c.mux.Lock()
	defer c.mux.Unlock()

	entry, exists := c.cache[key]; 
	if !exists{
		return nil, false
	}
	return entry.val, true
}