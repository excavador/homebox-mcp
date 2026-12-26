# AGENTS.md

Short rules for AI agents. People follow the same rules. If this page and the documents disagree, the
documents win; then correct this page.

## What this is

An [MCP](https://modelcontextprotocol.io) server for a [HomeBox](https://homebox.software) inventory: an AI assistant
finds, adds and changes things in the inventory through it, with their files and maintenance records.

What it offers: the [README](README.md). Do not copy versions into other pages.

## Who decides

The maintainer. Open an issue before you add a tool, a setting or a dependency.

## Neighbours

- [sluis](https://github.com/truvity/sluis) gives the sign-in. Its small proxy checks the token in front of this
  server. The server itself checks nobody, so its MCP endpoint listens on loopback only.
  The one request without a token is the one-time link for a file.
- [mcp](https://github.com/opwerm/mcp) holds what other MCP servers of the same maintainer share. This server does
  not use it.
- [HomeBox](https://homebox.software) itself is not ours. Its API changes between versions, and three of its
  surprises are handled here.

## Check

```sh
devbox run -- just check
```

It needs no HomeBox and no account. CI runs the same recipe.

## How a change lands

- Branch from `master`, open a pull request. The job `build` must be green. Squash merge, no force push.
- A merge releases nothing. A release is a tag `v*`: it publishes the image and the chart.
- A test of a behaviour counts only after you have broken the thing it names and seen it fail.

## Only the maintainer

- Tags.
- Changes to `LICENSE` and to `.github/workflows`.

## Never in this repository

- Host names, addresses, account names, tokens, real inventory data, also not in tests. Use example names.
- A way to reach what the README lists under "What it will not do": sign-in and keys, members, bulk import, notifiers and
  the actions on the whole inventory. That list is a safety border, not a gap.

## Before you act, read the page

| Before you | Read |
|---|---|
| add a tool | [docs/development.md](docs/development.md#adding-a-tool) |
| change the upload link | [docs/architecture.md](docs/architecture.md#the-upload-link-is-the-one-request-that-carries-no-bearer-token) |
| change how a request is served or a caller is checked | [docs/design/cimd-auth.md](docs/design/cimd-auth.md) |
| change the chart | [docs/development.md](docs/development.md#the-chart) |
| prepare a release | [docs/development.md](docs/development.md#releasing) and `CHANGELOG.md` |
