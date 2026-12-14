// Package userref loads the public face of a user (TeamMemberRef) inside hand-written queries.
package userref

import (
	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// Columns selects the fields Row scans, for a users table aliased as u.
// The handle is only exposed when the user chose to share their public profile.
const Columns = "u.id, u.name, u.avatar_key, CASE WHEN u.profile_shared THEN u.handle::text END"

// Row is the scan target for Columns. It never carries an email address.
type Row struct {
	ID        uuid.UUID
	Name      string
	AvatarKey *string
	Handle    *string
}

// Dest returns the scan destinations in Columns order.
func (r *Row) Dest() []any { return []any{&r.ID, &r.Name, &r.AvatarKey, &r.Handle} }

func (r Row) Ref() api.TeamMemberRef {
	return api.TeamMemberRef{UserId: r.ID, DisplayName: r.Name, Handle: r.Handle, AvatarKey: r.AvatarKey}
}

// NullableRow scans a LEFT JOINed user: every column may be NULL.
type NullableRow struct {
	ID        *uuid.UUID
	Name      *string
	AvatarKey *string
	Handle    *string
}

func (r *NullableRow) Dest() []any { return []any{&r.ID, &r.Name, &r.AvatarKey, &r.Handle} }

// Ref returns nil when the join found no user.
func (r NullableRow) Ref() *api.TeamMemberRef {
	if r.ID == nil || r.Name == nil {
		return nil
	}
	ref := api.TeamMemberRef{UserId: *r.ID, DisplayName: *r.Name, Handle: r.Handle, AvatarKey: r.AvatarKey}
	return &ref
}
