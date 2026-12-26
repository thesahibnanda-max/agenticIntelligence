package validator

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

func newValidationError(format string, arguments ...any) error {
	return validationError{message: fmt.Sprintf(format, arguments...)}
}

func validateRequired(field string, value string) error {
	if strings.TrimSpace(value) == "" {
		return newValidationError("%s cannot be empty", field)
	}
	return nil
}

func validateULID(field string, value string) error {
	if err := validateRequired(field, value); err != nil {
		return err
	}
	if _, err := utils.ParseULID(value); err != nil {
		return newValidationError("%s %q must be a ULID", field, value)
	}
	return nil
}

func validateDirectory(field string, value string) error {
	if err := validateRequired(field, value); err != nil {
		return err
	}
	if !filepath.IsAbs(strings.TrimSpace(value)) {
		return newValidationError("%s %q must be an absolute path", field, value)
	}
	return nil
}

func validateSession(sessionID string, directory string) error {
	if err := validateRequired("session_id", sessionID); err != nil {
		return err
	}
	if directory != "" {
		return validateDirectory("directory", directory)
	}
	return nil
}

func validateInterests(directories []string, gitRemoteURLs []string) error {
	for _, directory := range directories {
		if err := validateDirectory("directories_of_interest", directory); err != nil {
			return err
		}
	}
	for _, remote := range gitRemoteURLs {
		if err := validateRequired("git_remote_urls_of_interest", remote); err != nil {
			return err
		}
	}
	return nil
}

func validateUsage(r dto.AcceptEventRequest) error {
	if r.Type != enums.ModelResponseType {
		if r.InputTokens > 0 || r.OutputTokens > 0 || r.CacheReadTokens > 0 || r.CacheWriteTokens > 0 || r.CostUSD != 0 {
			return newValidationError("only %s events can have tokens or cost, got %s", enums.ModelResponseType, r.Type)
		}
		return nil
	}
	if r.CostUSD < 0 {
		return newValidationError("cost_usd cannot be negative")
	}
	if err := validateRequired("model", r.Model); err != nil {
		return err
	}
	if strings.TrimSpace(r.ToolCallID) == "" {
		return newValidationError("tool_call_id must hold the response id for %s events", enums.ModelResponseType)
	}
	return nil
}

func validateAnswer(answer dto.ModelAnswer) error {
	if err := validateRequired("answer_id", answer.AnswerID); err != nil {
		return err
	}
	if err := validateRequired("model", answer.Model); err != nil {
		return err
	}
	if _, err := utils.ParseTimestamp(answer.AnsweredAt); err != nil {
		return newValidationError("answered_at %q must be an RFC 3339 timestamp", answer.AnsweredAt)
	}
	if max(answer.InputTokens, answer.OutputTokens, answer.CacheReadTokens, answer.CacheWriteTokens) > maxTokens {
		return newValidationError("token counts must be at most %d", maxTokens)
	}
	return nil
}

func isToolCall(eventType enums.Type) bool {
	switch eventType {
	case enums.UserPromptType, enums.SessionStartType, enums.SessionEndType, enums.ModelResponseType, enums.UnknownType:
		return false
	}
	return true
}

func validateAnalysisPage(offset uint, limit uint) error {
	if limit > maxAnalysisLimit {
		return newValidationError("limit must be at most %d, got %d", maxAnalysisLimit, limit)
	}
	if offset > maxAnalysisOffset {
		return newValidationError("offset must be at most %d, got %d", maxAnalysisOffset, offset)
	}
	return nil
}
