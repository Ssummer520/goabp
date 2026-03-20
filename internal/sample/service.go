package sample

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/dto"
	"github.com/alan/goabp/internal/abp/exceptions"
)

type TodoAppService struct {
	repo TodoRepository
}

func NewTodoAppService(repo TodoRepository) *TodoAppService {
	return &TodoAppService{repo: repo}
}

func (s *TodoAppService) Get(ctx context.Context, input *TodoGetInput) (*TodoDto, error) {
	if input.Id == nil {
		return nil, exceptions.NewValidationException("id is required", "Id field is required")
	}
	todo, err := s.repo.GetById(ctx, input.Id.String())
	if err != nil {
		return nil, exceptions.NewEntityNotFoundException("Todo", input.Id.String())
	}
	return s.toDto(todo), nil
}

func (s *TodoAppService) GetList(ctx context.Context, input *TodoGetListInput) (*dto.PagedResultDto[*TodoListDto], error) {
	skipCount := input.GetSkipCount()
	maxResultCount := input.GetMaxResultCount()
	if maxResultCount <= 0 {
		maxResultCount = 10
	}

	todos, total, err := s.repo.GetList(ctx, skipCount, maxResultCount, input.Filter)
	if err != nil {
		return nil, err
	}

	items := make([]*TodoListDto, len(todos))
	for i, t := range todos {
		items[i] = s.toListDto(&t)
	}

	page := 1
	if skipCount > 0 && maxResultCount > 0 {
		page = (skipCount / maxResultCount) + 1
	}

	return dto.NewPagedResult(items, total, page, maxResultCount), nil
}

func (s *TodoAppService) Create(ctx context.Context, input *CreateTodoInput) (*TodoDto, error) {
	todo := &Todo{
		Id:        uuid.New().String(),
		Title:     input.Title,
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.Create(ctx, todo); err != nil {
		return nil, err
	}
	return s.toDto(todo), nil
}

func (s *TodoAppService) Update(ctx context.Context, id uuid.UUID, input *UpdateTodoInput) (*TodoDto, error) {
	todo, err := s.repo.GetById(ctx, id.String())
	if err != nil {
		return nil, exceptions.NewEntityNotFoundException("Todo", id.String())
	}

	todo.Title = input.Title
	if input.Completed != nil {
		todo.Completed = *input.Completed
	}
	todo.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, todo); err != nil {
		return nil, err
	}

	return s.toDto(todo), nil
}

func (s *TodoAppService) Delete(ctx context.Context, id uuid.UUID) error {
	exists, err := s.repo.Exists(ctx, id.String())
	if err != nil {
		return err
	}
	if !exists {
		return exceptions.NewEntityNotFoundException("Todo", id.String())
	}
	return s.repo.Delete(ctx, id.String())
}

func (s *TodoAppService) toDto(todo *Todo) *TodoDto {
	id, _ := uuid.Parse(todo.Id)
	return &TodoDto{
		Id:        id,
		Title:     todo.Title,
		Completed: todo.Completed,
	}
}

func (s *TodoAppService) toListDto(todo *Todo) *TodoListDto {
	id, _ := uuid.Parse(todo.Id)
	return &TodoListDto{
		Id:        id,
		Title:     todo.Title,
		Completed: todo.Completed,
	}
}
