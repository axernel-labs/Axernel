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

func convertRunInput(input api.RunInput) models.RunInput {
	var converted models.RunInput

	if input.RunDataInput != nil {
		converted.Data = input.RunDataInput.Data
	}
	if input.RunReplyInput != nil {
		converted.Reply = convertRunReply(input.RunReplyInput.Reply)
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
