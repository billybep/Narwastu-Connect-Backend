package main

import (
	"fmt"
	"log"

	"app/internal/auth"
	"app/internal/config"
	"app/internal/server"
	supabase "app/internal/storage"
	"app/pkg/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := repository.OpenDB(cfg.DB.DSN())
	if err != nil {
		log.Fatal(err)
	}

	if cfg.DB.AutoMigrate {
		if err := server.RunAutoMigrate(db); err != nil {
			log.Fatal(err)
		}
	}

	supabaseClient := supabase.NewClient(
		cfg.Supabase.URL+"/storage/v1",
		cfg.Supabase.Key,
		cfg.Supabase.Bucket,
	)
	fmt.Println("🔥 Supabase initialized")

	firebaseClient, err := auth.NewFirebaseClient(
		cfg.Firebase.ServiceAccountJSON,
		cfg.Firebase.CredentialsFile,
	)
	if err != nil {
		log.Fatal(err)
	}

	e := server.New(server.Dependencies{
		Config:   cfg,
		DB:       db,
		Supabase: supabaseClient,
		Firebase: firebaseClient,
	})

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
