package get_application_list

import (
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	"spbu_proj/internal/domain/user"
	gen "spbu_proj/internal/generated"
)

func applicationList(applications []application.Application, role user.Role) *gen.GetApplicationListOKApplicationJSON {
	list := make(gen.GetApplicationListOKApplicationJSON, 0, len(applications))
	format := response.OwnApplication
	if role == user.RoleAdmin {
		format = response.Application
	}
	for _, app := range applications {
		list = append(list, *format(app))
	}
	return &list
}

func applicationFilter(filter gen.GetApplicationListFilter) application.Status {
	return application.Status(filter)
}
