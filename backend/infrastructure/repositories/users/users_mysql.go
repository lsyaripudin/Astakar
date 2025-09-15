package infrastructure

import (
	"asta-karya-application/domain/models"
	"asta-karya-application/domain/repositories"
	"context"
	"database/sql"
)

type mysqlUserRepo struct {
	DB *sql.DB
}

func NewMysqlUserRepo(db *sql.DB) repositories.UserRepository {
	return &mysqlUserRepo{DB: db}
}

func (m *mysqlUserRepo) GetUserByID(ctx context.Context, id int) (*models.Users, error) {
	query := `SELECT id, username, password, role_id, email, created_at
              FROM users WHERE id = @id`

	row := m.DB.QueryRowContext(ctx, query, sql.Named("id", id))

	var tx models.Users
	err := row.Scan(
		&tx.ID,
		&tx.Username,
		&tx.Password,
		&tx.RoleID,
		&tx.Email,
		&tx.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &tx, nil
}

func (m *mysqlUserRepo) GetUserByUsername(ctx context.Context, username string) (*models.Users, error) {
	query := `SELECT id, name, username, password, role_id, email, created_at
              FROM users WHERE username = @username`

	row := m.DB.QueryRowContext(ctx, query, sql.Named("username", username))

	var user models.Users
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Username,
		&user.Password,
		&user.RoleID,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (m *mysqlUserRepo) Insert(ctx context.Context, tx *models.Users) (*models.Users, error) {
	query := `INSERT INTO users
        (name, username, password, role_id, email, created_at)
		OUTPUT INSERTED.id
        VALUES (@name, @username, @password, @role_id, @email, SYSDATETIME())`

	var id int
	err := m.DB.QueryRowContext(ctx, query,
		sql.Named("name", tx.Name),
		sql.Named("username", tx.Username),
		sql.Named("password", tx.Password),
		sql.Named("role_id", tx.RoleID),
		sql.Named("email", tx.Email),
	).Scan(&id)

	if err != nil {
		return nil, err
	}

	tx.ID = id
	return tx, nil
}
