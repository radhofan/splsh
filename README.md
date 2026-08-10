# Splsh

> **Lightweight, Windows-first project-local development environment manager.**

Splsh provides a reproducible development environment without containers or VMs. Applications run natively on your host machine while toolchains are provisioned locally inside `.splsh/` based on a declarative `splsh.yaml` manifest.

---

## 💡 Why Splsh?

Managing global runtimes (Node.js, .NET, Java, Python, Go) across multiple projects often leads to **PATH pollution**, conflicting runtime versions, and complex version managers (`nvm`, `nvs`, `sdkman`, `pyenv`, `asdf`) that modify global state.

Docker solves reproducibility but introduces container overhead, file-system synchronization lag, hypervisor resource consumption, and complex IDE integrations on Windows.

**Splsh takes a third approach:**
- **No containers or VMs**: Binaries execute natively on the host OS.
- **Zero global PATH pollution**: Runtimes are isolated inside `.splsh/tools/` within each project repository.
- **Reproducible environment**: A single `splsh.yaml` defines required project toolchains.
- **Seamless workflow**: Run commands like `splsh node --version` or `splsh npm install` without manually managing PATH variables.

---

## 🛠️ Supported Runtimes & Toolchains

| Tool / Runtime | Manifest Key | Resolved Source | Provided Binaries | Managed Environment Variables | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Node.js** | `node` | nodejs.org dist | `node`, `npm`, `npx`, `corepack` | `PATH` | ✅ Supported |
| **Java JDK** | `java` | Adoptium Temurin JDK | `java`, `javac`, `jar`, `javap` | `JAVA_HOME`, `PATH` | ✅ Supported |
| **.NET SDK** | `dotnet` | Microsoft .NET Release Index | `dotnet` | `DOTNET_ROOT`, `PATH` | ✅ Supported |
| **Go SDK** | `go` | go.dev/dl | `go`, `gofmt` | `GOROOT`, `GOPATH`, `PATH` | 🗓️ Roadmap |
| **Python** | `python` | python.org / Standalone | `python`, `pip`, `venv` | `PYTHONPATH`, `PATH` | 🗓️ Roadmap |

### 🗄️ Planned Native Services

| Service | Manifest Key | Process Management | Status |
| :--- | :--- | :--- | :--- |
| **PostgreSQL** | `postgres` | Native process supervision | 🗓️ Roadmap |
| **Redis** | `redis` | Native process supervision | 🗓️ Roadmap |
| **RabbitMQ** | `rabbitmq` | Native process supervision | 🗓️ Roadmap |

---

## ⚔️ How Splsh Compares

| Feature | Docker | Scoop / Homebrew | Splsh |
| :--- | :--- | :--- | :--- |
| **Execution Model** | Isolated VM / Container | Host Native | Host Native |
| **Scope** | Container OS | Machine-level | Project-local (`.splsh/`) |
| **PATH Modification** | N/A | Global user PATH | Per-process execution |
| **Performance** | Virtualized / Emulated | Native | Native |
| **Footprint** | High (GBs, VM RAM) | Low | Lightweight (tool binaries only) |
| **Setup Command** | `docker compose up` | Manual PATH setups | `splsh install` |

---

## 📁 Project-Local Structure

Running `splsh init` creates a lightweight `.splsh/` directory in your repository:

```
my-project/
├── splsh.yaml
├── .gitignore
├── .splsh/
│   ├── tools/
│   │   ├── node/24.19.0/
│   │   ├── java/21.0.12+8.0.LTS/
│   │   └── dotnet/10.0.302/
│   ├── services/
│   ├── downloads/
│   ├── cache/
│   └── state/
├── frontend/
└── backend/
```

The generated `.splsh/` folder is automatically added to `.gitignore`.

---

## 🚀 Quick Start

### 1. Initialize Project Manifest

```cmd
splsh init
```

This auto-detects existing project files (`package.json`, `.nvmrc`, `pom.xml`, `*.csproj`) and generates `splsh.yaml`:

```yaml
tools:
  node: "24"
  java: "21"
  dotnet: "10"
```

### 2. Provision Environment

```cmd
splsh install
```

Splsh resolves required tools, verifies SHA256 checksums from official distribution sources, and extracts binaries into `.splsh/tools/`.

### 3. Execute Commands

Invoke native toolchains directly through `splsh`:

```cmd
# Node.js / React
splsh npm run dev

# Java
splsh javac -d bin -sourcepath src src/com/demo/Application.java
splsh java -cp bin com.demo.Application

# .NET
splsh dotnet run
```

---

## 🧹 Removing Splsh from a Project

To completely remove `splsh` configuration, downloaded tools, and binaries from a project directory:

```cmd
splsh remove
```

This safely deletes `.splsh/`, `splsh.yaml`, and removes the `.splsh/` entry from `.gitignore`.

---

## 📖 Complete CLI Reference

- `splsh init`: Initialize `splsh.yaml` with auto-detected project dependencies.
- `splsh install`: Download and extract declared tools into `.splsh/tools/`.
- `splsh list`: View declared vs installed tools and their version status.
- `splsh env`: Inspect constructed environment variables (`PATH`, `JAVA_HOME`, `DOTNET_ROOT`).
- `splsh remove`: Remove all splsh configuration and `.splsh` binaries from the project.
- `splsh <tool> <args...>`: Transparently execute any installed project toolchain.
