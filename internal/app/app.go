package app

import (
	"github.com/tegehhat/dead_forum/internal/config"
	"github.com/tegehhat/dead_forum/pkg/logger"
)

type App struct {
	Logger *logger.Logger
	cfg    *config.Config
}

func New(log *logger.Logger, cfg *config.Config) *App {
	return &App{
		Logger: log,
		cfg:    cfg,
	}
}

func (app *App) Run() {

}
