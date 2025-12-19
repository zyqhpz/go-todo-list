package model

type Task struct {
	ID          int    `json:"id" query:"id"`
	Title       string `json:"title" query:"title"`
	IsCompleted bool   `json:"is_completed" query:"is_completed"`
	CreatedAt   string `json:"created_at" query:"created_at"`
	UpdatedAt   string `json:"updated_at" query:"updated_at"`
	DeletedAt   string `json:"deleted_at,omitempty" query:"deleted_at"`
}

type TaskCreate struct {
	Body struct {
		Title string `json:"title" doc:"Task title"`
	}
}

type TaskUpdate struct {
	Id int `path:"id" doc:"Task ID"`

	Body struct {
		Title       *string `json:"title,omitempty" doc:"Task title"`
		IsCompleted *bool   `json:"is_completed,omitempty" doc:"Task is completed or not"`
	}
}
