package sample

const (
	PermissionTodoCreate = "sample.todo.create"
	PermissionTodoUpdate = "sample.todo.update"
	PermissionTodoDelete = "sample.todo.delete"
	PermissionTodoView   = "sample.todo.view"
	PermissionTodoExport = "sample.todo.export"
)

type PermissionDefinitions struct{}

func GetPermissionDefinitions() []PermissionDefinition {
	return []PermissionDefinition{
		{
			Name:        PermissionTodoCreate,
			DisplayName: "Create Todo",
			Description: "Allows creating new todo items",
		},
		{
			Name:        PermissionTodoUpdate,
			DisplayName: "Update Todo",
			Description: "Allows updating existing todo items",
		},
		{
			Name:        PermissionTodoDelete,
			DisplayName: "Delete Todo",
			Description: "Allows deleting todo items",
		},
		{
			Name:        PermissionTodoView,
			DisplayName: "View Todo",
			Description: "Allows viewing todo items",
		},
	}
}

type PermissionDefinition struct {
	Name        string
	DisplayName string
	Description string
}
