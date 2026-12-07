# Contributing

**English** | [Русский](CONTRIBUTING.md)

Code of conduct: [CODE_OF_CONDUCT.en.md](CODE_OF_CONDUCT.en.md). Report a vulnerability privately, as described in [SECURITY.en.md](SECURITY.en.md), not in an issue. Questions and ideas go to Discussions.

## Getting started

Requires Go 1.26+.

```sh
git clone https://github.com/Windemiatrix/go-libs
cd go-libs
make help            # list the commands
make test            # every check, as in CI (on macOS)
make mod vet cover   # on Linux: what the Linux CI job runs
```

## How a change gets in

The path is the same for everyone: the maintainer, external contributors (from a fork branch) and Dependabot. AI agents have separate rules in [AGENTS.en.md](AGENTS.en.md).

1. Branch from an up-to-date `main`: `<type>/<topic>`, for example `feat/schema-photos12`, `fix/template-parser`. Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`.
2. Test first, then code (TDD): a test that fails for the right reason, then the code that makes it pass. A bug fix starts with a test that reproduces the bug. For ported behavior, the test is checked against the osxphotos reference where one exists.
3. Before the PR, `make test` is green locally: it runs every check, the linters included. The shell scripts are checked with `shellcheck`, which you install yourself (`brew install shellcheck`); every other tool is fetched by `go run`.
4. Open a PR into `main`. The description says what changes and why. There are no direct pushes to `main`.
5. `ci-ok` is green: it aggregates all required checks into one.
6. Only squash merge, done by the maintainer. No approvals are required for now because there is a single developer; merging stays the maintainer's decision.

## PR title

The PR title becomes the commit title on `main`.

- Format `<type>(<scope>)[!]: <description>`, for example `feat(schema): add photos12 schema`. The scope is required: lowercase letters, digits, `._/-`.
- `!` right after the scope marks an incompatible change of the public API: `feat(photosdb)!: rename the query options`. The marker decides the next version (see "Releases (for the maintainer)") and moves the title to the "Breaking changes" section of the release notes. The body of a squash commit is empty, and `BREAKING CHANGE:` in it is not recognized.
- English, printable ASCII only, at most 70 characters, no `#<number>`: GitHub appends ` (#<PR number>)` itself.
- The `pr-title` workflow checks it when the PR is opened, on every push and on every title edit. Before opening the PR you can check the title locally: `make pr-title PR_TITLE='...'`.
- **Do not edit the title or body in the squash-merge dialog.** The only place to fix a title is the PR itself; otherwise `main` gets a title the check never saw.
- Commit titles inside a branch are not checked: squash discards them.

The PR title ends up in the release notes: word it for a user of the module. There is no separate change list.

## Red `ci-ok` on `main`

The history of `main` is never rewritten: force-push and deletion are forbidden, tags are immutable. A red `ci-ok` on `main` is fixed by the next PR.

## Dependencies

A new direct dependency goes in its own PR with a rationale: why it is needed, why the standard library is not enough, its license (compatible with MIT) and how it is maintained. The maintainer reviews `go.mod` and `go.sum`.

## Language

- Code, comments, commit messages and PR titles are in English.
- Documents are in Russian and English at the same time, with the same meaning: `*.md` and `*.en.md`.

## Personal data and test materials

Public history cannot be undone: forks and archives keep whatever once reached the repository. Commits and PRs must not contain:

- your Photos libraries and any copies or exports of them, names of your albums, paths, UUIDs and GUIDs, exact counts from your library;
- passwords and tokens.

`testdata/` holds only `database/Photos.sqlite` (and its `-wal`) and the search databases `database/search/psi.sqlite` and `leo.sqlite` (and their `-wal`) of test libraries with a verified license, and synthetic fragments; images are not copied. `testdata/` lies outside the module directories and is not part of the module zip. The module directory (`osxphotos/`, `cliout/`) goes into the zip whole, so no test data is put there. Reference files are never edited by hand: a separate manual workflow generates them from a pinned osxphotos version.

Tests and documents use generic examples: `IMG_0001.HEIC`, `2024/05-01 - Holidays`, `user@example.com`. Optional: run `gitleaks` and a personal list of forbidden strings, kept outside the repository, before committing.

A Photos schema for a new macOS version is not added blindly: without a test library of that version it stays unsupported. Open an issue with the "new macOS/Photos version" template.

## Tests

- `make cover` runs the tests of each module with `-race` and the coverage threshold of 80% for each module. One module: `make cover-<module>`, for example `make cover-cliout`.
- Reference comparison: the output of `Open` is compared with osxphotos results (by UUID) on its test libraries and on the synthetic database. Known divergences are recorded with reasons in `testdata/golden/divergences.json`.
- The latest osxphotos: the manual `upstream-check` workflow builds the reference data with the latest version on PyPI, runs the module tests on it and, when they differ or the reference data cannot be built, opens as github-actions[bot] the issue `osxphotos <version>: the port differs from upstream` (or comments on its open one). It changes neither the port nor the reference data in the repository: the update goes the usual way, through a PR.
- Schemas: range boundaries and the gaps between them; every column that is read exists in the DDL of its schema.
- Fields beyond osxphotos, intentional differences and states that its libraries lack are checked with SQL migrations with synthetic values on a temporary copy of the database. The rules and the list of cases are in [testdata/libraries/SOURCES.md](testdata/libraries/SOURCES.md).

## Tests that modify Photos

Tests of the future `photokit` that modify a library (tag `photokit_live`) will run only by hand, under a separate macOS account with a separate Apple ID and a test library, never in CI; all other tests do not touch the library.

## External contributors

- CI for a PR from a fork runs after the maintainer approves it.
- Explain in the description any PR that changes `.github/`, `scripts/`, `Makefile`, `.svu.*.yml`, `go.mod` or `go.sum`: the maintainer checks that it does not weaken the checks.
- Building on macOS will be needed for `photokit` (cgo); the rest of the code builds and is checked on Linux too.

## Releases (for the maintainer)

Each module (`osxphotos`, `cliout`) is released separately, with its own tag `<module>/vX.Y.Z`. A release of a module comes out by itself after every merged PR that changed the module directory. The `release` job of `ci.yml` releases it once CI on the commit in `main` is green. For each module the job runs `govulncheck`, then `scripts/release.sh`. The script computes the version, publishes the GitHub Release tagging that commit and warms up the Go proxy. A failed release of one module does not stop the other.

The version is computed, not assigned, by [svu](https://github.com/caarlos0/svu). It takes the titles of the commits on `main` that changed the module directory since the last tag of the module. The rules are in `.svu.<module>.yml`. The first release of a module is `<module>/v0.1.0`. Once the module has a tag, `make next-version MODULE=<module>` shows the next version. `make release-preview MODULE=<module>` prints the tag, the notes and the release commands, publishing nothing. It also says when there is nothing to release. CI runs it in every PR; there it sees the commits of the branch, not the future squash title.

| Titles since the last tag | before `1.0.0` | after `1.0.0` |
|---|---|---|
| there is a `type(scope)!:` | minor | major |
| otherwise there is a `feat(scope):` | minor | minor |
| otherwise any other type, or a title outside the rule | patch | patch |

A PR that did not change the module directory does not release that module. The move to `1.0.0` is not derived from titles: the maintainer releases it by running `ci.yml` by hand (Run workflow). The module is chosen in the `major` field. From version 2 the module path in `<module>/go.mod` gets the `/vN` suffix: the same PR with `!` changes it; nothing checks it automatically.

The release notes are the titles of the PRs that changed the module directory between two tags of the module. Each title ends with ` (#N)`; the sections of the notes: Breaking changes, Features, Bug fixes, Documentation, Other. They are in English only and are not translated by hand. There is no `CHANGELOG.md`.

A published tag is never moved: the Go proxy caches the module version. A faulty version is superseded by the next one together with a `retract` directive.
