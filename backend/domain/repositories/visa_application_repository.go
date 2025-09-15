package repositories

import (
    "asta-karya-application/domain/models"
    "context"
)

type VisaApplicationRepository interface {
    GetByID(ctx context.Context, id int) (*models.VisaApplication, error)
    List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.VisaApplication, int, error)
    Create(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error)
    Update(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error)
    Delete(ctx context.Context, id int) error
    ExistsByPassport(ctx context.Context, passport string, excludeID int) (bool, error)
}

