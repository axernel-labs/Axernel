package converters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
)

func ConvertCreateRunRequest(request api.CreateRunRequest, idempotencyKey string) services.CreateRunInput {
	return services.CreateRunInput{
		IdempotencyKey: idempotencyKey,
		Input:          convertRunInput(request.Input),
		TimeoutMinutes: request.TimeoutMinutes,
		MCPCredentials: convertMCPCredentials(request.McpCredentials),
	}
}

func convertRunInput(input api.RunInputRequest) services.RunInput {
	var converted services.RunInput

	if input.RunDataInputRequest != nil {
		converted.Data = input.RunDataInputRequest.Data
		converted.Attachments = convertRunAttachments(input.RunDataInputRequest.Attachments)
	}
	if input.RunReplyInputRequest != nil {
		converted.Reply = convertRunReply(input.RunReplyInputRequest.Reply)
		converted.Attachments = convertRunAttachments(input.RunReplyInputRequest.Attachments)
	}

	return converted
}

func convertRunAttachments(attachments []api.RunAttachmentInput) []services.RunAttachmentInput {
	var converted []services.RunAttachmentInput
	for _, attachment := range attachments {
		converted = append(converted, services.RunAttachmentInput{
			FileID:      attachment.FileId,
			Description: attachment.GetDescription(),
		})
	}
	return converted
}

func convertRunReply(reply api.RunReply) *models.RunReply {
	answers := make([]models.RunReplyAnswer, 0, len(reply.Answers))
	for _, answer := range reply.Answers {
		answers = append(answers, models.RunReplyAnswer{
			QuestionID: answer.QuestionId,
			Value:      answer.Value,
		})
	}

	return &models.RunReply{
		ToRunID: reply.ToRunId,
		Answers: answers,
	}
}
