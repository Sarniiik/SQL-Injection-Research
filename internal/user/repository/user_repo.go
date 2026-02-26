package repository

import (
	"context"
	"database/sql"
	"task-1/internal/user/model"
)

//Implementation Query After Parameterized Query

type (
	Repository interface {
		InsertUser(ctx context.Context, user *model.User) (res int, err error)
		GetUserWithParam(ctx context.Context, idnum string) ([]model.User, error)
		UpdateUser(ctx context.Context, user *model.User) (res int, err error)
		DeleteUser(ctx context.Context, idnum string) (int, error)
	}

	repository struct {
		DB *sql.DB
	}
)

func NewUserRepository(db *sql.DB) Repository {

	return &repository{
		DB: db,
	}
}

func (ur *repository) InsertUser(ctx context.Context, user *model.User) (res int, err error) {

	statement := `
	INSERT INTO tbl_user (name, address, birthdate, idnum) 
	VALUES ($1, $2, $3, $4) 
	RETURNING id
	`

	var id int

	err = ur.DB.QueryRowContext(ctx, statement,
		user.Name,
		user.Address,
		user.Birthdate,
		user.IDNum,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil

}

func (ur *repository) GetUserWithParam(ctx context.Context, idnum string) ([]model.User, error) {

	stmt := `
	SELECT 
		a.id,
		a.name,
		a.address,
		a.birthdate,
		a.idnum
	FROM tbl_user a
	WHERE a.deleted_at IS NULL
	AND a.idnum ILIKE $1
	`

	rows, err := ur.DB.QueryContext(ctx, stmt, "%"+idnum+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resp []model.User

	for rows.Next() {
		var user model.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Address,
			&user.Birthdate,
			&user.IDNum,
		)
		if err != nil {
			return nil, err
		}

		resp = append(resp, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return resp, nil
}

func (ur *repository) UpdateUser(ctx context.Context, user *model.User) (int, error) {

	statement := `
	UPDATE tbl_user
	SET name = $1,
	    address = $2,
	    birthdate = $3
	WHERE idnum = $4
	RETURNING id
	`

	var id int

	err := ur.DB.QueryRowContext(
		ctx,
		statement,
		user.Name,
		user.Address,
		user.Birthdate,
		user.IDNum,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (ur *repository) DeleteUser(ctx context.Context, idnum string) (int, error) {

	statement := `
	DELETE FROM tbl_user
	WHERE idnum = $1
	RETURNING id
	`

	var id int

	err := ur.DB.QueryRowContext(
		ctx,
		statement,
		idnum,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}
