package main

import (
	"os"

	"github.com/tegehhat/dead_forum/internal/app"
	"github.com/tegehhat/dead_forum/internal/config"
	"github.com/tegehhat/dead_forum/pkg/logger"
)

func main() {
	log := logger.New("debug")

	cfg, err := config.New()
	if err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}

	log.Info("Starting dead forum")

	application := app.New(log, cfg)

	application.Run()
	log.Error("Error")
}
