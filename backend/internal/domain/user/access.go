package user

import domainerrors "spbu_proj/internal/domain/errors"

type Access struct {
	AuthenticatedID string
	RequestedID     string
}

func (a Access) Validate() error {
	if a.AuthenticatedID == "" || a.AuthenticatedID != a.RequestedID {
		return domainerrors.ErrForbidden
	}
	return nil
}
