package main

import (
	"context"
	"devvault/models"
	"devvault/services"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) GetAllProjects() ([]models.Project, error) {
	return services.GetAllProjects()
}

func (a *App) CreateProject(name string) (models.Project, error) {
	return services.CreateProject(name)
}

func (a *App) UpdateProjectSummary(id int, summary string) error {
	return services.UpdateProjectSummary(id, summary)
}