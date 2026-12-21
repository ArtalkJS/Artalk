# Contributing Guide

This guide explains how to set up a local development environment and contribute code, documentation, tests, or feedback to Artalk.

Languages: [English](https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md) • [简体中文](https://artalk.js.org/zh/develop/contributing.html)

## Setup

Fork the repository on GitHub, then clone your fork:

```sh
git clone https://github.com/ArtalkJS/Artalk.git
cd Artalk
```

## Development Environment

Install these tools to develop the Artalk server and client:

- [Node.js](https://nodejs.org/en/) (>= 22.19.0)
- [pnpm](https://pnpm.io/) (>= 10.33.2)
- [Go](https://go.dev/) (>= 1.26)
- [Docker](https://www.docker.com/) (>= 20.10.0) (optional)
- [Docker Compose](https://docs.docker.com/compose/) (>= 1.29.0) (optional)

## Workflow Overview

1. Start the local services from the repository root:
   - Run `make dev` to start the Artalk server on port `23366`.
   - Run `pnpm dev` to start the Artalk client on port `5173`.
   - Run `pnpm dev:sidebar` to start the sidebar on port `23367` (optional).
2. Open `http://localhost:5173` in your browser to develop and test changes.
3. Run tests:
   - Server unit tests: `make test`
   - Client unit tests: `pnpm test`
   - Client end-to-end tests: `make test-frontend-e2e`
4. Build the client with `pnpm build:all`. Output files go to `ui/artalk/dist`. GitHub Actions publishes the client package to npm automatically.
5. Build the server:
   - Run `make build-frontend` first so that the built client and sidebar files are copied into `/public` for embedding.
   - Run `make build` to compile the server binary.

Additional references:

- Plugin development: read the [Plugin Development Guide](https://artalk.js.org/en/develop/plugin.html).
- Build targets: inspect `Makefile` in the repository root.
- CI workflows: inspect `.github/workflows` for automated builds, tests, Docker publishing, npm publishing, and GitHub Releases.

### Fedora RPM Releases

The release workflow sends the release version to the `@artalk/artalk` COPR project and waits for the build result. COPR uses the scripts on the `dist/fedora` branch and the matching `artalk_ui.tar.gz` release asset. Set `COPR_BUILD_WEBHOOK_URL` to the project's custom webhook base URL in GitHub Actions secrets.

To build RPMs for an existing release, run the Build and Publish workflow with its version, select `rpm`, and turn off Dry run. This keeps the existing release tag and skips npm and Docker publishing. A dry run does not contact COPR. If a request times out, inspect COPR build history before retrying.

## Project Structure

Artalk is a monorepo with the Go server at the root and the TypeScript client packages in `./ui`.

### Directory Overview

- `bin/`: Compiled server binaries (git-ignored).
- `cmd/`: CLI command entry points.
- `conf/`: Sample configuration templates.
- `data/`: Local runtime data (git-ignored).
- `docs/`: Documentation site and landing page source code.
- `i18n/`: Server translation files.
- `local/`: Local scratch files (git-ignored).
- `internal/`: Internal Go packages.
- `public/`: Embedded static client assets copied during builds.
- `scripts/`: Development and build scripts.
- `server/`: HTTP server and API handlers.
- `ui/`: Client, sidebar, and plugin packages.
- `.github/`: GitHub Actions workflows.
- `.vscode/`: VS Code workspace configuration.

## Server Development

### Run the Server

1. Copy `./conf/artalk.example.yml` to `./artalk.yml` and edit it as needed.
2. Run `make dev` to start the server on `http://localhost:23366`. Keep the default port during local testing.
3. To pass CLI arguments instead of `server`, run `ARGS="version" make dev`.

`make dev` compiles the server with debug symbols for GDB. In VS Code, press `F5` to start a debug session directly.

### Build the Server

1. Fetch the latest Git tags with `git fetch --tags` so that the build embeds the release version. You can also set `VERSION="v1.0.0"` and `COMMIT_HASH="66128e"` explicitly.
2. Run `make build-frontend` to bundle the client and sidebar assets into `/public`.
3. Run `make build` to compile the server binary into `./bin`.

## Client Development

### Run the Client

1. Install dependencies with `pnpm install`.
2. Start the client development server with `pnpm dev --port 5173`.
3. Open `http://localhost:5173` in your browser.
4. Start the sidebar development server with `pnpm dev:sidebar` when working on the sidebar.

Ports `5173` and `23367` are included in the server's `ATK_TRUSTED_DOMAINS` configuration during development.

### Build the Client

Run `make build-frontend` (which invokes `scripts/build-frontend.sh`) to build the client and sidebar into `/public` for server embedding.

### Publish Client Packages

GitHub Actions publishes the core `artalk` package to npm using `.github/workflows/build-ui.yml`.

Plugins in the monorepo are not published automatically. To publish a plugin manually, update its version in `package.json` and run:

```sh
pnpm publish --access public
```

#### Check Published Versions

Run `pnpm check:publish` to make sure that every public package in the workspace matches its latest version on npm. The script skips private packages and accepts `-F` to filter by package:

```sh
pnpm check:publish
```

### Link Local `@artalk/plugin-kit` and `eslint-plugin-artalk`

By default, the workspace installs `@artalk/plugin-kit` and `eslint-plugin-artalk` from npm. To test local edits to either package, link them from the repository root:

```sh
pnpm link --global --dir ui/eslint-plugin-artalk
pnpm link --global --dir ui/plugin-kit

pnpm link eslint-plugin-artalk
pnpm link @artalk/plugin-kit
```

Changes in `ui/eslint-plugin-artalk` and `ui/plugin-kit` take effect in the workspace immediately. To unlink them, run:

```sh
pnpm unlink eslint-plugin-artalk
pnpm unlink @artalk/plugin-kit

pnpm uninstall --global eslint-plugin-artalk
pnpm uninstall --global @artalk/plugin-kit
```

Read the [pnpm link documentation](https://pnpm.io/cli/link) for details.

## Docker Development

### Build the Docker Image

Run this command from the repository root and replace `TAG` with your tag name (for example `latest`):

```sh
docker build -t artalk:TAG .
```

### Skip the Client Build

If you already built the client outside Docker, pass `SKIP_UI_BUILD=true` to speed up the image build:

```sh
docker build --build-arg SKIP_UI_BUILD=true -t artalk:latest .
```

Read `Dockerfile` for build arguments and stages.

## Testing

### Server Tests

- Run all Go unit tests: `make test`
- Print test coverage: `make test-coverage`
- Generate an HTML coverage report: `make test-coverage-html`
- Run tests for a specific package:

```sh
TEST_PATHS="./server/..." make test
```

### Client Tests

- Run Vitest unit tests: `pnpm test`
- Run Playwright end-to-end tests: `make test-frontend-e2e`

### Continuous Integration

GitHub Actions runs both server and client test suites automatically on pull requests and builds.

## Configuration Templates

Configuration templates live in `/conf` and follow the naming pattern `artalk.example.[lang].yml` (for example `artalk.example.zh-CN.yml`). Artalk parses these templates to generate the Dashboard Settings interface, environment variable names, and documentation.

`internal/config/config.go` defines the Go `Config` struct used to parse YAML files. When you add, change, or remove a configuration option, update both the templates in `/conf` and the `Config` struct.

After editing configuration templates, run:

```sh
make update-conf
```

To regenerate the environment variable documentation, run:

```sh
make update-conf-docs
```

## Documentation

The documentation site has three packages: Guide Documentation, Landing Page, and Swagger API Documentation.

### Guide Documentation (`docs`)

- Directory: `docs/docs/guide`
- Dev command: `pnpm -F docs dev:docs`
- Build command: `pnpm -F docs build:docs`
- Output directory: `docs/docs/.vitepress/dist`

### Landing Page (`docs-landing`)

- Directory: `docs/landing`
- Dev command: `pnpm -F docs-landing dev:landing`
- Build command: `pnpm -F docs-landing build:landing`
- Output directory: `docs/landing/dist`

### Swagger API Documentation (`docs-swagger`)

- Directory: `docs/swagger`
- Build command: `make update-swagger`
- Output directory: `docs/swagger`

Swagger annotations live in `/server`. Running `make update-swagger` updates the Swagger documentation and regenerates the HTTP client at `ui/artalk/src/api/v2.ts`.

### Combined Build

Run `pnpm build:docs` to build all three documentation packages into `docs/docs/.vitepress/dist`.

### Environment Variable Documentation

Run `make update-conf-docs` after changing configuration templates in `/conf` to update `docs/docs/guide/env.md`.

## Translations (i18n)

When you add or change `i18n.T` calls in Go code, run this command to update the translation keys under `/i18n`:

```sh
make update-i18n
```

To improve translations without writing Go code, edit the YAML files under `/i18n` directly and open a pull request.

## Questions

If you have questions or need help, open an issue in [GitHub Issues](https://github.com/ArtalkJS/Artalk/issues).
