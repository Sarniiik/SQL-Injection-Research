package repository

import (
	"github.com/stretchr/testify/assert"
	"task-1/internal/database"
	"task-1/internal/user/model"
	"testing"
)

func TestRepository_GetUsers(t *testing.T) {
	db, _ := database.GetDB()

	db.AutoMigrate(&model.User{})

	userRepo := NewUserRepository(db)

	users, err := userRepo.GetUsers()

	assert.Nil(t, err)

	assert.NotNil(t, users)

	assert.Equal(t, users[0].Name, "sara")
	assert.Equal(t, len(users), 1)

}

func TestRepository_GetUser(t *testing.T) {

	db, _ := database.GetDB()
	userRepo := NewUserRepository(db)

	user, err := userRepo.GetUser(1)

	assert.Nil(t, err)
	assert.NotNil(t, user)

	assert.Equal(t, user.Name, "sara")

}
