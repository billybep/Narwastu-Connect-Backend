package admin

import (
	"errors"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const minSeedPasswordLength = 12

func seedConfigFromEnv() (name, phone, email, password string, enabled bool, err error) {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("ADMIN_SEED_ENABLED")), "true") {
		return "", "", "", "", false, nil
	}

	email = strings.TrimSpace(os.Getenv("ADMIN_SEED_EMAIL"))
	if email == "" {
		return "", "", "", "", true, errors.New("ADMIN_SEED_EMAIL is required when ADMIN_SEED_ENABLED=true")
	}

	password = os.Getenv("ADMIN_SEED_PASSWORD")
	if len(password) < minSeedPasswordLength {
		return "", "", "", "", true, errors.New("ADMIN_SEED_PASSWORD must be at least 12 characters")
	}

	name = strings.TrimSpace(os.Getenv("ADMIN_SEED_NAME"))
	if name == "" {
		name = "System Administrator"
	}
	phone = strings.TrimSpace(os.Getenv("ADMIN_SEED_PHONE"))

	return name, phone, email, password, true, nil
}

// Seed creates an initial system administrator from environment variables when ADMIN_SEED_ENABLED=true.
func Seed(db *gorm.DB) {
	name, phone, email, password, enabled, err := seedConfigFromEnv()
	if !enabled {
		log.Println("ℹ️ Admin seeding skipped (ADMIN_SEED_ENABLED is not true)")
		return
	}
	if err != nil {
		log.Println("admin seeding aborted:", err)
		return
	}
	if db == nil {
		log.Println("admin seeding aborted: database is nil")
		return
	}

	var count int64
	if err := db.Model(&Admin{}).Count(&count).Error; err != nil {
		log.Println("failed to check existing admins:", err)
		return
	}
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("failed to hash admin seed password:", err)
		return
	}

	seedAdmin := Admin{
		Name:        name,
		PhoneNumber: phone,
		Email:       email,
		Password:    string(hash),
		Role:        RoleSystemAdmin,
	}

	if err := db.Create(&seedAdmin).Error; err != nil {
		log.Println("failed to seed admin:", err)
		return
	}

	log.Println("✅ Admin seeding done")
}
