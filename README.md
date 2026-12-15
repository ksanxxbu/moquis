# Moquis

A local HTTP client with a Go engine, a command-line interface and a desktop workspace built with Wails and Svelte 5. The two interfaces use the same JSON request files and SQLite history.

![Moquis desktop in dark mode with a sample profile response](docs/screenshots/dark.png)

## Run the local demo

From the repository root, start the sample API in one terminal. It listens only on the loopback interface.

```bash
# Start a local API with a profile, a create endpoint and a slow response.
go run ./examples
```

In a second terminal, run the saved request or open the desktop application after building it.

```bash
# Resolve the same collection and environment used in Desktop.
go run ./apps/cli run examples/demo/users/profile --env examples/demo/env/local
# Start the Linux desktop binary.
./bin/moquis-desktop
```

In Desktop, open the **examples/demo** folder. Select **local.json**, open **users/profile.json** and press Ctrl+Enter. Try the POST template or enter `http://127.0.0.1:18323/slow` to test cancellation. The local API returns example data without persisting user records.

## Build on Linux Mint or Ubuntu

Use the Go version declared in go.mod, Node 22.23 or compatible, pnpm 12.26, a C compiler, pkg-config, GTK 3 and WebKitGTK 4.1 development headers. Install the system headers with your distribution’s package manager. Ubuntu packages include `build-essential`, `pkg-config`, `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`.

```bash
# Install the same Wails CLI version used by the application.
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
# Include Go-installed tools in this shell.
export PATH="$(go env GOPATH)/bin:$PATH"
# Compile the web assets and native application.
./apps/desktop/build.sh
# Build the CLI independently.
go build -o bin/moquis ./apps/cli
```

The script uses pnpm with the frozen lockfile, checks Svelte types and compiles the native binary with WebKitGTK 4.1. A browser-only Vite session needs a test adapter for desktop functions. The native binary calls Go directly.

## Verify

```bash
# Exercise Go services, the CLI and the Wails adapter.
go test -race ./...
# Inspect Go code for common mistakes.
go vet ./...
# Run the frontend checks from its package root.
cd apps/desktop/frontend
# Restore the locked packages.
pnpm install --frozen-lockfile
# Check Svelte and TypeScript.
pnpm run check
# Check source syntax and lint rules.
pnpm run lint
# Run component and data-model tests.
pnpm run test
# Build the version used by the browser tests.
pnpm run build
# Install the browser used by Playwright.
pnpm exec playwright install chromium
# Run the five viewport scenarios.
pnpm run test:e2e
```

## Learn and explore

- [Desktop guide, shortcuts, data storage and demo script](docs/DESKTOP.md)
- [Spanish learning notes, from CLI to desktop](explicaciones/README.md)
- [Architecture decisions](docs/ARQUITECTURA.md)
- [Light theme](docs/screenshots/light.png) · [Editor](docs/screenshots/editor.png) · [History](docs/screenshots/history.png) · [Settings](docs/screenshots/settings.png) · [Collection runner](docs/screenshots/batch.png)

Screenshots use the Playwright fixture. Linux is the current build target. The project license is pending. Third-party font and icon licenses are in docs/licenses.
