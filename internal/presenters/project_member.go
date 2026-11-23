package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentProjectMember(membership models.ProjectMembership) api.ProjectMember {
	return api.ProjectMember{
		UserId:   membership.UserID,
		Name:     membership.User.Name,
		Email:    membership.User.Email,
		Role:     api.ProjectRole(membership.Role),
		JoinedAt: membership.CreatedAt,
	}
}

func PresentProjectMemberList(result *stores.PaginatedResult[models.ProjectMembership]) api.ProjectMemberList {
	items := make([]api.ProjectMember, 0, len(result.Items))
	for _, membership := range result.Items {
		items = append(items, PresentProjectMember(membership))
	}
	return api.ProjectMemberList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
