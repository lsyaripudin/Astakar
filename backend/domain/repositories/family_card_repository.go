package repositories

import (
    "asta-karya-application/domain/models"
    "context"
)

type FamilyCardRepository interface {
    GetByID(ctx context.Context, id int) (*models.FamilyCard, error)
    List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.FamilyCard, int, error)
    Create(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error)
    Update(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error)
    Delete(ctx context.Context, id int) error
    ExistsByKKNumber(ctx context.Context, kk string, excludeID int) (bool, error)
}
