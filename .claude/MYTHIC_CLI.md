# Mythic CLI

A CLI and MCP server for interacting with a [Mythic C2](https://github.com/its-a-feature/Mythic) instance. This tool is **designed for consumption by AI agents and automated tooling**, not for direct human use. All output is structured JSON to facilitate machine parsing.

## Interfaces

This tool exposes two interfaces to the Mythic server:

- **CLI** (`cli.py`) — A command-line interface invoked via `python cli.py`. Suitable for agents that shell out commands.
- **MCP Server** (`mcp.py`) — A [FastMCP](https://github.com/jlowin/fastmcp) server exposing the same operations as MCP tools. Suitable for agents with native MCP support.

## Installation

Requires Python >= 3.12.

```bash
uv sync
```

## CLI Usage

```bash
python cli.py --host <HOST> --port <PORT> --username <USER> --password <PASS> --command <COMMAND> [--parameters '<JSON>']
```

### Global Arguments

| Argument       | Required | Description                        |
|----------------|----------|------------------------------------|
| `--host`       | Yes      | Mythic server hostname or IP       |
| `--port`       | Yes      | Mythic server port                 |
| `--username`   | Yes      | Mythic username                    |
| `--password`   | Yes      | Mythic password                    |
| `--command`    | Yes      | Command to execute (see below)     |
| `--parameters` | No       | JSON string of command parameters  |
| `--help`       | No       | Show help message with command information and parameters expected |

### Output Format

All commands return a JSON object:

```json
{
    "success": true,
    "data": { ... },
    "error": null
}
```

### Commands

#### `help`

Display all available commands and their parameter formats. No parameters required.

```bash
python cli.py --host 10.0.0.1 --port 7443 --username admin --password password --help
```

---

#### `check_access`

Check connectivity to the Mythic server. No parameters required.

```bash
python cli.py --host 10.0.0.1 --port 7443 --username admin --password password --command check_access
```

---

#### `get_registered_agents`

List all registered agent types. No parameters required.

```bash
python cli.py ... --command get_registered_agents
```

---

#### `get_commands_for_agent`

Get all commands available for a specific agent type.

| Parameter    | Type   | Required | Description              |
|--------------|--------|----------|--------------------------|
| `agent_name` | string | Yes      | Name of the agent type   |

```bash
python cli.py ... --command get_commands_for_agent --parameters '{"agent_name": "apollo"}'
```

---

#### `get_c2_profiles`

Get all C2 profiles registered on the Mythic server. No parameters required.

```bash
python cli.py ... --command get_c2_profiles
```

---

#### `get_agent_build_parameters`

Get build parameters for a specific agent type.

| Parameter    | Type   | Required | Description              |
|--------------|--------|----------|--------------------------|
| `agent_name` | string | Yes      | Name of the agent type   |

```bash
python cli.py ... --command get_agent_build_parameters --parameters '{"agent_name": "apollo"}'
```

---

#### `list_callbacks`

List callbacks from the Mythic server.

| Parameter     | Type | Required | Default | Description                          |
|---------------|------|----------|---------|--------------------------------------|
| `active_only` | bool | No       | `true`  | Only return active callbacks         |
| `max_results` | int  | No       | `10`    | Maximum number of callbacks to return|

```bash
python cli.py ... --command list_callbacks --parameters '{"active_only": true, "max_results": 5}'
```

---

#### `create_task`

Issue a task to a callback.

| Parameter              | Type   | Required | Description                                |
|------------------------|--------|----------|--------------------------------------------|
| `command`              | string | Yes      | The command to execute                     |
| `parameters`           | dict   | Yes      | Command parameters as key/value pairs      |
| `callback_display_id`  | int    | Yes      | Display ID of the callback to task         |

```bash
python cli.py ... --command create_task --parameters '{"command": "shell", "parameters": {"command": "whoami"}, "callback_display_id": 1}'
```

Returns `{"task_id": <id>}` in the `data` field.

---

#### `get_task_output`

Retrieve output for a previously created task.

| Parameter | Type | Required | Description                       |
|-----------|------|----------|-----------------------------------|
| `task_id` | int  | Yes      | Display ID of the task            |

```bash
python cli.py ... --command get_task_output --parameters '{"task_id": 42}'
```

---

#### `upload_file`

Upload a local file to the Mythic server. The file can then be referenced by commands (e.g. for agent uploads).

| Parameter    | Type   | Required | Description                          |
|--------------|--------|----------|--------------------------------------|
| `filename`   | string | Yes      | Remote filename on the Mythic server |
| `local_path` | string | Yes      | Local filesystem path to the file    |

```bash
python cli.py ... --command upload_file --parameters '{"filename": "implant.exe", "local_path": "/tmp/implant.exe"}'
```

Returns `{"file_id": "<uuid>"}` in the `data` field.

---

#### `download_file`

Download a file that was previously retrieved by an agent.

| Parameter    | Type   | Required | Description                              |
|--------------|--------|----------|------------------------------------------|
| `file_id`    | string | Yes      | UUID of the file on the Mythic server    |
| `local_path` | string | Yes      | Local path to save the downloaded file   |

```bash
python cli.py ... --command download_file --parameters '{"file_id": "abc-123", "local_path": "/tmp/loot.txt"}'
```

---

#### `create_payload`

Build a new payload on the Mythic server.

| Parameter          | Type   | Required | Default                    | Description                                                                 |
|--------------------|--------|----------|----------------------------|-----------------------------------------------------------------------------|
| `agent_name`       | string | Yes      |                            | Agent type to build                                                         |
| `c2_profiles`      | list   | Yes      |                            | C2 profile configs (see below)                                              |
| `build_parameters` | list   | Yes      |                            | Build parameter dicts, each with `name` and `value`                         |
| `filename`         | string | Yes      |                            | Output filename for the payload                                             |
| `operating_system` | string | Yes      |                            | Target OS: `windows`, `linux`, or `macOS`                                   |
| `description`      | string | No       | `"Created via MythicClient"` | Description for the payload                                                 |

**`c2_profiles` format:**

```json
[
  {
    "c2_profile": "http",
    "c2_profile_parameters": {
      "callback_host": "https://10.0.0.1",
      "callback_port": 443
    }
  }
]
```

```bash
python cli.py ... --command create_payload --parameters '{"agent_name": "apollo", "c2_profiles": [{"c2_profile": "http", "c2_profile_parameters": {"callback_host": "https://10.0.0.1"}}], "build_parameters": [{"name": "output_type", "value": "WinExe"}], "filename": "payload.exe", "operating_system": "windows"}'
```

Returns `{"payload_id": "<uuid>"}` in the `data` field.

---

#### `create_payload_and_wait`

Create a new payload on the Mythic server and wait for the build to complete. Parameters are the same as `create_payload` with an additional `timeout` parameter.

| Parameter          | Type   | Required | Default                    | Description                                                                 |
|--------------------|--------|----------|----------------------------|-----------------------------------------------------------------------------|
| `agent_name`       | string | Yes      |                            | Agent type to build                                                         |
| `c2_profiles`      | list   | Yes      |                            | C2 profile configs (same format as `create_payload`)                        |
| `build_parameters` | list   | Yes      |                            | Build parameter dicts, each with `name` and `value`                         |
| `filename`         | string | Yes      |                            | Output filename for the payload                                             |
| `operating_system` | string | Yes      |                            | Target OS: `windows`, `linux`, or `macOS`                                   |
| `description`      | string | No       | `"Created via MythicClient"` | Description for the payload                                                 |
| `timeout`          | int    | No       | `120`                      | How long to wait for the build to complete (seconds)                        |

```bash
python cli.py ... --command create_payload_and_wait --parameters '{"agent_name": "apollo", "c2_profiles": [{"c2_profile": "http", "c2_profile_parameters": {"callback_host": "https://10.0.0.1"}}], "build_parameters": [{"name": "output_type", "value": "WinExe"}], "filename": "payload.exe", "operating_system": "windows", "timeout": 120}'
```

---

#### `download_payload`

Download a built payload from the Mythic server.

| Parameter    | Type   | Required | Description                              |
|--------------|--------|----------|------------------------------------------|
| `payload_id` | string | Yes      | UUID of the payload on the Mythic server |
| `local_path` | string | Yes      | Local path to save the downloaded payload|

```bash
python cli.py ... --command download_payload --parameters '{"payload_id": "abc-123", "local_path": "/tmp/payload.exe"}'
```

---

#### `get_payload_by_id`

Get detailed information about a payload by its UUID, including build status, C2 profile configuration, build parameters, and file metadata.

| Parameter    | Type   | Required | Description                              |
|--------------|--------|----------|------------------------------------------|
| `payload_id` | string | Yes      | UUID of the payload to look up           |

```bash
python cli.py ... --command get_payload_by_id --parameters '{"payload_id": "abc-123"}'
```

---

#### `get_payload_build_status`

Get the build status of a payload.

| Parameter    | Type   | Required | Description                              |
|--------------|--------|----------|------------------------------------------|
| `payload_id` | string | Yes      | UUID of the payload to check             |

```bash
python cli.py ... --command get_payload_build_status --parameters '{"payload_id": "abc-123"}'
```

---

#### `get_callback_by_payload_id`

Get callback information for a specific payload.

| Parameter    | Type   | Required | Description                              |
|--------------|--------|----------|------------------------------------------|
| `payload_id` | string | Yes      | UUID of the payload to find a callback for|

```bash
python cli.py ... --command get_callback_by_payload_id --parameters '{"payload_id": "abc-123"}'
```

## MCP Server Usage

The MCP server exposes the same operations as tools via the FastMCP protocol. Connection details are provided through environment variables.

### Environment Variables

| Variable         | Description                  |
|------------------|------------------------------|
| `MYTHIC_HOST`    | Mythic server hostname or IP |
| `MYTHIC_PORT`    | Mythic server port           |
| `MYTHIC_USERNAME`| Mythic username              |
| `MYTHIC_PASSWORD`| Mythic password              |

### Running

```bash
MYTHIC_HOST=10.0.0.1 MYTHIC_PORT=7443 MYTHIC_USERNAME=admin MYTHIC_PASSWORD=password python mcp.py
```

### Available Tools

The MCP server exposes the following tools, with identical semantics to the CLI commands:

- `check_access()`
- `get_registered_agents()`
- `get_commands_for_agent(agent_name)`
- `list_callbacks(active_only?, max_results?)`
- `create_task(command, parameters, callback_display_id)`
- `get_task_output(task_id)`
- `upload_file(filename, local_path)`
- `download_file(file_id, local_path)`
- `get_c2_profiles()`
- `get_agent_build_parameters(agent_name)`
- `create_payload(agent_name, c2_profiles, build_parameters, filename, operating_system, description?)`
- `get_payload_by_id(payload_id)`
- `download_payload(payload_id, local_path)`
- `get_payload_build_status(payload_id)`
- `get_callback_by_payload_id(payload_id)`
- `create_payload_and_wait(agent_name, c2_profiles, build_parameters, filename, operating_system, description?, timeout?)`

## Typical Agent Workflow

1. **Connect** — `check_access` to verify connectivity.
2. **Discover** — `get_registered_agents` to list available agent types, then `get_commands_for_agent` to understand capabilities.
3. **Build** — Use `get_c2_profiles` and `get_agent_build_parameters` to discover build options, then `create_payload` to generate a payload.
4. **Operate** — `list_callbacks` to find active sessions, `create_task` to issue commands, and `get_task_output` to retrieve results.
5. **File Transfer** — `upload_file` to stage files on the server, `download_file` to retrieve agent-collected files.
