# Mock Mythic Server for Protocol Testing

This document describes how to use the mock Mythic server for protocol-level testing of the agent. This is a critical part of the Tier 1 testing pipeline, allowing you to validate that your agent can perform basic check-in and tasking with a controlled C2 environment before moving on to more complex integration tests.

## Setting Up the Mock C2 Server

1. Ensure you have Docker installed and running on your local machine.
2. Build the mock Mythic server Docker image:

   ```bash
   docker build -t mock-mythic-server ./scripts/mock_mythic_server
   ```

3. Start the mock Mythic server container:

   ```bash
   docker run -d -p 8000:8000 --name mock-mythic-server mock-mythic-server
   ```

This will start the mock Mythic server and expose it on `http://localhost:8000`. The server will simulate basic Mythic C2 behavior, allowing your agent to check in, perform key exchange, and handle simple tasking. The AES key used for encryption is set in the Dockerfile and can be modified as needed for testing.

## Running Protocol Tests

With the mock Mythic server running, you can execute protocol-level tests against it. These tests will validate that your agent can:

- Successfully check in with the C2 server
- Complete the key exchange process
- Handle basic tasking and return results

A local test suite should be developed to automate these checks. You can run the tests using your preferred testing framework and ensure that all tests pass before proceeding to Tier 2.

Endpoints are available at `http://localhost:8000`. Outside of simulating the Mythic API, the mock server provides a simple interface for testing:

```
POST /queue_task            — Queue a task for an agent to receive
GET  /agents                — List all checked-in agents and their state
GET  /agents/{uuid}         — Detailed view of a single agent
GET  /agents/{uuid}/responses — All task responses received from an agent
GET  /responses             — All task responses across all agents
POST /reset                 — Clear all state (between test cases)
```

**POST /queue_task body:**
```json
{
    "agent_uuid": "",
    "command": "shell",
    "parameters": "whoami"
}
```

**GET /agents response:**
```json
{
    "count": 1,
    "agents": [
        {
            "payload_uuid": "...",
            "callback_uuid": "...",
            "checked_in": true,
            "checkin_data": { "user": "bob", "hostname": "target", ... },
            "tasks": { "queued": 3, "dispatched": 2, "pending": 1 },
            "responses": { "total": 2, "completed": 2, "errors": 0 }
        }
    ]
}
```

**GET /responses response:**
```json
{
    "count": 2,
    "responses": [
        {
            "task_id": "...",
            "status": "success",
            "user_output": "root",
            "completed": true,
            "agent_callback_uuid": "...",
            "agent_payload_uuid": "..."
        }
    ]
}

## Troubleshooting

- If the agent fails to check in, verify that the mock Mythic server is running and accessible at `http://localhost:8000`.
- Check the logs of the mock Mythic server container for any errors or issues:
  ```bash
  docker logs mock-mythic-server
  ```
- Ensure that your agent's configuration is correctly pointing to the mock Mythic server's address and port.