# NSGo Flag Icons

NSGo Flag Icons is flag-icons for NSGo as a library of its own. Read [ARCHITECTURE.md](ARCHITECTURE.md) before changing code.

## Principles

- NSGo comes from the release `go.mod` requires; never require an untagged NSGo commit. When the flags need a change in NSGo, land it on NSGo's `main` first, following that repository's own instructions, then run `go get github.com/nsgo-dev/nsgo@<version>` once a release includes it.
- Keep the [boundaries](ARCHITECTURE.md#boundaries): NSGo's public packages only, no runtime registry in package `flags`, generated files only from `tools/flaggen`.
- Keep `LICENSE` for this repository's code and `LICENSE-FLAGS` for upstream's flags.

## Verification

Run the checks in [Verification](ARCHITECTURE.md#verification) from the repository root. After an upstream update or a change to the gallery's look, look at the macOS screenshots, and refresh `website/assets/gallery.png` when the gallery changed.

## Documentation

- Update a document only when a fact its reader needs changes, and repair documents you touch instead of only appending to them.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Record completed user-visible outcomes as one-sentence bullets (at most 120 characters, crediting each pull request's author, such as `(#12 by @alice)`) in a kebab-case fragment under [changelog.d/](changelog.d/README.md), never directly in [CHANGELOG.md](CHANGELOG.md).
- At release time, rewrite `CHANGELOG.md` from the fragments as one flat release section.
- Keep `README.md` and [docs/readme/README.zh-CN.md](docs/readme/README.zh-CN.md) equivalent; everything else, including code comments, is English.
- Track planned work in GitHub Issues, not in roadmap files.
