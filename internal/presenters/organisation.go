package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentOrganisation(organisation models.Organisation) api.Organisation {
	return api.Organisation{
		Id:        organisation.ID,
		Name:      organisation.Name,
		CreatedAt: organisation.CreatedAt,
		UpdatedAt: organisation.UpdatedAt,
	}
}

func PresentCurrentUserOrganisationList(
	result *stores.PaginatedResult[models.OrganisationMembership],
) api.CurrentUserOrganisationList {
	items := make([]api.CurrentUserOrganisation, 0, len(result.Items))
	for _, membership := range result.Items {
		items = append(items, api.CurrentUserOrganisation{
			Organisation: PresentOrganisation(*membership.Organisation),
			Role:         api.OrganisationRole(membership.Role),
		})
	}
	return api.CurrentUserOrganisationList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
