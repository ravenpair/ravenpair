package uid

import "github.com/google/uuid"

// New returns a new UUID v7 (time-ordered).
func New() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New().String()
	}
	return id.String()
}
