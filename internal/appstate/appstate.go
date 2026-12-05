package appstate

import "sync"

var (
	mu        sync.RWMutex
	workspace string
)

func GetWorkspace() string {
	mu.RLock()
	defer mu.RUnlock()

	return workspace
}

func SetWorkspace(value string) {
	mu.Lock()
	defer mu.Unlock()

	workspace = value
}
