package repository

import (
	"context"
	"fmt"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"gorm.io/gorm"
)

func (r *repository) GetProjects(ctx context.Context) ([]Project, error) {
	projects := make([]Project, 0)
	if err := r.db.WithContext(ctx).
		Order("id").
		Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("get projects: %w", err)
	}
	return projects, nil
}

func (r *repository) GetProjectByID(ctx context.Context, id string) (Project, error) {
	var project Project
	result := r.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&project)
	if result.Error != nil {
		return Project{}, fmt.Errorf("get project %q: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return Project{}, fmt.Errorf("get project %q: not found", id)
	}
	return project, nil
}

func (r *repository) RegisterProject(ctx context.Context, params RegisterProjectParams) (Project, error) {
	if params.Name == "" || params.NormalizedName == "" {
		return Project{}, fmt.Errorf("project needs a name and a normalized name")
	}
	directories := r.appendMissing([]string{}, params.Directories)
	gitRemoteURLs := r.appendMissing([]string{}, params.GitRemoteURLs)

	var project Project
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var projects []Project
		if err := tx.Order("id").Find(&projects).Error; err != nil {
			return fmt.Errorf("get projects: %w", err)
		}

		existing, err := r.findRegisteredProject(projects, params.NormalizedName, directories, gitRemoteURLs)
		if err != nil {
			return err
		}
		now := utils.CurrentTimestamp()
		if existing == nil {
			project = Project{
				ID:                      utils.NewULID(),
				Name:                    params.Name,
				NormalizedName:          params.NormalizedName,
				Description:             params.Description,
				DirectoriesOfInterest:   directories,
				GitRemoteURLsOfInterest: gitRemoteURLs,
				CreatedAt:               now,
				UpdatedAt:               now,
			}
			if err := tx.Create(&project).Error; err != nil {
				return fmt.Errorf("create project %q: %w", params.Name, err)
			}
			return nil
		}

		project = *existing
		changed := r.mergeInterests(&project, directories, gitRemoteURLs)
		if project.Description == "" && params.Description != "" {
			project.Description = params.Description
			changed = true
		}
		if !changed {
			return nil
		}
		project.UpdatedAt = now
		if err := tx.Model(&project).
			Select("Description", "DirectoriesOfInterest", "GitRemoteURLsOfInterest", "UpdatedAt").
			Updates(&project).Error; err != nil {
			return fmt.Errorf("update project %q: %w", project.ID, err)
		}
		return nil
	})
	if err != nil {
		return Project{}, err
	}
	return project, nil
}

func (r *repository) AddProjectInterests(ctx context.Context, params AddProjectInterestsParams) (Project, error) {
	var project Project
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", params.ID).Limit(1).Find(&project)
		if result.Error != nil {
			return fmt.Errorf("get project %q: %w", params.ID, result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("get project %q: not found", params.ID)
		}

		if !r.mergeInterests(&project, params.Directories, params.GitRemoteURLs) {
			return nil
		}

		project.UpdatedAt = utils.CurrentTimestamp()
		if err := tx.Model(&project).
			Select("DirectoriesOfInterest", "GitRemoteURLsOfInterest", "UpdatedAt").
			Updates(&project).Error; err != nil {
			return fmt.Errorf("update project %q: %w", params.ID, err)
		}
		return nil
	})
	if err != nil {
		return Project{}, err
	}
	return project, nil
}

func (r *repository) UpdateProjectDescription(ctx context.Context, params UpdateProjectDescriptionParams) error {
	result := r.db.WithContext(ctx).
		Model(&Project{}).
		Where("id = ?", params.ID).
		Updates(map[string]interface{}{
			"description": params.Description,
			"updated_at":  utils.CurrentTimestamp(),
		})
	if result.Error != nil {
		return fmt.Errorf("update project %q description: %w", params.ID, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("update project %q description: not found", params.ID)
	}
	return nil
}
