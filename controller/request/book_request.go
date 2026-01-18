package request

type BookRequest struct {
	Title       string  `json:"title" validate:"required"`
	Description string  `json:"description" validate:"required"`
	Stock       int64   `json:"stock" validate:"required"`
	CategoryIDs []int64 `json:"category_ids"`
}
