package rest

import (
	"github.com/p12s/cha-ching/internal/usecase"
)

type Handler struct {
	ucPing usecase.Ping
}

func New(useCases *usecase.UseCase) *Handler {
	return &Handler{
		ucPing: useCases.Ping,
	}
}
