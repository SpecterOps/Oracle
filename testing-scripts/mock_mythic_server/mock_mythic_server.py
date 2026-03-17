#!/usr/bin/env python3
"""
mock_c2_server.py — Lightweight Mock Mythic C2 Server

A faithful implementation of the Mythic agent protocol endpoints,
designed to be driven by the agent's own unit/integration tests.

Agent-facing:
    POST /agent_message         — Standard Mythic agent message endpoint

Management API (for agent tests to drive and inspect):
    POST /queue_task            — Queue a task for an agent to receive
    GET  /agents                — List all checked-in agents and their state
    GET  /agents/{uuid}         — Detailed view of a single agent
    GET  /agents/{uuid}/responses — All task responses received from an agent
    GET  /responses             — All task responses across all agents
    POST /reset                 — Clear all state (between test cases)

Usage:
    # Plaintext mode (no encryption)
    python mock_c2_server.py

    # AES-256 PSK mode
    python mock_c2_server.py --aes-key "base64-encoded-32-byte-key"

    # Custom port
    python mock_c2_server.py --port 9000
"""

import argparse
import base64
import json
import logging
import os
import sys
import time
import uuid
from dataclasses import dataclass, field
from enum import Enum, auto
from pathlib import Path
from typing import Optional

from aiohttp import web

# ---------------------------------------------------------------------------
# Logging
# ---------------------------------------------------------------------------

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
)
log = logging.getLogger("mock_c2")


# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

class EncryptionMode(Enum):
    PLAINTEXT = auto()
    AES_PSK = auto()


@dataclass
class ServerConfig:
    host: str = "0.0.0.0"
    port: int = 8080
    encryption: EncryptionMode = EncryptionMode.PLAINTEXT
    aes_key: Optional[bytes] = None


# ---------------------------------------------------------------------------
# Crypto — AES-256-CBC with PKCS7 (matches Mythic default)
# ---------------------------------------------------------------------------

def _pad_pkcs7(data: bytes, bs: int = 16) -> bytes:
    n = bs - (len(data) % bs)
    return data + bytes([n] * n)


def _unpad_pkcs7(data: bytes) -> bytes:
    n = data[-1]
    if n > 16 or n == 0:
        raise ValueError("Invalid PKCS7 padding")
    return data[:-n]


def _hmac_sha256(key: bytes, data: bytes) -> bytes:
    import hmac
    import hashlib
    return hmac.new(key, data, hashlib.sha256).digest()


def aes_encrypt(plaintext: bytes, key: bytes) -> bytes:
    from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes
    iv = os.urandom(16)
    enc = Cipher(algorithms.AES(key), modes.CBC(iv)).encryptor()
    ct = enc.update(_pad_pkcs7(plaintext)) + enc.finalize()
    mac = _hmac_sha256(key, iv + ct)
    return iv + ct + mac


def aes_decrypt(blob: bytes, key: bytes) -> bytes:
    from cryptography.hazmat.primitives.ciphers import Cipher, algorithms, modes
    if len(blob) < 16 + 16 + 32:
        raise ValueError("Ciphertext too short")
    iv = blob[:16]
    ct = blob[16:-32]
    mac_received = blob[-32:]
    mac_computed = _hmac_sha256(key, iv + ct)
    if mac_received != mac_computed:
        raise ValueError("HMAC verification failed")
    dec = Cipher(algorithms.AES(key), modes.CBC(iv)).decryptor()
    return _unpad_pkcs7(dec.update(ct) + dec.finalize())


# ---------------------------------------------------------------------------
# Data model
# ---------------------------------------------------------------------------

@dataclass
class QueuedTask:
    task_id: str
    command: str
    parameters: str
    queued_at: float = field(default_factory=time.time)
    dispatched: bool = False
    dispatched_at: Optional[float] = None


@dataclass
class TaskResponse:
    task_id: str
    status: str
    user_output: str = ""
    error: str = ""
    completed: bool = False
    received_at: float = field(default_factory=time.time)

    def to_dict(self) -> dict:
        return {
            "task_id": self.task_id,
            "status": self.status,
            "user_output": self.user_output,
            "error": self.error,
            "completed": self.completed,
            "received_at": self.received_at,
        }


@dataclass
class Agent:
    payload_uuid: str
    callback_uuid: str = ""
    checked_in: bool = False
    checkin_data: dict = field(default_factory=dict)
    checkin_time: Optional[float] = None
    last_seen: Optional[float] = None
    task_queue: list[QueuedTask] = field(default_factory=list)
    responses: list[TaskResponse] = field(default_factory=list)
    get_tasking_count: int = 0
    post_response_count: int = 0

    def summary(self) -> dict:
        return {
            "payload_uuid": self.payload_uuid,
            "callback_uuid": self.callback_uuid,
            "checked_in": self.checked_in,
            "checkin_data": self.checkin_data,
            "checkin_time": self.checkin_time,
            "last_seen": self.last_seen,
            "tasks": {
                "queued": len(self.task_queue),
                "dispatched": sum(1 for t in self.task_queue if t.dispatched),
                "pending": sum(1 for t in self.task_queue if not t.dispatched),
            },
            "responses": {
                "total": len(self.responses),
                "completed": sum(1 for r in self.responses if r.completed),
                "errors": sum(1 for r in self.responses if r.status == "error"),
            },
            "get_tasking_count": self.get_tasking_count,
            "post_response_count": self.post_response_count,
        }

    def detail(self) -> dict:
        d = self.summary()
        d["task_queue"] = [
            {
                "task_id": t.task_id,
                "command": t.command,
                "parameters": t.parameters,
                "dispatched": t.dispatched,
                "queued_at": t.queued_at,
                "dispatched_at": t.dispatched_at,
            }
            for t in self.task_queue
        ]
        d["responses_list"] = [r.to_dict() for r in self.responses]
        return d


class AgentStore:
    """Thread-safe-ish store for agent state. Fine for single-process aiohttp."""

    def __init__(self):
        self._by_payload: dict[str, Agent] = {}
        self._by_callback: dict[str, Agent] = {}

    def reset(self):
        self._by_payload.clear()
        self._by_callback.clear()

    def resolve(self, uuid_str: str) -> Optional[Agent]:
        return self._by_payload.get(uuid_str) or self._by_callback.get(uuid_str)

    def checkin(self, payload_uuid: str, checkin_data: dict) -> Agent:
        agent = self._by_payload.get(payload_uuid)
        if not agent:
            agent = Agent(payload_uuid=payload_uuid)
            self._by_payload[payload_uuid] = agent

        agent.checked_in = True
        agent.checkin_data = checkin_data
        agent.checkin_time = time.time()
        agent.last_seen = agent.checkin_time
        agent.callback_uuid = str(uuid.uuid4())
        self._by_callback[agent.callback_uuid] = agent

        log.info(
            "Checkin: payload=%s callback=%s user=%s@%s pid=%s",
            payload_uuid,
            agent.callback_uuid,
            checkin_data.get("user", "?"),
            checkin_data.get("hostname", "?"),
            checkin_data.get("pid", "?"),
        )
        return agent

    def queue_task(self, target_uuid: str, command: str,
                   parameters: str = "") -> Optional[QueuedTask]:
        agent = self.resolve(target_uuid)
        if not agent:
            return None
        task = QueuedTask(
            task_id=str(uuid.uuid4()),
            command=command,
            parameters=parameters,
        )
        agent.task_queue.append(task)
        log.info("Task queued: agent=%s task=%s cmd=%s",
                 target_uuid, task.task_id, command)
        return task

    def all_agents(self) -> list[Agent]:
        # Deduplicate (payload and callback point to same object)
        seen = set()
        out = []
        for a in self._by_payload.values():
            if id(a) not in seen:
                seen.add(id(a))
                out.append(a)
        return out

    def all_responses(self) -> list[dict]:
        out = []
        for a in self.all_agents():
            for r in a.responses:
                entry = r.to_dict()
                entry["agent_callback_uuid"] = a.callback_uuid
                entry["agent_payload_uuid"] = a.payload_uuid
                out.append(entry)
        return out


# ---------------------------------------------------------------------------
# Mythic protocol envelope
# ---------------------------------------------------------------------------

def decode_agent_message(body: bytes, config: ServerConfig) -> tuple[str, dict]:
    decoded = base64.b64decode(body)
    agent_uuid = decoded[:36].decode("ascii")
    payload = decoded[36:]
    if config.encryption == EncryptionMode.AES_PSK and config.aes_key:
        payload = aes_decrypt(payload, config.aes_key)
    return agent_uuid, json.loads(payload)


def encode_response(resp_uuid: str, data: dict, config: ServerConfig) -> bytes:
    payload = json.dumps(data).encode()
    if config.encryption == EncryptionMode.AES_PSK and config.aes_key:
        payload = aes_encrypt(payload, config.aes_key)
    return base64.b64encode(resp_uuid.encode("ascii") + payload)


# ---------------------------------------------------------------------------
# Mythic action handlers
# ---------------------------------------------------------------------------

def handle_checkin(agent_uuid: str, msg: dict, store: AgentStore) -> tuple[str, dict]:
    agent = store.checkin(agent_uuid, msg)
    return agent.callback_uuid, {
        "action": "checkin",
        "id": agent.callback_uuid,
        "status": "success",
    }


def handle_get_tasking(agent_uuid: str, msg: dict,
                       store: AgentStore) -> tuple[str, dict]:
    agent = store.resolve(agent_uuid)
    if not agent:
        log.warning("get_tasking from unknown UUID: %s", agent_uuid)
        return agent_uuid, {"action": "get_tasking", "tasks": []}

    agent.last_seen = time.time()
    agent.get_tasking_count += 1

    tasking_size = msg.get("tasking_size", -1)
    pending = [t for t in agent.task_queue if not t.dispatched]
    if tasking_size > 0:
        pending = pending[:tasking_size]

    tasks_out = []
    for t in pending:
        t.dispatched = True
        t.dispatched_at = time.time()
        tasks_out.append({
            "command": t.command,
            "parameters": t.parameters,
            "timestamp": t.queued_at,
            "id": t.task_id,
        })

    if tasks_out:
        log.info("Dispatched %d task(s) to %s", len(tasks_out), agent_uuid)

    return agent_uuid, {"action": "get_tasking", "tasks": tasks_out}


def handle_post_response(agent_uuid: str, msg: dict,
                         store: AgentStore) -> tuple[str, dict]:
    agent = store.resolve(agent_uuid)
    if not agent:
        log.warning("post_response from unknown UUID: %s", agent_uuid)
        return agent_uuid, {"action": "post_response", "responses": []}

    agent.last_seen = time.time()
    agent.post_response_count += 1

    acks = []
    for r in msg.get("responses", []):
        task_id = r.get("task_id", "")
        result = TaskResponse(
            task_id=task_id,
            status=r.get("status", "success"),
            user_output=r.get("user_output", ""),
            error=r.get("error", ""),
            completed=r.get("completed", False),
        )
        agent.responses.append(result)
        acks.append({"task_id": task_id, "status": "success"})
        log.info(
            "Response: task=%s status=%s completed=%s len=%d",
            task_id, result.status, result.completed, len(result.user_output),
        )

    return agent_uuid, {"action": "post_response", "responses": acks}


ACTION_HANDLERS = {
    "checkin": handle_checkin,
    "get_tasking": handle_get_tasking,
    "post_response": handle_post_response,
}


# ---------------------------------------------------------------------------
# Route: Agent message endpoint
# ---------------------------------------------------------------------------

async def agent_message(request: web.Request) -> web.Response:
    config: ServerConfig = request.app["config"]
    store: AgentStore = request.app["store"]

    body = await request.read()
    try:
        agent_uuid, msg = decode_agent_message(body, config)
    except Exception as e:
        log.error("Decode failed: %s", e)
        return web.Response(status=400, text=str(e))

    action = msg.get("action", "")
    handler = ACTION_HANDLERS.get(action)
    if not handler:
        log.warning("Unknown action: %s", action)
        return web.Response(status=400, text=f"Unknown action: {action}")

    resp_uuid, resp_data = handler(agent_uuid, msg, store)
    encoded = encode_response(resp_uuid, resp_data, config)
    return web.Response(body=encoded, content_type="application/octet-stream")


# ---------------------------------------------------------------------------
# Route: POST /queue_task
# ---------------------------------------------------------------------------

async def queue_task(request: web.Request) -> web.Response:
    """
    Queue a task for a specific agent.

    POST body:
    {
        "agent_uuid": "<payload or callback uuid>",
        "command": "shell",
        "parameters": "whoami"
    }

    If agent_uuid is omitted or "*", the task is queued to ALL checked-in agents.
    """
    store: AgentStore = request.app["store"]
    data = await request.json()

    command = data.get("command", "")
    parameters = data.get("parameters", "")
    target = data.get("agent_uuid", "*")

    if not command:
        return web.json_response(
            {"error": "command is required"}, status=400
        )

    queued = []
    if target == "*":
        for agent in store.all_agents():
            if agent.checked_in:
                task = store.queue_task(agent.callback_uuid, command, parameters)
                if task:
                    queued.append({
                        "agent_uuid": agent.callback_uuid,
                        "task_id": task.task_id,
                    })
    else:
        task = store.queue_task(target, command, parameters)
        if task:
            queued.append({"agent_uuid": target, "task_id": task.task_id})
        else:
            return web.json_response(
                {"error": f"Agent not found: {target}"}, status=404
            )

    return web.json_response({"queued": queued})


# ---------------------------------------------------------------------------
# Route: GET /agents
# ---------------------------------------------------------------------------

async def list_agents(request: web.Request) -> web.Response:
    store: AgentStore = request.app["store"]
    agents = [a.summary() for a in store.all_agents()]
    return web.json_response({"agents": agents, "count": len(agents)})


# ---------------------------------------------------------------------------
# Route: GET /agents/{uuid}
# ---------------------------------------------------------------------------

async def get_agent(request: web.Request) -> web.Response:
    store: AgentStore = request.app["store"]
    agent_uuid = request.match_info["uuid"]
    agent = store.resolve(agent_uuid)
    if not agent:
        return web.json_response({"error": "Agent not found"}, status=404)
    return web.json_response(agent.detail())


# ---------------------------------------------------------------------------
# Route: GET /agents/{uuid}/responses
# ---------------------------------------------------------------------------

async def get_agent_responses(request: web.Request) -> web.Response:
    store: AgentStore = request.app["store"]
    agent_uuid = request.match_info["uuid"]
    agent = store.resolve(agent_uuid)
    if not agent:
        return web.json_response({"error": "Agent not found"}, status=404)
    return web.json_response({
        "agent_uuid": agent_uuid,
        "responses": [r.to_dict() for r in agent.responses],
        "count": len(agent.responses),
    })


# ---------------------------------------------------------------------------
# Route: GET /responses
# ---------------------------------------------------------------------------

async def all_responses(request: web.Request) -> web.Response:
    store: AgentStore = request.app["store"]
    responses = store.all_responses()
    return web.json_response({"responses": responses, "count": len(responses)})


# ---------------------------------------------------------------------------
# Route: POST /reset
# ---------------------------------------------------------------------------

async def reset(request: web.Request) -> web.Response:
    store: AgentStore = request.app["store"]
    store.reset()
    log.info("State reset")
    return web.json_response({"status": "reset"})


# ---------------------------------------------------------------------------
# App factory
# ---------------------------------------------------------------------------

def build_app(config: ServerConfig) -> web.Application:
    app = web.Application()
    app["config"] = config
    app["store"] = AgentStore()

    # Mythic agent endpoint
    app.router.add_post("/agent_message", agent_message)

    # Management API
    app.router.add_post("/queue_task", queue_task)
    app.router.add_get("/agents", list_agents)
    app.router.add_get("/agents/{uuid}", get_agent)
    app.router.add_get("/agents/{uuid}/responses", get_agent_responses)
    app.router.add_get("/responses", all_responses)
    app.router.add_post("/reset", reset)

    return app


# ---------------------------------------------------------------------------
# CLI
# ---------------------------------------------------------------------------

def main():
    parser = argparse.ArgumentParser(description="Mock Mythic C2 Server")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8000)
    parser.add_argument(
        "--aes-key", default=None,
        help="Base64-encoded 32-byte AES key for PSK encryption",
    )
    args = parser.parse_args()

    config = ServerConfig(host=args.host, port=args.port)

    if args.aes_key:
        config.encryption = EncryptionMode.AES_PSK
        config.aes_key = base64.b64decode(args.aes_key)
        if len(config.aes_key) != 32:
            log.error("AES key must be exactly 32 bytes")
            sys.exit(1)

    app = build_app(config)

    log.info(
        "Mock C2 starting on %s:%d (encryption=%s)",
        config.host, config.port, config.encryption.name,
    )
    log.info("Agent endpoint:  POST /agent_message")
    log.info("Management API:  GET /agents, GET /responses, POST /queue_task, POST /reset")

    web.run_app(app, host=config.host, port=config.port, print=None)


if __name__ == "__main__":
    main()