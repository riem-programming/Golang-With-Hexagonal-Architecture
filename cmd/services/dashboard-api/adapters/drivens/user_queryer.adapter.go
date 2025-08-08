package adapters

import (
	"HEXAGONAL-GO/cmd/services/dashboard-api/models"
	ports "HEXAGONAL-GO/cmd/services/repository/ports/drivers"
	"context"
)

type (
	GetUser func(username string) (string, error)
)

type UserQueryerAdapter struct {
	ctx context.Context
	drivers ports.ForManagingUser
}

func (a *UserQueryerAdapter) GetUser(username string) (*models.User, error) {
	user, err := a.drivers.GetUser(username)
	if err != nil {
		return nil, err
	}
	mappedUser := models.User{
		Username: user.Username,
		Password: user.Password,
	}
	return &mappedUser, err
}

func CreateUserQueryerAdapter(ctx context.Context ,drivers ports.ForManagingUser) *UserQueryerAdapter {
	return &UserQueryerAdapter{
		ctx: ctx,
		drivers: drivers,
	}
}