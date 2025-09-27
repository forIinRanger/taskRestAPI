package store

import (
	"context"
	"slices"
	"strings"
	"sync"
	"taskworker/internal/domain"
	"taskworker/internal/http/transform"
	"time"
)

type Storage interface {
	Get(ctx context.Context, query transform.QueryForDatabaseDTO) []*domain.Task
	Insert(ctx context.Context, task *domain.Task)
	Delete(ctx context.Context, id string)
	Update(ctx context.Context, id string, query transform.CreatingTaskDTO)
}

type MyDatabase struct {
	Tasks []*domain.Task
	Mu    sync.RWMutex
}

func (db *MyDatabase) Get(ctx context.Context, query transform.QueryForDatabaseDTO) []*domain.Task {
	select {
	case <-ctx.Done():
		return []*domain.Task{}
	default:
	}
	db.Mu.RLock()
	if query.Id != "" { // если мы отбираем по query, то этого параметра не будет, поэтому проверка дублирует handler проверку
		for _, task := range db.Tasks {
			if task.TaskId == query.Id {
				db.Mu.RUnlock()
				return []*domain.Task{task}
			}
		}
		return []*domain.Task{}
	}

	res := make([]*domain.Task, len(db.Tasks))
	for i, task := range db.Tasks {
		select {
		case <-ctx.Done():
			return []*domain.Task{}
		default:
		}
		res[i] = &domain.Task{
			TaskId:    task.TaskId,
			Title:     task.Title,
			Content:   task.Content,
			Status:    task.Status,
			Priority:  task.Priority,
			Tags:      task.Tags,
			DueDate:   task.DueDate,
			CreatedAt: task.CreatedAt,
			UpdatedAt: task.UpdatedAt,
		}
	}
	db.Mu.RUnlock()
	if query.Status != "" {
		j := 0
		for _, task := range res {
			select {
			case <-ctx.Done():
				return []*domain.Task{}
			default:
			}
			if task.Status == query.Status {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}

	if len(query.Tags) != 0 {
		j := 0
		for _, task := range res {
			select {
			case <-ctx.Done():
				return []*domain.Task{}
			default:
			}
			if hasIntersectionSlice(query.Tags, task.Tags) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}

	if query.Q != "" {
		j := 0
		for _, task := range res {
			select {
			case <-ctx.Done():
				return []*domain.Task{}
			default:
			}
			if strings.Contains(task.Title, query.Q) || strings.Contains(task.Content, query.Q) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}

	if query.Sort != "" {
		if strings.HasSuffix(query.Sort, "desc") {
			select {
			case <-ctx.Done():
				return []*domain.Task{}
			default:
			}
			slices.SortFunc(res, func(a *domain.Task, b *domain.Task) int {
				if a.Priority == "high" {
					return -1
				}
				if a.Priority == "normal" && b.Priority == "low" {
					return -1
				}
				return 1
			})
		}
	} else {
		slices.SortFunc(res, func(a *domain.Task, b *domain.Task) int {
			if a.Status == "high" {
				return 1
			}
			if a.Status == "normal" && b.Status == "low" {
				return 1
			}
			return -1
		})
	}
	//begin := min((query.Page-1)*query.PageSize, len(res))
	//end := min((query.Page)*(query.PageSize), len(res))
	return res

}
func (db *MyDatabase) Insert(ctx context.Context, task *domain.Task) {
	select {
	case <-ctx.Done():
		return
	default:
	}
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.Tasks = append(db.Tasks, task)
}
func (db *MyDatabase) Delete(ctx context.Context, id string) {
	select {
	case <-ctx.Done():
		return
	default:
	}
	db.Mu.Lock()
	defer db.Mu.Unlock()
	for idx, task := range db.Tasks {
		if task.TaskId == id {
			db.Tasks = append(db.Tasks[:idx], db.Tasks[idx+1:]...)
			break
		}
	}
}
func (db *MyDatabase) Update(ctx context.Context, id string, query transform.CreatingTaskDTO) {
	select {
	case <-ctx.Done():
		return
	default:
	}
	db.Mu.Lock()
	defer db.Mu.Unlock()
	for _, task := range db.Tasks {
		if task.TaskId == id {
			if query.Priority != "" {
				task.Priority = query.Priority
			}
			if query.Title != "" {
				task.Title = query.Title
			}
			if query.Status != "" {
				task.Status = query.Status
			}
			if query.Content != "" {
				task.Content = query.Content
			}
			if len(query.Tags) != 0 {
				task.Tags = query.Tags
			}
			if query.DueDate != "" {
				task.DueDate = query.DueDate
			}
			task.UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}
}
func hasIntersectionSlice(a, b []string) bool {
	set := make(map[string]bool)

	// Добавляем все элементы первого slice в map
	for _, item := range a {
		set[item] = true
	}

	// Проверяем элементы второго slice
	for _, item := range b {
		if set[item] {
			return true
		}
	}

	return false
}
