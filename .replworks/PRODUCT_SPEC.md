# PRODUCT_SPEC.md

# repl-cli

## Purpose

- repl-cli is a command-line program for REPL Works projects.
- repl-cli installs the canonical AGENTS.md into a directory.
- repl-cli reports task progress read from TASKS.md.
- repl-cli verifies a project against a fixed set of rules.
- repl-cli replaces a project's AGENTS.md with the canonical AGENTS.md while keeping its preserved blocks.
- repl-cli prints the definition excerpts of the next task and of the identifiers it references, so an agent can read only the parts of the authoritative documents that a task needs.
- Project directory: the current working directory in which a command runs.
- REPL Works project: a project directory that contains AGENTS.md and a .replworks/ directory.

## Problem

- AGENTS.md is copied unchanged into every REPL Works project.
- No program verifies that a project follows the rules defined by AGENTS.md.
- No program verifies that a project's AGENTS.md matches the canonical AGENTS.md.
- An agent reads every authoritative document in full for every task, even when a task needs only a few definitions.

## Product Goals

- The product MUST enable the user to create the AGENTS.md file and the .replworks/ directory in a project directory.
- The product MUST enable the user to see how many tasks are complete.
- The product MUST enable the user to detect violations of the rules in FR-013 through FR-017, FR-055, and FR-056.
- The product MUST enable the user to update AGENTS.md to the canonical AGENTS.md.
- The product MUST enable the user to read the next task and the definitions it references without reading whole documents.

## Users

- A person who runs commands in a terminal.
- An AI agent that runs commands in a terminal.
- A continuous integration job that runs commands.

## Inputs

- Command and options given on the command line.
- Files in the project directory.
- Content of TASKS.md on the base branch of the git repository of the project directory.
- Canonical AGENTS.md document: https://www.repl.net/documents/agents.md
- Helper script:
  - https://www.repl.net/scripts/ask-human.sh
- Agent Skills:
  - https://www.repl.net/skills/repl-product-spec/SKILL.md
  - https://www.repl.net/skills/repl-tech-stack/SKILL.md
  - https://www.repl.net/skills/repl-architecture/SKILL.md
  - https://www.repl.net/skills/repl-tasks/SKILL.md
  - https://www.repl.net/skills/repl-auto-run/SKILL.md
- `repl init` and `repl sync` always use the canonical AGENTS.md document and install the helper script from its published source.
- Authoritative documents: the five files AGENTS.md, .replworks/PRODUCT_SPEC.md, .replworks/TECH_STACK.md, .replworks/ARCHITECTURE.md, .replworks/TASKS.md.
- Task: an entry in TASKS.md that has a task ID and a completion state.
- Task ID: the identifier of a task.
- Completion state: complete or incomplete, as recorded in TASKS.md.
- Newly complete task: a task whose completion state is complete in the working tree and is incomplete or absent in TASKS.md on the base branch.
- Base branch: the git branch against which the working tree is compared. The default is main.
- UNVERIFIED mark: the text [UNVERIFIED] within a heading line of .replworks/PRODUCT_SPEC.md, .replworks/TECH_STACK.md, or .replworks/ARCHITECTURE.md in the working tree.
- Marked section: the heading line that holds an UNVERIFIED mark and every following line up to, but not including, the next heading line outside a fenced code block that starts with no more `#` characters than it, or the end of the text.
- Marked section title: the text of the heading line that holds an UNVERIFIED mark, after its leading `#` characters, with every [UNVERIFIED] removed, each run of spaces or tabs replaced by one space, and the rest trimmed.
- Mark in scope of a task: an UNVERIFIED mark for which the task's definition excerpt either (a) references an identifier whose first definition line lies in the mark's marked section, or (b) contains, outside any fenced code block, a line that contains both the file name of the mark's document (for example `PRODUCT_SPEC.md`) and a non-empty marked section title.
- Violation: a failed result of one rule in FR-013 through FR-017, FR-055, FR-056, and FR-086 through FR-088.
- Fenced code block: a run of lines that opens with a line of three or more backticks or tildes and closes with a line of the same character in at least the same count. An unclosed fenced code block extends to the end of the text.
- Block opening line: a line outside any fenced code block whose entire content is either `<name>` or `<!-- BEGIN:name -->`, with no indentation and no other text. In `<name>`, name starts with a letter and contains only letters, digits, `_`, and `-`. In `<!-- BEGIN:name -->`, name starts with a letter or digit and contains only letters, digits, `_`, `.`, and `-`. A line whose content also appears as a block opening line in the canonical AGENTS.md is not a block opening line.
- Block closing line: a line outside any fenced code block whose entire content is `</name>` for an opening line `<name>`, or `<!-- END:name -->` for an opening line `<!-- BEGIN:name -->`, with the same name, no indentation, and no other text.
- Preserved block: the lines of AGENTS.md from a block opening line through the first following block closing line for the same name, inclusive. Lines between them are not examined for further opening lines.
- Identifier: a text of one of these forms: `T-` followed by one or more ASCII digits (task); `FR-`, `EL-`, `ERR-`, `AC-`, or `UF-` followed by exactly three ASCII digits; `SCR-` followed by exactly three ASCII digits and at most one ASCII uppercase letter (screen); `C` followed by one or more ASCII digits (component); `AR-` followed by one or more ASCII digits (architectural rule).
- Defining document: TASKS.md for T identifiers; PRODUCT_SPEC.md for FR, EL, ERR, AC, UF, and SCR identifiers; ARCHITECTURE.md for C and AR identifiers.
- Definition line: a line outside any fenced code block in the defining document that is, for a T identifier, a task entry whose task ID equals the identifier; for an FR, EL, ERR, AC, or AR identifier, a line that starts with zero or more spaces or tabs followed by `- <identifier>: `; for a UF identifier, a line that starts with zero or more spaces or tabs followed by `- <identifier>` and then `: ` or a space; for a C identifier, a line that starts with `### <identifier>. `; for an SCR identifier, a line that starts with `### <identifier> `.
- Definition excerpt: for a C or SCR identifier, the definition line and every following line up to, but not including, the next line outside a fenced code block that starts with one to three `#` characters followed by a space, or the end of the text, without trailing empty lines; for any other identifier, the definition line and every immediately following line that is indented more than the definition line (starts with more spaces or tabs than it). When an identifier has more than one definition line, the first one is used. The excerpt keeps each line's text exactly.
- Section reference: in a line of the task excerpt printed by repl next or repl task that contains `ARCHITECTURE.md`, a text in double quotes after it that equals, after trimming, the title of a heading of level 2 or 3 in ARCHITECTURE.md. Its excerpt is that heading line and every following line up to, but not including, the next heading of level 1 to 3 outside a fenced code block, without trailing empty lines.
- Malformed definition line: a line outside any fenced code block in PRODUCT_SPEC.md or ARCHITECTURE.md that is not a definition line and either (a) starts with one to six `#` characters, one or more spaces, optionally `**` or a backtick, and then an identifier that the document defines, with no ASCII letter, digit, or `-` immediately after it; or (b) starts with zero or more spaces or tabs, optionally `-`, `*`, or `+` followed by one or more spaces, optionally `**` or a backtick, then an identifier that the document defines, optionally `**` or a backtick, and then `:` or `.`.
- Reference: an occurrence of an identifier outside any fenced code block, with no ASCII letter, digit, or `-` immediately before or after it. The text `<A> through <B>` or `<A> to <B>`, where A and B are identifiers of the same form and the number of A is lower than the number of B, also references every identifier of that form whose number lies between them and that has a definition line.
- Next task: the first incomplete task in TASKS.md order.
- Expected AGENTS.md: the canonical AGENTS.md content when AGENTS.md contains no preserved block. Otherwise the canonical AGENTS.md content, ending with a line break, followed by each preserved block in its AGENTS.md order, each preceded by one empty line and followed by a line break.

## Outputs

- Text lines printed by commands.
- One JSON object printed by a command when EL-007 is given.
- Exit code of each command.
- AGENTS.md file and .replworks/ directory created by repl init.
- `.replworks/scripts/ask-human.sh` created or replaced by init and sync.
- `.replworks/docs/IDEAS.md` and `.replworks/docs/PITCHING_SCRIPT.md` created empty by init when absent.
- AGENTS.md file replaced by repl sync with the expected AGENTS.md.
- `.claude/skills/<name>/SKILL.md` created or replaced by repl skills sync.

## Constraints

- None stated.

## External Systems

- https://www.repl.net/documents/agents.md
  - Relied behavior: serves the canonical AGENTS.md content used by init, sync, and check.
- https://www.repl.net/scripts/ask-human.sh
  - Relied behavior: serves the exact script content installed by init and sync.
- https://www.repl.net/skills/repl-product-spec/SKILL.md
  - Relied behavior: serves the verbatim skill file installed by skills sync for repl-product-spec.
- https://www.repl.net/skills/repl-tech-stack/SKILL.md
  - Relied behavior: serves the verbatim skill file installed by skills sync for repl-tech-stack.
- https://www.repl.net/skills/repl-architecture/SKILL.md
  - Relied behavior: serves the verbatim skill file installed by skills sync for repl-architecture.
- https://www.repl.net/skills/repl-tasks/SKILL.md
  - Relied behavior: serves the verbatim skill file installed by skills sync for repl-tasks.
- https://www.repl.net/skills/repl-auto-run/SKILL.md
  - Relied behavior: serves the verbatim skill file installed by skills sync for repl-auto-run.
- Git repository of the project directory
  - Relied behavior: provides the content of TASKS.md on the base branch.

## User Interface

- Surface: command line.
- Platforms: macOS, Linux, and Windows.
- Screens: None.

### Commands

- EL-001: repl init
  - Purpose: create AGENTS.md, the .replworks/ directory, the four authoritative documents, and the two human-edited documents under .replworks/ in the project directory.
  - Input: none.
  - Output: one line per created, skipped, or replaced item, each containing the item path.
  - Exit: 0 on completion, 2 on execution error.
- EL-002: repl status
  - Purpose: show task progress.
  - Input: none.
  - Output: the number of complete tasks, the total number of tasks, and the task ID of the first incomplete task in TASKS.md order or an indication that no incomplete task exists.
  - Exit: 0 on success, 2 on execution error.
- EL-003: repl check
  - Purpose: verify the project against the rules in FR-013 through FR-017, FR-055, and FR-056.
  - Input: option EL-004.
  - Output: one line per violation, containing the rule identifier, the file path, and a message. One line per execution error.
  - Exit: 0 when no violation and no execution error exist, 1 when at least one violation exists and no execution error exists, 2 when at least one execution error exists.
- EL-004: option --base <branch> of repl check
  - Purpose: set the base branch.
  - Input: a git branch name.
  - Output: none.
  - Exit: not applicable.
- EL-005: repl sync
  - Purpose: replace AGENTS.md with the expected AGENTS.md.
  - Input: none.
  - Output: an indication that AGENTS.md is up to date or a line-by-line difference, plus the helper script's created or replaced state.
  - Exit: 0 on completion, 2 on execution error.
- EL-006: repl skills sync
  - Purpose: create or update the five Agent Skills in the project directory.
  - Input: none.
  - Output: one line per skill, containing the skill name, the file path relative to the project directory, and whether the skill file was created, replaced, or is already up to date; one line per execution error.
  - Exit: 0 on completion, 2 on execution error.
- EL-007: option --json of every command
  - Purpose: print one JSON object instead of text lines.
  - Input: none.
  - Output: one JSON object whose fields are defined in User Interface / JSON Output; the encoding contains no ANSI escape sequences; the object occupies one line. The option has no effect on assistance output (usage help, completion, version information) or on ERR-005 handling.
  - Exit: the same code the command would exit with text lines.
- EL-008: repl next
  - Purpose: show the next task and the definitions of the identifiers it references.
  - Input: none.
  - Output: the definition excerpt of the next task, or an indication that no incomplete task exists; then the definition excerpt of each identifier referenced in the next task's excerpt, other than the next task itself; then the excerpt of each section reference; then one line per referenced identifier that has no definition line; one line per execution error.
  - Exit: 0 on completion, 2 on execution error.
- EL-009: repl show <identifier>...
  - Purpose: show the definitions of the given identifiers.
  - Input: one or more identifiers.
  - Output: the definition excerpt of each given identifier, in the given order; one line per given identifier that has no definition line; one line per execution error.
  - Exit: 0 when every identifier has a definition line and no execution error exists, 1 when at least one identifier has no definition line and no execution error exists, 2 when at least one execution error exists.
- EL-010: repl task <task ID>
  - Purpose: show a given task and the definitions of the identifiers it references.
  - Input: one task ID.
  - Output: the definition excerpt of the given task; then the definition excerpt of each identifier referenced in the task's excerpt, other than the task itself; then the excerpt of each section reference; then one line per referenced identifier that has no definition line; one line per execution error. When the task ID has no definition line, one line containing it instead of the excerpts.
  - Exit: 0 when the task has a definition line and no execution error exists, 1 when the task has no definition line and no execution error exists, 2 when at least one execution error exists.

### JSON Output

Common rules:

- When EL-007 is given, a command prints one JSON object instead of text lines.
- The object occupies one line.
- The object contains no ANSI escape sequences.
- The `errors` field contains the same message text as the human-readable error lines, without the `repl: ` prefix, in the same order.
- Unknown command or option handling (ERR-005) and assistance output are unchanged by EL-007.
- The object contains only the fields defined below. Fields with no value are omitted unless a field's definition says otherwise.

Objects per command:

- repl status: `{"complete": <integer>, "total": <integer>, "first_incomplete": <string | null>, "errors": [<string>, ...]}`
- repl check: `{"violations": [{"rule": <string>, "path": <string>, "message": <string>}, ...], "errors": [<string>, ...]}` — violations are in the fixed rule order and each message contains the rule-specific required content; errors are in gathering order.
- repl init: `{"items": [{"path": <string>, "state": "created" | "skipped" | "replaced" | "deleted"}, ...], "errors": [<string>, ...]}` — items are in the processing order defined in ARCHITECTURE.md.
- repl sync: `{"up_to_date": <boolean>, "diff": [{"kind": "added" | "removed", "line": <string>}, ...], "script": {"path": <string>, "state": "created" | "replaced"} | null, "errors": [<string>, ...]}` — `script` is null when the script step was not reached or its outcome is unknown; diff entries are in the same order as the human difference output.
- repl skills sync: `{"items": [{"name": <string>, "path": <string>, "state": "created" | "replaced" | "up to date"}, ...], "errors": [<string>, ...]}` — items are in the fixed skill order.
- repl next: `{"task": <definition> | null, "definitions": [<definition>, ...], "missing": [<string>, ...], "errors": [<string>, ...]}` — `task` is null when no incomplete task exists or TASKS.md cannot be read; definitions and missing identifiers are in the order of their first reference in the task excerpt.
- repl show: `{"definitions": [<definition>, ...], "missing": [<string>, ...], "errors": [<string>, ...]}` — definitions and missing identifiers are in the given order.
- repl task: `{"task": <definition> | null, "definitions": [<definition>, ...], "missing": [<string>, ...], "errors": [<string>, ...]}` — `task` is null when the task has no definition line or TASKS.md cannot be read; `missing` then contains the task ID; definitions and missing identifiers are otherwise in the order of their first reference in the task excerpt.
- `<definition>`: `{"id": <string>, "path": <string>, "line": <integer>, "text": <string>}` — `path` is the defining document relative to the project directory, `line` is the 1-based number of the definition line, and `text` is the definition excerpt with lines joined by a line feed and no trailing line break.

### Rule Identifiers

- documents-exist
- task-ids-unchanged
- single-task-completion
- no-unverified
- agents-canonical
- duplicate-definition
- unresolved-reference
- tasks-recognized
- task-entry-form
- definition-form

## Functional Requirements

### init

- FR-001: repl init MUST create AGENTS.md with the content of `https://www.repl.net/documents/agents.md` when AGENTS.md does not exist, without prompting for a selection.
- FR-002: repl init MUST create the .replworks/ directory in the project directory when it does not exist.
- FR-003: repl init MUST NOT modify an existing file except that it MUST replace `.replworks/scripts/ask-human.sh` with the exact published response and ensure that it has execute permission as defined in FR-041.
- FR-004: repl init MUST NOT create any file or directory other than AGENTS.md, .replworks/, the four documents defined in FR-036, `.replworks/scripts/ask-human.sh` plus its parent directory, and the files and directory defined in FR-043.
- FR-005: repl init MUST print the path of each item it created.
- FR-006: repl init MUST print the path of each item it skipped because the item already exists.
- FR-007: repl init MUST exit with code 0 when it completes, including when it skipped items.
- FR-036: repl init MUST create .replworks/PRODUCT_SPEC.md, .replworks/TECH_STACK.md, .replworks/ARCHITECTURE.md, and .replworks/TASKS.md as empty files when they do not exist.
- FR-037: repl init MUST create `.replworks/scripts/ask-human.sh` from the exact response text at `https://www.repl.net/scripts/ask-human.sh` when the file does not exist, and MUST replace the content of an existing file with that response while ensuring that it has execute permission as defined in FR-041.
- FR-038: repl init MUST NOT prompt for a canonical document selection.
- FR-043: repl init MUST create `.replworks/docs/` when it does not exist and create empty `.replworks/docs/IDEAS.md` and `.replworks/docs/PITCHING_SCRIPT.md` files when they do not exist. Existing entries MUST be skipped and left unchanged.
- FR-044: After either human-edited document exists, no repl-cli command MUST modify or delete it.

### status

- FR-008: repl status MUST print the number of complete tasks.
- FR-009: repl status MUST print the total number of tasks.
- FR-010: repl status MUST print the task ID of the first incomplete task in TASKS.md order.
- FR-011: repl status MUST print an indication that no incomplete task exists when every task is complete.
- FR-012: repl status MUST NOT modify any file.

### check

- FR-013: repl check MUST report a violation of rule documents-exist for each authoritative document that does not exist.
- FR-014: repl check MUST report a violation of rule task-ids-unchanged for each task ID that exists in TASKS.md on the base branch and does not exist in TASKS.md in the working tree.
- FR-015: repl check MUST report a violation of rule single-task-completion when the working tree contains more than one newly complete task.
- FR-016: repl check MUST report a violation of rule no-unverified for each UNVERIFIED mark in scope of at least one newly complete task. The message MUST contain the line number of the mark and the task ID of the first such task in TASKS.md order.
- FR-017: repl check MUST report a violation of rule agents-canonical when the content of AGENTS.md differs from the expected AGENTS.md, or when AGENTS.md contains a block opening line without a following block closing line for the same name. In the second case the message MUST contain the line number of that opening line.
- FR-018: repl check MUST print each violation on its own line containing the rule identifier, the file path, and a message.
- FR-019: repl check MUST NOT modify any file.
- FR-020: repl check MUST use main as the base branch when EL-004 is not given.
- FR-021: repl check MUST use the branch given by EL-004 as the base branch when EL-004 is given.
- FR-022: repl check MUST treat the base branch as having no tasks when TASKS.md does not exist on the base branch.
- FR-023: repl check MUST NOT evaluate rules task-ids-unchanged, single-task-completion, and no-unverified when TASKS.md does not exist in the working tree.
- FR-024: repl check MUST exit with code 0 when no violation and no execution error exist.
- FR-025: repl check MUST exit with code 1 when at least one violation exists and no execution error exists.
- FR-026: repl check MUST exit with code 2 when at least one execution error exists, regardless of violations.
- FR-055: repl check MUST report a violation of rule duplicate-definition for each identifier defined more than once in its defining document, namely each FR, EL, ERR, AC, UF, or SCR identifier defined by two or more lines in PRODUCT_SPEC.md, each C identifier defined by two or more lines in ARCHITECTURE.md, and each T identifier defined by two or more task entries in TASKS.md. Each violation's message MUST contain the identifier and the line numbers of its definitions. repl check MUST NOT evaluate rule duplicate-definition for a document that is absent or unreadable in the working tree.
- FR-056: repl check MUST report a violation of rule unresolved-reference for each identifier of the forms FR, EL, ERR, AC, UF, SCR, or C that appears in TASKS.md and has no definition in its defining document, namely PRODUCT_SPEC.md for FR, EL, ERR, AC, UF, and SCR identifiers, and ARCHITECTURE.md for C identifiers. Each violation's message MUST contain the identifier and the line number of its first appearance. repl check MUST NOT evaluate rule unresolved-reference when TASKS.md does not exist in the working tree. When PRODUCT_SPEC.md is absent or unreadable, repl check MUST NOT report violations for FR, EL, ERR, AC, UF, and SCR identifiers. When ARCHITECTURE.md is absent or unreadable, repl check MUST NOT report violations for C identifiers.
- FR-086: repl check MUST report a violation of rule tasks-recognized when TASKS.md exists in the working tree and contains no task. The violation's path MUST be TASKS.md.
- FR-087: repl check MUST report a violation of rule task-entry-form for each line of TASKS.md outside a fenced code block that starts with `-`, `*`, or `+`, then zero or more spaces, then `[`, and is not a task, and for each task whose task ID is not a T identifier. Each violation's message MUST contain the line number. repl check MUST NOT evaluate rule task-entry-form when TASKS.md is absent or unreadable in the working tree.
- FR-088: repl check MUST report a violation of rule definition-form for each malformed definition line in PRODUCT_SPEC.md and ARCHITECTURE.md. Each violation's message MUST contain the identifier and the line number. repl check MUST NOT evaluate rule definition-form for a document that is absent or unreadable in the working tree.

### sync

- FR-027: repl sync MUST use `https://www.repl.net/documents/agents.md` as its canonical content without prompting for a selection.
- FR-028: repl sync MUST NOT modify AGENTS.md when its content is identical to the expected AGENTS.md.
- FR-029: repl sync MUST print an indication that AGENTS.md is up to date when its content is identical to the expected AGENTS.md.
- FR-030: repl sync MUST print the line-by-line difference between the local AGENTS.md and the expected AGENTS.md when the contents differ.
- FR-031: repl sync MUST replace the content of AGENTS.md with the expected AGENTS.md when the contents differ.
- FR-045: repl sync MUST keep the content of every preserved block byte for byte.
- FR-039: repl sync MUST create or replace `.replworks/scripts/ask-human.sh` with the exact published script response on every invocation.
- FR-040: repl sync MUST replace an existing helper script with the exact published script response, even when AGENTS.md is already up to date.
- FR-041: On a platform that has file execute permission, the helper script installed by repl init MUST have execute permission whether it is created or replaced. On Windows, which has no file execute permission, this requirement does not apply.
- FR-042: On a platform that has file execute permission, the helper script installed by repl sync MUST have execute permission whether it is created or replaced. On Windows, which has no file execute permission, this requirement does not apply.
- FR-035: repl sync MUST render removed difference lines in red and added difference lines in green when its output is a terminal, and MUST render plain difference lines otherwise.

### skills sync

- FR-046: repl skills sync MUST download the skill file for each of the five skills from its published URL and store it byte for byte at `.claude/skills/<name>/SKILL.md`, creating parent directories as needed.
- FR-047: repl skills sync MUST obtain all five skill files before writing any of them.
- FR-048: repl skills sync MUST NOT modify a skill file whose content is identical to the downloaded bytes.
- FR-049: repl skills sync MUST print one line per skill, containing the skill name, the file path relative to the project directory, and whether the skill was created, replaced, or is already up to date.
- FR-050: repl skills sync MUST stop at the first write failure and report an execution error; skills installed before the failure remain and are reported.
- FR-051: repl skills sync MUST NOT access any network resource other than the five skill URLs.
- FR-052: repl skills sync MUST NOT write any file other than the five skill files and their parent directories.

### next

- FR-064: repl next MUST print the definition excerpt of the next task.
- FR-065: repl next MUST print an indication that no incomplete task exists when every task is complete or TASKS.md contains no task.
- FR-066: repl next MUST print, after the task excerpt, the definition excerpt of each distinct identifier referenced in the next task's excerpt, except the next task's own identifier, in the order of first reference.
- FR-067: repl next MUST print one line per distinct referenced identifier that has no definition line, containing that identifier. Such an identifier MUST NOT change the exit code.
- FR-068: When a defining document is absent, repl next MUST treat every identifier it defines as having no definition line. When a defining document other than TASKS.md cannot be read, repl next MUST report one execution error for that document and MUST NOT report its identifiers as having no definition line.
- FR-069: repl next MUST NOT modify any file.

### show

- FR-070: repl show MUST print the definition excerpt of each given identifier, in the given order. An identifier given more than once MUST be printed once, at its first position.
- FR-071: repl show MUST print one line per given identifier that has no definition line, containing that identifier.
- FR-072: When a defining document is absent, repl show MUST treat every identifier it defines as having no definition line. When a defining document cannot be read, repl show MUST report one execution error for that document and MUST NOT report its identifiers as having no definition line.
- FR-073: repl show MUST read only the defining documents of the given identifiers.
- FR-074: repl show MUST exit with code 0 when every given identifier has a definition line and no execution error exists, 1 when at least one given identifier has no definition line and no execution error exists, and 2 when at least one execution error exists.
- FR-075: repl show MUST NOT modify any file.

### task

- FR-079: repl task MUST print the definition excerpt of the given task, whatever its completion state.
- FR-080: repl task MUST print, after the task excerpt, the definition excerpt of each distinct identifier referenced in the task's excerpt, except the task's own identifier, in the order of first reference, and then the excerpt of each distinct section reference, as repl next does (FR-066, FR-078).
- FR-081: repl task MUST print one line per distinct referenced identifier that has no definition line, containing that identifier. Such an identifier MUST NOT change the exit code.
- FR-082: When the given task ID has no definition line, repl task MUST print one line containing that task ID, MUST NOT read any other document, and MUST exit with code 1.
- FR-083: When a defining document is absent, repl task MUST treat every identifier it defines as having no definition line. When a defining document other than TASKS.md cannot be read, repl task MUST report one execution error for that document and MUST NOT report its identifiers as having no definition line.
- FR-084: repl task MUST NOT modify any file.
- FR-085: When repl task is given --json, it MUST print {"task": <definition> | null, "definitions": [...], "missing": [...], "errors": [...]} as defined in User Interface / JSON Output.

### all commands

- FR-032: Every command MUST operate only on the project directory.
- FR-033: repl-cli MUST NOT access any network resource other than the canonical AGENTS.md document, the helper script, and the five skill URLs. Each command MUST request only the addresses its function requires: init and sync request the canonical AGENTS.md document and the helper script URL; check requests only the canonical AGENTS.md document; skills sync requests only the five skill URLs; status, next, show, and task request none.
- FR-034: Only repl init, repl sync, and repl skills sync MUST write files.
- FR-053: Every command other than repl skills sync MUST NOT create, modify, or delete anything under `.claude/`.
- FR-054: repl skills sync MUST NOT create, modify, or delete anything under `.claude/` other than the five skill files and their parent directories.
- FR-057: Every command MUST support the option --json. When given, a command MUST print one JSON object to stdout instead of text lines, MUST NOT emit ANSI escape sequences, and MUST exit with the same code it would exit with text lines. The object MUST contain only the fields defined in User Interface / JSON Output.
- FR-058: When repl status is given --json, it MUST print {"complete": n, "total": m, "first_incomplete": "ID" | null, "errors": [...]}; first_incomplete is null when every task is complete; total may be 0.
- FR-059: When repl check is given --json, it MUST print {"violations": [{"rule": ..., "path": ..., "message": ...}, ...], "errors": [...]}; violations in the fixed rule order and errors in gathering order.
- FR-060: When repl init is given --json, it MUST print {"items": [{"path": ..., "state": "created" | "skipped" | "replaced" | "deleted"}, ...], "errors": [...]}; items in the processing order.
- FR-061: When repl sync is given --json, it MUST print {"up_to_date": bool, "diff": [{"kind": "added" | "removed", "line": ...}, ...], "script": {"path": ..., "state": "created" | "replaced"} | null, "errors": [...]}; diff entries in the same order as the human difference output.
- FR-062: When repl skills sync is given --json, it MUST print {"items": [{"name": ..., "path": ..., "state": "created" | "replaced" | "up to date"}, ...], "errors": [...]}; items in the fixed skill order.
- FR-063: The option --json MUST NOT change the exit code of any command, and MUST NOT change assistance output or ERR-005 handling.
- FR-076: When repl next is given --json, it MUST print {"task": <definition> | null, "definitions": [...], "missing": [...], "errors": [...]} as defined in User Interface / JSON Output.
- FR-077: When repl show is given --json, it MUST print {"definitions": [...], "missing": [...], "errors": [...]} as defined in User Interface / JSON Output.
- FR-078: repl next MUST print, after the identifier excerpts, the excerpt of each distinct section reference in the next task's excerpt, in the order of first reference, with the id `ARCHITECTURE.md "<title>"`. A quoted text that matches no heading MUST NOT be printed or reported as missing.

## User Flows

- Flow 1: the user runs repl init in an empty directory -> AGENTS.md contains the canonical document, the helper script is installed, and .replworks/ exists -> the user runs repl check.
- Flow 2: the user runs repl status -> the user reads the number of complete tasks and the next task ID.
- Flow 3: the user runs repl check in a continuous integration job -> the job fails when the exit code is not 0.
- Flow 4: the user runs repl sync -> the user reads the difference -> AGENTS.md equals the expected AGENTS.md and the helper script matches its published source.
- Flow 5: the user runs repl skills sync -> the user reads one line per skill -> the five skill files exist under .claude/skills/ and match their published sources.
- Flow 6: an agent runs repl next --json, or repl task <task ID> --json for a task named by the human -> the agent reads the next task and the definitions it references -> the agent runs repl show for any further identifier it needs.

## Error Conditions

- ERR-001: The canonical AGENTS.md cannot be obtained.
  - repl init MUST NOT create or modify any file.
  - repl init MUST print an error line.
  - repl init MUST exit with code 2.
  - repl sync MUST NOT modify any file.
  - repl sync MUST print an error line.
  - repl sync MUST exit with code 2.
  - repl check MUST NOT evaluate rule agents-canonical.
  - repl check MUST print an error line.
  - repl check MUST evaluate the other rules.
  - repl check MUST exit with code 2.
- ERR-002: The project directory is not a git repository, or the base branch does not exist.
  - repl check MUST NOT evaluate rules task-ids-unchanged, single-task-completion, and no-unverified.
  - repl check MUST print an error line.
  - repl check MUST evaluate rules documents-exist and agents-canonical.
  - repl check MUST exit with code 2.
- ERR-003: TASKS.md does not exist in the working tree when repl status runs.
  - repl status MUST print an error line.
  - repl status MUST exit with code 2.
- ERR-004: AGENTS.md does not exist when repl sync runs.
  - repl sync MUST NOT create any file.
  - repl sync MUST print an error line.
  - repl sync MUST exit with code 2.
- ERR-005: An unknown command or an unknown option is given.
  - repl-cli MUST NOT modify any file.
  - repl-cli MUST print an error line.
  - repl-cli MUST exit with code 2.
- ERR-006: Reserved; init does not read interactive input.
- ERR-007: Reserved; sync does not read interactive input.
- ERR-008: AGENTS.md contains a block opening line without a following block closing line for the same name when repl sync runs.
  - repl sync MUST NOT modify any file.
  - repl sync MUST print an error line containing the line number of that opening line.
  - repl sync MUST exit with code 2.
- ERR-009: A skill file cannot be obtained from its published URL when repl skills sync runs.
  - repl skills sync MUST NOT create or modify any file.
  - repl skills sync MUST print an error line per skill that could not be obtained.
  - repl skills sync MUST exit with code 2.
- ERR-010: A skill file cannot be written when repl skills sync runs.
  - repl skills sync MUST report the skills that were installed before the failure.
  - repl skills sync MUST print an error line.
  - repl skills sync MUST exit with code 2.
- ERR-011: TASKS.md does not exist in the working tree, or cannot be read, when repl next or repl task runs.
  - repl next or repl task MUST print an error line.
  - repl next or repl task MUST NOT read any other document.
  - repl next or repl task MUST exit with code 2.
- ERR-012: repl show is given no argument, or an argument that is not an identifier.
  - With no identifier among the arguments, repl show MUST NOT read any file.
  - With at least one identifier among the arguments, repl show MUST still print the excerpts and missing lines of those identifiers.
  - repl show MUST print an error line naming each argument that is not an identifier, or stating that an identifier is required.
  - repl show MUST exit with code 2.
- ERR-013: repl task is given no argument, more than one argument, or an argument that is not a task ID.
  - repl task MUST NOT read any file.
  - repl task MUST print an error line naming the invalid argument, or stating that one task ID is required.
  - repl task MUST exit with code 2.

## Non-Goals

- repl-cli MUST NOT execute AI models.
- repl-cli MUST NOT store runtime state or project state.
- repl-cli MUST NOT verify browser tests for graphical-interface tasks.
- repl skills sync MUST NOT execute the skills it installs.

## Acceptance Criteria

- AC-001: Given an empty directory, when repl init runs without input, then AGENTS.md exists with the canonical document's exact content, the .replworks/ directory exists, and the exit code is 0. (FR-001, FR-002, FR-005, FR-007, EL-001)
- AC-002: Given a directory with an existing AGENTS.md, when repl init runs, then the content of AGENTS.md is unchanged, the output contains the AGENTS.md path as skipped, and the exit code is 0. (FR-003, FR-006, FR-007, EL-001)
- AC-003: Given an empty directory, when repl init runs, then no file or directory other than AGENTS.md, .replworks/, and the four documents defined in FR-036 exists. (FR-004, EL-001)
- AC-004: Given a TASKS.md with 5 tasks of which 2 are complete, when repl status runs, then the output contains 2, 5, and the task ID of the first incomplete task, and the exit code is 0. (FR-008, FR-009, FR-010, EL-002)
- AC-005: Given a TASKS.md in which every task is complete, when repl status runs, then the output contains an indication that no incomplete task exists. (FR-011, EL-002)
- AC-006: Given a project directory, when repl status runs, then no file is modified. (FR-012, EL-002)
- AC-007: Given a project directory without .replworks/PRODUCT_SPEC.md, when repl check runs, then one line reports rule documents-exist with the path of that file. (FR-013, FR-018, EL-003)
- AC-008: Given a TASKS.md in which a task ID that exists on the base branch is absent, when repl check runs, then one line reports rule task-ids-unchanged with that task ID. (FR-014, EL-003)
- AC-009: Given a working tree in which two tasks are newly complete, when repl check runs, then one line reports rule single-task-completion. (FR-015, EL-003)
- AC-010: Given a working tree in which one task is newly complete, its excerpt references FR-001, and an UNVERIFIED mark is on the heading of the section that defines FR-001, when repl check runs, then one line reports rule no-unverified for that mark, and the message contains the mark's line number and the task ID. (FR-016, EL-003)
- AC-011: Given a working tree in which no task is newly complete and one UNVERIFIED mark exists, when repl check runs, then no line reports rule no-unverified. (FR-016, EL-003)
- AC-012: Given an AGENTS.md that differs from the expected AGENTS.md, when repl check runs, then one line reports rule agents-canonical. (FR-017, EL-003)
- AC-013: Given a project that violates no rule, when repl check runs, then the exit code is 0. (FR-024, EL-003)
- AC-014: Given a project that violates at least one rule and has no execution error, when repl check runs, then the exit code is 1. (FR-025, EL-003)
- AC-015: Given no EL-004 option, when repl check runs, then the comparison uses the branch main. (FR-020, EL-003)
- AC-016: Given EL-004 with the branch name dev, when repl check runs, then the comparison uses the branch dev. (FR-021, EL-004)
- AC-017: Given a TASKS.md that does not exist on the base branch, when repl check runs, then every complete task in the working tree is a newly complete task. (FR-022, EL-003)
- AC-018: Given a project directory without TASKS.md, when repl check runs, then no line reports rules task-ids-unchanged, single-task-completion, or no-unverified. (FR-023, EL-003)
- AC-019: Given a project directory, when repl check runs, then no file is modified. (FR-019, EL-003)
- AC-020: Given an AGENTS.md identical to the expected AGENTS.md, when repl sync runs, then AGENTS.md is unmodified, the output indicates that it is up to date, the helper script is replaced with the live source, and the exit code is 0. (FR-027 through FR-031, FR-039, FR-040, EL-005)
- AC-021: Given an AGENTS.md that differs from the expected AGENTS.md, when repl sync runs, then the output contains the line-by-line difference, AGENTS.md equals the expected AGENTS.md, the helper script is replaced with the live source, and the exit code is 0. (FR-027, FR-029 through FR-031, FR-039, FR-040, EL-005)
- AC-041: Given an empty directory, repl init creates `.replworks/scripts/ask-human.sh` with the exact live script response.
- AC-042: Given an existing helper script, repl init replaces its content with the exact live script response while leaving an existing AGENTS.md unchanged.
- AC-043: Given either identical or differing AGENTS.md content, repl sync replaces an existing helper script with the exact live response and ensures execute permission as defined in FR-042.
- AC-044: Given an existing helper script, repl sync replaces its content even when AGENTS.md is already up to date.
- AC-022: Given that the canonical document or helper script is unreachable, when repl init runs, then no file is created or modified, an error line is printed, and the exit code is 2. (ERR-001, EL-001)
- AC-023: Given that the canonical document or helper script is unreachable, when repl sync runs, then AGENTS.md is unmodified, an error line is printed, and the exit code is 2. (ERR-001, EL-005)
- AC-024: Given that https://www.repl.net/documents/agents.md is unreachable and a violation of rule documents-exist exists, when repl check runs, then the violation is reported, an error line is printed, and the exit code is 2. (ERR-001, FR-026, EL-003)
- AC-025: Given a directory that is not a git repository, when repl check runs, then rules documents-exist and agents-canonical are evaluated, an error line is printed, and the exit code is 2. (ERR-002, EL-003)
- AC-026: Given a base branch that does not exist, when repl check runs, then an error line is printed and the exit code is 2. (ERR-002, EL-003, EL-004)
- AC-027: Given a project directory without TASKS.md, when repl status runs, then an error line is printed and the exit code is 2. (ERR-003, EL-002)
- AC-028: Given a project directory without AGENTS.md, when repl sync runs, then no file is created, an error line is printed, and the exit code is 2. (ERR-004, EL-005)
- AC-029: Given an unknown command, when repl-cli runs, then no file is modified, an error line is printed, and the exit code is 2. (ERR-005)
- AC-030: Given an unknown option, when repl-cli runs, then no file is modified, an error line is printed, and the exit code is 2. (ERR-005)
- AC-031: Given any command, when it runs, then no network request is sent to any address other than the canonical document URL, the helper script URL, and the five skill URLs; init requests the canonical document and the helper script URL; sync requests neither when AGENTS.md is absent and both otherwise; check requests only the canonical document URL; skills sync requests only the five skill URLs; status requests none. (FR-033)
- AC-032: Given repl status or repl check, when it runs, then no file is created, modified, or deleted. (FR-012, FR-019, FR-034)
- AC-033: Given an empty directory, repl init installs the canonical AGENTS.md and helper script without reading stdin, and exits with code 0. (FR-001, FR-002, FR-037, EL-001)
- AC-034: Given any stdin contents, repl init does not prompt or require a selection and completes according to the canonical source results. (FR-001, FR-038, EL-001)
- AC-035: Given init input that is empty or unavailable, repl init still proceeds without reading it. (FR-038, EL-001)
- AC-036: Given an AGENTS.md, repl sync uses the canonical source without reading stdin and completes. (FR-027, EL-005)
- AC-037: Given sync input that is empty or unavailable, repl sync still proceeds without reading it. (FR-027, EL-005)
- AC-038: Given an AGENTS.md that differs from the canonical document, when repl sync writes to a terminal, then removed difference lines contain the red terminal color sequence and added difference lines contain the green terminal color sequence. When output is not a terminal, the difference contains no color sequences. (FR-035, EL-005)
- AC-039: Given an empty directory, when repl init runs without input, then .replworks/PRODUCT_SPEC.md, .replworks/TECH_STACK.md, .replworks/ARCHITECTURE.md, and .replworks/TASKS.md exist with zero bytes, and each is reported as created. (FR-005, FR-036, EL-001)
- AC-040: Given a .replworks/ directory that contains some but not all of the four documents, when repl init runs, then each missing document is created empty, each existing document is unchanged and reported as skipped, and the exit code is 0. (FR-003, FR-006, FR-036, EL-001)
- AC-045: Given a project without `.replworks/docs/`, `repl init` creates the directory and empty `IDEAS.md` and `PITCHING_SCRIPT.md` files, and reports each created path.
- AC-046: Given either human-edited file already exists with content, `repl init` reports it as skipped and preserves its content byte for byte. `repl sync` also leaves both files unchanged.
- AC-047: Given an AGENTS.md that contains non-canonical text and a `<laravel-boost-guidelines>` … `</laravel-boost-guidelines>` block, when repl sync runs, then AGENTS.md equals the canonical content followed by one empty line and that block byte for byte, and the exit code is 0. (FR-031, FR-045, EL-005)
- AC-048: Given an AGENTS.md that contains a `<!-- BEGIN:nextjs-agent-rules -->` … `<!-- END:nextjs-agent-rules -->` block, when repl sync runs, then that block is kept byte for byte after the canonical content. (FR-031, FR-045, EL-005)
- AC-049: Given an AGENTS.md whose `<name>` and `</name>` lines appear only inside a fenced code block, indented, or with other text on the same line, when repl sync runs, then AGENTS.md equals the canonical content. (FR-031, EL-005)
- AC-050: Given an AGENTS.md that equals the expected AGENTS.md, when repl sync runs twice, then AGENTS.md is unmodified and the output indicates that it is up to date both times; when repl check runs, no line reports rule agents-canonical. (FR-017, FR-028, FR-029, EL-003, EL-005)
- AC-051: Given an AGENTS.md with a block opening line on line N and no following block closing line for the same name, when repl sync runs, then no file is modified, an error line containing N is printed, and the exit code is 2; when repl check runs, one line reports rule agents-canonical with N in its message. (FR-017, ERR-008, EL-003, EL-005)
- AC-052: Given an empty project directory, when repl skills sync runs, then `.claude/skills/repl-product-spec/SKILL.md` through `.claude/skills/repl-auto-run/SKILL.md` exist, each byte-identical to its published skill file, one line per skill is printed, and the exit code is 0. (EL-006, FR-046, FR-049)
- AC-053: Given skill files identical to the published bytes, when repl skills sync runs, then no file is created, modified, or deleted, each skill is reported as already up to date, and the exit code is 0. (FR-048, FR-049)
- AC-054: Given one unreachable skill URL, when repl skills sync runs, then no file is created or modified, one error line per unreachable skill is printed, and the exit code is 2. (ERR-009, FR-047)
- AC-055: Given any command other than repl skills sync, when it runs, then no file under `.claude/` is created, modified, or deleted. (FR-053)
- AC-056: Given repl skills sync, when it runs, then the only addresses requested are the five skill URLs. (FR-051)
- AC-057: Given a mix of identical and differing skill files, when repl skills sync runs, then only the differing files are created or replaced and each skill is reported with its outcome. (FR-046, FR-048, FR-049)
- AC-058: Given a PRODUCT_SPEC.md in which FR-001 is defined on two lines, when repl check runs, then one line reports rule duplicate-definition with the path, and the message contains FR-001 and both line numbers. (FR-055, FR-018, EL-003)
- AC-059: Given a TASKS.md containing a reference to AC-999 where PRODUCT_SPEC.md defines no AC-999, when repl check runs, then one line reports rule unresolved-reference with the path, and the message contains AC-999 and the line number of its first appearance. (FR-056, FR-018, EL-003)
- AC-060: Given a TASKS.md containing a reference to C99 where ARCHITECTURE.md has no C99 component, when repl check runs, then one line reports rule unresolved-reference with the path, and the message contains C99. (FR-056, FR-018, EL-003)
- AC-061: Given a project whose documents define each identifier once and whose TASKS.md references only defined identifiers, when repl check runs, then no line reports rules duplicate-definition or unresolved-reference. (FR-055, FR-056, EL-003)
- AC-062: Given an unreadable PRODUCT_SPEC.md, when repl check runs, then duplicate-definition and unresolved-reference do not report violations for that document, one execution error line is printed, and the exit code is 2. (FR-055, FR-056, FR-026, EL-003)
- AC-063: Given no TASKS.md in the working tree, when repl check runs, then no line reports rule unresolved-reference. (FR-023, FR-056, EL-003)
- AC-064: Given at least one duplicate-definition violation and no execution error, when repl check runs, then the exit code is 1. (FR-025, FR-055, EL-003)
- AC-065: Given a TASKS.md with 5 tasks of which 2 are complete and one first incomplete task ID "T-003", when repl status --json runs, then stdout parses as JSON object {"complete": 2, "total": 5, "first_incomplete": "T-003"} and the exit code is 0. (EL-007, FR-058, EL-002)
- AC-066: Given a project that violates rule documents-exist, when repl check --json runs, then stdout parses as {"violations": [{"rule": "documents-exist", "path": ".replworks/TASKS.md", "message": "document does not exist"}], "errors": []} in the fixed rule order and the exit code is 1. (EL-007, FR-059, EL-003)
- AC-067: Given a project that violates no rule, when repl check --json runs, then stdout parses as {"violations": [], "errors": []} and the exit code is 0. (EL-007, FR-059, EL-003)
- AC-068: Given an empty directory, when repl init --json runs, then stdout parses as {"items": [...]} with every created item reported with state "created", and the exit code is 0. (EL-007, FR-060, EL-001)
- AC-069: Given identical skill files, when repl skills sync --json runs, then stdout parses as {"items": [...]} in which every item has state "up to date", and the exit code is 0. (EL-007, FR-062, EL-006)
- AC-070: Given any command, when it is given --json, then the output contains no ANSI escape sequences. (EL-007, FR-057, FR-035)
- AC-071: Given --json, when repl help or repl version runs, then the output is the same as without --json. (EL-007, FR-063)
- AC-072: Given an AGENTS.md that differs from the expected AGENTS.md, when repl sync --json runs, then stdout parses as {"up_to_date": false, "diff": [...], "script": {"path": ".replworks/scripts/ask-human.sh", "state": "created" | "replaced"}} and the exit code is 0. (EL-007, FR-061, EL-005)
- AC-073: Given a TASKS.md whose first incomplete task T-002 has a two-line excerpt that references FR-001 and C3, a PRODUCT_SPEC.md that defines FR-001, and an ARCHITECTURE.md that has a `### C3. ` section, when repl next runs, then the output contains both lines of the T-002 excerpt, the FR-001 excerpt, and the C3 section, in that order, and the exit code is 0. (FR-064, FR-066, EL-008)
- AC-074: Given a TASKS.md in which every task is complete, when repl next runs, then the output contains an indication that no incomplete task exists and the exit code is 0. (FR-065, EL-008)
- AC-075: Given a next task that references AC-999 and a PRODUCT_SPEC.md that defines no AC-999, when repl next runs, then one line contains AC-999 and the exit code is 0. (FR-067, EL-008)
- AC-076: Given a next task whose excerpt contains `AC-010 through AC-012` and a PRODUCT_SPEC.md that defines AC-010, AC-011, and AC-012, when repl next runs, then the output contains the excerpts of all three. (FR-066, EL-008)
- AC-077: Given a next task whose excerpt references FR-001 only inside a fenced code block, when repl next runs, then the output does not contain the FR-001 excerpt. (FR-066, EL-008)
- AC-078: Given a project directory without TASKS.md, when repl next runs, then an error line is printed and the exit code is 2. (ERR-011, EL-008)
- AC-079: Given an unreadable ARCHITECTURE.md and a next task that references C3, when repl next runs, then one execution error line is printed, no line reports C3 as having no definition, and the exit code is 2. (FR-068, EL-008)
- AC-080: Given a PRODUCT_SPEC.md that defines FR-002 with two indented continuation lines, when repl show FR-002 runs, then the output contains the definition line and both continuation lines, does not contain the following unindented line, and the exit code is 0. (FR-070, EL-009)
- AC-081: Given an ARCHITECTURE.md that defines AR-03 and has a `### C2. ` section followed by a `### C3. ` section, when repl show C2 AR-03 runs, then the output contains the C2 section without the C3 heading, then the AR-03 excerpt, and the exit code is 0. (FR-070, EL-009)
- AC-082: Given a PRODUCT_SPEC.md that defines no FR-999, when repl show FR-001 FR-999 runs, then the output contains the FR-001 excerpt and one line containing FR-999, and the exit code is 1. (FR-071, FR-074, EL-009)
- AC-083: Given no argument, or the argument foo, when repl show runs, then no file is read, an error line is printed, and the exit code is 2. (ERR-012, EL-009)
- AC-084: Given a next task that references FR-001 and C3, when repl next --json runs, then stdout parses as {"task": {"id": "T-…", "path": ".replworks/TASKS.md", "line": …, "text": …}, "definitions": [{"id": "FR-001", …}, {"id": "C3", …}], "missing": [], "errors": []} and the exit code is 0. (EL-007, FR-076, EL-008)
- AC-085: Given a PRODUCT_SPEC.md that defines no FR-999, when repl show FR-999 --json runs, then stdout parses as {"definitions": [], "missing": ["FR-999"], "errors": []} and the exit code is 1. (EL-007, FR-077, EL-009)
- AC-086: Given repl next, repl show, or repl task, when it runs, then no file is created, modified, or deleted and no network request is sent. (FR-033, FR-069, FR-075, FR-084)
- AC-087: Given a PRODUCT_SPEC.md with a `### SCR-004 - Detail` section that contains the indented line `    - EL-142: control` followed by a more indented line and then the sibling `    - EL-143: other`, when repl show EL-142 SCR-004 runs, then the output contains the EL-142 line and its more indented line without EL-143, then the SCR-004 section up to the next heading, and the exit code is 0. (FR-070, EL-009)
- AC-088: Given a PRODUCT_SPEC.md that defines `- UF-001 Deploy: steps`, when repl show UF-001 runs, then the output contains that line and the exit code is 0. (FR-070, EL-009)
- AC-089: Given a next task whose line contains `ARCHITECTURE.md "Redeploy", "Unknown"` and an ARCHITECTURE.md with a `### Redeploy` section, when repl next --json runs, then the definitions end with {"id": "ARCHITECTURE.md \"Redeploy\"", …} holding that section, "Unknown" appears nowhere, and the exit code is 0. (FR-078, EL-008)
- AC-090: Given the arguments FR-001 and foo, when repl show runs, then the FR-001 excerpt and an error line naming foo are printed and the exit code is 2. (ERR-012, EL-009)
- AC-091: Given a PRODUCT_SPEC.md that defines EL-142 only on an indented line and a TASKS.md that references EL-142, when repl check runs, then no line reports EL-142 as unresolved. (FR-056, EL-003)
- AC-092: Given a TASKS.md whose complete task T-001 references FR-001 and C3, a PRODUCT_SPEC.md that defines FR-001, and an ARCHITECTURE.md with a `### C3. ` section, when repl task T-001 runs, then the output contains the T-001 excerpt, the FR-001 excerpt, and the C3 section, in that order, and the exit code is 0. (FR-079, FR-080, EL-010)
- AC-093: Given a task that references AC-999 and a PRODUCT_SPEC.md that defines no AC-999, when repl task runs for that task, then one line contains AC-999 and the exit code is 0. (FR-081, EL-010)
- AC-094: Given a TASKS.md that defines no T-999, when repl task T-999 --json runs, then stdout parses as {"task": null, "definitions": [], "missing": ["T-999"], "errors": []}, no other document is read, and the exit code is 1. (FR-082, FR-085, EL-010)
- AC-095: Given no argument, the argument FR-001, or the arguments T-001 T-002, when repl task runs, then no file is read, an error line is printed, and the exit code is 2. (ERR-013, EL-010)
- AC-096: Given an unreadable ARCHITECTURE.md and a task that references C3, when repl task runs for that task, then one execution error line is printed, no line reports C3 as having no definition, and the exit code is 2. (FR-083, EL-010)
- AC-097: Given a TASKS.md that contains no task, when repl check runs, then one line reports rule tasks-recognized with the path of TASKS.md and the exit code is 1. (FR-086, FR-025, EL-003)
- AC-098: Given a TASKS.md containing the line `- [x]T-001 Build` on line N, when repl check runs, then one line reports rule task-entry-form with N in its message. (FR-087, EL-003)
- AC-099: Given a TASKS.md containing the task `- [ ] TASK-1 Build` on line N, when repl check runs, then one line reports rule task-entry-form with N in its message. (FR-087, EL-003)
- AC-100: Given a PRODUCT_SPEC.md containing `- **FR-001**: text` on line N, when repl check runs, then one line reports rule definition-form, and the message contains FR-001 and N. (FR-088, EL-003)
- AC-101: Given an ARCHITECTURE.md containing `## C3 Rule Evaluator` on line N, when repl check runs, then one line reports rule definition-form, and the message contains C3 and N. (FR-088, EL-003)
- AC-102: Given a project whose documents use only definition lines and task entries, when repl check runs, then no line reports rules tasks-recognized, task-entry-form, or definition-form. (FR-086, FR-087, FR-088, EL-003)
- AC-103: Given a working tree in which one task is newly complete and one UNVERIFIED mark exists in a section the task neither references by identifier nor names, when repl check runs, then no line reports rule no-unverified. (FR-016, EL-003)
- AC-104: Given a working tree in which one task is newly complete and its excerpt contains a line with `TECH_STACK.md` and the title of a TECH_STACK.md heading that holds an UNVERIFIED mark, when repl check runs, then one line reports rule no-unverified for that mark. (FR-016, EL-003)
- AC-105: Given a next task whose excerpt contains `AC-010 to AC-012` and a PRODUCT_SPEC.md that defines AC-010, AC-011, and AC-012, when repl next runs, then the output contains the excerpts of all three. (FR-066, EL-008)
- AC-106: Given a TASKS.md in which task T-001 appears on two task entries, when repl check runs, then one line reports rule duplicate-definition with the path of TASKS.md, and the message contains T-001 and both line numbers. (FR-055, EL-003)
