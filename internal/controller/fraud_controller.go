package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

type FraudController struct {
	fraudSvc service.FraudService
}

func NewFraudController(fraudSvc service.FraudService) *FraudController {
	return &FraudController{fraudSvc: fraudSvc}
}

// GetPatterns godoc
// GET /fraud-patterns
func (c *FraudController) GetPatterns(ctx *gin.Context) {
	result, err := c.fraudSvc.DetectPatterns()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}
