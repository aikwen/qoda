package render

import (
	"container/list"
	"os"
	"time"
)

type renderCacheEntry struct {
	path    string
	modTime time.Time
	size    int64
	html    string
}

// renderCache 实现固定容量的 LRU 渲染缓存。
// 仅允许 Worker 串行访问，不提供并发安全保证。
type renderCache struct {
	capacity int
	items    map[string]*list.Element
	order    *list.List
}

func newRenderCache(cacheCapacity int) *renderCache {
	return &renderCache{
		capacity: cacheCapacity,
		items:    make(map[string]*list.Element),
		order:    list.New(),
	}
}

// get 查询缓存，文件元数据发生变化时移除旧缓存。
func (c *renderCache) get(
	path string,
	info os.FileInfo,
) (string, bool) {
	element, ok := c.items[path]
	if !ok {
		return "", false
	}

	entry := element.Value.(*renderCacheEntry)

	if !entry.modTime.Equal(info.ModTime()) ||
		entry.size != info.Size() {
		c.order.Remove(element)
		delete(c.items, path)

		return "", false
	}

	c.order.MoveToFront(element)

	return entry.html, true
}

// put 插入或更新缓存，超出容量时淘汰最近最少使用的条目。
func (c *renderCache) put(
	path string,
	info os.FileInfo,
	html string,
) {
	if c.capacity == 0 {
		return
	}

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
	oldEntry := oldest.Value.(*renderCacheEntry)

	delete(c.items, oldEntry.path)
	c.order.Remove(oldest)
}

// clear 清空所有缓存条目，保留缓存容量。
func (c *renderCache) clear() {
	clear(c.items)
	c.order.Init()
}
