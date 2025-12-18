package messages

import (
	"fmt"

	"github.com/google/uuid"
)

func ErrRolesNotFound(roles []uuid.UUID) string {
	return fmt.Sprintf("Roles not found: %v", roles)
}
