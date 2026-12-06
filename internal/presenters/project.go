package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentProject(project models.Project) api.Project {
	return api.Project{
		Id:        project.ID,
		OrgId:     project.OrgID,
		Name:      project.Name,
		CreatedAt: project.CreatedAt,
		UpdatedAt: project.UpdatedAt,
	}
}

func PresentProjectList(result *stores.PaginatedResult[models.Project]) api.ProjectList {
	items := make([]api.Project, 0, len(result.Items))
	for _, project := range result.Items {
		items = append(items, PresentProject(project))
	}
	return api.ProjectList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
