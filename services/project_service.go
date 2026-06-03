package services

import (
	"devvault/db"
	"devvault/models"
	"time"
)

func GetAllProjects() ([]models.Project, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, summary, status, created_at, updated_at
		FROM projects
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []models.Project{}

	for rows.Next() {
		var p models.Project

		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Summary,
			&p.Status,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		projects = append(projects, p)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return projects, nil
}

func CreateProject(name string) (models.Project, error) {
	now := time.Now().Format("2006-01-02 15:04:05")

	result, err := db.DB.Exec(`
		INSERT INTO projects (name, summary, status, created_at, updated_at)
		VALUES (?, '', 'active', ?, ?)
	`, name, now, now)
	if err != nil {
		return models.Project{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Project{}, err
	}

	project := models.Project{
		ID:        int(id),
		Name:      name,
		Summary:   "",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}

	return project, nil
}

func UpdateProjectSummary(id int, summary string) error {
	now := time.Now().Format("2006-01-02 15:04:05")

	_, err := db.DB.Exec(`
		UPDATE projects
		SET summary = ?, updated_at = ?
		WHERE id = ?
	`, summary, now, id)

	return err
}