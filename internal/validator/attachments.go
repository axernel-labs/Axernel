package validator

import (
	"fmt"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

const maxAttachments = 20

func ValidateAttachments(attachments []AttachmentInput) error {
	if len(attachments) > maxAttachments {
		return apperrors.InvalidRequest("At most 20 attachments are allowed.")
	}

	fileIDs := make(map[string]struct{}, len(attachments))
	for _, attachment := range attachments {
		if strings.TrimSpace(attachment.FileID) == "" {
			return apperrors.InvalidRequest("Attachment file ID is required.")
		}
		if _, exists := fileIDs[attachment.FileID]; exists {
			return apperrors.InvalidRequest(
				fmt.Sprintf("Attachment file %q is included more than once.", attachment.FileID),
			)
		}
		fileIDs[attachment.FileID] = struct{}{}
	}
	return nil
}
