package ports

import "HEXAGONAL-GO/cmd/services/dashboard-api/models"

type ForQueryUser interface {
	GetUser(username string) (*models.User, error)
}