package usecases

import (
    "asta-karya-application/domain/models"
    "asta-karya-application/domain/repositories"
    "context"
)

type VisaApplicationUseCase interface {
    GetByID(ctx context.Context, id int) (*models.VisaApplication, error)
    List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.VisaApplication, int, error)
    Create(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error)
    Update(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error)
    Delete(ctx context.Context, id int) error
    ExistsByPassport(ctx context.Context, passport string, excludeID int) (bool, error)
}

type visaUsecase struct{ repo repositories.VisaApplicationRepository }

func NewVisaUsecase(r repositories.VisaApplicationRepository) VisaApplicationUseCase { return &visaUsecase{repo: r} }

func (u *visaUsecase) GetByID(ctx context.Context, id int) (*models.VisaApplication, error) { return u.repo.GetByID(ctx, id) }

func (u *visaUsecase) List(ctx context.Context, search, orderBy, orderDir string, page, perPage int) ([]*models.VisaApplication, int, error) {
    if page <= 0 { page = 1 }
    if perPage <= 0 || perPage > 100 { perPage = 10 }
    return u.repo.List(ctx, search, orderBy, orderDir, page, perPage)
}

func (u *visaUsecase) Create(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error) { return u.repo.Create(ctx, va) }
func (u *visaUsecase) Update(ctx context.Context, va *models.VisaApplication) (*models.VisaApplication, error) { return u.repo.Update(ctx, va) }
func (u *visaUsecase) Delete(ctx context.Context, id int) error { return u.repo.Delete(ctx, id) }
func (u *visaUsecase) ExistsByPassport(ctx context.Context, passport string, excludeID int) (bool, error) {
    return u.repo.ExistsByPassport(ctx, passport, excludeID)
}

