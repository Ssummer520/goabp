package domain

var (
	_ Entity      = (*EntityBase[any])(nil)
	_ ValueObject = (*ValueObjectBase)(nil)
)
