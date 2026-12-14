package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"delala-backend/internal/application/dtos"
	"delala-backend/internal/application/ports"
	derrors "delala-backend/internal/domain/errors"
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
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, round)
}

func (h *GameHandler) SubmitGuess(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	var req dtos.GuessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
			Success: false,
			Message: "Invalid request body",
			ErrorCode: common.StringPtr("VALIDATION_ERROR"),
		})
		return
	}

	guess, err := h.gameService.SubmitGuess(c.Request.Context(), userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, guess)
}

func (h *GameHandler) GetLeaderboard(c *gin.Context) {
	limit := 50
	if l := c.Query("limit"); l != "" {
		// parse limit
	}

	leaderboard, err := h.gameService.GetLeaderboard(c.Request.Context(), limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": leaderboard})
}

func (h *GameHandler) GetMyHistory(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	history, err := h.gameService.GetUserGameHistory(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": history})
}

func (h *GameHandler) GetMyRank(c *gin.Context) {
	userID, ok := common.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dtos.ErrorResponse{
			Success: false,
			Message: "Unauthorized",
			ErrorCode: common.StringPtr("UNAUTHORIZED"),
		})
		return
	}

	rank, err := h.gameService.GetUserRank(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"rank": rank})
}

func (h *GameHandler) handleError(c *gin.Context, err error) {
	var domainErr *derrors.DomainError
	if errors.As(err, &domainErr) {
		switch domainErr.Code {
		case "VALIDATION_ERROR":
			c.JSON(http.StatusBadRequest, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "NOT_FOUND":
			c.JSON(http.StatusNotFound, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		case "CONFLICT":
			c.JSON(http.StatusConflict, dtos.ErrorResponse{
				Success: false,
				Message: domainErr.Message,
				ErrorCode: common.StringPtr(domainErr.Code),
			})
		default:
			c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{
				Success: false,
				Message: "Internal server error",
				ErrorCode: common.StringPtr("INTERNAL_ERROR"),
			})
		}
		return
	}

	c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{
		Success: false,
		Message: "Internal server error",
		ErrorCode: common.StringPtr("INTERNAL_ERROR"),
	})
}