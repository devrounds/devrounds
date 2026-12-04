# devrounds

One local CLI that does a "round" of checks on any repo or dev machine and gives a single verdict on whether a project is ready to run.

> Early development (v0.3). `round`, `check`, `env`, `map`, `scan`, `story` and `flow` work today.

## Install

Pick one:

    npm install -g devrounds

    pip install devrounds

The npm and pip packages are thin wrappers. They download the prebuilt release binary for your platform and verify its checksum.

Or download a binary for Linux, macOS or Windows from the [Releases page](https://github.com/devrounds/devrounds/releases). Or, with Go installed:

    go install github.com/devrounds/devrounds@latest

## Usage

    devrounds              # same as: devrounds round
    devrounds round [path] # check + env in one pass, one verdict
    devrounds check [path] # readiness checks
    devrounds env [path]   # environment-variable drift
    devrounds map [path]   # what is listening on which port
    devrounds scan [path]  # takeover report for an unfamiliar repo
    devrounds story [path] # work log from git history
    devrounds flow         # learn and save repeated command workflows

Example:

    $ devrounds check
    Check on shop-api

    OK    Runtime   Node 20.11.0 matches .nvmrc
    OK    Binaries  found: git, node, npm
    WARN  Ports     3000 in use (node.exe, pid 4121), expected by Node default
    FAIL  .env      .env not found, 3 missing: DATABASE_URL, JWT_SECRET, REDIS_URL

    Result: NOT READY (2 issues)
    Next: copy .env.example .env

The exit code is 1 when anything fails and 0 otherwise, so it works in CI.

## What it checks

`check`
- Pinned runtime version (`.nvmrc`, `.node-version`, `.python-version`) against the installed one
- Required binaries (git, plus docker, node, npm or python when the project needs them)
- Ports the project expects (from Compose files, `PORT`-style names in `.env.example`, or the Node/Python default) and which process holds them
- `.env` against `.env.example`: missing or empty names
- Packages: whether `node_modules` exists for Node projects (and that pnpm, yarn or bun is installed when the lockfile needs it), and whether a Python virtual environment exists or is active. It does not check which Python packages are installed
- Docker Compose services: which services in your compose file are running (services behind a `profiles:` entry are skipped)

`env`
- Names used in code (`process.env.X`, `os.environ["X"]`, `os.getenv("X")`) but missing from `.env.example` and Docker/Compose files
- Names in `.env.example` that no code uses
- Names referenced in GitHub Actions workflows but missing locally

`map`
- Every listening TCP port with its process name, PID and the folder the process was started from
- Running Docker containers (image, Compose project and service, published ports), and which container publishes each port
- With a project path (`devrounds map .`): the ports that project names in its Compose files and `.env.example`, and which of them are held by something other than the project. Processes started inside the project folder and containers of its own Compose project count as the project
- `--health` (needs a path): one GET on `127.0.0.1` for each of the project ports that is listening, status code only, never reading the response body. `--health-path` changes the path from `/health`. Well-known non-HTTP ports such as 5432 are skipped
- `--markdown` and `--out <file>` write a report you can share: your home folder is shown as `~` and no environment values are included. `--json` prints an object with `ports`, `containers` and `docker_available`, plus `project` and `health` when a path is given

`scan`
- Project type, pinned runtime, entry points and likely run commands. Other kinds of project fall back to commands found in Docker, Compose and Makefile files, CI config and the README
- Gaps: missing README, LICENSE, pinned runtime, env documentation or CI
- Risks: secret-looking files that are committed (by file name only, contents are never read) and debug flags left on
- History: commit count, last activity, top contributors (names only, never emails) and the folders changed most in the last 90 days
- Dependencies: versions that accept anything, packages installed from a URL or git, a missing lockfile, and pinned Node or Python versions at or near end of life (static rules only, no registry lookups)
- Start and Ask: up to five read-only commands to try first and questions for the previous maintainer, chosen from what the scan found (devrounds only suggests commands, it never runs them)
- `--json` for machine-readable output, `--markdown` for a Markdown document, and `--out <file>` to write the report to a file as UTF-8

`story`
- Non-merge commits in a date range (`--since 7d`, `2w` or a date, optional `--until`). By default only yours, matched by your git `user.email`; `--all` and `--author` change that
- Grouped by area (the top-level folder most changed files are in) or by day (`--by day`), printed as text, Markdown or a short standup (`--format text|markdown|standup`); `--json` supported
- Fixed grouping rules only, no AI. Read-only: it just runs git log

`flow`
- Opt-in. `devrounds flow init bash|zsh|powershell` prints a small hook for your shell profile; devrounds never edits your profile, and removing the hook stops recording
- Records each command text, folder, project, exit code and duration in a local SQLite file, kept for 90 days, and nothing is sent anywhere. Secrets are removed before anything is stored (values after flags like `--password`, `KEY=value` assignments, authorization headers, passwords in URLs, well-known token formats and long token-like words). Commands that start with a space and `devrounds flow` commands are never recorded
- `flow suggest` lists sequences of 2 to 5 successful commands that you repeated at least 3 times in a project. `flow save <name> --from <#>` saves one as an editable YAML file in your user config folder after you confirm. `flow list`, `flow show` and `flow delete` manage the saved workflows
- `flow run <name>` shows the folder and the steps and asks before it runs anything; `--dry-run` runs nothing. Destructive or risky steps (such as rm, Remove-Item, git reset --hard, force pushes, DROP TABLE, sudo) need you to type the workflow name at an interactive terminal, and `--yes` never skips that. It stops at the first failing step and exits with the exit code of that step
- `flow status`, `flow on`, `flow off` and `flow forget` show, pause, resume and delete what is recorded

## Rules

- Never prints secret values. Names and file locations only.
- Fully local. No accounts, no network calls.
- Read-only. It never changes your machine.

## Limits

- Node and Python projects only for now.
- Environment variables are found by pattern matching, so dynamically built names are missed, and so are variables read by tools outside the scanned `.js`, `.ts` and `.py` files.
- Compose ports that use variables or ranges are skipped.
- `scan` cannot tell whether a package is outdated, because that needs a registry lookup and devrounds makes no network calls. It checks pins, lockfiles and end-of-life runtimes instead. `pyproject.toml` dependencies are not analyzed yet, and the end-of-life dates come from a built-in table.
- The commands and questions in `scan` come from simple rules. Treat them as a starting point, not an audit.
- `story` puts each commit in the folder where most of its files changed, so release and version-bump commits can land in an unexpected area. Commit subjects are shown as written, so read the log before sharing it.
- The Docker Compose check has only been tested against a stand-in docker command, not a real Docker install. A service that exits on purpose, such as a migration job, shows as not running.
- `map` matches a container to a project by its Compose project name, which defaults to the folder name, so a project started with a custom project name is not recognized as the project itself.
- `flow` redaction is pattern based, so a secret in an unusual form can still be stored. Start a command with a space to keep it out of the history, and run `flow forget` to delete everything. The Bash hook does not record how long a command took, and Windows PowerShell 5.1 can replace characters outside ASCII in recorded commands.
- Secret detection is by file name only, so a secret inside an ordinarily named file is not found.
- Process names and folders for system services and other users' processes may be hidden (shown as `-`), especially on Windows and macOS.

## License

MIT










