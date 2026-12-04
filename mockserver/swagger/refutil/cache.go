package refutil

import (
	"encoding/json"
	"path/filepath"
	"sync"

	"github.com/go-openapi/spec"
)

// Cache caches parsed spec documents by file path during ref resolution.
// A nil Cache is valid and disables caching.
type Cache struct {
	mu   sync.RWMutex
	docs map[string]any
}

// NewCache creates a new empty ref resolution cache.
func NewCache() *Cache {
	return &Cache{
		docs: make(map[string]any),
	}
}

// Clear removes all cached spec documents.
func (c *Cache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.docs = make(map[string]any)
}

func (c *Cache) loadDoc(path string) (any, error) {
	path = filepath.Clean(path)

	if c != nil {
		c.mu.RLock()
		if doc, ok := c.docs[path]; ok {
			c.mu.RUnlock()
			return doc, nil
		}
		c.mu.RUnlock()
	}

	b, err := spec.PathLoader(path)
	if err != nil {
		return nil, err
	}
	var doc any
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}

	if c != nil {
		c.mu.Lock()
		if c.docs == nil {
			c.docs = make(map[string]any)
		}
		c.docs[path] = doc
		c.mu.Unlock()
	}

	return doc, nil
}
