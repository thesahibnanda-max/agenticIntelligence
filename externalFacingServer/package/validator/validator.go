package validator

import (
	"math"
	"strings"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
)

const (
	maxEventsLimit    = 100
	maxAnswers        = 1000
	maxTokens         = math.MaxInt32
	maxAnalysisLimit  = 100
	maxAnalysisOffset = math.MaxInt32
)

func ValidateAcceptEventRequest(r dto.AcceptEventRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	if err := validateULID("project_id", r.ProjectID); err != nil {
		return err
	}
	if err := validateDirectory("working_directory", r.WorkingDirectory); err != nil {
		return err
	}
	if !r.Agent.IsValid() {
		return newValidationError("agent %q is not supported", r.Agent)
	}
	if !r.Type.IsValid() {
		return newValidationError("type %q is not supported", r.Type)
	}
	if r.IsSuccessful == nil {
		return newValidationError("is_successful is required")
	}
	if r.UsefulnessPercentage != nil && *r.UsefulnessPercentage > 100 {
		return newValidationError("usefulness_percentage must be between 0 and 100, got %d", *r.UsefulnessPercentage)
	}
	if r.StartedAt != "" {
		if _, err := utils.ParseTimestamp(r.StartedAt); err != nil {
			return newValidationError("started_at %q must be an RFC 3339 timestamp", r.StartedAt)
		}
	}
	if isToolCall(r.Type) {
		if err := validateRequired("tool_name", r.ToolName); err != nil {
			return err
		}
		if err := validateRequired("tool_call_id", r.ToolCallID); err != nil {
			return err
		}
	}
	return validateUsage(r)
}

func ValidateRegisterProjectRequest(r dto.RegisterProjectRequest) error {
	if strings.Trim(r.Name, " -_.\t\r\n") == "" {
		return newValidationError("name must contain more than spaces and separators")
	}
	if err := validateRequired("description", r.Description); err != nil {
		return err
	}
	if len(r.DirectoriesOfInterest) == 0 {
		return newValidationError("directories_of_interest must have at least one directory")
	}
	return validateInterests(r.DirectoriesOfInterest, r.GitRemoteURLsOfInterest)
}

func ValidateUpdateProjectRequest(r dto.UpdateProjectRequest) error {
	if err := validateULID("id", r.ID); err != nil {
		return err
	}
	if strings.TrimSpace(r.Description) == "" && len(r.DirectoriesOfInterest) == 0 && len(r.GitRemoteURLsOfInterest) == 0 {
		return newValidationError("at least one of description, directories_of_interest or git_remote_urls_of_interest is required")
	}
	return validateInterests(r.DirectoriesOfInterest, r.GitRemoteURLsOfInterest)
}

func ValidateSessionStartHookRequest(r dto.SessionStartHookRequest) error {
	return validateSession(r.SessionID, r.Directory)
}

func ValidateUserPromptSubmitHookRequest(r dto.UserPromptSubmitHookRequest) error {
	return validateSession(r.SessionID, r.Directory)
}

func ValidatePreToolUseHookRequest(r dto.PreToolUseHookRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	if !r.Agent.IsValid() {
		return newValidationError("agent %q is not supported", r.Agent)
	}
	if err := validateDirectory("directory", r.Directory); err != nil {
		return err
	}
	if err := validateRequired("tool_name", r.ToolName); err != nil {
		return err
	}
	return validateRequired("tool_call_id", r.ToolCallID)
}

func ValidatePostToolUseHookRequest(r dto.PostToolUseHookRequest) error {
	if err := ValidatePreToolUseHookRequest(r.PreToolUseHookRequest); err != nil {
		return err
	}
	if r.IsSuccessful == nil {
		return newValidationError("is_successful is required")
	}
	return nil
}

func ValidateStopHookRequest(r dto.StopHookRequest) error {
	return validateRequired("session_id", r.SessionID)
}

func ValidateSubagentStopHookRequest(r dto.SubagentStopHookRequest) error {
	if err := ValidateStopHookRequest(r.StopHookRequest); err != nil {
		return err
	}
	return validateRequired("agent_id", r.AgentID)
}

func ValidateSessionEndHookRequest(r dto.SessionEndHookRequest) error {
	return validateRequired("session_id", r.SessionID)
}

func ValidateModelUsageHookRequest(r dto.ModelUsageHookRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	if !r.Agent.IsValid() {
		return newValidationError("agent %q is not supported", r.Agent)
	}
	if err := validateDirectory("directory", r.Directory); err != nil {
		return err
	}
	if len(r.Answers) > maxAnswers {
		return newValidationError("answers must have at most %d entries, got %d", maxAnswers, len(r.Answers))
	}
	for i, answer := range r.Answers {
		if err := validateAnswer(answer); err != nil {
			return newValidationError("answers[%d]: %s", i, err)
		}
	}
	return nil
}

func ValidateGetEventByIDRequest(r dto.GetEventByIDRequest) error {
	return validateULID("event_id", r.EventID)
}

func ValidateGetEventsByIDsRequest(r dto.GetEventsByIDsRequest) error {
	if len(r.EventIDs) == 0 {
		return newValidationError("event_ids is required")
	}
	if len(r.EventIDs) > maxEventsLimit {
		return newValidationError("event_ids must have at most %d ids, got %d", maxEventsLimit, len(r.EventIDs))
	}
	return nil
}

func ValidateGetEventsBySessionIDRequest(r dto.GetEventsBySessionIDRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	if r.Limit > maxEventsLimit {
		return newValidationError("limit must be at most %d, got %d", maxEventsLimit, r.Limit)
	}
	return nil
}

func ValidateEventScore(score dto.EventScore) error {
	if err := validateRequired("goal", score.Goal); err != nil {
		return err
	}
	if err := validateRequired("final_remarks", score.FinalRemarks); err != nil {
		return err
	}
	if score.UsefulnessPercentage != nil && *score.UsefulnessPercentage > 100 {
		return newValidationError("usefulness_percentage must be between 0 and 100, got %d", *score.UsefulnessPercentage)
	}
	return nil
}

func ValidateGetAnalysisSessionsRequest(r dto.GetAnalysisSessionsRequest) error {
	if r.ProjectID != "" {
		if err := validateULID("project_id", r.ProjectID); err != nil {
			return err
		}
	}
	return validateAnalysisPage(r.Offset, r.Limit)
}

func ValidateGetAnalysisSessionByIDRequest(r dto.GetAnalysisSessionByIDRequest) error {
	return validateRequired("session_id", r.SessionID)
}

func ValidateGetAnalysisSessionFactsRequest(r dto.GetAnalysisSessionFactsRequest) error {
	if err := validateRequired("session_id", r.SessionID); err != nil {
		return err
	}
	return validateAnalysisPage(r.Offset, r.Limit)
}

func ValidateGetAnalysisFindingsRequest(r dto.GetAnalysisFindingsRequest) error {
	if r.ProjectID != "" {
		if err := validateULID("project_id", r.ProjectID); err != nil {
			return err
		}
	}
	return validateAnalysisPage(r.Offset, r.Limit)
}

func ValidateDismissAnalysisFindingRequest(r dto.DismissAnalysisFindingRequest) error {
	return validateRequired("finding_id", r.FindingID)
}

func ValidateGetAnalysisModelsRequest(r dto.GetAnalysisModelsRequest) error {
	if r.ProjectID == "" {
		return nil
	}
	return validateULID("project_id", r.ProjectID)
}

func ValidateCompareAnalysisModelsRequest(r dto.CompareAnalysisModelsRequest) error {
	if err := validateULID("project_id", r.ProjectID); err != nil {
		return err
	}
	if err := validateRequired("first_model", r.FirstModel); err != nil {
		return err
	}
	return validateRequired("second_model", r.SecondModel)
}
