package adapters

import (
	"HEXAGONAL-GO/cmd/services/dashboard-api/models"
	ports "HEXAGONAL-GO/cmd/services/repository/ports/drivers"
	"context"
)

type UserQueryerMockAdapter struct {
	ctx context.Context
	drivers ports.ForManagingUser
}

func (a *UserQueryerMockAdapter) GetUser(username string) (*models.User, error) {
	mappedUser := models.User{
		Username: "Rafa god",
		Password: "123456",
	}
	return &mappedUser, nil
}

func CreateUserQueryerMockAdapter(ctx context.Context ,drivers ports.ForManagingUser) *UserQueryerMockAdapter {
	return &UserQueryerMockAdapter{
		ctx: ctx,
		drivers: drivers,
	}
}