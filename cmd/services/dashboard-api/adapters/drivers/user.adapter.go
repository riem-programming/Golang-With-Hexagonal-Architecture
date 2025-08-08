package adapters

import (
	dashboardapi "HEXAGONAL-GO/cmd/services/dashboard-api"
	"HEXAGONAL-GO/cmd/services/dashboard-api/models"
	"context"
)

type UserAdapter struct {
	ctx context.Context
	dashboardApi dashboardapi.DashboardApi
}

func (a *UserAdapter) GetUser(username string) (*models.User, error) {
	return  a.dashboardApi.GetUser(a.ctx, username)
}

func CreateUserAdapter(ctx context.Context, dashboardApi *dashboardapi.DashboardApi) *UserAdapter {
	return &UserAdapter{
		ctx: ctx,
		dashboardApi: *dashboardApi,
		}
}
