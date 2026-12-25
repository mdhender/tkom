package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/auth"
)

const InvitationTTL = 7 * 24 * time.Hour

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
)

type Invitation struct {
	ID         int64      `json:"id"`
	Email      string     `json:"email"`
	TokenHash  string     `json:"-"`
	InvitedBy  int64      `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Status InvitationStatus `json:"status" db:"-"`

	Inviter *User `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

func (i *Invitation) StatusAt(now time.Time) InvitationStatus {
	switch {
	case i.AcceptedAt != nil:
		return InvitationAccepted
	case !i.ExpiresAt.After(now):
		return InvitationExpired
	default:
		return InvitationPending
	}
}

func (i *Invitation) IsPending(now time.Time) bool {
	return i.StatusAt(now) == InvitationPending
}

func GenerateInvitationToken() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}

	raw = hex.EncodeToString(buf)

	return raw, HashInvitationToken(raw), nil
}

func HashInvitationToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))

	return hex.EncodeToString(sum[:])
}

func ManageInvitations() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsAdmin)
	}
}
