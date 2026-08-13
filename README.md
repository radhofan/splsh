# Splsh

> **Lightweight, Windows-first project-local development environment manager.**

Splsh provides a reproducible development environment without containers or VMs. Applications run natively on your host machine while toolchains are provisioned locally inside `.splsh/` based on a declarative `splsh.yaml` manifest.

---

## Why Splsh?

Managing global runtimes (Node.js, .NET, Java, Python, Go) across multiple projects often leads to **PATH pollution**, conflicting runtime versions, and complex version managers (`nvm`, `nvs`, `sdkman`, `pyenv`, `asdf`) that modify global state. Docker solves reproducibility but introduces container overhead and resource consumption.

Splsh's philosophy is **run and forget**. The aim of this tool is minimize storage and resource consumption on machines as much as possible while still providing exact replication for projects.

**Splsh's approach:**

- **No containers or VMs**: Binaries execute natively on the host OS.
- **Zero global PATH pollution**: Runtimes are isolated inside `.splsh/tools/` within each project repository.
- **Reproducible environment**: A single `splsh.yaml` defines required project toolchains.
- **Seamless workflow**: Run commands like `splsh node --version` or `splsh npm install` without manually managing PATH variables.

---

## Current Supported Runtimes & Toolchains

| Tool / Runtime | Manifest Key | Resolved Source                | Provided Binaries                | Managed Environment Variables | Status    |
| :------------- | :----------- | :----------------------------- | :------------------------------- | :---------------------------- | :-------- |
| **Node.js**    | `node`       | nodejs.org dist                | `node`, `npm`, `npx`, `corepack` | `PATH`                        | Supported |
| **Java JDK**   | `java`       | Adoptium Temurin JDK           | `java`, `javac`, `jar`, `javap`  | `JAVA_HOME`, `PATH`           | Supported |
| **.NET SDK**   | `dotnet`     | Microsoft .NET Release Index   | `dotnet`                         | `DOTNET_ROOT`, `PATH`         | Supported |
| **Go SDK**     | `go`         | go.dev/dl                      | `go`, `gofmt`                    | `GOROOT`, `PATH`              | Supported |
| **Python**     | `python`     | Standalone Python Distribution | `python`, `pip`, `venv`          | `PYTHONHOME`, `PATH`          | Supported |

### Planned Native Services

| Service        | Manifest Key | Process Management         | Status      |
| :------------- | :----------- | :------------------------- | :---------- |
| **PostgreSQL** | `postgres`   | Native process supervision | In progress |
| **Redis**      | `redis`      | Native process supervision | In progress |
| **RabbitMQ**   | `rabbitmq`   | Native process supervision | In progress |

---

## Demo Projects

The repository includes ready-to-run demo projects inside [`demo/`](splsh/demo):

1. **[`demo/node-demo`](splsh/demo/node-demo)** (Node.js React + Vite SPA):

   ```cmd
   cd demo/node-demo
   ..\..\splsh.exe npm run dev
   ```

2. **[`demo/java-demo`](splsh/demo/java-demo)** (Java JDK App):

   ```cmd
   cd demo/java-demo
   ..\..\splsh.exe java -cp bin com.demo.Application
   ```

3. **[`demo/net-demo`](splsh/demo/net-demo)** (ASP.NET Core Web API):

   ```cmd
   cd demo/net-demo
   ..\..\splsh.exe dotnet run
   ```

4. **[`demo/python-demo`](splsh/demo/python-demo)** (Python Standalone App):

   ```cmd
   cd demo/python-demo
   ..\..\splsh.exe python app.py
   ```

5. **[`demo/go-demo`](demo/go-demo)** (Go Application):
   ```cmd
   cd demo/go-demo
   ..\..\splsh.exe go run main.go
   ```

---

## 🚀 Quick Start

### 1. Initialize Project Manifest

```cmd
splsh init
```

This auto-detects existing project files (`package.json`, `.nvmrc`, `pom.xml`, `*.csproj`, `go.mod`, `.python-version`) and generates `splsh.yaml`:

```yaml
tools:
  node: "24"
  java: "21"
  dotnet: "10"
  go: "1.22"
  python: "3.12"
```

### 2. Provision Environment

```cmd
splsh install
```

Splsh resolves required tools, verifies SHA256 checksums from official distribution sources, and extracts binaries into `.splsh/tools/`.

### 3. Execute Commands

Invoke native toolchains directly through `splsh`:

```cmd
splsh npm run dev
splsh java -cp bin com.demo.Application
splsh dotnet run
splsh go run main.go
splsh python app.py
```

---

## Remove Splsh from a Project

To completely remove `splsh` configuration, downloaded tools, and binaries from a project directory:

```cmd
splsh remove
```

This safely deletes `.splsh/`, `splsh.yaml`, and removes the `.splsh/` entry from `.gitignore`.

---

## CLI Reference

- `splsh init`: Initialize `splsh.yaml` with auto-detected project dependencies.
- `splsh install`: Download and extract declared tools into `.splsh/tools/`.
- `splsh list`: View declared vs installed tools and their version status.
- `splsh env`: Inspect constructed environment variables (`PATH`, `JAVA_HOME`, `DOTNET_ROOT`, `GOROOT`, `PYTHONHOME`).
- `splsh remove`: Remove all splsh configuration and `.splsh` binaries from the project.
- `splsh <tool> <args...>`: Transparently execute any installed project toolchain.

## Future works

Currently aiming to make Splsh as lightweight as possible with some potential improvements on the Go code and currently still in development for making native processes and programming environment faster within Splsh to avoid splsh's own overhead.
