package repositoryV

import (
	"context"
	"database/sql"
	"fmt"
	"task-1/internal/user/model"
	"task-1/internal/user/repository"
)

//Implementation Query After Parameterized Query

type (
	RepositoryV struct {
		DB *sql.DB
	}
)

func NewUserRepositoryV(db *sql.DB) repository.Repository {

	return &RepositoryV{
		DB: db,
	}
}

func (rV *RepositoryV) GetUserWithParam(c context.Context, idnum string) ([]model.User, error) {
	var resp []model.User

	//  Vulnerable to SQL Injection
	stmt := `
	SELECT a.id, a.name, a.address, a.birthdate, a.idnum
	FROM tbl_user a
	WHERE a.deleted_at IS NULL
	AND a.idnum LIKE '%` + idnum + `%'
	`

	rows, err := rV.DB.QueryContext(c, stmt)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	for rows.Next() {
		var tch model.User
		err := rows.Scan(
			&tch.ID,
			&tch.Name,
			&tch.Address,
			&tch.Birthdate,
			&tch.IDNum,
		)
		if err != nil {
			return resp, err
		}

		resp = append(resp, tch)
	}

	return resp, nil
}

func (rV *RepositoryV) UpdateUser(c context.Context, param *model.User) (res int, err error) {

	statement := fmt.Sprintf(`
UPDATE tbl_user
SET name = '%s',
    address = '%s',
    birthdate = '%s'
WHERE idnum = '%s'
RETURNING id
`,
		param.Name,
		param.Address,
		param.Birthdate,
		param.IDNum,
	)

	err = rV.DB.QueryRowContext(c, statement).Scan(&res)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (rV *RepositoryV) DeleteUser(ctx context.Context, idNum string) (res int, err error) {

	// Vulnerable to SQL Injection

	statement := `
        DELETE FROM tbl_user
        WHERE idnum='` + idNum + `'
        RETURNING id
    `

	err = rV.DB.QueryRowContext(ctx, statement).Scan(&res)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (rV *RepositoryV) InsertUser(ctx context.Context, user *model.User) (res int, err error) {

	return 0, nil
}
