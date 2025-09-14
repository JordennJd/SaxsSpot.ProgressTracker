package queries

import "github.com/google/uuid"

type ChangeJobMessageQuery struct {
	JobID   uuid.UUID `json:"job_id"`
	Message string    `json:"message"`
}
