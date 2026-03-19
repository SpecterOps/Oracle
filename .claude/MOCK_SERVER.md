# Mock Mythic Server for Protocol Testing

This document describes how to use the mock Mythic server for protocol-level testing of the agent. This is a critical part of the Tier 1 testing pipeline, allowing you to validate that your agent can perform basic check-in and tasking with a controlled C2 environment before moving on to more complex integration tests.

## Setting Up the Mock C2 Server

1. Ensure you have Docker installed and running on your local machine.
2. Build the mock Mythic server Docker image:

   ```bash
   docker build -t mock-mythic-server ./testing-scripts/mock_mythic_server
   ```

3. Start the mock Mythic server container:

   ```bash
   docker run -d -p 8000:8000 --name mock-mythic-server mock-mythic-server
   ```

This will start the mock Mythic server and expose it on `http://localhost:8000`. The server simulates basic Mythic C2 behavior, allowing your agent to check in, perform key exchange, and handle simple tasking.

### Encryption Configuration

The Docker container runs in **AES-256 PSK mode** by default. The AES key is set in the Dockerfile CMD:

```
0jJ0acPmHYW1MBoHyoqbvbPGFjYzewnVwj6B7bJsJ2U=
```

This is a base64-encoded 32-byte key. Your agent must use this key for AES-256-CBC encryption when communicating with the mock server (see the Agent Protocol section below for details).

To run in **plaintext mode** (no encryption), override the CMD:

```bash
docker run -d -p 8000:8000 --name mock-mythic-server mock-mythic-server python3 mock_mythic_server.py
```

To use a **custom AES key**:

```bash
docker run -d -p 8000:8000 --name mock-mythic-server mock-mythic-server python3 mock_mythic_server.py --aes-key "<your-base64-32-byte-key>"
```

## Agent Protocol — POST /agent_message

This is the endpoint your agent binary communicates with. It implements the standard Mythic agent message protocol.

### Envelope Format

Both requests and responses use the same envelope format:

```
Base64( <36-byte-agent-UUID> + <payload> )
```

- **Agent UUID**: 36 ASCII characters (the payload UUID for checkin, callback UUID thereafter)
- **Payload**: JSON bytes, optionally encrypted with AES-256-CBC

### Encryption (AES-256-CBC + HMAC-SHA256)

When the server is running in AES PSK mode, the payload portion is encrypted:

**Encrypt (agent → server and server → agent):**
1. JSON-encode the payload
2. PKCS7-pad to 16-byte boundary
3. Generate a random 16-byte IV
4. AES-256-CBC encrypt with the PSK key and IV
5. Compute HMAC-SHA256(key, IV + ciphertext)
6. Final payload = `IV (16 bytes) + ciphertext + HMAC (32 bytes)`

**Decrypt:**
1. Extract IV (first 16 bytes), ciphertext (middle), MAC (last 32 bytes)
2. Verify HMAC-SHA256(key, IV + ciphertext) matches received MAC
3. AES-256-CBC decrypt with key and IV
4. Remove PKCS7 padding
5. JSON-decode

### Actions

The agent sends JSON payloads with an `action` field. Three actions are supported:

#### `checkin`

First message from the agent. Registers the agent and returns a callback UUID.

**Request:**
```json
{
    "action": "checkin",
    "os": "Linux",
    "user": "bob",
    "hostname": "target",
    "pid": 1234
}
```

The request can include any fields — they are all stored as `checkin_data`.

**Response:**
```json
{
    "action": "checkin",
    "id": "<callback_uuid>",
    "status": "success"
}
```

After checkin, the agent must use the returned `callback_uuid` (not the payload UUID) as the UUID prefix in subsequent messages.

#### `get_tasking`

Polls for queued tasks.

**Request:**
```json
{
    "action": "get_tasking",
    "tasking_size": -1
}
```

`tasking_size` of `-1` returns all pending tasks. A positive value limits the number returned.

**Response:**
```json
{
    "action": "get_tasking",
    "tasks": [
        {
            "command": "shell",
            "parameters": "whoami",
            "timestamp": 1710800000.0,
            "id": "<task_id>"
        }
    ]
}
```

#### `post_response`

Sends task results back to the server.

**Request:**
```json
{
    "action": "post_response",
    "responses": [
        {
            "task_id": "<task_id>",
            "status": "success",
            "user_output": "root",
            "error": "",
            "completed": true
        }
    ]
}
```

**Response:**
```json
{
    "action": "post_response",
    "responses": [
        {
            "task_id": "<task_id>",
            "status": "success"
        }
    ]
}
```

## Management API

These endpoints are for test harnesses to drive and inspect server state. They are not part of the Mythic agent protocol.

```
POST /queue_task              — Queue a task for an agent to receive
GET  /agents                  — List all checked-in agents and their state
GET  /agents/{uuid}           — Detailed view of a single agent
GET  /agents/{uuid}/responses — All task responses received from an agent
GET  /responses               — All task responses across all agents
POST /reset                   — Clear all state (between test cases)
```

### POST /queue_task

Queue a task for a specific agent, or broadcast to all agents.

**Request body:**
```json
{
    "agent_uuid": "<payload_uuid or callback_uuid>",
    "command": "shell",
    "parameters": "whoami"
}
```

If `agent_uuid` is `"*"` or omitted, the task is queued to **all** checked-in agents.

**Response:**
```json
{
    "queued": [
        {
            "agent_uuid": "<uuid>",
            "task_id": "<uuid>"
        }
    ]
}
```

### GET /agents

**Response:**
```json
{
    "count": 1,
    "agents": [
        {
            "payload_uuid": "...",
            "callback_uuid": "...",
            "checked_in": true,
            "checkin_data": { "user": "bob", "hostname": "target", ... },
            "checkin_time": 1710800000.0,
            "last_seen": 1710800010.0,
            "tasks": { "queued": 3, "dispatched": 2, "pending": 1 },
            "responses": { "total": 2, "completed": 2, "errors": 0 },
            "get_tasking_count": 5,
            "post_response_count": 2
        }
    ]
}
```

### GET /agents/{uuid}

Returns the same fields as the `/agents` list entry, plus:

- `task_queue` — Full task list with `task_id`, `command`, `parameters`, `dispatched`, `queued_at`, `dispatched_at`
- `responses_list` — Full response history with `task_id`, `status`, `user_output`, `error`, `completed`, `received_at`

### GET /agents/{uuid}/responses

**Response:**
```json
{
    "agent_uuid": "...",
    "count": 2,
    "responses": [
        {
            "task_id": "...",
            "status": "success",
            "user_output": "root",
            "error": "",
            "completed": true,
            "received_at": 1710800010.0
        }
    ]
}
```

### GET /responses

All task responses across all agents.

**Response:**
```json
{
    "count": 2,
    "responses": [
        {
            "task_id": "...",
            "status": "success",
            "user_output": "root",
            "error": "",
            "completed": true,
            "received_at": 1710800010.0,
            "agent_callback_uuid": "...",
            "agent_payload_uuid": "..."
        }
    ]
}
```

### POST /reset

Clears all state. Use between test cases.

**Response:**
```json
{
    "status": "reset"
}
```

## Troubleshooting

- If the agent fails to check in, verify that the mock Mythic server is running and accessible at `http://localhost:8000`.
- Check the logs of the mock Mythic server container for any errors or issues:
  ```bash
  docker logs mock-mythic-server
  ```
- Ensure that your agent's configuration is correctly pointing to the mock Mythic server's address and port.
- If you see HMAC verification failures, check that both the agent and server are using the same AES key and that the encrypt/decrypt order (IV + ciphertext + HMAC) matches.
