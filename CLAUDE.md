# CLAUDE.md

fujitag does three things with Fujifilm film simulation recipes:

- **Builds a recipe list** from Fuji X Weekly (`scrape`), to which the user's AI agent can add authors, descriptions and tags (`describe`).
- **Recognises and tags photos** (`tag`): matches a photo's MakerNote settings against the list and records the recipe as title, description and keywords in JPEG/HEIF files and in the RAF's sidecar `DSCF1234.RAF.xmp`.
- **Exports the recipes** (`recipes`) as CSV, text, or an import for pratik's Film Recipes web app.

Go, with ExifTool for metadata. Start with the [README](README.md); details are in [docs/requirements.md](docs/requirements.md), [docs/matching.md](docs/matching.md), [docs/usage.md](docs/usage.md), [docs/recipes.md](docs/recipes.md) and [docs/decisions.md](docs/decisions.md). Don't repeat their content here.

## Keep the docs current

The project is pre-release: the docs describe what the code does **now**, plus the planned phases marked as such. After every change, update the doc that describes it, in the same commit:

| Change | Update |
|---|---|
| CLI command or flag | `docs/usage.md` (and the `usage` string in `cmd/fujitag/main.go`) |
| Parser: label, value form, recipes.json field | `docs/recipes.md` |
| Matching rule, weight or threshold | `docs/matching.md` |
| Output field, file type, write mode, app compatibility learnt | `docs/requirements.md` |
| Phase done or started | README status table and `docs/requirements.md` phases |
| Another tool worth knowing about | README "Existing tools"; if it writes recipes to a camera, `docs/camera-transfer.md` |
| A design decision made or changed (with the user) | `docs/decisions.md`: the decision, why, alternatives, what it replaced |

## Be polite to Fuji X Weekly

- Keep live requests few and spaced (`-delay` is 3s); iterate on cached pages (`-offline`, `fujitag parse`).
- Never commit scraped pages, `recipes.json` or the report: they are for personal use. Test pages in `internal/*/testdata` are synthetic or small excerpts.

## Code and commits

- `gofmt`, `go vet ./...`, `go test ./...` and `golangci-lint run ./...` must pass before a commit.
- Never write to or delete a RAF file; a RAF gets the recipe only in its sidecar `DSCF1234.RAF.xmp`, created only when the file it's named after exists (`tag.Safe` enforces this). Only `.xmp` files are ever deleted or renamed. Never create a `DSCF1234.xmp` next to a RAW+JPEG pair: Apple Photos won't import the pair (D3). Never overwrite a user's own description text, title or keywords: fujitag only replaces its own lines, title and prefixed keywords (see docs/decisions.md D1–D8).
- Work on a branch, merge into `main` with `--ff-only` when asked. Don't push unless asked.
