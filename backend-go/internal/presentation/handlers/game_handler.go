package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	"delala-backend/internal/presentation/common"
)

type GameHandler struct {
	gameService ports.GameService
}

func NewGameHandler(gameService ports.GameService) *GameHandler {
	return &GameHandler{gameService: gameService}
}

func (h *GameHandler) GetCurrentRound(c *gin.Context) {
	round, err := h.gameService.GetCurrentRound(c.Request.Context())
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, round)
}

func (h *GameHandler) SubmitGuess(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.GuessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondValidationError(c, err)
		return
	}

	guess, err := h.gameService.SubmitGuess(c.Request.Context(), userID, req)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, guess)
}

func (h *GameHandler) GetLeaderboard(c *gin.Context) {
	leaderboard, err := h.gameService.GetLeaderboard(c.Request.Context(), common.Limit(c, 50, 100))
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": leaderboard})
}

func (h *GameHandler) GetMyHistory(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	history, err := h.gameService.GetUserGameHistory(c.Request.Context(), userID)
	if err != nil {
		common.RespondError(c, err)
		return
	}
	if history == nil {
		history = []dtos.GameGuessDTO{}
	}
	c.JSON(http.StatusOK, gin.H{"items": history})
}

func (h *GameHandler) GetMyRank(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success:   false,
			Message:   "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	rank, points, guesses, err := h.gameService.GetUserRank(c.Request.Context(), userID)
	if err != nil {
		common.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"rank": rank, "points": points, "guesses": guesses})
}
