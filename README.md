# repl-cli

Command-line program for REPL Works projects.

`repl` installs the canonical AGENTS.md into a project directory, reports task
progress read from TASKS.md, verifies a project against a fixed set of rules,
and replaces a project's AGENTS.md with the canonical AGENTS.md.

## Install

```sh
brew install replworks/tap/repl-cli
```

On Windows:

```powershell
winget install replworks.repl
```

Or download a prebuilt archive from
[GitHub Releases](https://github.com/replworks/repl-cli/releases) for darwin,
linux, and windows (amd64, arm64). Linux users can also install the `.deb`
package from the [replworks APT repository](https://apt.repl.net).

On Windows, `.replworks/scripts/ask-human.sh` needs a bash shell such as
Git Bash to run.

## Usage

```sh
repl init          # create AGENTS.md and the .replworks documents
repl status        # report task progress from .replworks/TASKS.md
repl check         # verify the project against the project rules
repl sync          # replace AGENTS.md with the canonical AGENTS.md
repl next          # print the next task and the definitions it references
repl task T-001    # print the given task and the definitions it references
repl show FR-001   # print the definitions of the given identifiers
```

Every command accepts `--json` and then prints one JSON object instead of text
lines.

## Reading only what a task needs

`repl next`, `repl task`, and `repl show` let an AI agent read only the parts of the
authoritative documents that a task needs, instead of the whole documents.

- `repl next` prints the first incomplete task in `.replworks/TASKS.md`, then
  the definition of each identifier the task references, including every
  identifier in a range such as `AC-010 through AC-014`. Identifiers that have
  no definition are listed at the end.
- `repl task <task ID>` prints the given task, whether complete or not, and
  the definitions it references, in the same form as `repl next`. It exits
  with 1 when the task has no definition.
- `repl show <identifier>...` prints the definitions of the given identifiers
  in the given order. It exits with 1 when an identifier has no definition.

Identifiers: `T-001` (task), `FR-001`, `EL-001`, `ERR-001`, `AC-001`,
`UF-001` (user flow), `SCR-001` (screen) (from PRODUCT_SPEC.md), `C1`
(component) and `AR-01` (architectural rule) (from ARCHITECTURE.md).

```sh
repl next --json
repl task T-041 --json
repl show C4 AR-05 --json
```

These commands only read files and send no network request.

`repl check` also reports documents these commands cannot read: a TASKS.md
with no recognizable task, task lines that are not in the `- [ ] T-001 Title`
form, identifiers in PRODUCT_SPEC.md or ARCHITECTURE.md that are not
written as definition lines (for example `- **FR-001**:` or `## C3 Name`), and
an identifier defined twice, including a task ID on two task lines of TASKS.md
(`repl next` and `repl task` read only the first).

The canonical AGENTS.md requires `repl`: agents read a task through these
commands instead of reading the documents in full, and stop to ask the human
to install or upgrade `repl` when it is missing or a command is unknown.

## Agent Skills

Agent Skills are SKILL.md packages that AI agents can load on demand. The five
REPL Works skills are published in
[replworks/repl-skills](https://github.com/replworks/repl-skills) as a plugin
marketplace. Install them once and every project can use them.

Claude Code:

```sh
claude plugin marketplace add replworks/repl-skills
claude plugin install repl@repl-skills
```

Codex, Cursor, and other agents:

```sh
npx skills add replworks/repl-skills -g
```

Earlier versions of `repl` installed the skills into each project. Remove those
copies, the `repl-*` directories under `.claude/skills/`, so that an agent does
not load an outdated one.

Skills included: `repl-product-spec`, `repl-tech-stack`, `repl-architecture`,
`repl-tasks`, `repl-auto-run`.

## Build

```sh
make build      # go build -o repl ./cmd/repl
make check      # gofmt check, go vet, go test
```

## Development environment

Requirements:

- Go 1.26 or newer. `go.mod` declares the required version.
- `git` on `PATH`. `repl check` reads `.replworks/TASKS.md` from the base
  branch, and the test suite creates real repositories.
- Dev tools: `gofmt`, `go vet`, `golangci-lint` v2.x, `govulncheck`, and
  `goreleaser` v2.x for releases.

Commands:

```sh
make build          # go build -o repl ./cmd/repl
make test           # go test ./...
make vet            # go vet ./...
make lint           # golangci-lint run ./...
make fmt            # go fmt ./...
make check          # gofmt check, go vet, go test ./...
```

Run the local build from a scratch directory outside this repository, so a
command never changes the repository's own documents. `make build` writes the
`repl` binary to the repository root (it is excluded from version control):

```sh
make build
scratch_dir=$(mktemp -d)
cd "$scratch_dir"
/path/to/repl-cli/repl init
/path/to/repl-cli/repl sync
```

`status` and `check` read `.replworks/TASKS.md`, so create it in the scratch
directory when you exercise those commands.

The default test suite needs no network access, no external service, and no
manual interaction, but it does run the local `git` executable. Tests that
contact the canonical source and real repositories carry the `e2e` build tag
and run only on demand:

```sh
go test -tags e2e ./...   # requires network access to www.repl.net
```

Vulnerability scan:

```sh
go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...
```

Release, from a `vMAJOR.MINOR.PATCH` tag:

```sh
make release-check   # goreleaser check
make snapshot        # goreleaser release --snapshot --clean
```

## License

MIT
