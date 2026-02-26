package database

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetDB(t *testing.T) {
	_, err := GetDB()

	assert.Nil(t, err)

}
