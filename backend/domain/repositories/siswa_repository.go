package repositories

import (
	"asta-karya-application/domain/models"
	"context"
)

type SiswaRepository interface {
	GetByID(ctx context.Context, id int) (*models.Siswa, error)
	GetAll(ctx context.Context) ([]*models.Siswa, error)
	Insert(ctx context.Context, tx *models.Siswa) (*models.Siswa, error)
	Update(ctx context.Context, tx *models.Siswa) (*models.Siswa, error)
	Delete(ctx context.Context, id int) error
}
