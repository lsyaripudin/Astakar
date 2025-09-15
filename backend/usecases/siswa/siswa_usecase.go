package usecases

import (
	"asta-karya-application/domain/models"
	"asta-karya-application/domain/repositories"
	websocket "asta-karya-application/interfaces/websocket"
	"context"
)

type SiswaUseCase interface {
	GetSiswaById(ctx context.Context, id int) (*models.Siswa, error)
	GetAllSiswa(ctx context.Context) ([]*models.Siswa, error)
	CreateSiswa(ctx context.Context, tx *models.Siswa) (*models.Siswa, error)
	UpdateSiswa(ctx context.Context, tx *models.Siswa) (*models.Siswa, error)
	DeleteSiswa(ctx context.Context, id int) error
}

type siswaUsecase struct {
	siswaRepo repositories.SiswaRepository
}

func NewSiswaUsecase(siswaRepo repositories.SiswaRepository) SiswaUseCase {
	return &siswaUsecase{
		siswaRepo: siswaRepo,
	}
}

func (uc *siswaUsecase) GetSiswaById(ctx context.Context, id int) (*models.Siswa, error) {
	return uc.siswaRepo.GetByID(ctx, id)
}

func (uc *siswaUsecase) GetAllSiswa(ctx context.Context) ([]*models.Siswa, error) {
	return uc.siswaRepo.GetAll(ctx)
}

func (u *siswaUsecase) CreateSiswa(ctx context.Context, siswa *models.Siswa) (*models.Siswa, error) {
	created, err := u.siswaRepo.Insert(ctx, siswa)
	if err != nil {
		return nil, err
	}

	// Fetch all siswa untuk dikirim ke WebSocket client
	allSiswa, _ := u.siswaRepo.GetAll(ctx)
	go websocket.TriggerSiswaBroadcast(allSiswa)

	return created, nil
}

func (u *siswaUsecase) UpdateSiswa(ctx context.Context, siswa *models.Siswa) (*models.Siswa, error) {
	return u.siswaRepo.Update(ctx, siswa)
}

func (u *siswaUsecase) DeleteSiswa(ctx context.Context, id int) error {
	return u.siswaRepo.Delete(ctx, id)
}
