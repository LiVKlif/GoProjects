package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

//var errTODO = errors.New("TODO: реализуйте операцию через GORM")

// TODO: список проектов, сортировка по ID (Find).
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project
	result := db.WithContext(ctx).Order("id ASC").Find(&projects)
	if result.Error != nil {
		return nil, fmt.Errorf("не удалось получить задачу: %w", result.Error)
	}
	return projects, nil
}

// TODO: список задач с предварительной загрузкой Project (Preload).
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task
	result := db.WithContext(ctx).Preload("Project").Order("id ASC").Find(&tasks)
	if result.Error != nil {
		return nil, fmt.Errorf("не удалось получить задачу: %w", result.Error)
	}
	return tasks, nil
}

// TODO: фильтр project_id и сортировка; самостоятельная часть.
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task
	result := db.WithContext(ctx).Where("project_id = ?", id).Order("id ASC").Find(&tasks)
	if result.Error != nil {
		return nil, fmt.Errorf("не удалось получить задачу %d: %w", id, result.Error)
	}
	return tasks, nil
}

// TODO: поиск задачи по ID, отдельно обрабатывать ErrRecordNotFound.
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task
	result := db.WithContext(ctx).Where("id = ?", id).Preload("Project").First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return Task{}, fmt.Errorf("задача %d не найдена: %w", id, result.Error)
	}
	if result.Error != nil {
		return Task{}, fmt.Errorf("не удалось получить задачу %d: %w", id, result.Error)
	}
	return task, nil
}

// TODO: validateNewTask, проверка существования Project, Create.
func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	title, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, fmt.Errorf("некорректные данные задачи %d: %w", projectID, err)
	}
	var project Project
	result := db.WithContext(ctx).Where("id = ?", projectID).First(&project)
	if result.Error != nil {
		return Task{}, fmt.Errorf("ошибка поиска проекта %d: %w", projectID, result.Error)
	}
	task := Task{
		ProjectID: projectID,
		Title:     title,
		Status:    "new",
		Priority:  priority,
	}
	result = db.WithContext(ctx).Create(&task)
	if result.Error != nil {
		return Task{}, fmt.Errorf("не удалось создать задачу %d: %w", projectID, result.Error)
	}
	return task, nil
}

// TODO: Update("status","done"), проверка RowsAffected.
func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).Model(&Task{}).Where("id = ?", id).Update("status", "done")
	if result.Error != nil {
		return fmt.Errorf("ошибка обновления задачи %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("Задача %d не обновлена", id)
	}
	return nil
}

// TODO: Delete, проверка RowsAffected; самостоятельная часть.
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).Where("id = ?", id).Delete(&Task{})
	if result.Error != nil {
		return fmt.Errorf("ошибка удаления задачи %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("задача %d не найдена", id)
	}
	return nil
}
