package stores

import "context"

type RoleAssignmentStore interface {
	Add(ctx context.Context, userID, role, domain string) error
	Remove(ctx context.Context, userID, role, domain string) error
}
