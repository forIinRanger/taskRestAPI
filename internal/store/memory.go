package store

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"taskworker/internal/model"
	"taskworker/internal/service"
)

type Storage interface {
	Get(query url.Values, id string)
	Put(task *models.Task)
	Delete(id string)
	Update(id string, query map[string]string)
}

type MyDatabase struct {
	Tasks []*models.Task
	Mu    sync.RWMutex
}

func (db *MyDatabase) Get(query url.Values, id string) []*models.Task {
	db.Mu.RLock()
	if id != "" {
		for _, task := range db.Tasks {
			if task.TaskId == id {
				db.Mu.RUnlock()
				return []*models.Task{task}
			}
		}
	}
	var res []*models.Task
	copy(res, db.Tasks)
	db.Mu.RUnlock()
	if st := query["status"]; len(st) != 0 { // TODO: написать валидацию get запроса
		j := 0
		for _, task := range res {
			if task.Status == st[0] {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}
	if tags := query["tag"]; len(tags) != 0 {
		j := 0
		for _, task := range res {
			if service.HasIntersectionSlice(tags, task.Tags) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}
	if q := query.Get("q"); q != "" {
		j := 0
		for _, task := range res {
			if strings.Contains(task.Title, q) || strings.Contains(task.Content, q) {
				res[j] = task
				j++
			}
		}
		res = res[:j]
	}
	if sorting := query.Get("sort"); sorting != "" {
		s := strings.Split(sorting, ",")
		if s[1] == "desc" {
			slices.SortFunc(res, func(a *models.Task, b *models.Task) int {
				if a.Status == "high" {
					return 1
				}
				if a.Status == "normal" && b.Status == "low" {
					return 1
				}
				return -1
			})
		} else if s[1] == "asc" {
			slices.SortFunc(res, func(a *models.Task, b *models.Task) int {
				if a.Status == "high" {
					return -1
				}
				if a.Status == "normal" && b.Status == "low" {
					return -1
				}
				return 1
			})
		}
	}
	page, err := strconv.Atoi(query.Get("page"))
	if err != nil {
		page = 1
	}
	pageSize, err := strconv.Atoi(query.Get("pageSize"))
	if err != nil {
		pageSize = 10
	}
	return res[min((page-1)*pageSize, len(res)):min((page-1)*(pageSize+1), len(res))]

}
func (db *MyDatabase) Put(task *models.Task) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.Tasks = append(db.Tasks, task)
}
func (db *MyDatabase) Delete(id string) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	for idx, task := range db.Tasks {
		if task.TaskId == id {
			db.Tasks = append(db.Tasks[:idx], db.Tasks[idx+1:]...)
			break
		}
	}
}
func (db *MyDatabase) Update(id string, query map[string]string) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	for _, task := range db.Tasks {
		if task.TaskId == id {
			for key, newValue := range query {
				switch key {
				case "title":
					task.Title = newValue
				case "content":
					task.Content = newValue
				case "status":
					task.Status = newValue
				case "priority":
					task.Priority = newValue
				case "tags":
					task.Tags = strings.Split(newValue, " ")
				case "dueDate":
					task.DueDate = newValue
				}
			}
			break
		}
	}
}
