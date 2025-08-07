package service

import (
	"context"
	"errors"
	"sync"

	"06.08.25/archiver/internal/domain"
)

type ArchiveRepository interface {
	Create(ctx context.Context, task domain.Archive) error
	GetTask(ctx context.Context, id int64) (domain.Archive, error)
	GetStatus(ctx context.Context, id int64) (string, error)
	Update(ctx context.Context, task domain.Archive) error
}

type Archive struct {
	repo           ArchiveRepository
	activeMux      sync.Mutex
	activeTasksMap map[int64]struct{}
}

func NewArchive(repo ArchiveRepository) *Archive {
	return &Archive{
		repo:           repo,
		activeTasksMap: make(map[int64]struct{}),
	}
}

var activeTasks = make(chan struct{}, 3)

func (a *Archive) Create(ctx context.Context, task domain.Archive) error {
	a.activeMux.Lock()
	defer a.activeMux.Unlock()

	if len(a.activeTasksMap) >= 3 {
		return errors.New("сервер перегружен, максимум 3 активных задачи")
	}

	task.Status = "pending"
	if err := a.repo.Create(ctx, task); err != nil {
		return err
	}

	a.activeTasksMap[task.Id] = struct{}{}
	return nil
}

func (a *Archive) GetStatus(ctx context.Context, id int64) (status string, err error) {
	return a.repo.GetStatus(ctx, id)
}

func (a *Archive) GetTask(ctx context.Context, id int64) (domain.Archive, error) {
	return a.repo.GetTask(ctx, id)
}

func (a *Archive) AddUrl(ctx context.Context, id int64, url string) error {
	task, err := a.repo.GetTask(ctx, id)
	if err != nil {
		return err
	}

	if task.Status != "pending" {
		return errors.New("архив уже в процессе или завершён")
	}

	if len(task.URLs) >= 3 {
		return errors.New("превышен лимит в 3 ссылки")
	}

	task.URLs = append(task.URLs, url)

	if err := a.repo.Update(ctx, task); err != nil {
		return err
	}

	if len(task.URLs) == 3 {
		select {
		case activeTasks <- struct{}{}:
			go func() {
				defer func() {
					<-activeTasks
					a.activeMux.Lock()
					delete(a.activeTasksMap, task.Id)
					a.activeMux.Unlock()
				}()
				a.processTask(context.TODO(), task)
			}()
		default:
			return errors.New("сервер перегружен, попробуйте позже")
		}
	}

	return nil
}
