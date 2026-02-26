package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/service"
)

type SimulationController struct {
	simulationSvc service.SimulationService
}

func NewSimulationController(simulationSvc service.SimulationService) *SimulationController {
	return &SimulationController{simulationSvc: simulationSvc}
}

// Simulate godoc
// POST /simulation
// Body: { "strategy": "fight_above", "threshold": 70 }
//       { "strategy": "refund_below", "amount": 50 }
func (c *SimulationController) Simulate(ctx *gin.Context) {
	var req service.SimulationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Strategy != "fight_above" && req.Strategy != "refund_below" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "strategy must be 'fight_above' or 'refund_below'"})
		return
	}

	result, err := c.simulationSvc.Simulate(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}
