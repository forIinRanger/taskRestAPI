package store

import (
	"strings"
	"sync"
	models "taskworker/internal/model"
)

type Storage interface {
	Get(query map[string]string)
	Put(task models.Task)
	Delete(id string)
	Update(id string, query map[string]string)
}

type MyDatabase struct {
	Tasks []models.Task
	mu    sync.RWMutex
}

func (db *MyDatabase) Get(query map[string]string) {

}

func (db *MyDatabase) Put(task models.Task) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.Tasks = append(db.Tasks, task)
}

func (db *MyDatabase) Delete(id string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for idx, task := range db.Tasks {
		if task.Id == id {
			db.Tasks = append(db.Tasks[:idx], db.Tasks[idx+1:]...)
			break
		}
	}
}
func (db *MyDatabase) Update(id string, query map[string]string) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, task := range db.Tasks {
		if task.Id == id {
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
					task.Tags = strings.Split(newValue, " ") //TODO: дописать реализацию обновления тегов
				case "dueDate":
				}
			}
			break
		}
	}
}
