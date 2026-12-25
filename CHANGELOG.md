# Release Notes

## v0.11.0 - 2026-12-25

### Breaking change

`repl skills sync` is removed. Install the Agent Skills once from [replworks/repl-skills](https://github.com/replworks/repl-skills) instead:

```sh
claude plugin marketplace add replworks/repl-skills
claude plugin install repl@repl-skills
```
For Codex, Cursor, and other agents: `npx skills add replworks/repl-skills -g`. Then remove old copies, the `repl-*` directories under `.claude/skills/` of each project.

### What's Changed

* docs: drop repl skills sync from the specification and add T-041 by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/68
* feat!: remove repl skills sync (T-041) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/69
* chore: remove project copies of the repl skills by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/70

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.10.0...v0.11.0

## v0.9.3 - 2026-12-06

### What's Changed

* feat(check): report duplicate task IDs in TASKS.md (T-039) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/64

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.9.2...v0.9.3

## v0.9.2 - 2026-12-05

### What's Changed

* feat(check): report only UNVERIFIED marks in scope of a newly complete task by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/63

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.9.1...v0.9.2

## v0.9.1 - 2026-12-04

### What's Changed

* chore: sync AGENTS.md and skills with the canonical source by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/60
* feat(check): report unrecognizable tasks and definitions (T-037) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/61
* docs: describe the check rules in README and repl check help by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/62

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.9.0...v0.9.1

## v0.9.0 - 2026-12-03

### What's Changed

* docs(spec): specify repl task and its architecture (T-036) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/56
* feat: show a named task and its referenced definitions with repl task (T-036) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/57
* ci: run macOS verification only for pushes to main and releases by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/58
* docs(readme): state that the canonical AGENTS.md requires repl by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/59

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.8.1...v0.9.0

## v0.8.1 - 2026-12-03

### What's Changed

* chore(agents): sync AGENTS.md with the canonical document by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/53
* docs(readme): document repl next and repl show by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/54
* feat: resolve nested elements, screens, user flows, and architecture sections (T-035) by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/55

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.8.0...v0.8.1

## v0.8.0 - 2026-11-18

### What's Changed

* docs: specify repl next and repl show for scoped document reading by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/50
* feat(show): add repl show to print identifier definitions by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/51
* feat(next): add repl next to print the next task and its references by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/52

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.7.0...v0.8.0

## v0.7.0 - 2026-11-18

### What's Changed

* feat(check): add duplicate-definition and unresolved-reference rules by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/47
* chore: add Agent Skills to the project by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/48
* feat(cli): add --json output to every command by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/49

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.6.0...v0.7.0

## v0.5.0 - 2026-11-04

### What's Changed

* chore: add ask-human script and update agent orchestration rules by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/43
* feat(sync): keep framework blocks in AGENTS.md by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/44
* ci: run macOS verification for maintainer changes by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/45

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.4.0...v0.5.0

## v0.4.0 - 2026-10-23

### What's Changed

* feat(init): install helper script on init and sync by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/41
* feat(init): create human-edited docs files by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/42

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.3.3...v0.4.0

## v0.3.3 - 2026-10-22

### What's Changed

* fix(ci): remove Windows verification by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/40

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.3.2...v0.3.3

## v0.3.2 - 2026-10-22

### What's Changed

* fix(release): remove Windows artifacts by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/39

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.3.1...v0.3.2

## v0.3.1 - 2026-10-22

### What's Changed

* docs: correct Homebrew installation path by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/37
* fix(init): make helper script executable by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/38

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.3.0...v0.3.1

## v0.3.0 - 2026-10-20

### What's Changed

* feat(init): manage ask-human script by agent mode by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/35
* ci: make CI workflow reusable and add cross-compile checks by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/36

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.2.2...v0.3.0

## v0.2.2 - 2026-10-19

### What's Changed

* fix(release): configure Homebrew binary name by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/34

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.2.1...v0.2.2

## v0.2.1 - 2026-10-19

### What's Changed

* feat: create the four authoritative documents with init by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/33

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.2.0...v0.2.1

## v0.2.0 - 2026-10-18

### What's Changed

* fix: update homebrew cask hooks to use custom_block for macOS postflight steps by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/7
* chore: renewal started by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/8
* feat: bootstrap the repl CLI project foundation by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/9
* feat: reject an unknown command or option by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/10
* feat: report task progress with status by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/11
* test: cover status execution errors from unreadable TASKS.md by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/12
* feat: create AGENTS.md and .replworks with init by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/13
* test: cover init skipping existing items by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/14
* test: report a failed init write as an execution error by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/15
* feat: replace AGENTS.md with the canonical AGENTS.md using sync by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/16
* test: cover the sync difference and replacement path by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/17
* test: cover the sync local read failures by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/18
* feat: report missing authoritative documents with check by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/19
* feat: report an AGENTS.md that differs from the canonical text by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/20
* feat: select and validate the base branch with check by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/21
* feat: report removed task IDs with check by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/22
* feat: report multiple newly complete tasks with check by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/23
* feat: report UNVERIFIED marks with check by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/24
* test: report check execution errors from unreadable inputs by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/25
* test: complete check output, ordering, and exit codes by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/26
* test: confine every command to the project directory by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/27
* test: limit network access to the canonical source by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/28
* docs: add a development environment section to the README by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/29
* docs: run the local build from the sample directory by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/30
* feat: select AGENTS.md document during init by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/31
* feat: select AGENTS.md document during sync by [@replworks-bot](https://github.com/replworks-bot) in https://github.com/replworks/repl-cli/pull/32

### New Contributors

* [@replworks-bot](https://github.com/replworks-bot) made their first contribution in https://github.com/replworks/repl-cli/pull/8

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.1.3...v0.2.0

## v0.1.3 - 2026-09-27

### What's Changed

* docs: update `installation` using `homebrew` in `README.md` by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/5
* chore: update workflows and dependencies by [@cable8mm](https://github.com/cable8mm) in https://github.com/replworks/repl-cli/pull/6

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.1.2...v0.1.3

## v0.1.2 - 2026-07-02

### What's Changed

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.1.1...v0.1.2

## v0.1.1 - 2026-07-02

### What's Changed

* chore(deps): "Node 20 is being deprecated." by @cable8mm in https://github.com/replworks/repl-cli/pull/4

**Full Changelog**: https://github.com/replworks/repl-cli/compare/v0.1.0...v0.1.1

## v0.1.0 - 2026-07-02

### What's Changed

* feat: create repl cli app by @cable8mm in https://github.com/replworks/repl-cli/pull/1
* feat: add copy templates when running `init` command by @cable8mm in https://github.com/replworks/repl-cli/pull/2
* feat: setup go release by @cable8mm in https://github.com/replworks/repl-cli/pull/3

### New Contributors

* @cable8mm made their first contribution in https://github.com/replworks/repl-cli/pull/1

**Full Changelog**: https://github.com/replworks/repl-cli/commits/v0.1.0
