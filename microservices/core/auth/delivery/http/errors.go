package http

import (
	"errors"
	"net/http"

	"github.com/Romaniwe/okoski.ru_backend/internal/domain"
	"github.com/Romaniwe/okoski.ru_backend/pkg/response"
)

func (h *handler) handleAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		response.NotFoundJSON(w)
	case errors.Is(err, domain.ErrUnauthorized):
		response.UnauthorizedJSON(w)
	case errors.Is(err, domain.ErrConflict):
		response.ConflictJSON(w)
	case errors.Is(err, domain.ErrForbidden):
		response.ForbiddenJSON(w)
	case errors.Is(err, domain.ErrInvalidInput):
		response.BadRequestJSON(w)
	default:
		response.InternalErrorJSON(w)
	}
}
