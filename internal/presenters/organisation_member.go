package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentOrganisationMember(membership models.OrganisationMembership) api.OrganisationMember {
	return api.OrganisationMember{
		UserId:   membership.UserID,
		Name:     membership.User.Name,
		Email:    membership.User.Email,
		Role:     api.OrganisationRole(membership.Role),
		JoinedAt: membership.CreatedAt,
	}
}

func PresentOrganisationMemberList(
	result *stores.PaginatedResult[models.OrganisationMembership],
) api.OrganisationMemberList {
	items := make([]api.OrganisationMember, 0, len(result.Items))
	for _, membership := range result.Items {
		items = append(items, PresentOrganisationMember(membership))
	}
	return api.OrganisationMemberList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
