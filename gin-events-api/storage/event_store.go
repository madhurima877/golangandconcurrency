package store

import (
	"gin-events-api/models"
	"sync"
)

var (
	events = make(map[string]models.Event)
	mu     sync.RWMutex
)

func CreateEvent(event models.Event) {
	mu.Lock()
	defer mu.Unlock()
	events[event.ID] = event
}
func GetAllEvents() []models.Event {
	return events
}
