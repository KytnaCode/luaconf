# Contributing

Thanks for helping. This file is a guide for setting up the project and
contributing.

## Setup

To run and build the project you need:

- Go tool chain (tested with version 1.27.4).
- [golangci-lint](https://github.com/golangci/golangci-lint) to run formatter
  and linters (tested with version 2.15.0)
- [mdsf](https://github.com/hougesen/mdsf) to format and lint code blocks in
  Markdown.
  - [stylua](https://github.com/JohnnyMorganz/StyLua) to format Lua blocks.
- [rumdl](https://github.com/rvben/rumdl) for formatting markdown files.
- [doctoc](https://github.com/thlorenz/doctoc) for generate Markdown TOC.
- [just task runner](https://github.com/casey/just) to run project tasks.

If you use Nix you can just execute `nix develop` to enter in the default
development shell.

To set up the project run:

```sh
git clone https://github.com/kytnacode/luaconf
cd luaconf
go mod download
just check # Ensure everything is fine before start working.
```

## Precommit

Before submit a pull request remember to run:

```sh
just check
```

It runs formatters and linters, run tests, check examples are working and check
for vulnerabilities.

## Code style

Code style is enforced by `golangci-lint`, format and lint the project by
calling:

```sh
just lint
```

## Commit conventions

Pull requests are squash-merged, so your individual commits can have any form as
they are descriptive, but please write PR's title in conventional commit form:

```text
<type>(<optional scope>): <summary>
```

Some common types are:

| Type       | Use for                                    |
|------------|--------------------------------------------|
| `feat`     | New user-visible behavior                  |
| `fix`      | Bug fixes                                  |
| `perf`     | Performance improvement                    |
| `docs`     | Documentation-only change                  |
| `refactor` | Internal restructuring, no behavior change |
| `test`     | Tests only                                 |
| `chore`    | Tooling, deps, just recipes, misc          |
| `ci`       | Workflows under `.github/`                 |
| `build`    | Build system, packaging                    |

## Review process

I'm maintaining this project alone, but I'm very active in GitHub, I try to
review pull request each two or three days.
