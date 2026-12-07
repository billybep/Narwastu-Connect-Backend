package server

import (
	"app/internal/admin"
	"app/internal/auth"
	"app/internal/event"
	"app/internal/finance"
	"app/internal/member"
	"app/internal/organization"
	"app/internal/schedule"
	"app/internal/sermon"
	"app/internal/verse"
	"app/internal/wartajemaat"

	"gorm.io/gorm"
)

// RunAutoMigrate runs GORM schema migration for all domain models.
func RunAutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// User Auth
		&auth.User{},

		// Verse of the day
		&verse.Verse{},
		&verse.VerseLike{},
		&event.Event{},

		// Data Jemaat
		&member.Site{},
		&member.Member{},
		&member.FamilyRelationship{},

		// Khotbah
		&sermon.Sermon{},

		// Jadwal Melayani
		&schedule.ServiceSchedule{},

		// Keuangan / Finance
		&finance.Account{},
		&finance.Transaction{},
		&finance.Balance{},

		// Organization
		&organization.Organization{},

		// WartaJemaat
		&wartajemaat.WartaJemaat{},

		// Admin
		&admin.Admin{},
	)
}
