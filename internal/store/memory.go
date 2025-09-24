package store

import (
	"context"
	"slices"
	"strings"
	"sync"
	"taskworker/internal/model"
	"time"
)

type Storage interface {
	Get(query map[string]string) []*models.Task
	Put(task *models.Task)
	Delete(id string)
	Update(id string, query map[string]string)
}

type MyDatabase struct {
	Tasks []*models.Task
	Mu    sync.RWMutex
}

func (db *MyDatabase) Get(ctx context.Context, query models.QueryForDatabaseDTO) []*models.Task {
	if ctx.Err() != nil {
		return []*models.Task{}
	}
	db.Mu.RLock()
	if query.Id != "" { // если мы отбираем по query, то этого параметра не будет, поэтому проверка дублирует handler проверку
		for _, task := range db.Tasks {
			if task.TaskId == query.Id {
				db.Mu.RUnlock()
				return []*models.Task{task}
			}
		}
		return []*models.Task{}
	}

	res := make([]*models.Task, len(db.Tasks))
	for i, task := range db.Tasks {
		res[i] = &models.Task{
			TaskId:    task.TaskId,
			Title:     task.Title,
			Content:   task.Content,
			Status:    task.Status,
			Priority:  task.Priority,
			Tags:      task.Tags,
			DueDate:   task.DueDate,
			CreatedAt: task.CreatedAt,
			UpdatedAt: task.UpdatedAt,
			Mu:        sync.RWMutex{},
		}
	}
	db.Mu.RUnlock()
	if query.Status != "" {
		j := 0
		for _, task := range res {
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

			if HasIntersectionSlice(query.Tags, task.Tags) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}

	if query.Q != "" {
		j := 0
		for _, task := range res {
			if strings.Contains(task.Title, query.Q) || strings.Contains(task.Content, query.Q) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}

	if query.Sort != "" {
		if strings.HasSuffix(query.Sort, "desc") {
			slices.SortFunc(res, func(a *models.Task, b *models.Task) int {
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
		slices.SortFunc(res, func(a *models.Task, b *models.Task) int {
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
func (db *MyDatabase) Put(ctx context.Context, task *models.Task) {
	if ctx.Err() != nil {
		return
	}
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.Tasks = append(db.Tasks, task)
}
func (db *MyDatabase) Delete(ctx context.Context, id string) {
	if ctx.Err() != nil {
		return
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
func (db *MyDatabase) Update(ctx context.Context, id string, query models.CreatingTaskDTO) {
	if ctx.Err() != nil {
		return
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
func HasIntersectionSlice(a, b []string) bool {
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
