package main

import (
	dashboardapi "HEXAGONAL-GO/cmd/services/dashboard-api"
	dashboard_adapters_drivens "HEXAGONAL-GO/cmd/services/dashboard-api/adapters/drivens"
	dashboard_adapters "HEXAGONAL-GO/cmd/services/dashboard-api/adapters/drivers"
	ports "HEXAGONAL-GO/cmd/services/dashboard-api/ports/drivers"
	"HEXAGONAL-GO/cmd/services/repository"
	adapters "HEXAGONAL-GO/cmd/services/repository/adapters/drivers"
	"context"
)

func Compose() ports.ForUser {
	// Create ctx (context)
	ctx := context.Background()

	// Create Repository
	repository := repository.NewRepository()

	// Crear el repository drivers
	userManagerProxyAdapter := adapters.CreateUserManagerProxyAdapter(ctx, repository)

	//Create dashboard api drivens
	userQueryerAdapter := dashboard_adapters_drivens.CreateUserQueryerAdapter(ctx, &userManagerProxyAdapter)

	// Create dashboard api 
	dashboardApi := dashboardapi.NewDashboardService(userQueryerAdapter)

	// Create dasboard api drivers
	userAdapter := dashboard_adapters.CreateUserAdapter(ctx, dashboardApi)

	return userAdapter
}

func ComposeMock() ports.ForUser {
	// Create ctx (context)
	ctx := context.Background()

	// Create Repository
	repository := repository.NewRepository()

	// Crear el repository drivers
	userManagerProxyAdapter := adapters.CreateUserManagerProxyAdapter(ctx, repository)

	//Create dashboard api drivens
	userQueryerAdapter := dashboard_adapters_drivens.CreateUserQueryerMockAdapter(ctx, &userManagerProxyAdapter)

	// Create dashboard api 
	dashboardApi := dashboardapi.NewDashboardService(userQueryerAdapter)

	// Create dasboard api drivers
	userAdapter := dashboard_adapters.CreateUserAdapter(ctx, dashboardApi)

	return userAdapter
}