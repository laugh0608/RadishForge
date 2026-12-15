package projects

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pageSize = 30

type principal struct {
	issuer  string
	subject string
}

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type page struct {
	Items     []item `json:"items"`
	NextAfter string `json:"next_after,omitempty"`
}

type store struct{ db *pgxpool.Pool }

func (s store) list(ctx context.Context, owner principal, after int64) (page, error) {
	rows, err := s.db.Query(ctx, `
SELECT p.id::text, p.name FROM radishforge.projects p
WHERE (p.workbench_issuer, p.workbench_subject) = ($1, $2) AND p.id > $3
ORDER BY p.id LIMIT $4`, owner.issuer, owner.subject, after, pageSize+1)
	return collectPage(rows, err)
}

func (s store) create(ctx context.Context, owner principal, name string) (item, error) {
	var project item
	err := s.db.QueryRow(ctx, `
INSERT INTO radishforge.projects (workbench_issuer, workbench_subject, name)
VALUES ($1, $2, $3)
ON CONFLICT (workbench_issuer, workbench_subject, name) DO NOTHING
RETURNING id::text, name`, owner.issuer, owner.subject, name).Scan(&project.ID, &project.Name)
	return project, err
}

func (s store) project(ctx context.Context, owner principal, id int64) (item, error) {
	var result item
	err := s.db.QueryRow(ctx, `
SELECT id::text, name FROM radishforge.projects
WHERE id = $1 AND (workbench_issuer, workbench_subject) = ($2, $3)`, id, owner.issuer, owner.subject).
		Scan(&result.ID, &result.Name)
	return result, err
}

func (s store) components(ctx context.Context, owner principal, projectID, after int64) (page, error) {
	rows, err := s.db.Query(ctx, `
SELECT c.id::text, c.name FROM radishforge.project_components c
JOIN radishforge.projects p ON p.id = c.project_id
WHERE p.id = $1 AND (p.workbench_issuer, p.workbench_subject) = ($2, $3) AND c.id > $4
ORDER BY c.id LIMIT $5`, projectID, owner.issuer, owner.subject, after, pageSize+1)
	return collectPage(rows, err)
}

func (s store) add(ctx context.Context, owner principal, projectID int64, name, instance string, repoID int64) (item, error) {
	var component item
	err := s.db.QueryRow(ctx, `
INSERT INTO radishforge.project_components (project_id, name, instance_id, repository_id)
SELECT id, $4, $5, $6 FROM radishforge.projects
WHERE id = $1 AND (workbench_issuer, workbench_subject) = ($2, $3)
ON CONFLICT (project_id, name) DO NOTHING
RETURNING id::text, name`, projectID, owner.issuer, owner.subject, name, instance, repoID).
		Scan(&component.ID, &component.Name)
	return component, err
}

func (s store) repository(ctx context.Context, owner principal, projectID, componentID int64) (string, int64, error) {
	var instance string
	var id int64
	err := s.db.QueryRow(ctx, `
SELECT c.instance_id, c.repository_id FROM radishforge.project_components c
JOIN radishforge.projects p ON p.id = c.project_id
WHERE p.id = $1 AND c.id = $2 AND (p.workbench_issuer, p.workbench_subject) = ($3, $4)`,
		projectID, componentID, owner.issuer, owner.subject).Scan(&instance, &id)
	return instance, id, err
}

func collectPage(rows pgx.Rows, err error) (page, error) {
	if err != nil {
		return page{}, err
	}
	defer rows.Close()
	result := page{Items: make([]item, 0)}
	for rows.Next() {
		var entry item
		if err := rows.Scan(&entry.ID, &entry.Name); err != nil {
			return page{}, err
		}
		if len(result.Items) == pageSize {
			result.NextAfter = result.Items[pageSize-1].ID
			break
		}
		result.Items = append(result.Items, entry)
	}
	return result, rows.Err()
}
