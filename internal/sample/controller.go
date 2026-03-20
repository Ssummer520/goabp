package sample

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/web"
)

type TodoController struct {
	app *TodoAppService
}

func NewTodoController(app *TodoAppService) *TodoController {
	return &TodoController{app: app}
}

func (c *TodoController) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/todos", c.GetList)
	g.GET("/todos/:id", c.Get)
	g.POST("/todos", c.Create)
	g.PUT("/todos/:id", c.Update)
	g.DELETE("/todos/:id", c.Delete)
}

// @Summary Get paginated todo list
// @Tags Todos
// @Accept json
// @Produce json
// @Param skipCount query int false "Skip count"
// @Param maxResultCount query int false "Max result count"
// @Param filter query string false "Filter by title"
// @Success 200 {object} web.Response{data=[]TodoListDto}
// @Router /api/todos [get]
func (c *TodoController) GetList(ctx *gin.Context) {
	var input TodoGetListInput
	if err := ctx.ShouldBindQuery(&input); err != nil {
		web.BadRequest(ctx, err.Error())
		return
	}

	result, err := c.app.GetList(ctx.Request.Context(), &input)
	if err != nil {
		web.InternalError(ctx, err.Error())
		return
	}
	web.Success(ctx, result.Items)
}

// @Summary Get a single todo
// @Tags Todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Success 200 {object} web.Response{data=TodoDto}
// @Router /api/todos/{id} [get]
func (c *TodoController) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		web.BadRequest(ctx, "invalid id format")
		return
	}

	result, err := c.app.Get(ctx.Request.Context(), &TodoGetInput{Id: id})
	if err != nil {
		web.InternalError(ctx, err.Error())
		return
	}
	web.Success(ctx, result)
}

// @Summary Create a new todo
// @Tags Todos
// @Accept json
// @Produce json
// @Param input body CreateTodoInput true "Create input"
// @Success 201 {object} web.Response{data=TodoDto}
// @Router /api/todos [post]
func (c *TodoController) Create(ctx *gin.Context) {
	var input CreateTodoInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		web.BadRequest(ctx, err.Error())
		return
	}

	result, err := c.app.Create(ctx.Request.Context(), &input)
	if err != nil {
		web.InternalError(ctx, err.Error())
		return
	}
	web.Created(ctx, result)
}

// @Summary Update a todo
// @Tags Todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Param input body UpdateTodoInput true "Update input"
// @Success 200 {object} web.Response{data=TodoDto}
// @Router /api/todos/{id} [put]
func (c *TodoController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		web.BadRequest(ctx, "invalid id format")
		return
	}

	var input UpdateTodoInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		web.BadRequest(ctx, err.Error())
		return
	}

	result, err := c.app.Update(ctx.Request.Context(), id, &input)
	if err != nil {
		web.InternalError(ctx, err.Error())
		return
	}
	web.Success(ctx, result)
}

// @Summary Delete a todo
// @Tags Todos
// @Accept json
// @Produce json
// @Param id path string true "Todo ID"
// @Success 204 "No Content"
// @Router /api/todos/{id} [delete]
func (c *TodoController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		web.BadRequest(ctx, "invalid id format")
		return
	}

	if err := c.app.Delete(ctx.Request.Context(), id); err != nil {
		web.InternalError(ctx, err.Error())
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}
