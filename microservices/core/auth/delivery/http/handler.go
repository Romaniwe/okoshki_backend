package http

import (
	"context"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/Romaniwe/okoski.ru_backend/internal/model"
	"github.com/Romaniwe/okoski.ru_backend/microservices/core/auth/dto"
	"github.com/Romaniwe/okoski.ru_backend/pkg/jwtmanager"
)

//go:generate mockgen -destination=../../../../mocks/auth/service/service_mock.go -package=mock_auth_service github.com/Romaniwe/okoski.ru_backend/microservices/core/auth/delivery/http IService
type IService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	DeleteUserByID(ctx context.Context, userID uuid.UUID) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type Handler interface {
	RegisterRoutes(public, protected, csrfProtected *mux.Router)
}

type handler struct {
	service    IService
	jwtManager *jwtmanager.Manager
}

func NewHandler(svc IService, jwtManager *jwtmanager.Manager) Handler {
	return &handler{
		service:    svc,
		jwtManager: jwtManager,
	}
}
