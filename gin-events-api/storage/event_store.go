package store

import (
	"gin-events-api/models"
	"sync"
)

var (
	events = make(map[string]models.Event)
	mu     sync.RWMutex
)

func CreateEvent() {
	mu.Lock()
	defer mu.Unlock()
	events[event.ID] = event
}
