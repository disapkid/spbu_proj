package patch_application

import (
	gen "spbu_proj/internal/generated"
	usecase "spbu_proj/internal/usecase/patch_application"
)

func applicationPatch(req *gen.ApplicationPatch, number gen.ApplicationNumber) (int64, usecase.Changes) {
	var changes usecase.Changes
	if value, ok := req.Title.Get(); ok {
		title := string(value)
		changes.Title = &title
	}
	if value, ok := req.Summary.Get(); ok {
		summary := string(value)
		changes.Summary = &summary
	}
	return int64(number), changes
}
