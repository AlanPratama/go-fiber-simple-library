package response

import "time"

type BookDTO struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Categories []CategoryDTO `json:"categories"`
	RentLogs   []RentLogDTO  `json:"rent_logs"`
}
