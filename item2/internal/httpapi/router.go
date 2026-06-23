package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"coupon-seckill/internal/model"

	"github.com/gin-gonic/gin"
)

type Store interface {
	CreateCampaign(ctx context.Context, c model.Campaign) (int64, error)
	GetCampaign(ctx context.Context, id int64) (model.Campaign, error)
	GetOrder(ctx context.Context, id int64) (model.Order, error)
	ListUserOrders(ctx context.Context, userID int64) ([]model.Order, error)
}

type Seckill interface {
	Preheat(ctx context.Context, campaignID int64, stock int) error
	Reserve(ctx context.Context, userID, campaignID int64) (model.SeckillResult, error)
}

func NewRouter(store Store, seckill Seckill) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	api.POST("/campaigns", func(c *gin.Context) {
		var req struct {
			Name      string    `json:"name" binding:"required"`
			Stock     int       `json:"stock" binding:"required,min=1"`
			StartTime time.Time `json:"start_time"`
			EndTime   time.Time `json:"end_time"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusBadRequest, "bad_request", err)
			return
		}
		campaign := model.Campaign{
			Name: req.Name, Stock: req.Stock, Status: "active",
			StartTime: req.StartTime, EndTime: req.EndTime,
		}
		id, err := store.CreateCampaign(c.Request.Context(), campaign)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", err)
			return
		}
		campaign.ID = id
		c.JSON(http.StatusCreated, campaign)
	})

	api.POST("/campaigns/:id/preheat", func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		campaign, err := store.GetCampaign(c.Request.Context(), id)
		if err != nil {
			writeError(c, statusFromError(err), codeFromError(err), err)
			return
		}
		if err := seckill.Preheat(c.Request.Context(), id, campaign.Stock); err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "preheated", "campaign_id": id, "stock": campaign.Stock})
	})

	api.POST("/campaigns/:id/seckill", func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		var req struct {
			UserID int64 `json:"user_id" binding:"required,min=1"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			writeError(c, http.StatusBadRequest, "bad_request", err)
			return
		}
		result, err := seckill.Reserve(c.Request.Context(), req.UserID, id)
		if err != nil {
			writeError(c, statusFromError(err), codeFromError(err), err)
			return
		}
		c.JSON(http.StatusAccepted, result)
	})

	api.GET("/orders/:id", func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		order, err := store.GetOrder(c.Request.Context(), id)
		if err != nil {
			writeError(c, statusFromError(err), codeFromError(err), err)
			return
		}
		c.JSON(http.StatusOK, order)
	})

	api.GET("/users/:userID/orders", func(c *gin.Context) {
		userID, ok := parseID(c, "userID")
		if !ok {
			return
		}
		orders, err := store.ListUserOrders(c.Request.Context(), userID)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal_error", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"orders": orders})
	})

	return r
}

func parseID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "bad_request", errors.New("invalid id"))
		return 0, false
	}
	return id, true
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func writeError(c *gin.Context, status int, code string, err error) {
	c.JSON(status, gin.H{"code": code, "message": err.Error()})
}

func statusFromError(err error) int {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, model.ErrDuplicateOrder), errors.Is(err, model.ErrOutOfStock), errors.Is(err, model.ErrStockNotPreheated):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func codeFromError(err error) string {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return "not_found"
	case errors.Is(err, model.ErrDuplicateOrder):
		return "duplicate_order"
	case errors.Is(err, model.ErrOutOfStock):
		return "out_of_stock"
	case errors.Is(err, model.ErrStockNotPreheated):
		return "stock_not_preheated"
	default:
		return "internal_error"
	}
}
