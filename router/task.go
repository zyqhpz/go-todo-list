package router

import (
	"context"
	"fmt"
	"go-todo-list/model"
	"go-todo-list/utils"
	"time"

	db "go-todo-list/db"

	"github.com/rs/zerolog/log"
)

func GetTasks(ctx context.Context, input *struct {
	IsCompleted utils.OptionalParam[bool] `query:"is_completed" doc:"Filter by completion status"`
}) (*model.ResponseBase, error) {
	resp := &model.ResponseBase{}

	tasks := make([]model.Task, 0)

	for _, task := range db.Tasks {
		if input.IsCompleted.IsSet &&
			task.IsCompleted != input.IsCompleted.Value {
			continue
		}
		tasks = append(tasks, task)
	}

	resp.Body.Data = tasks
	return resp, nil
}

func GetTaskById(ctx context.Context, input *struct {
	Id int `path:"id"`
}) (*model.ResponseBase, error) {
	resp := &model.ResponseBase{}

	task, ok := db.Tasks[input.Id]
	if !ok {
		return nil, fmt.Errorf("task %d not found", input.Id)
	}

	resp.Body.Data = task
	return resp, nil
}

func CreateTask(ctx context.Context, input *model.TaskCreate) (*model.ResponseBase, error) {
	resp := &model.ResponseBase{}

	newID := 1
	if len(db.Tasks) > 0 {
		newID = db.Tasks[len(db.Tasks)].ID + 1
	}

	newTask := model.Task{
		ID:          newID,
		Title:       input.Body.Title,
		IsCompleted: false,
		CreatedAt:   time.Now().Format(time.RFC3339),
		UpdatedAt:   time.Now().Format(time.RFC3339),
	}

	resp.Body.Data = newTask

	db.Tasks[newID] = newTask

	if err := db.SaveTasks(); err != nil {
		return resp, err
	}

	log.Debug().Msgf("task created with id %d", newID)

	return resp, nil
}

func UpdateTask(ctx context.Context, input *model.TaskUpdate) (*model.ResponseBase, error) {
	resp := &model.ResponseBase{}

	task, ok := db.Tasks[input.Id]
	if !ok {
		return nil, fmt.Errorf("task %d not found", input.Id)
	}

	if input.Body.Title != nil {
		task.Title = *input.Body.Title
	}

	if input.Body.IsCompleted != nil {
		task.IsCompleted = *input.Body.IsCompleted
	}

	task.UpdatedAt = time.Now().Format(time.RFC3339)

	db.Tasks[input.Id] = task
	resp.Body.Data = task

	if err := db.SaveTasks(); err != nil {
		return resp, err
	}

	log.Debug().Msgf("task updated with id %d", input.Id)

	return resp, nil
}

func DeleteTask(ctx context.Context, input *struct {
	Id int `path:"id"`
}) (*model.ResponseBase, error) {
	resp := &model.ResponseBase{}

	if _, ok := db.Tasks[input.Id]; !ok {
		return nil, fmt.Errorf("task %d not found", input.Id)
	}

	// HARD DELETE IMPLEMENTATION
	// delete(db.Tasks, input.Id)

	// SOFT DELETE IMPLEMENTATION
	task := db.Tasks[input.Id]
	task.DeletedAt = time.Now().Format(time.RFC3339)
	resp.Body.Data = task

	db.Tasks[input.Id] = task

	if err := db.SaveTasks(); err != nil {
		return resp, err
	}

	log.Debug().Msgf("task deleted with id %d", input.Id)

	return resp, nil
}
