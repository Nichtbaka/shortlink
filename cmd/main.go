package main

import (
	"log"
	"log/slog"

	"shortlink/internal/config"
	"shortlink/pkg/logger"
)

func main() {
	// 1. Загружаем конфиг
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("❌ Не удалось загрузить конфиг: %v", err)
	}
	config.GlobalConfig = cfg

	// 2. Инициализируем логгер
	logger.InitGlobalLogger(cfg.Logger.Level, cfg.Logger.JSON)
	log := logger.GlobalLogger

	log.Info("🚀 Запуск ShortLink сервиса",
		slog.String("app", cfg.App.Name),
		slog.String("env", cfg.App.Env),
		slog.String("version", cfg.App.Version),
	)

	log.Info("✅ Конфигурация загружена успешно")

	// Дальше будет подключение к БД и запуск сервера...
}
