package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

type ChargebackController struct {
	chargebackSvc service.ChargebackService
}

func NewChargebackController(chargebackSvc service.ChargebackService) *ChargebackController {
	return &ChargebackController{chargebackSvc: chargebackSvc}
}

// List godoc
// GET /chargebacks
// Query params: reason_code, country, date_from, date_to, sort_by, page, limit
func (c *ChargebackController) List(ctx *gin.Context) {
	params := service.ChargebackListParams{
		SortBy: ctx.DefaultQuery("sort_by", "priority"),
		Page:   queryInt(ctx, "page", 1),
		Limit:  queryInt(ctx, "limit", 20),
	}

	// Filters
	if rc := ctx.Query("reason_code"); rc != "" {
		code := domain.ReasonCode(rc)
		params.Filters.ReasonCode = &code
	}
	if co := ctx.Query("country"); co != "" {
		country := domain.Country(co)
		params.Filters.Country = &country
	}
	if df := ctx.Query("date_from"); df != "" {
		t, err := time.Parse("2006-01-02", df)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid date_from format, use YYYY-MM-DD"})
			return
		}
		params.Filters.DateFrom = &t
	}
	if dt := ctx.Query("date_to"); dt != "" {
		t, err := time.Parse("2006-01-02", dt)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid date_to format, use YYYY-MM-DD"})
			return
		}
		params.Filters.DateTo = &t
	}

	result, err := c.chargebackSvc.List(params)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetByID godoc
// GET /chargebacks/:id
func (c *ChargebackController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	result, err := c.chargebackSvc.GetDetail(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func queryInt(ctx *gin.Context, key string, defaultVal int) int {
	raw := ctx.Query(key)
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		return defaultVal
	}
	return v
}
