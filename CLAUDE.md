# CLAUDE.md

fujitag: recognises the Fujifilm film simulation recipe a photo was taken with (from its MakerNote settings, matched against Fuji X Weekly recipes) and writes it to XMP sidecars and/or into JPEG/HEIF files. Go, with ExifTool for metadata. Start with the [README](README.md); details are in [docs/requirements.md](docs/requirements.md), [docs/matching.md](docs/matching.md), [docs/usage.md](docs/usage.md) and [docs/recipes.md](docs/recipes.md). Don't repeat their content here.

## Keep the docs current

The project is pre-release: the docs describe what the code does **now**, plus the planned phases marked as such. After every change, update the doc that describes it, in the same commit:

| Change | Update |
|---|---|
| CLI command or flag | `docs/usage.md` (and the `usage` string in `cmd/fujitag/main.go`) |
| Parser: label, value form, recipes.json field | `docs/recipes.md` |
| Matching rule, weight or threshold | `docs/matching.md` |
| Output field, file type, write mode, app compatibility learnt | `docs/requirements.md` |
| Phase done or started | README status table and `docs/requirements.md` phases |
| Another tool worth knowing about | README "Existing tools" |

## Be polite to Fuji X Weekly

- Keep live requests few and spaced (`-delay` is 3s); iterate on cached pages (`-offline`, `fujitag parse`).
- Never commit scraped pages, `recipes.json` or the report: they are for personal use. Test pages in `internal/*/testdata` are synthetic or small excerpts.

## Code and commits

- `gofmt`, `go vet ./...`, `go test ./...` and `golangci-lint run ./...` must pass before a commit.
- Never modify RAF files. Writing into JPEG/HEIF only when the user chose `--write embedded` or `both`.
- Work on a branch, merge into `main` with `--ff-only` when asked. Don't push unless asked.
