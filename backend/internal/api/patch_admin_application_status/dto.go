package patch_admin_application_status

import (
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func applicationStatusPatch(req *gen.ApplicationStatusPatch, number gen.ApplicationNumber) (int64, application.Status) {
	return int64(number), application.Status(req.Status)
}
