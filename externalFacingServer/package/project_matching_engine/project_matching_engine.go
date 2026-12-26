package projectMatchingEngine

import (
	"context"
	"slices"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/repository"
	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/set"
)

type ProjectMatchingEngine interface {
	MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error)
}

type engineChain interface {
	MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error)
}

func NewProjectMatchingEngine(repository repository.Repository) ProjectMatchingEngine {
	return &projectMatchingEngine{
		chain: []engineChain{
			&sessionIDEngine{sessionEngine{repository: repository}},
			&parentSessionIDEngine{sessionEngine{repository: repository}},
			&gitRemoteURLEngine{repository: repository},
			&directoryEngine{repository: repository},
		},
	}
}

type projectMatchingEngine struct {
	chain []engineChain
}

type MatchProjectInput struct {
	ParentSessionID string
	SessionID       string
	Directory       string
	GitRemoteURL    string
}

func (engine *projectMatchingEngine) MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error) {
	for _, chain := range engine.chain {
		matched, ok, err := chain.MatchProject(ctx, input)
		if err != nil {
			return set.NewHashSet[string](), false, err
		}
		if ok {
			return matched, true, nil
		}
	}
	return set.NewHashSet[string](), false, nil
}

type sessionEngine struct {
	repository repository.Repository
}

type sessionIDEngine struct {
	sessionEngine
}

type parentSessionIDEngine struct {
	sessionEngine
}

type gitRemoteURLEngine struct {
	repository repository.Repository
}

type directoryEngine struct {
	repository repository.Repository
}

func (engine *sessionIDEngine) MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error) {
	return engine.matchSession(ctx, input.SessionID)
}

func (engine *parentSessionIDEngine) MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error) {
	return engine.matchSession(ctx, input.ParentSessionID)
}

func (engine *gitRemoteURLEngine) MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error) {
	final := set.NewHashSet[string]()
	if input.GitRemoteURL == "" {
		return final, false, nil
	}

	projects, err := engine.repository.GetProjects(ctx)
	if err != nil {
		return final, false, err
	}

	for _, project := range projects {
		if slices.Contains(project.GitRemoteURLsOfInterest, input.GitRemoteURL) {
			final.Add(project.ID)
		}
	}

	return final, !final.Empty(), nil
}

func (engine *directoryEngine) MatchProject(ctx context.Context, input MatchProjectInput) (matchedProjectIDs set.Set[string], ok bool, err error) {
	final := set.NewHashSet[string]()
	if input.Directory == "" {
		return final, false, nil
	}

	projects, err := engine.repository.GetProjects(ctx)
	if err != nil {
		return final, false, err
	}

	closest := 0
	for _, project := range projects {
		for _, directory := range project.DirectoriesOfInterest {
			if len(directory) < closest || !engine.isInside(input.Directory, directory) {
				continue
			}
			if len(directory) > closest {
				closest = len(directory)
				final.Clear()
			}
			final.Add(project.ID)
		}
	}

	return final, !final.Empty(), nil
}
