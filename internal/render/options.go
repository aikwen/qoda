package render

import "fmt"

// config 定义渲染服务的内部配置。
type config struct {
	queueCapacity int
	cacheCapacity int
}

// Option 用于覆盖渲染服务的默认配置。
type Option func(*config)

// defaultConfig 返回渲染服务的默认配置。
func defaultConfig() config {
	return config{
		queueCapacity: queueCapacity,
		cacheCapacity: renderCacheCapacity,
	}
}

// WithQueueCapacity 设置渲染任务队列容量。
func WithQueueCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.queueCapacity = capacity
	}
}

// WithCacheCapacity 设置渲染缓存容量，0 表示禁用缓存。
func WithCacheCapacity(capacity int) Option {
	return func(cfg *config) {
		cfg.cacheCapacity = capacity
	}
}

// validate 检查渲染服务配置是否合法。
func (c config) validate() error {
	if c.queueCapacity <= 0 {
		return fmt.Errorf("queue capacity must be greater than 0")
	}

	if c.cacheCapacity < 0 {
		return fmt.Errorf("cache capacity must not be negative")
	}

	return nil
}
