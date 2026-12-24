package main

import (
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type SafeMap struct {
	events map[int]interface{}
	mu     sync.RWMutex
}

var store = SafeMap{events: make(map[int]interface{})}

type Event struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  string `json:"age"`
	Job  string `json:"job"`
}

var count = 0

func main() {
	r := gin.Default()

	v1 := r.Group("/events")
	{
		v1.POST("/", func(c *gin.Context) {
			store.mu.Lock()
			defer store.mu.Unlock()
			var req Event
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"message": "bad body"})
				return
			}
			req.ID = count // add this
			store.events[count] = req
			count++
			c.JSON(201, gin.H{"data": req})

		})
		v1.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{"data": store.events})
			return
		})
		v1.GET("/:id", func(c *gin.Context) {
			store.mu.RLock()
			defer store.mu.RUnlock()
			id := c.Params.ByName("id")
			idint, err := strconv.Atoi(id)
			if err != nil {
				c.JSON(400, gin.H{"message": "bad id"})
				return
			}
			val, ok := store.events[idint]
			if !ok {
				c.JSON(400, gin.H{"message": "bad id"})
				return
			}
			c.JSON(200, gin.H{"data": val})
			return
		})
		v1.PUT("/:id", func(c *gin.Context) {
			idint, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(400, gin.H{"message": "bad id"})
				return
			}
			var req Event
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(400, gin.H{"message": "bad body"})
				return
			}

			store.mu.Lock()
			defer store.mu.Unlock()
			if _, ok := store.events[idint]; !ok {
				c.JSON(404, gin.H{"message": "event not found"})
				return
			}
			req.ID = idint
			store.events[idint] = req
			c.JSON(200, gin.H{"data": req})
		})
		v1.DELETE("/:id", func(c *gin.Context) {
			id := c.Params.ByName("id")
			store.mu.RLock()
			defer store.mu.RUnlock()
			idint, _ := strconv.Atoi(id)
			val, ok := store.events[idint]
			if !ok {
				c.JSON(400, gin.H{"message": "bad id"})
				return
			}
			vv := val.(Event)
			store.mu.Lock()
			defer store.mu.Unlock()
			delete(store.events, vv.ID)

			c.JSON(200, gin.H{"message": "deleted successfully"})
			return
		})
	}
	r.Run(":8080")
}
