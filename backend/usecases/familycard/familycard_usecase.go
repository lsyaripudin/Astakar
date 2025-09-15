package usecases

import (
    "asta-karya-application/domain/models"
    "asta-karya-application/domain/repositories"
    "context"
)

type FamilyCardUseCase interface {
    GetByID(ctx context.Context, id int) (*models.FamilyCard, error)
    List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.FamilyCard, int, error)
    Create(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error)
    Update(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error)
    Delete(ctx context.Context, id int) error
    ExistsByKKNumber(ctx context.Context, kk string, excludeID int) (bool, error)
}

type familyCardUsecase struct {
    repo repositories.FamilyCardRepository
}

func NewFamilyCardUsecase(repo repositories.FamilyCardRepository) FamilyCardUseCase {
    return &familyCardUsecase{repo: repo}
}

func (u *familyCardUsecase) GetByID(ctx context.Context, id int) (*models.FamilyCard, error) {
    return u.repo.GetByID(ctx, id)
}

func (u *familyCardUsecase) List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.FamilyCard, int, error) {
    if page <= 0 {
        page = 1
    }
    if perPage <= 0 || perPage > 100 {
        perPage = 10
    }
    return u.repo.List(ctx, search, orderBy, orderDir, page, perPage)
}

func (u *familyCardUsecase) Create(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error) {
    return u.repo.Create(ctx, fc)
}

func (u *familyCardUsecase) Update(ctx context.Context, fc *models.FamilyCard) (*models.FamilyCard, error) {
    return u.repo.Update(ctx, fc)
}

func (u *familyCardUsecase) Delete(ctx context.Context, id int) error {
    return u.repo.Delete(ctx, id)
}

func (u *familyCardUsecase) ExistsByKKNumber(ctx context.Context, kk string, excludeID int) (bool, error) {
    return u.repo.ExistsByKKNumber(ctx, kk, excludeID)
}
