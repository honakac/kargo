# kargo

Fast Go CLI project manager with JSON config for launching workspaces in your favorite editors.

## Features

- Organize projects and map each one to a configured editor.
- Launch projects quickly from the terminal with `kargo open`.
- Customize how editors are invoked using `-a, --arg` with `{PROJECT_PATH}` placeholder support.
- Simple, human-readable JSON storage.

## Installation

Make sure you have [Go](https://go.dev/) installed, then build or install from source:

```sh
git clone https://github.com/honakac/kargo.git
cd kargo
go install .
```

## Usage

### Managing Editors

Before adding projects, register the editors you want to use.

- **List editors**

  ```sh
  kargo editor list
  ```

- **Add an editor**

  ```sh
  kargo editor add
  ```

  You can pass custom arguments to the editor executable using the repeatable `-a` / `--arg` flag (defaults to `[{PROJECT_PATH}]`):

  ```sh
  -a, --arg stringArray   Argument for editor executable (default [{PROJECT_PATH}])
  ```

  The `{PROJECT_PATH}` placeholder is replaced with the selected project's path when launched.

- **Remove an editor**
  ```sh
  kargo editor rm
  ```

### Managing Projects

- **Add a project**

  ```sh
  kargo add
  ```

- **List projects**

  ```sh
  kargo list
  ```

- **Open a project**

  ```sh
  kargo open
  ```

- **Remove a project**
  ```sh
  kargo rm
  ```

## License

MIT
