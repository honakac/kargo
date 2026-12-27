# kargo

**A minimalist, fast CLI project manager written in Go.**  
Keep your projects and editors in one place, and launch any workspace in your favorite editor with a single command.

```
$ kargo open my-project
```

## Why kargo?

- **Lightweight** — a single Go binary with no runtime dependencies.
- **Editor-agnostic** — point kargo at any editor executable, with the arguments you like.
- **Human-readable storage** — everything lives in a simple JSON file you can read and edit by hand.
- **Zero setup friction** — add an editor, add a project, open it. That's it.

## Installation

Make sure [Go](https://go.dev/) is installed, then install straight from source:

```sh
git clone https://github.com/honakac/kargo.git
cd kargo
go install .
```

Make sure `$GOPATH/bin` (or `$HOME/go/bin`) is on your `PATH`.

## Basic usage

Getting started takes three steps.

### 1. Register an editor

Tell kargo which editor to use. The `{PROJECT_PATH}` placeholder is replaced with the path of the project you open.

```sh
kargo editor add code "VS Code" /usr/bin/code
```

### 2. Add a project

Register a project and link it to an editor.

```sh
kargo add code my-project my-project ~/src/my-project
```

### 3. Open it

Launch the project in its editor:

```sh
kargo open my-project
```

Projects and editors can be referenced by **ID, alias, or name**, so you never have to type long paths or IDs.

And when you want to jump back into whatever you worked on last:

```sh
kargo reopen
```

## How it works

kargo stores everything in a single JSON file inside your user config directory:

```
~/.config/kargo.json
```

It holds your registered editors, your projects, and the most recently opened project — so it's easy to back up, version, or edit by hand.

## License

MIT
