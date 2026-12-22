# Splsh

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/splsh-banner-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/splsh-banner-light.svg">
    <img src="docs/assets/splsh-banner-light.svg" alt="Splsh provisions development tools from a project manifest" width="100%">
  </picture>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-10b981?style=flat-square" alt="MIT license"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26.2-007d9c?style=flat-square" alt="Go 1.26.2"></a>
  <a href="#quick-start"><img src="https://img.shields.io/badge/Platform-Windows%20first-2563eb?style=flat-square" alt="Windows first"></a>
  <a href="#supported-toolchains"><img src="https://img.shields.io/badge/Toolchains-5-0f766e?style=flat-square" alt="Five supported toolchains"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> &nbsp;·&nbsp;
  <a href="CONTRIBUTING.md">Contributing</a> &nbsp;·&nbsp;
  <a href="#how-it-works">How It Works</a> &nbsp;·&nbsp;
  <a href="#supported-toolchains">Toolchains</a> &nbsp;·&nbsp;
  <a href="#verification">Verification</a> &nbsp;·&nbsp;
  <a href="#roadmap">Roadmap</a> &nbsp;·&nbsp;
  <a href="#documentation-and-help">Help</a>
</p>

---

**Splsh is a Windows-first development environment manager.** Declare tool versions in `splsh.yaml` and run them natively from the project. Splsh installs runtimes under `.splsh/tools/` and configures the environment for the command it launches, so projects can use different versions without changing your global `PATH` or running a container or VM.

## Quick Start

> [!IMPORTANT]
> These commands require an existing Splsh executable on your `PATH`. This checkout does not include the CLI entry point or a prebuilt executable, so a fresh clone cannot build or run the CLI on its own.

Run these commands in a project that uses Node.js:

```powershell
splsh init
splsh install
splsh node --version
```

`splsh init` detects common project files such as `package.json`, `.nvmrc`, `pom.xml`, `*.csproj`, `go.mod`, and `.python-version`. Check the generated manifest before running `splsh install`. The [Node demo](demo/node-demo) includes a manifest ready to use with an existing Splsh executable.

## How It Works

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/splsh-workflow-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/splsh-workflow-light.svg">
    <img src="docs/assets/splsh-workflow-light.svg" alt="Splsh reads splsh.yaml, installs runtimes into .splsh/tools, then runs commands with a project-local environment" width="100%">
  </picture>
</p>

A manifest can declare one or more runtimes:

```yaml
tools:
  node: "24"
  java: "21"
  dotnet: "10"
  go: "1.22"
  python: "3.12"
```

Splsh resolves the requested toolchains and verifies SHA-256 checksums when supplied by the runtime resolver. Commands such as `splsh npm run dev` and `splsh go run main.go` use the provisioned tools. Use `splsh list` to check installation status or `splsh env` to inspect the environment.

## Supported Toolchains

| Runtime | Manifest key | Distribution | Example |
|---|---|---|---|
| Node.js | `node` | Node.js distribution | `splsh npm run dev` |
| Java JDK | `java` | Adoptium Temurin | `splsh java -version` |
| .NET SDK | `dotnet` | Microsoft .NET release index | `splsh dotnet run` |
| Go SDK | `go` | Go downloads | `splsh go run main.go` |
| Python | `python` | Python Standalone Builds | `splsh python app.py` |

## Verification

Run the Go package tests from the repository root with the toolchain declared in [go.mod](go.mod):

```powershell
go test ./...
```

The repository includes tests for manifest parsing, project handling, environment construction, archive extraction, and process execution.

## Roadmap

Native PostgreSQL, Redis, and RabbitMQ process management is planned. Reducing CLI startup and provisioning overhead is also ongoing work.

## Documentation and Help

- [Demo projects](demo) for Node.js, Java, .NET, Go, and Python.
- [GitHub Issues](https://github.com/radhofan/splsh/issues) for bugs, usage questions, and feature requests.

<details>
<summary><strong>CLI reference</strong></summary>

| Command | Purpose |
|---|---|
| `splsh init` | Detect project files and create `splsh.yaml`. |
| `splsh install` | Provision the tools declared in the manifest. |
| `splsh list` | Compare declared tools with installed versions. |
| `splsh env` | Print the generated environment, including `PATH` and runtime-specific variables. |
| `splsh <tool> <args...>` | Run a provisioned tool in the project environment. |
| `splsh remove` | Delete `.splsh/` and `splsh.yaml`, and remove the `.splsh/` entry from `.gitignore`. |

</details>

## Contributing

Read the [contributing guide](CONTRIBUTING.md) to claim an issue, verify your changes, and open a pull request. See the [Code of Conduct](CODE_OF_CONDUCT.md) for community expectations.
