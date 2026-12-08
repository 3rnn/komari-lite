package accounts

import (
	"testing"

	"github.com/komari-monitor/komari/database/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openPreferenceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.User{}))
	require.NoError(t, db.Create(&models.User{UUID: "user-1", Username: "admin", Passwd: "hash"}).Error)
	return db
}

func TestUpdateUserPreferencesWithDBStoresLanguage(t *testing.T) {
	db := openPreferenceTestDB(t)
	require.NoError(t, UpdateUserPreferencesWithDB(db, "user-1", " zh-CN "))

	var user models.User
	require.NoError(t, db.First(&user, "uuid = ?", "user-1").Error)
	require.Equal(t, "zh-CN", user.Language)
}

func TestUpdateUserPreferencesWithDBRejectsInvalidValues(t *testing.T) {
	db := openPreferenceTestDB(t)
	require.Error(t, UpdateUserPreferencesWithDB(db, "user-1", "not-a-language"))
	require.Error(t, UpdateUserPreferencesWithDB(db, "user-1", ""))
	require.Error(t, UpdateUserPreferencesWithDB(db, "", "en-US"))
	require.Error(t, UpdateUserPreferencesWithDB(db, "missing", "en-US"))
}
