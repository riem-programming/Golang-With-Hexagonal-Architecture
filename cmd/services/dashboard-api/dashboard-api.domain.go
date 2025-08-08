package dashboardapi

import (
	"HEXAGONAL-GO/cmd/services/dashboard-api/models"
	ports "HEXAGONAL-GO/cmd/services/dashboard-api/ports/drivens"
	"context"
)

type DashboardApi struct {
	// drivens
	userQueryer ports.ForQueryUser
}

func (d *DashboardApi) GetUser(ctx context.Context, username string) (*models.User, error) {
	return d.userQueryer.GetUser(username)
}

func NewDashboardService(userQueryer ports.ForQueryUser) *DashboardApi {
	return &DashboardApi{
		userQueryer: userQueryer,
	}
}