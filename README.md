# GitLab Toolkit

Web UI tool for managing GitLab tags and cleaning up CI job artifacts. Run it inside any git repository with a GitLab remote — it auto-detects the project and uses your git credentials.

## Features

- **Tags Management** — View local and remote tags, bulk delete with scope selector (local only / remote only / both)
- **Artifacts Cleanup** — Browse CI job artifacts with pagination, filter by age, bulk erase to free disk space
- **Live Progress** — Streaming delete progress with per-item results
- **Zero Config** — Auto-detects GitLab host and project from git remote, authenticates via git credential helper
- **Single Binary** — No dependencies, embedded web UI, runs on Linux/macOS/Windows

## Installation

### From .deb package (Linux)

Download the latest `.deb` from [Releases](../../releases) and install:

```bash
sudo dpkg -i gitlab-toolkit_*_amd64.deb
```

### From source

```bash
go install gitlab-toolkit@latest
```

Or clone and build:

```bash
git clone <repo-url>
cd gitlab-toolkit
go build -o gitlab-toolkit .
```

## Usage

```bash
cd /path/to/your-gitlab-repo
gitlab-toolkit
```

Opens a browser at `http://localhost:8080` with a tabbed interface:

- **Tags** tab — lists all local and remote tags with `[LOCAL]`/`[REMOTE]` badges
- **Artifacts** tab — lists CI jobs with artifacts, shows sizes, supports pagination

### Options

```
-port int    HTTP server port (default 8080)
```

## Authentication

The tool uses your existing git credentials via `git credential fill`. Make sure your credential helper is configured:

```bash
# Store credentials (plaintext file)
git config --global credential.helper store

# Or use system keychain
git config --global credential.helper libsecret   # Linux
git config --global credential.helper osxkeychain  # macOS
```

Your token needs the `api` scope for artifact deletion. If you only have `read_repository`/`write_repository`, tag operations will work but artifact cleanup will fail.

## How It Works

1. Reads `git remote get-url origin` to detect GitLab host and project path
2. Runs `git credential fill` to get your stored token
3. Uses GitLab REST API v4 for remote operations
4. Uses `git tag` commands for local tag operations
5. Artifact cleanup uses `POST /jobs/:id/erase` endpoint for reliable deletion

## Release

Pushing a version tag triggers GitHub Actions to build `.deb` packages (amd64 + arm64) and create a release:

```bash
git tag v1.0.0
git push origin v1.0.0
```
