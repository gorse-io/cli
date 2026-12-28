# Gorse CLI

[![CI](https://github.com/gorse-io/cli/actions/workflows/ci.yml/badge.svg)](https://github.com/gorse-io/cli/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/gorse-io/cli/branch/main/graph/badge.svg)](https://codecov.io/gh/gorse-io/cli)
[![GitHub release](https://img.shields.io/github/v/release/gorse-io/cli)](https://github.com/gorse-io/cli/releases/latest)
[![GitHub downloads](https://img.shields.io/github/downloads/gorse-io/cli/total)](https://github.com/gorse-io/cli/releases)
[![npm version](https://img.shields.io/npm/v/%40gorse%2Fcli)](https://www.npmjs.com/package/@gorse/cli)
[![npm downloads](https://img.shields.io/npm/dm/%40gorse%2Fcli)](https://www.npmjs.com/package/@gorse/cli)

CLI for Gorse recommender system.

## Install

- Install using bash:

```sh
curl -fsSL https://gorse.io/install.sh | sh
```

- Install using PowerShell:

```powershell
irm https://gorse.io/install.ps1 | iex
```

- Install using npm:

```sh
npm install -g @gorse/cli
```

- Install using Homebrew:

```sh
brew tap gorse-io/tap
brew install gorse-cli
```

- Install using scoop:

```sh
scoop bucket add gorse https://github.com/gorse-io/scoop-bucket
scoop install gorse-cli
```

- Install using Nix (with flakes enabled):

```sh
nix profile install github:gorse-io/cli
```

To try it without installing, run `nix run github:gorse-io/cli -- --help`.

- Install using Go:

```sh
go install github.com/gorse-io/cli@latest
```

## Shell Completion

For shell completion setup instructions, replace `<shell>` with `bash`, `zsh`, `fish`, or `powershell` and run:

```bash
gorse-cli completion <shell> --help
```
