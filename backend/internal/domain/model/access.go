package model

import domainerrors "spbu_proj/internal/domain/errors"

type UserAccess struct {
	AuthenticatedID string
	RequestedID     string
}

func (a UserAccess) Validate() error {
	if a.AuthenticatedID == "" || a.AuthenticatedID != a.RequestedID {
		return domainerrors.ErrForbidden
	}
	return nil
}
