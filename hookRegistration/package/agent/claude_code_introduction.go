package agent

import (
	"context"
	"fmt"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/usage"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

func (a *claudeCodeAgent) introduction(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput, maxLength int) (string, error) {
	response, err := client.SessionStart(ctx, a.sessionRequest(ctx, input))
	if err != nil || response.SystemDirective == "" {
		return "", err
	}
	text := ""
	for _, withSamples := range []bool{true, false} {
		if !withSamples {
			for name, curl := range response.CurlCommands {
				curl.SampleResponses = nil
				response.CurlCommands[name] = curl
			}
		}
		commands, err := utils.FromObjectToStringOrByteArray[map[string]externalFacingServerClient.CurlCommand, string](response.CurlCommands)
		if err != nil {
			return "", fmt.Errorf("encode curl commands: %w", err)
		}
		text = response.SystemDirective + "\n\n## `curl_commands`\n\n```json\n" + commands + "\n```"
		if a.length(text) <= maxLength {
			break
		}
	}
	return text, nil
}

func (a *claudeCodeAgent) missedIntroduction(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput, room int) string {
	text, err := a.findMissedIntroduction(ctx, client, input)
	if err == nil && text != "" && a.length(text) <= room {
		var isSaved bool
		if isSaved, err = a.saveIntroduced(ctx, input, true); isSaved {
			return text
		}
	}
	if err != nil {
		a.workspace.Log(fmt.Sprintf("%s: %v", input.HookEventName, err))
	}
	return ""
}

func (a *claudeCodeAgent) findMissedIntroduction(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) (string, error) {
	if err := a.startUsage(ctx, input); err != nil {
		return "", err
	}
	session, exists, err := usage.NewStore(a.workspace.UsageDirectory()).Load(input.SessionID)
	if err != nil || !exists || session.IsIntroduced {
		return "", err
	}
	return a.introduction(ctx, client, input, maxMissedIntroductionLength)
}

func (a *claudeCodeAgent) saveIntroduced(ctx context.Context, input hookInput, isIntroduced bool) (isSaved bool, err error) {
	store := usage.NewStore(a.workspace.UsageDirectory())
	err = a.withUsageLock(ctx, store, usageLockParams{sessionID: input.SessionID, wait: usageLockWait}, func() error {
		session, exists, err := a.loadUsage(store, input)
		if err != nil || !exists {
			return err
		}
		if session.IsIntroduced != isIntroduced {
			session.IsIntroduced = isIntroduced
			if err := store.Save(session); err != nil {
				return err
			}
		}
		isSaved = true
		return nil
	})
	return isSaved, err
}
