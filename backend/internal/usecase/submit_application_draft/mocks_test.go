package submit_application_draft

import (
	"context"

	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
)

type testRepository struct {
	profile func(context.Context, string) (user.Profile, error)
	load    func(context.Context, string) (application.Draft, error)
	submit  func(context.Context, string, string) (application.Application, error)
}

func (r testRepository) Profile(ctx context.Context, id string) (user.Profile, error) {
	return r.profile(ctx, id)
}

func (r testRepository) LoadDraft(ctx context.Context, id string) (application.Draft, error) {
	return r.load(ctx, id)
}

func (r testRepository) SubmitDraft(ctx context.Context, id, revision string) (application.Application, error) {
	return r.submit(ctx, id, revision)
}
