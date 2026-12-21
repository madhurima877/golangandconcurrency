package handler

import (
	"errors"
	"log"
	"time"
	"url-shortener/internal/events"
	"url-shortener/internal/store"

	"github.com/gin-gonic/gin"
)

type shortenReq struct {
	URL        string `json:"url" binding:"required"`
	TTLSeconds int64  `json:"ttl_seconds"`
}
type Handler struct {
	store    *store.Store
	producer *events.Producer
}

func New(s *store.Store, p *events.Producer) *Handler {
	return &Handler{store: s, producer: p}
}
func (h *Handler) Ping(c *gin.Context) {
	c.JSON(200, gin.H{"message": "pong"})
}
func (h *Handler) Shorten(c *gin.Context) {

	var req shortenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"message": err.Error()})
		return
	}
	ttl := time.Duration(req.TTLSeconds) * time.Second
	code, err := h.store.Save(c.Request.Context(), req.URL, ttl)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not save url"})
		return
	}
	c.JSON(200, gin.H{"code": code, "short_url": "http://localhost:8080/api/" + code})
	return
}
func (h *Handler) Redirect(c *gin.Context) {
	code := c.Params.ByName("code")
	url, err := h.store.Get(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(404, gin.H{"error": "notfound"})
			return
		}
		c.JSON(500, gin.H{"error": "could not read url"})
		return
	}
	ev := events.ClickEvent{Code: code, IP: c.ClientIP(), Time: time.Now()}
	if err := h.producer.Publish(c.Request.Context(), ev); err != nil {
		log.Println("publish click: ", err)
	}
	c.Redirect(302, url)
}
func (h *Handler) Register(r *gin.Engine) {
	api := r.Group("/api")
	api.GET("/ping", h.Ping)
	api.POST("/shorten", h.RateLimit(5, time.Minute), h.Shorten)
	api.GET("/:code", h.Redirect)
}

func (h *Handler) RateLimit(limit int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, err := h.store.Allow(c.Request.Context(), c.ClientIP(), limit, window)
		if err != nil {
			c.Next()
			return
		}
		if !ok {
			c.AbortWithStatusJSON(429, gin.H{"error": "too many requests"})
			return
		}
		c.Next()
	}
}
