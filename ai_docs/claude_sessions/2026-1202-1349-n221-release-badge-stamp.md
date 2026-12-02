# N-221: release binaries stamp dbc web's build badge

Session: `d596d236-ea6d-484e-bfcd-2c6d3ac06d66`

## Ask

"Next list item N-221": release binaries (`.goreleaser.yml`) were built
without `scripts/stamp.sh`, so a released dbc's build badge had the hash and
commit time (the toolchain's VCS info) but no commit subject. The item's
sketch: release.yml runs `sh scripts/stamp.sh` into an env var, and
goreleaser's `ldflags` take it via `{{ .Env.… }}`. Then `/sw`.

## What was there already

- `scripts/stamp.sh` resolves the cats version go.mod pins
  (`go mod download -json`) and runs that version's `buildbadge/stamp.sh`,
  so the `-X` names never drift from the package linked. It prints one line:
  `-X …buildbadge.hash=<short> -X …buildbadge.subjectB64=<b64> -X
  …buildbadge.when=<%cI>`. There are no spaces inside a value and no quotes,
  since the subject travels base64. Offline it prints nothing.
- Its callers were `mac-install.sh` and the cats plugin's build command
  (`cats-plugin.toml`). goreleaser's build had only `ldflags: [-s -w]`.
- release.yml's order: test → version → git identity → bump commit
  ("Release vX.Y.Z [skip ci]", auto-bump path only) → tag → GoReleaser. So
  the commit goreleaser builds is HEAD after the bump step.

## What changed

- **`.github/workflows/release.yml`**: a new "Stamp build badge" step sits
  between "Tag release" and "Run GoReleaser". It runs
  `STAMP=$(sh scripts/stamp.sh)`, echoes it to the log, and writes
  `DBC_STAMP=$STAMP` to `$GITHUB_ENV`. An empty stamp is a `::warning::`,
  not a failure: a badge without its subject is no reason to hold back a
  release, the same stance stamp.sh takes for a local build. The comment
  says why the step must come after the bump commit, and why the value
  suits both `$GITHUB_ENV`'s `NAME=value` form and goreleaser's ldflags:
  it is one line, space-separated, with no quotes.
- **`.goreleaser.yml`**: `ldflags` gained a second entry,
  `'{{ index .Env "DBC_STAMP" }}'`.

### Why `index .Env "DBC_STAMP"` and not `.Env.DBC_STAMP`

The item suggested the dot form, but it would have broken every build
without the variable. That source was read at v2.20.3, not run:

- goreleaser's `internal/tmpl/tmpl.go` builds every template with
  `Option("missingkey=error")`. `.Env` is `context.Env`, a named
  `map[string]string`. So `.Env.DBC_STAMP` fails with "map has no entry for
  key" whenever the variable is unset, for example in a local
  `goreleaser build --snapshot`.
- The builtin `index` returns the zero value for a missing map key, and
  `missingkey` does not apply to it.
- `internal/builders/golang/build.go` templates ldflags with
  `tpl.Slice(details.Ldflags, tmpl.NonEmpty())` and passes
  `"-ldflags="+strings.Join(ldflags, " ")`. The empty entry is dropped, so
  an unstamped build gets exactly `-ldflags=-s -w`, as before this change.

## Verification

- **The workflow step**: its `run:` block, pulled out of release.yml
  verbatim, was run under `bash -e` with `GITHUB_ENV` set to a scratch file.
  It exited 0 and wrote one line, `DBC_STAMP=-X …hash=0f8def6 -X
  …subjectB64=… -X …when=2026-11-29T21:15:44-06:00`.
- **The template**: a scratch Go program reproduced goreleaser's template
  options (`missingkey=error`, `.Env` as a named map, NonEmpty filtering,
  entries joined with a space):
  - The dot form with the variable unset failed: "map has no entry for key
    \"DBC_STAMP\"".
  - The index form with the variable unset gave `"-s -w"`.
  - The index form with the variable set gave `-s -w -X …hash=… -X
    …subjectB64=… -X …when=…`.
- **The binary**: dbc built with `CGO_ENABLED=0 go build -ldflags="<that
  joined string>"` records it in `go version -m`. Served as `dbc web` from a
  scratch HOME and read with a Bearer secret, the page carried
  `window.__buildInfo={"hash":"0f8def6","subject":"Session doc: Learn SQL,
  an interactive SQL course in dbc web","when":"2026-11-30T03:15:44Z",
  "dirty":true}`. `dirty` was true only because the edits were uncommitted.
  The server was stopped afterwards.
- Both YAML files parse (Ruby's YAML). The step list reads, in order:
  "Tag release", "Stamp build badge", "Run GoReleaser".
- **Not run: goreleaser itself.** The official v2.20.3 darwin/arm64 release
  was downloaded into the session scratchpad, and its checksum matched
  `checksums.txt`. Auto mode's classifier then refused to run the
  downloaded binary ("Undermining Oversight"). The session did not work
  around that, and the check stays open on N-221, which moved to Validate.

## How to finish the check

Either:

- locally, with a goreleaser v2 on PATH, run
  `DBC_STAMP="$(sh scripts/stamp.sh)" goreleaser build --snapshot --clean
  --single-target`, then `go version -m dist/*/dbc | grep ldflags`. Run it
  once more without `DBC_STAMP` (expect `-ldflags=-s -w`), then
  `rm -rf dist`. `dist/` is not in `.gitignore`.
- or at the next release: the "Stamp build badge" step prints the stamp,
  and a released binary's badge card names "Release vX.Y.Z [skip ci]"
  (the pushed commit's subject, on a manual-bump release).

## Next

Closed: None. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: N-221 → Validate. Updated: N-221 (what was done, what was checked,
the goreleaser run still to do). Full list: `ai_docs/todo/next-list.md`.
