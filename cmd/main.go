package main

import (
	"log"
	"log/slog"

	"github.com/dibyaps/todo-server/config"
	"github.com/dibyaps/todo-server/internal/database"
	"github.com/dibyaps/todo-server/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config error: ", err)
	}

	_, err = logger.New(cfg.LogLevel, cfg.LogFile)
	if err != nil {
		log.Fatal("logger error: ", err)
	}
	slog.Info("config loaded",
		"port", cfg.Port,
		"dbPath", cfg.DBPath,
		"logLevel", cfg.LogLevel,
	)

	db, err := database.New(cfg.DBPath)
	if err != nil {
		slog.Error("database error", "error", err)
		log.Fatal(err)
	}
	slog.Info("database ready", "path", cfg.DBPath)

	if err := db.SeedAdmin(cfg.AdminEmail, cfg.AdminPassword); err != nil {
		slog.Error("seed admin error", "error", err)
		log.Fatal(err)
	}
	slog.Info("admin ready", "email", cfg.AdminEmail)

	slog.Info("server starting", "port", cfg.Port)
}