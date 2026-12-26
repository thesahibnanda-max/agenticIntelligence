# agenticIntelligence

See what your AI coding agent really does, and let it learn from that. Everything runs on your own computer, and nothing you do leaves it.

![The home page, with made-up data](docs/home.png)

It records every tool your agent uses, such as commands, file reads, edits and searches. Then it answers questions in plain sentences:

- **What fails most,** and how much time that costs
- **What you can improve,** with a clear tip for each problem
- **Funnels:** how many tasks get from one step to the next, and where the others stop
- **Flows:** what your agent usually does after each step
- **Predictions,** such as risky commands, wasted work and the best AI model for a task. They are learned from your own work only, and shown once they prove better than simple counting.

It works with **Claude Code** 2.1.345 or newer. Other agents can be added, see [ADDING_AN_AGENT.md](ADDING_AN_AGENT.md).

## Install or update

The same command does both.

**macOS and Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/thesahibnanda-max/agenticIntelligence/main/install.sh | bash
```

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/thesahibnanda-max/agenticIntelligence/main/install.ps1 | iex
```

| System | Needs |
|---|---|
| macOS | 13.3 or newer, Apple Silicon or Intel |
| Linux | glibc 2.35 or newer, such as Ubuntu 22.04, Debian 12 or Fedora 36, on x64 or arm64 |
| Windows | 64-bit x64 |

The installer checks the download against its published checksum before it replaces anything.

## Use

```bash
agenticIntelligence
```

Then open **http://127.0.0.1:12837** and use Claude Code as usual. Stop it with `Ctrl+C`.

The first start adds hooks to your Claude Code settings. Your other settings stay as they are, and a backup is made first. To take only the hooks out again:

```bash
agenticIntelligence remove
```

## Privacy

- Your recordings, numbers and predictions stay in the `agenticIntelligence` folder in your home folder.
- The website can only be opened from your own computer.
- To leave out folders or git remotes, list them in `~/agenticIntelligence/ignore.json`:

```json
{
  "directories": ["~/private"],
  "git_remote_urls": ["github.com/my-company"]
}
```

## Uninstall

This stops it, takes the hooks out of Claude Code, and **deletes everything it recorded and learned**. It asks before it starts.

**macOS and Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/thesahibnanda-max/agenticIntelligence/main/uninstall.sh | bash
```

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/thesahibnanda-max/agenticIntelligence/main/uninstall.ps1 | iex
```

## When something is wrong

- **It says a port is in use:** ports 12834 to 12838 must be free on your computer.
- **Something else:** the details are in `~/agenticIntelligence/logs`.

## Build it yourself

You need Go 1.27.5, Node.js 22.12, CMake 3.28 and a C++ compiler, or newer versions of them.

```bash
./cmd/build.sh
./dist/agenticIntelligence
```

How the code is organised, and how to run the tests, is in [AGENTS.md](AGENTS.md).
