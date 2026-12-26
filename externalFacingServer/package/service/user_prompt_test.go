package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	apiCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/api_ctx"
	analysisWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/analysisWing"
	intelligenceWingClient "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/clients/intelligenceWing"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	staticCtx "github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/static_ctx"
)

func TestProjectDirectiveOnlyUntilTheProjectIsSaved(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, home)
	}
	database, err := repository.NewRepository(filepath.Join(home, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	static, err := staticCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	api, err := apiCtx.NewContext()
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(database, static, api, analysisWingClient.NewAnalysisWingClient(api), intelligenceWingClient.NewIntelligenceWingClient(api))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if _, err := database.RegisterProject(t.Context(), repository.RegisterProjectParams{Name: "Demo", NormalizedName: "demo"}); err != nil {
		t.Fatal(err)
	}

	mapping := filepath.Join(home, "agenticIntelligence", "session-project-mapping.json")
	for _, test := range []struct {
		name, mapping string
		isShown       bool
	}{
		{"no file", "", true},
		{"another session", `{"other": {"project_name": "Demo"}}`, true},
		{"broken file", `{"s": `, true},
		{"broken entry", `{"s": {}}`, true},
		{"saved", `{"s": {"project_name": "Demo"}}`, false},
	} {
		if test.mapping != "" {
			if err := os.WriteFile(mapping, []byte(test.mapping), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		response, err := s.UserPromptSubmitHook(t.Context(), dto.UserPromptSubmitHookRequest{SessionID: "s", Directory: home})
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		if isShown := strings.HasPrefix(response.ProjectDirective, "# Choosing the project"); isShown != test.isShown || (!test.isShown && response.ProjectDirective != "") {
			t.Errorf("%s: got directive %.40q", test.name, response.ProjectDirective)
		}
		if len(response.SuggestedProjects)+len(response.OtherProjects) != 1 {
			t.Errorf("%s: the project list must always be there", test.name)
		}
	}
}
