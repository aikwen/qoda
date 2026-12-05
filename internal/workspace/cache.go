package workspace

import (
	"container/list"
	"os"
	"sync"
	"time"
)

var renderCacheCapacity = 50

type renderCacheEntry struct {
	path    string
	modTime time.Time
	size    int64
	html    string
}

type renderCache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*list.Element
	order    *list.List
}

func newRenderCache() *renderCache {
	return &renderCache{
		capacity: renderCacheCapacity,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}
}

func (c *renderCache) get(
	path string,
	info os.FileInfo,
) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	element, ok := c.items[path]
	if !ok {
		return "", false
	}

	entry := element.Value.(*renderCacheEntry)

	// 文件已经变化，旧缓存直接失效。
	if !entry.modTime.Equal(info.ModTime()) ||
		entry.size != info.Size() {
		c.order.Remove(element)
		delete(c.items, path)

		return "", false
	}

	c.order.MoveToFront(element)

	return entry.html, true
}

func (c *renderCache) put(
	path string,
	info os.FileInfo,
	html string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element, ok := c.items[path]; ok {
		entry := element.Value.(*renderCacheEntry)

		entry.modTime = info.ModTime()
		entry.size = info.Size()
		entry.html = html

		c.order.MoveToFront(element)

		return
	}

	entry := &renderCacheEntry{
		path:    path,
		modTime: info.ModTime(),
		size:    info.Size(),
		html:    html,
	}

	element := c.order.PushFront(entry)
	c.items[path] = element

	if c.order.Len() <= c.capacity {
		return
	}

	oldest := c.order.Back()
	if oldest == nil {
		return
	}

	oldEntry := oldest.Value.(*renderCacheEntry)

	delete(c.items, oldEntry.path)
	c.order.Remove(oldest)
}

func (c *renderCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*list.Element)
	c.order.Init()
}
