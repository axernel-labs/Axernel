package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

func PresentFile(file models.File) api.File {
	return api.File{
		Id:        file.ID,
		OrgId:     file.OrgID,
		ProjectId: file.ProjectID,
		Name:      file.Name,
		MediaType: file.MediaType,
		SizeBytes: file.SizeBytes,
		Sha256:    file.SHA256,
		CreatedAt: file.CreatedAt,
	}
}

func PresentFileList(result *stores.PaginatedResult[models.File]) api.FileList {
	items := make([]api.File, 0, len(result.Items))
	for _, file := range result.Items {
		items = append(items, PresentFile(file))
	}

	return api.FileList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}
