package dto

type TodoRequest struct {
	Title       string `json:"title" validate:"required,max=255"`
	Description string `json:"description"`
	IsCompleted *bool  `json:"is_completed"`
}
