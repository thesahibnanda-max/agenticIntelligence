package service

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/cache"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/dto"
)

func (s *testServer) prompt(sessionID string, directory string, remote string) dto.UserPromptSubmitHookResponse {
	s.Helper()
	response, err := s.UserPromptSubmitHook(s.Context(), dto.UserPromptSubmitHookRequest{SessionID: sessionID, Directory: directory, GitRemoteURL: remote})
	if err != nil {
		s.Fatal(err)
	}
	return response
}

func (s *testServer) project(name string) dto.ProjectResponse {
	s.Helper()
	response := s.prompt("reader", "/nowhere", "")
	for _, project := range slices.Concat(response.SuggestedProjects, response.OtherProjects) {
		if project.Name == name {
			return project
		}
	}
	s.Fatalf("project %q is missing", name)
	return dto.ProjectResponse{}
}

func TestOneProjectIsFoundFromAllItsReposAndFolders(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"other": {"project_name": "Blog", "description": "A blog.", "directories_of_interest": ["/work/blog"]}}`)
	s.call("other", "1", "")
	s.saveMapping(`{"s": {"project_name": "Shop", "description": "A web shop: API and website.", "directories_of_interest": ["/work/shop-api", "/work/shop-web/"], "git_remote_urls_of_interest": ["git@github.com:Me/shop-api.git", "https://user:secret@github.com/me/shop-web"]}}`)
	s.call("s", "2", "")

	shop := s.project("Shop")
	if shop.Description != "A web shop: API and website." || !slices.Equal(shop.DirectoriesOfInterest, []string{"/work/shop-api", "/work/shop-web"}) || !slices.Equal(shop.GitRemoteURLsOfInterest, []string{"github.com/me/shop-api", "github.com/me/shop-web"}) {
		t.Fatalf("got %+v", shop)
	}
	for name, place := range map[string][2]string{
		"first repo":    {"/elsewhere/a", "https://github.com/me/shop-api.git"},
		"second repo":   {"/elsewhere/b", "git@github.com:me/shop-web.git"},
		"first folder":  {"/work/shop-api/cmd", ""},
		"second folder": {"/work/shop-web", ""},
	} {
		if found := s.prompt(name, place[0], place[1]).SuggestedProjects; len(found) != 1 || found[0].Name != "Shop" {
			t.Errorf("%s: got %+v", name, found)
		}
	}
	if found := s.prompt("neighbour", "/work/shop-api-old", ""); len(found.SuggestedProjects) != 0 || len(found.OtherProjects) != 2 {
		t.Errorf("a similar name is not a match, got %+v", found)
	}
}

func TestLaterSessionsAddToAProject(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"old": {"project_name": "Shop"}}`)
	s.call("old", "1", "")
	if shop := s.project("Shop"); shop.Description != "" || len(shop.DirectoriesOfInterest) != 0 {
		t.Fatalf("got %+v", shop)
	}
	s.saveMapping(`{"a": {"project_name": "shop", "description": "First.", "directories_of_interest": ["/work/api"]}, "b": {"project_name": "Shop", "description": "Second.", "directories_of_interest": ["/work/web"], "git_remote_urls_of_interest": ["github.com/me/web"]}, "c": {"project_name": "Shop"}}`)
	s.call("a", "2", "")
	s.call("b", "3", "")
	s.call("c", "4", "")
	s.call("a", "5", "")
	s.Service.(*service).l1Cache = cache.NewInmemoryCache[[]string]()
	s.call("a", "6", "")
	shop := s.project("Shop")
	if shop.Description != "Second." || !slices.Equal(shop.DirectoriesOfInterest, []string{"/work/api", "/work/web"}) || !slices.Equal(shop.GitRemoteURLsOfInterest, []string{"github.com/me/web"}) {
		t.Errorf("an older session must not undo a newer description, got %+v", shop)
	}
	s.saveMapping(`{"a": {"project_name": "Shop", "description": "Third."}}`)
	s.call("a", "7", "")
	if shop := s.project("Shop"); shop.Description != "Third." || len(shop.DirectoriesOfInterest) != 2 {
		t.Errorf("a changed entry counts again, got %+v", shop)
	}
	if projects := s.count(`SELECT COUNT(*) FROM projects`); projects != 1 {
		t.Errorf("got %d projects", projects)
	}
}

func TestTheChosenNameAlwaysDecides(t *testing.T) {
	s := newTestServer(t)
	s.saveMapping(`{"a": {"project_name": "Shop", "git_remote_urls_of_interest": ["github.com/me/mono"], "directories_of_interest": ["/work/mono/shop"]}, "b": {"project_name": "Admin", "git_remote_urls_of_interest": ["github.com/me/mono"], "directories_of_interest": ["/work/mono/admin"]}}`)
	first, second := s.event(s.call("a", "1", "")).ProjectID, s.event(s.call("b", "2", "")).ProjectID
	if *first != s.project("Shop").ID || *second != s.project("Admin").ID || *first == *second {
		t.Errorf("got %s and %s", *first, *second)
	}
	if found := s.prompt("new", "/work/mono", "github.com/me/mono").SuggestedProjects; len(found) != 2 {
		t.Errorf("both products of the repo should be suggested, got %+v", found)
	}
}

func TestBadDetailsNeverStopTheRecording(t *testing.T) {
	s := newTestServer(t)
	long := strings.Repeat("é", 2000)
	for i, details := range []string{
		`"description": 5, "directories_of_interest": {"a": 1}, "git_remote_urls_of_interest": [7, null]`,
		`"description": "  ", "directories_of_interest": ["", "relative/path", "/", "~", "~/", "` + filepath.ToSlash(s.home) + `", "` + filepath.ToSlash(filepath.Dir(s.home)) + `"], "git_remote_urls_of_interest": ["", " ", "none", "/", "https://", "github.com"]`,
	} {
		s.saveMapping(fmt.Sprintf(`{"s": {"project_name": "Demo", %s}}`, details))
		if s.event(s.call("s", fmt.Sprint(i), "")).ProjectID == nil {
			t.Errorf("%s: the call has no project", details)
		}
		if demo := s.project("Demo"); demo.Description != "" || len(demo.DirectoriesOfInterest) != 0 || len(demo.GitRemoteURLsOfInterest) != 0 {
			t.Errorf("%s: got %+v", details, demo)
		}
	}
	s.saveMapping(`{"s": {"project_name": "Demo", "description": "` + long + `", "directories_of_interest": "~/code/demo", "git_remote_urls_of_interest": ["github.com/me/demo", "/srv/git/demo.git"]}}`)
	s.call("s", "last", "")
	demo := s.project("Demo")
	if len([]rune(demo.Description)) != 600 || !slices.Equal(demo.DirectoriesOfInterest, []string{filepath.Join(s.home, "code", "demo")}) || !slices.Equal(demo.GitRemoteURLsOfInterest, []string{"github.com/me/demo", "/srv/git/demo.git"}) {
		t.Errorf("got %d characters, %v and %v", len([]rune(demo.Description)), demo.DirectoriesOfInterest, demo.GitRemoteURLsOfInterest)
	}
}

func TestTheDirectiveNamesTheFolderAndRemote(t *testing.T) {
	s := newTestServer(t)
	directive := s.prompt("s", "/work/shop", "git@github.com:Me/Shop.git").ProjectDirective
	for _, want := range []string{"`/work/shop`", "`github.com/me/shop`", `"s": {`, filepath.Join(s.home, "agenticIntelligence", "session-project-mapping.json")} {
		if !strings.Contains(directive, want) {
			t.Errorf("%s is missing in %s", want, directive)
		}
	}
	if directive := s.prompt("s2", "/work/shop", "").ProjectDirective; strings.Contains(directive, "{{") || !strings.Contains(directive, "no git remote") {
		t.Errorf("got %s", directive)
	}
	if length := len(directive); length > 5000 {
		t.Errorf("the directive has %d characters, which leaves too little room for the projects", length)
	}
}
