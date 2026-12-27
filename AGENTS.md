# AGENTS.md

Guidance for AI agents and people who change this code.

## What it is

agenticIntelligence records what AI coding agents do, analyses it and learns from it, all on the user's own computer. It ships as one program per platform for macOS, Linux and Windows.

## Layout

| Folder | What it does | Language | Port |
|---|---|---|---|
| `agenticIntelligence.go` | The launcher. Has all programs below inside, installs, starts, restarts and stops them | Go | 12838 (lock) |
| `preRequisites` | Checks that a supported agent is installed, then exits | Go | |
| `hookRegistration` | Adds or removes the hooks in the agent, and is the program those hooks run | Go | |
| `externalFacingServer` | Stores every event, and is the gateway to all other services | Go | 12834 |
| `analysisWing` | Numbers, problems, funnels and flows | Go | 12835 |
| `intelligenceWing` | Trains and serves the predictions | C++20 | 12836 |
| `uiLayer` | The website: a Go server with the React page from `uiLayer/page` inside | Go, TypeScript | 12837 |

The order is: agent → hooks → `externalFacingServer` → queue → `analysisWing` and `intelligenceWing`. The website goes the other way: page → `uiLayer` → `externalFacingServer` → the rest.

## Commands

```bash
ln -sf ../../.github/hooks/pre-push .git/hooks/pre-push   # once after cloning
./.github/hooks/pre-push                                  # run all tests
./cmd/build.sh                                            # services into binaries/, finished program into dist/
(cd analysisWing && go test ./...)                        # one Go service
(cd uiLayer/page && npm ci && npm run check && npm test)  # the page
```

- Tests run in the pre-push hook. GitHub Actions only builds.
- Do not replace the link with `git config core.hooksPath`, because that turns off hooks people have set up for all their repositories.
- Every push to `main` that builds on all five platforms is published as the next version (`v0.1.0`, `v0.1.1`, ...), and `install.sh` and `install.ps1` download the newest one. So push to `main` only what users may get.
- Changes to documents, scripts and git hooks alone publish nothing.
- For a bigger step, push the tag yourself, such as `v0.2.0`. The next automatic version is then `v0.2.1`.

## Rules for the product

- Nothing leaves the user's computer. No telemetry, no accounts, no calls to outside services.
- Servers listen on `127.0.0.1` only, and refuse requests from other websites.
- The hooks must never touch the user's other hooks, settings or permissions, and never stop the agent when something fails.
- Never test on real agent settings. Set `HOME` to a temporary folder first (`USERPROFILE` on Windows).
- Users never see service names or ports in the website, not even in errors.
- The page calls only `uiLayer`, and `uiLayer` calls only `externalFacingServer`.
- The agent chooses the project of a session, never the server. The server suggests, and stores the name, description, folders and remotes the agent saved. A project is a product and can have many repos and folders.
- Predictions are trained only on the user's own computer. One is shown only after it beats simple counting on calls it hasn't seen.
- Anything about one specific agent stays in the places listed in [ADDING_AN_AGENT.md](ADDING_AN_AGENT.md).

## Rules for Go

- No comments, except directives such as `//go:embed`.
- Helpers are methods on their struct and live in `helper.go`. Constructors and stateless packages such as `utils`, `validator` and `normalization` are exempt.
- Public functions of a layer take `ctx` and at most one more argument. Use a `XxxParams` struct for more.
- Every layer has its own structs with JSON tags, and the service maps between them. Database structs stay in `repository`.
- Normalization happens only in `normalization`, called first in the service layer.
- Wrap errors with `fmt.Errorf` and `%w`. No sentinel errors.
- In the services, JSON goes through `utils/json_utils.go`.
- A new endpoint is also described in `api_ctx` of its service.

## Rules for the website

- People must understand it without explanation: full sentences first, then numbers, then details.
- Large text, few colours, and each colour has one meaning. Never show something by colour alone.
- Every page can be filtered. If something isn't ready, say so and say what is missing.
- Dark only, and it must work on a phone.

## When you add something

- **A service:** add it to `agenticIntelligence.go`, `cmd/build.sh`, `.github/hooks/pre-push` and `.github/workflows/actions.yaml`.
- **A folder or file in the user's home:** add it to `uninstall.sh` and `uninstall.ps1`, or uninstalling leaves it behind.
- **An agent:** follow [ADDING_AN_AGENT.md](ADDING_AN_AGENT.md).

## Commits

One line in the style of Conventional Commits, such as `fix: keep saved funnels after an update`.
