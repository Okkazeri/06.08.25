package repository

import (
	"context"
	"errors"
	"sync"

	"06.08.25/archiver/internal/domain"
)

type ArchiveRepository struct {
	m     sync.Mutex
	tasks map[int64]domain.Archive
}

func NewArchiveRepository() *ArchiveRepository {
	return &ArchiveRepository{
		tasks: make(map[int64]domain.Archive),
	}
}

func (r *ArchiveRepository) Create(ctx context.Context, task domain.Archive) error {
	r.m.Lock()
	defer r.m.Unlock()

	if task.Id == 0 {
		return domain.ErrTaskNotFound
	}
	r.tasks[task.Id] = task
	return nil
}

func (r *ArchiveRepository) GetStatus(ctx context.Context, id int64) (string, error) {
	r.m.Lock()
	defer r.m.Unlock()

	task, exists := r.tasks[id]
	if !exists {
		return "", domain.ErrTaskNotFound
	}
	return task.Status, nil
}

func (r *ArchiveRepository) AddUrl(ctx context.Context, taskID int64, url string) error {
	r.m.Lock()
	defer r.m.Unlock()

	task, exists := r.tasks[taskID]
	if !exists {
		return domain.ErrTaskNotFound
	}

	if len(task.URLs) >= 3 {
		return errors.New("error: file limit")
	}

	task.URLs = append(task.URLs, url)
	r.tasks[taskID] = task
	return nil
}

func (r *ArchiveRepository) GetTask(ctx context.Context, id int64) (domain.Archive, error) {
	r.m.Lock()
	defer r.m.Unlock()

	task, exists := r.tasks[id]
	if !exists {
		return domain.Archive{}, domain.ErrTaskNotFound
	}
	return task, nil
}

func (r *ArchiveRepository) Update(ctx context.Context, task domain.Archive) error {
	r.m.Lock()
	defer r.m.Unlock()

	_, exists := r.tasks[task.Id]
	if !exists {
		return domain.ErrTaskNotFound
	}

	r.tasks[task.Id] = task
	return nil
}
