# Helix - Stateful Boilerplate Synchronization Engine

Helix is an intelligent synchronization engine designed to eliminate "Fork & Forget" by managing the lifecycle between a central Boilerplate and inherited End Services. It uses a **Resolution Memory** to statefully remember user choices during updates.

## 🚀 Quick Start for Testers

If you want to test the Helix engine locally, follow these steps.

### Prerequisites
- **Go** (1.20+)
- **Node.js** (18+)
- **Git**

### 1. Build the Project
Clone this repository and build the binaries:

```bash
# Build the Frontend (GUI)
cd web
npm install
npm run build
cd ..

# Build the CLI Engine
go build -o helix-cli cmd/helix/main.go
```

### 2. Run the Test Environment
We have provided a script that sets up a complete mock environment with a "fake" upstream and a "drifting" local service to simulate a real-world conflict scenario.

```bash
# This script creates ~/helix-test and ~/helix-upstream
bash setup_test.sh
```

### 3. Test the Workflow

**Step 1: Validate & Resolve**
Go to the test service directory and run the validation engine. This detects that `Makefile` and `README.md` have changed in both the service and the boilerplate.

```bash
cd ~/helix-test
./helix-cli validate
```

You should see:
> Detected 2 unresolved conflicts.
> Starting Resolution Server...

**Step 2: Use the GUI**
Open **http://localhost:8080** in your browser.
1. You will see a diff for `Makefile`. Choose **"Keep My Version"** or **"Accept Template Update"**.
2. The UI will advance to `README.md`. Make a choice there too.
3. Once done, the server records your choices in `.sync-resolutions.json`.

**Step 3: Verify Persistence**
Check that your choices were saved:

```bash
cat .sync-resolutions.json
```

**Step 4: Sync**
(Optional) In a real scenario, running `sync` would apply the changes.
```bash
./helix-cli sync
```

## 🏗 Architecture

- **CLI (Go):** Handles git operations (`merge-tree`, `fetch`), logic, and the local API server.
- **GUI (React):** A lightweight web interface for manual conflict resolution.
- **Memory (`.sync-resolutions.json`):** Stores the state of every decision so you aren't asked again.

## 🤝 Contributing
1. Fork the repo.
2. Create a feature branch.
3. Submit a PR.

