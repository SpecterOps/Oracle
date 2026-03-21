# mythicd — Agent Instructions

mythicd deploys Mythic C2 agents to a remote Mythic server over gRPC, replacing SSH/SCP workflows. It has two binaries:

- **mythicd-server** — daemon running on the Mythic server host, executes mythic-cli and docker commands locally
- **mythicd-cli** — client CLI run from the developer workstation

## Building

```bash
make build     # cross-compiles server (linux/amd64) and builds CLI for local arch → dist/
make cli       # CLI only → dist/mythicd-cli
make server    # server only → dist/mythicd-server
make proto     # regenerate protobuf (requires protoc + Go plugins)
make all       # proto + cli + server
```

Output directory is `dist/`. Copy `dist/mythicd-server` to the Mythic host manually.

## Server Setup

The server binary has zero runtime dependencies beyond `mythic-cli` and `docker` being available on the host.

Start it on the Mythic host:
```bash
./mythicd-server
# or with flags:
./mythicd-server --listen :50051 --mythic-cli /usr/local/bin/mythic-cli --mythic-dir /opt/Mythic --staging-dir /tmp/mythicd-staging
```

Server configuration (flags override env vars, env vars override defaults):

| Flag | Env Var | Default | Description |
|------|---------|---------|-------------|
| `--listen` | `MYTHICD_LISTEN` | `:50051` | gRPC listen address |
| `--mythic-cli` | `MYTHICD_MYTHIC_CLI` | `mythic-cli` | Path to mythic-cli binary |
| `--staging-dir` | `MYTHICD_STAGING_DIR` | `/tmp/mythicd-staging` | Where uploaded agent tarballs are extracted |
| `--mythic-dir` | `MYTHICD_MYTHIC_DIR` | `/opt/Mythic` | Working directory for mythic-cli commands |

A systemd unit is provided at `deploy/mythicd-server.service`.

## CLI Commands

All commands accept these global flags:
- `--server` / `-s` — daemon address (default: `localhost:50051`, env: `MYTHICD_SERVER`)
- `--timeout` / `-t` — timeout in seconds (default: `300`)

### Health Check

```bash
mythicd-cli ping -s mythic-server:50051
```

Returns the server version, mythic-cli path, and mythic directory. Use this to verify connectivity before doing anything else.

### Full Deploy (most common operation)

```bash
mythicd-cli deploy ./path/to/agent-source --agent <agent-name> -s mythic-server:50051
```

This runs the complete workflow in sequence: **upload -> install -> build -> start**. Output is streamed in real time with phase prefixes (`[UPLOAD]`, `[INSTALL]`, `[BUILD]`, `[START]`). If any phase fails (non-zero exit), it aborts immediately — no automatic retries.

The `--agent` flag is required and must match the agent's name as mythic-cli expects it.

### Individual Operations

Each phase of deploy can be run independently:

```bash
# Upload agent source to the server's staging directory
mythicd-cli upload ./path/to/agent-source --agent <agent-name>

# Run mythic-cli install (installs from staging dir)
mythicd-cli install <agent-name>

# Run mythic-cli build
mythicd-cli build <agent-name>

# Container lifecycle
mythicd-cli start <agent-name>
mythicd-cli stop <agent-name>
mythicd-cli restart <agent-name>
```

### Monitoring

```bash
# Show all running containers (parsed docker ps output)
mythicd-cli status

# Show container logs
mythicd-cli logs <agent-name>
mythicd-cli logs <agent-name> --tail 50       # or -n 50
mythicd-cli logs <agent-name> --follow        # or -f
```

## Common Workflows

### First-time deploy of an agent

```bash
mythicd-cli ping -s mythic-server:50051                              # verify connectivity
mythicd-cli deploy ./spaceinvaderz --agent spaceinvaderz -s mythic-server:50051
mythicd-cli status -s mythic-server:50051                            # confirm container is running
mythicd-cli logs spaceinvaderz --tail 20 -s mythic-server:50051      # check for startup errors
```

**IMPORTANT:** The source directory passed to `deploy` (or `upload`) must follow the exact layout that `mythic-cli install` expects. This is NOT the same as your development repo layout — it is a self-contained deployment directory. The required structure is:

```
deploy-dir/
├── config.json                         # must exist at root
├── Payload_Type/
│   └── <agent-name>/                   # folder name must match --agent
│       ├── Dockerfile
│       ├── main.py (or main.go + Makefile)
│       └── <agent-name>/               # agent package
│           └── ...
└── C2_Profiles/                        # optional — only if shipping a custom C2 profile
    └── ...
```

The `config.json` at the root must reference the agent with `"folder": "Payload_Type"`:

```json
{
  "remote_repositories": [],
  "installed_services": [
    {
      "name": "<agent-name>",
      "type": "payload",
      "folder": "Payload_Type"
    }
  ],
  "global_docker_compose": ""
}
```

**Common errors from incorrect layout:**

| Error message | Cause | Fix |
|---|---|---|
| `Failed to find config.json` | No `config.json` at the root of the uploaded directory | Add `config.json` to the root of your deploy directory |
| `Failed to list Payload_Type folder` | The `Payload_Type/` subdirectory is missing or doesn't contain the agent folder | Ensure `Payload_Type/<agent-name>/` exists with Dockerfile and source |
| `Failed to list contents of C2_Profiles folder from clone` | No `C2_Profiles/` directory | **This is a warning, not a fatal error** — the container will still start. Safe to ignore if you are not shipping a custom C2 profile. |

**Tip:** If your development repo has a different layout (e.g., `Payload_Type/` is at the repo root), create a separate deployment directory with the correct structure and copy files into it before deploying. Do not assume that deploying the repo root will work.

### Iterating on agent code

After making changes locally, re-deploy:
```bash
mythicd-cli deploy ./spaceinvaderz --agent spaceinvaderz -s mythic-server:50051
```

The deploy command handles stop/rebuild automatically via mythic-cli.

### Debugging a failed deploy

If deploy fails at a phase, run that phase individually to isolate the issue:
```bash
mythicd-cli upload ./spaceinvaderz --agent spaceinvaderz -s mythic-server:50051
mythicd-cli install spaceinvaderz -s mythic-server:50051
mythicd-cli build spaceinvaderz -s mythic-server:50051
mythicd-cli logs spaceinvaderz --tail 50 -s mythic-server:50051
```

### Using environment variable for server address

Set `MYTHICD_SERVER` to avoid passing `-s` every time:
```bash
export MYTHICD_SERVER=mythic-server:50051
mythicd-cli ping
mythicd-cli deploy ./spaceinvaderz --agent spaceinvaderz
```

## Architecture Notes

- gRPC proto definition is at `proto/mythicd/v1/mythicd.proto`, generated Go code is committed in `gen/mythicd/v1/`
- The server only executes a fixed set of operations (install, build, start, stop, restart) — there is no arbitrary command execution
- Uploads are tar.gz streams; `.git/`, `__pycache__/`, and `*.pyc` are excluded automatically
- All command output (stdout and stderr) is streamed line-by-line back to the client in real time
- The connection is plaintext gRPC (no TLS) — intended for use over a trusted network or tunnel

## Modifying the Code

- **Adding a new operation**: Add to the `Operation` enum in `proto/mythicd/v1/mythicd.proto`, run `make proto`, then add the case to `operationArgs()` in `internal/server/handler.go` and register the cobra command in `internal/client/commands.go`
- **Changing upload behavior**: Client-side tar logic is in `internal/client/upload.go`, server-side extraction in `internal/server/upload.go`
- **Changing deploy phases**: The phase sequence is in the `Deploy` handler in `internal/server/handler.go`
