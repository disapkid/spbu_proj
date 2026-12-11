package get_avatar_test

import (
	"context"
	"errors"
	"testing"

	getavatar "spbu_proj/internal/api/get_avatar"
	"spbu_proj/internal/api/internal/apitest"
	gen "spbu_proj/internal/generated"
)

func TestGetAvatarAccessAndEmptyProfile(t *testing.T) {
	server, _, _ := apitest.NewServer(t, "../../../migrations")
	const path = "/api/v1/personal-data/avatar"
	apitest.Send(t, server, "GET", path+"?userId=alice", "", "", nil, 401)
	apitest.Send(t, server, "GET", path+"?userId=alice", "bob-token", "", nil, 403)
	apitest.Send(t, server, "GET", path+"?userId=alice", "alice-token", "", nil, 204)
}

func TestHandlerStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := getavatar.New(nil).GetAvatar(ctx, gen.GetAvatarParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}
