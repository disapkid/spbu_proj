package get_application_list

import (
	"spbu_proj/internal/api/internal/response"
	"spbu_proj/internal/domain/application"
	gen "spbu_proj/internal/generated"
)

func applicationList(applications []application.Application) *gen.GetApplicationListOKApplicationJSON {
	list := make(gen.GetApplicationListOKApplicationJSON, 0, len(applications))
	for _, app := range applications {
		list = append(list, *response.Application(app))
	}
	return &list
}

func applicationFilter(filter gen.GetApplicationListFilter) application.Status {
	return application.Status(filter)
}
