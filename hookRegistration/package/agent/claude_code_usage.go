package agent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	externalFacingServerClient "github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/clients/externalFacingServer"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/logfile"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/usage"
	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/utils"
)

const (
	maxAnswersPerRequest = 500
	maxTokens            = math.MaxInt32
	maxBytesPerRequest   = 16 << 20
	minReadsForWarning   = 3
	usageLockWait        = 300 * time.Millisecond
	usageTimeLimit       = 4 * time.Second
	leftoverTimeLimit    = 500 * time.Millisecond
	lastAnswerWait       = 2 * time.Second
	lastAnswerQuietTime  = 500 * time.Millisecond
	lastAnswerCheckDelay = 50 * time.Millisecond
	usageKeptFor         = 30 * 24 * time.Hour
	missingLogKeptFor    = 24 * time.Hour
)

type usageLine struct {
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	PromptID  string      `json:"promptId"`
	Effort    effortLevel `json:"effort"`
}

type usageMessage struct {
	Message struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			InputTokens      float64 `json:"input_tokens"`
			OutputTokens     float64 `json:"output_tokens"`
			CacheReadTokens  float64 `json:"cache_read_input_tokens"`
			CacheWriteTokens float64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

type usageLockParams struct {
	sessionID string
	wait      time.Duration
}

type usageBatch struct {
	agentID   string
	turnID    string
	isOpen    bool
	since     time.Time
	answers   []externalFacingServerClient.ModelAnswer
	positions map[string]int
	bytes     int
	known     uint
	unknown   uint
}

func (a *claudeCodeAgent) recordUsage(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput, isServerFine bool) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("reading tokens crashed: %v", recovered)
		}
	}()
	switch input.HookEventName {
	case sessionStartEvent:
		err := a.startUsage(ctx, input)
		if isServerFine {
			err = errors.Join(err, a.collectLeftoverUsage(ctx, client, input.SessionID))
		}
		return err
	case userPromptSubmitEvent:
		return a.startUsage(ctx, input)
	case stopEvent, subagentStopEvent, sessionEndEvent:
		if isServerFine {
			return a.collectUsage(ctx, client, input)
		}
	}
	return nil
}

func (a *claudeCodeAgent) startUsage(ctx context.Context, input hookInput) error {
	store := usage.NewStore(a.workspace.UsageDirectory())
	if store.Exists(input.SessionID) {
		return nil
	}
	return a.withUsageLock(ctx, store, usageLockParams{sessionID: input.SessionID, wait: usageLockWait}, func() error {
		_, _, err := a.loadUsage(store, input)
		return err
	})
}

func (a *claudeCodeAgent) collectUsage(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, input hookInput) error {
	ctx, cancel := context.WithTimeout(ctx, usageTimeLimit)
	defer cancel()
	store := usage.NewStore(a.workspace.UsageDirectory())
	lock := usageLockParams{sessionID: input.SessionID, wait: usageLockWait}
	if input.HookEventName == sessionEndEvent {
		lock.wait = lastAnswerWait
	}
	return a.withUsageLock(ctx, store, lock, func() error {
		session, exists, err := a.loadUsage(store, input)
		if err != nil || !exists {
			return err
		}
		if input.HookEventName != sessionEndEvent {
			return a.sendUsage(ctx, client, store, &session)
		}

		deadline, quietSince, lastSize := time.Now().Add(lastAnswerWait), time.Now(), int64(-1)
		for {
			if err := a.sendUsage(ctx, client, store, &session); err != nil {
				return err
			}
			log := session.Logs[a.logName(session, session.LogPath)]
			if !log.IsOpen {
				return nil
			}
			if log.Position.Offset != lastSize {
				quietSince, lastSize = time.Now(), log.Position.Offset
			}
			if ctx.Err() != nil || time.Now().After(deadline) || time.Since(quietSince) > lastAnswerQuietTime {
				return nil
			}
			time.Sleep(lastAnswerCheckDelay)
		}
	})
}

func (a *claudeCodeAgent) collectLeftoverUsage(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, currentSessionID string) error {
	ctx, cancel := context.WithTimeout(ctx, leftoverTimeLimit)
	defer cancel()
	store := usage.NewStore(a.workspace.UsageDirectory())
	sessions, err := store.Sessions()
	if err != nil {
		return err
	}

	var problems []error
	for _, candidate := range sessions {
		if ctx.Err() != nil {
			break
		}
		if candidate.SessionID == currentSessionID {
			continue
		}
		unchangedFor := time.Since(candidate.UpdatedAt)
		if _, err := os.Stat(candidate.LogPath); errors.Is(err, os.ErrNotExist) && unchangedFor < missingLogKeptFor {
			continue
		} else if errors.Is(err, os.ErrNotExist) || unchangedFor > usageKeptFor || !a.isClaudeLog(candidate.LogPath) {
			problems = append(problems, store.Forget(candidate.SessionID))
			continue
		}
		if !a.hasUnreadUsage(candidate) {
			continue
		}
		isIgnored, err := a.isIgnored(ctx, hookInput{Directory: candidate.Directory})
		if err != nil {
			continue
		}
		if isIgnored {
			problems = append(problems, store.Forget(candidate.SessionID))
			continue
		}
		problems = append(problems, a.withUsageLock(ctx, store, usageLockParams{sessionID: candidate.SessionID, wait: usageLockWait}, func() error {
			session, exists, err := store.Load(candidate.SessionID)
			if err != nil || !exists {
				return err
			}
			return a.sendUsage(ctx, client, store, &session)
		}))
	}
	return errors.Join(problems...)
}

func (a *claudeCodeAgent) withUsageLock(ctx context.Context, store usage.Store, params usageLockParams, work func() error) error {
	lockCtx, cancel := context.WithTimeout(ctx, params.wait)
	defer cancel()
	unlock, isLocked, err := store.Lock(lockCtx, params.sessionID)
	if err != nil || !isLocked {
		return err
	}
	defer unlock()
	return work()
}

func (a *claudeCodeAgent) loadUsage(store usage.Store, input hookInput) (session usage.Session, exists bool, err error) {
	session, exists, err = store.Load(input.SessionID)
	if err != nil {
		return usage.Session{}, false, err
	}
	if !a.isClaudeLog(input.TranscriptPath) {
		return session, exists, nil
	}
	if exists && session.LogPath == input.TranscriptPath {
		return session, true, nil
	}

	if exists {
		session.LogPath, session.Logs = input.TranscriptPath, map[string]usage.Log{}
		return session, true, store.Save(session)
	}
	position, err := logfile.End(input.TranscriptPath)
	if err != nil {
		return usage.Session{}, false, err
	}
	session = usage.Session{SessionID: input.SessionID, Directory: input.Directory, LogPath: input.TranscriptPath, Since: time.Now().UTC(), Logs: map[string]usage.Log{}}
	if session.Directory == "" {
		session.Directory = a.homeDirectory
	}
	session.Logs[a.logName(session, session.LogPath)] = usage.Log{Position: position, TurnID: input.PromptID}
	return session, true, store.Save(session)
}

func (a *claudeCodeAgent) isClaudeLog(path string) bool {
	if filepath.Ext(path) != ".jsonl" || !filepath.IsAbs(path) {
		return false
	}
	root := filepath.Join(a.configDirectory(), "projects")
	if a.isInside(root, filepath.Clean(path)) && !a.isRealFile(path) {
		return true
	}
	realRoot, rootErr := filepath.EvalSymlinks(root)
	realPath, pathErr := filepath.EvalSymlinks(path)
	return rootErr == nil && pathErr == nil && a.isInside(realRoot, realPath)
}

func (a *claudeCodeAgent) isRealFile(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, os.ErrNotExist)
}

func (a *claudeCodeAgent) isInside(root string, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != "." && filepath.IsLocal(relative)
}

func (a *claudeCodeAgent) usageLogs(session usage.Session) []string {
	paths := []string{session.LogPath}
	_ = filepath.WalkDir(filepath.Join(strings.TrimSuffix(session.LogPath, ".jsonl"), "subagents"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), "agent-") && filepath.Ext(path) == ".jsonl" {
			paths = append(paths, path)
		}
		return nil
	})
	return paths
}

func (a *claudeCodeAgent) logName(session usage.Session, path string) string {
	name, err := filepath.Rel(filepath.Dir(session.LogPath), path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(name)
}

func (a *claudeCodeAgent) hasUnreadUsage(session usage.Session) bool {
	return slices.ContainsFunc(a.usageLogs(session), func(path string) bool {
		return logfile.HasMore(path, session.Logs[a.logName(session, path)].Position)
	})
}

func (a *claudeCodeAgent) sendUsage(ctx context.Context, client externalFacingServerClient.ExternalFacingServerClient, store usage.Store, session *usage.Session) error {
	unknown := uint(0)
	for _, path := range a.usageLogs(*session) {
		name := a.logName(*session, path)
		for hasMore := true; hasMore; {
			log := session.Logs[name]
			if ctx.Err() != nil || !logfile.HasMore(path, log.Position) {
				break
			}
			batch := &usageBatch{turnID: log.TurnID, isOpen: log.IsOpen, since: session.Since, positions: map[string]int{}}
			if path != session.LogPath {
				batch.agentID = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "agent-"), ".jsonl")
			}
			result, err := logfile.Read(ctx, logfile.ReadParams{Path: path, Position: log.Position, Handle: batch.add})
			if err != nil {
				return err
			}
			if len(batch.answers) > 0 {
				if ctx.Err() != nil {
					return nil
				}
				_, err := client.ModelUsage(ctx, externalFacingServerClient.ModelUsageRequest{SessionID: session.SessionID, Agent: claudeCodeAgentName, Directory: session.Directory, Answers: batch.answers})
				if externalFacingServerClient.IsRefused(err) {
					a.workspace.Log(fmt.Sprintf("tokens of %d answers were not saved: %v", len(batch.answers), err))
				} else if err != nil {
					return fmt.Errorf("save tokens: %w", err)
				}
			}

			unknown += batch.unknown
			session.KnownAnswers += batch.known
			if read := (usage.Log{Position: result.Position, TurnID: batch.turnID, IsOpen: batch.isOpen}); read != log {
				if path == session.LogPath {
					session.Reads++
				}
				session.Logs = maps.Clone(session.Logs)
				session.Logs[name] = read
				if err := store.Save(*session); err != nil {
					return err
				}
			}
			hasMore = result.HasMore
		}
	}

	if session.KnownAnswers > 0 || session.HasFormatWarning || (unknown == 0 && session.Reads < minReadsForWarning) {
		return nil
	}
	a.workspace.Log("Claude Code's session log has a format this version does not know, so tokens are missing. Everything else is still recorded")
	session.HasFormatWarning = true
	return store.Save(*session)
}

func (b *usageBatch) add(line []byte) (keepReading bool) {
	b.bytes += len(line)
	b.read(line)
	return len(b.answers) < maxAnswersPerRequest && b.bytes < maxBytesPerRequest
}

func (b *usageBatch) read(line []byte) {
	if !bytes.Contains(line, []byte(`"assistant"`)) && !bytes.Contains(line, []byte(`"promptId"`)) {
		return
	}
	entry, err := utils.FromStringOrByteArrayToObject[usageLine](line)
	if err != nil {
		return
	}
	switch entry.Type {
	case "user":
		if entry.PromptID != "" {
			b.turnID = entry.PromptID
		}
		b.isOpen = true
		return
	case "assistant":
		b.isOpen = false
	default:
		return
	}

	answer, err := utils.FromStringOrByteArrayToObject[usageMessage](line)
	if err != nil {
		b.unknown++
		return
	}
	message := answer.Message
	if strings.HasPrefix(message.Model, "<") {
		b.known++
		return
	}
	answeredAt, err := time.Parse(time.RFC3339, entry.Timestamp)
	if err != nil || message.ID == "" || message.Model == "" || message.Usage == nil {
		b.unknown++
		return
	}
	b.known++
	if answeredAt.Before(b.since) {
		return
	}

	tokens := externalFacingServerClient.ModelAnswer{
		AnswerID:         message.ID,
		AgentID:          b.agentID,
		TurnID:           b.turnID,
		Model:            message.Model,
		Effort:           string(entry.Effort),
		InputTokens:      b.tokenCount(message.Usage.InputTokens),
		OutputTokens:     b.tokenCount(message.Usage.OutputTokens),
		CacheReadTokens:  b.tokenCount(message.Usage.CacheReadTokens),
		CacheWriteTokens: b.tokenCount(message.Usage.CacheWriteTokens),
		AnsweredAt:       entry.Timestamp,
	}
	position, isKnown := b.positions[message.ID]
	if !isKnown {
		b.positions[message.ID] = len(b.answers)
		b.answers = append(b.answers, tokens)
		return
	}
	known := &b.answers[position]
	known.InputTokens = max(known.InputTokens, tokens.InputTokens)
	known.OutputTokens = max(known.OutputTokens, tokens.OutputTokens)
	known.CacheReadTokens = max(known.CacheReadTokens, tokens.CacheReadTokens)
	known.CacheWriteTokens = max(known.CacheWriteTokens, tokens.CacheWriteTokens)
}

func (b *usageBatch) tokenCount(value float64) uint64 {
	if !(value > 0) {
		return 0
	}
	return uint64(min(value, maxTokens))
}
