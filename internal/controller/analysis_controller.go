package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

type AnalysisController struct {
	analysisSvc service.AnalysisService
}

func NewAnalysisController(analysisSvc service.AnalysisService) *AnalysisController {
	return &AnalysisController{analysisSvc: analysisSvc}
}

// GetAnalysis godoc
// GET /analysis
func (c *AnalysisController) GetAnalysis(ctx *gin.Context) {
	result, err := c.analysisSvc.GetAnalysis()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}
