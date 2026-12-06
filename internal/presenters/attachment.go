package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

func presentAttachments(attachments []models.Attachment) []api.Attachment {
	presented := make([]api.Attachment, 0, len(attachments))
	for _, attachment := range attachments {
		item := api.Attachment{FileId: attachment.FileID, Name: attachment.Name, MediaType: attachment.MediaType}
		if attachment.Description != "" {
			item.SetDescription(attachment.Description)
		}
		presented = append(presented, item)
	}
	return presented
}
