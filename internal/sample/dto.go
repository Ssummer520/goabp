package sample

import (
	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/dto"
)

type TodoGetListInput struct {
	dto.PagedAndSortedResultRequestDto
	Filter string `form:"filter"`
}

type CreateTodoInput struct {
	Title string `json:"title" binding:"required,min=1,max=256"`
}

type UpdateTodoInput struct {
	Title     string `json:"title" binding:"required,min=1,max=256"`
	Completed *bool  `json:"completed"`
}

type TodoDto struct {
	Id        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
}

type TodoListDto struct {
	Id        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
}

type TodoGetInput struct {
	Id *uuid.UUID `form:"id" uri:"id" binding:"required"`
}
