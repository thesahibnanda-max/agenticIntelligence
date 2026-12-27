package usage

import (
	"time"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/logfile"
)

type Session struct {
	SessionID        string         `json:"session_id"`
	Directory        string         `json:"directory"`
	LogPath          string         `json:"log_path"`
	Since            time.Time      `json:"since"`
	UpdatedAt        time.Time      `json:"updated_at"`
	Logs             map[string]Log `json:"logs"`
	Reads            uint           `json:"reads"`
	KnownAnswers     uint           `json:"known_answers"`
	HasFormatWarning bool           `json:"has_format_warning"`
	IsIntroduced     bool           `json:"is_introduced"`
}

type Log struct {
	Position logfile.Position `json:"position"`
	TurnID   string           `json:"turn_id"`
	IsOpen   bool             `json:"is_open"`
}
