package auth

import (
	"app/pkg/repository"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	if db == nil {
		db = repository.DB
	}
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByProvider(pid, provider string) (*User, error) {
	var u User
	if err := r.db.Where("provider = ? AND provider_id = ?", provider, pid).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Create(u *User) error {
	return r.db.Create(u).Error
}

func (r *UserRepository) Save(u *User) error {
	return r.db.Save(u).Error
}

func (r *UserRepository) FindByEmail(email string) (*User, error) {
	var u User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) DeleteUser(userID uint) error {
	// Cascade otomatis handle VerseLikes karena sudah ada OnDelete:CASCADE
	return r.db.Delete(&User{}, userID).Error
}
