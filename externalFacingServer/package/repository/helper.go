package repository

import (
	"bytes"
	"context"
	"database/sql/driver"
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/mattn/go-sqlite3"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/enums"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

//go:embed extensions
var extensionFiles embed.FS

var extensionNames = map[string]string{
	"darwin_arm64":  "libhonker_ext.dylib",
	"darwin_amd64":  "libhonker_ext.dylib",
	"linux_arm64":   "libhonker_ext.so",
	"linux_amd64":   "libhonker_ext.so",
	"windows_amd64": "honker_ext.dll",
}

type jsonSerializer struct{}

func (jsonSerializer) Scan(ctx context.Context, field *schema.Field, dst reflect.Value, dbValue interface{}) error {
	value := reflect.New(field.FieldType)
	var err error
	switch data := dbValue.(type) {
	case nil:
	case string:
		err = utils.FromStringOrByteArrayIntoObject(data, value.Interface())
	case []byte:
		err = utils.FromStringOrByteArrayIntoObject(data, value.Interface())
	default:
		err = fmt.Errorf("unsupported type %T", dbValue)
	}
	if err != nil {
		return fmt.Errorf("decode column %q: %w", field.DBName, err)
	}
	field.ReflectValueOf(ctx, dst).Set(value.Elem())
	return nil
}

func (jsonSerializer) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	data, err := utils.FromObjectToStringOrByteArray[interface{}, string](fieldValue)
	if err != nil {
		return nil, fmt.Errorf("encode column %q: %w", field.DBName, err)
	}
	if data == "null" {
		return nil, nil
	}
	return data, nil
}

type honkerConnector struct {
	driver *sqlite3.SQLiteDriver
	dsn    string
}

func newHonkerConnector(dsn string, extensionPath string) *honkerConnector {
	return &honkerConnector{
		dsn: dsn,
		driver: &sqlite3.SQLiteDriver{
			ConnectHook: func(conn *sqlite3.SQLiteConn) error {
				return conn.LoadExtension(extensionPath, "sqlite3_honkerext_init")
			},
		},
	}
}

func (c *honkerConnector) Connect(context.Context) (driver.Conn, error) {
	return c.driver.Open(c.dsn)
}

func (c *honkerConnector) Driver() driver.Driver {
	return c.driver
}

func (r *repository) extractExtension(goos string, goarch string, directory string) (string, error) {
	platform := goos + "_" + goarch
	name, ok := extensionNames[platform]
	if !ok {
		return "", fmt.Errorf("honker extension is not available for %s", platform)
	}
	content, err := extensionFiles.ReadFile(path.Join("extensions", platform, name))
	if err != nil {
		return "", fmt.Errorf("read honker extension: %w", err)
	}

	target, err := filepath.Abs(filepath.Join(directory, name))
	if err != nil {
		return "", fmt.Errorf("resolve honker extension path: %w", err)
	}
	if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, content) {
		return target, nil
	}

	temporary, err := os.CreateTemp(directory, name+".*.tmp")
	if err != nil {
		return "", fmt.Errorf("create honker extension file: %w", err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("write honker extension: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("close honker extension file: %w", err)
	}
	if err := os.Rename(temporary.Name(), target); err != nil {
		return "", fmt.Errorf("save honker extension: %w", err)
	}
	return target, nil
}

func (r *repository) appendMissing(existing []string, additions []string) []string {
	for _, addition := range additions {
		if addition != "" && !slices.Contains(existing, addition) {
			existing = append(existing, addition)
		}
	}
	return existing
}

func (r *repository) mergeInterests(project *Project, directories []string, gitRemoteURLs []string) bool {
	known := len(project.DirectoriesOfInterest) + len(project.GitRemoteURLsOfInterest)
	project.DirectoriesOfInterest = r.appendMissing(project.DirectoriesOfInterest, directories)
	project.GitRemoteURLsOfInterest = r.appendMissing(project.GitRemoteURLsOfInterest, gitRemoteURLs)
	return len(project.DirectoriesOfInterest)+len(project.GitRemoteURLsOfInterest) > known
}

func (r *repository) findRegisteredProject(projects []Project, normalizedName string, directories []string, gitRemoteURLs []string) (*Project, error) {
	var sameName *Project
	var sameRemote, sameDirectory []*Project
	for i := range projects {
		project := &projects[i]
		if project.NormalizedName == normalizedName {
			sameName = project
		}
		if r.haveCommon(project.GitRemoteURLsOfInterest, gitRemoteURLs) {
			sameRemote = append(sameRemote, project)
		}
		if r.haveCommon(project.DirectoriesOfInterest, directories) {
			sameDirectory = append(sameDirectory, project)
		}
	}

	for _, matches := range [][]*Project{sameRemote, sameDirectory} {
		if len(matches) == 1 {
			return matches[0], nil
		}
		if len(matches) > 1 {
			if slices.Contains(matches, sameName) {
				return sameName, nil
			}
			return nil, fmt.Errorf("several registered projects match, use the id of one of them: %s", r.describeProjects(matches))
		}
	}

	if sameName != nil && len(sameName.GitRemoteURLsOfInterest) > 0 && len(gitRemoteURLs) > 0 {
		return nil, fmt.Errorf("project %s has the same name but a different git remote, use its id if it is the same product or register a more specific name", r.describeProjects([]*Project{sameName}))
	}
	return sameName, nil
}

func (r *repository) haveCommon(first []string, second []string) bool {
	return slices.ContainsFunc(first, func(value string) bool {
		return slices.Contains(second, value)
	})
}

func (r *repository) describeProjects(projects []*Project) string {
	descriptions := make([]string, 0, len(projects))
	for _, project := range projects {
		descriptions = append(descriptions, fmt.Sprintf("%q (%s)", project.Name, project.ID))
	}
	return strings.Join(descriptions, ", ")
}

func (r *repository) checkEvent(event Event) error {
	if event.SessionID == "" {
		return fmt.Errorf("event needs a session id")
	}
	if event.ProjectID != nil && *event.ProjectID == "" {
		return fmt.Errorf("event has an empty project id")
	}
	if !event.Agent.IsValid() {
		return fmt.Errorf("invalid event agent %q", event.Agent)
	}
	if !event.Type.IsValid() {
		return fmt.Errorf("invalid event type %q", event.Type)
	}
	if event.UsefulnessPercentage != nil && *event.UsefulnessPercentage > 100 {
		return fmt.Errorf("invalid event usefulness percentage %d: must be between 0 and 100", *event.UsefulnessPercentage)
	}
	hasUsage := event.InputTokens > 0 || event.OutputTokens > 0 || event.CacheReadTokens > 0 || event.CacheWriteTokens > 0 || event.CostUSD != 0
	if hasUsage && event.Type != enums.ModelResponseType {
		return fmt.Errorf("only %s events can have tokens or cost, got %s", enums.ModelResponseType, event.Type)
	}
	return nil
}

func (r *repository) checkEventProcess(event Event) error {
	if event.ExternalID == "" {
		return fmt.Errorf("event process needs an external id")
	}
	return r.checkEvent(event)
}

func (r *repository) insertEvent(db *gorm.DB, event Event) (Event, error) {
	event.ID = utils.NewULID()
	if event.Input == nil {
		event.Input = map[string]interface{}{}
	}
	if event.StartedAt == "" {
		timeTakenMs := uint64(0)
		if event.TimeTakenMs != nil {
			timeTakenMs = *event.TimeTakenMs
		}
		event.StartedAt = utils.TimestampBeforeNow(timeTakenMs)
	}
	now := utils.CurrentTimestamp()
	event.CreatedAt = now
	event.UpdatedAt = now

	result := db.
		Clauses(clause.OnConflict{
			Columns:     []clause.Column{{Name: "session_id"}, {Name: "external_id"}},
			TargetWhere: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "external_id <> ''"}}},
			DoNothing:   true,
		}).
		Create(&event)
	if result.Error != nil {
		return Event{}, fmt.Errorf("create event: %w", result.Error)
	}
	if result.RowsAffected > 0 {
		return event, nil
	}

	var existing Event
	result = db.Where("session_id = ? AND external_id = ?", event.SessionID, event.ExternalID).Limit(1).Find(&existing)
	if result.Error != nil {
		return Event{}, fmt.Errorf("get event with external id %q: %w", event.ExternalID, result.Error)
	}
	if result.RowsAffected == 0 {
		return Event{}, fmt.Errorf("get event with external id %q: not found", event.ExternalID)
	}
	return existing, nil
}
