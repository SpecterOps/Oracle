import os
from typing import Any, Dict, List
from contextlib import asynccontextmanager
from fastmcp import FastMCP, Context
from lib import mythicclient


def _require_env(name: str) -> str:
    value = os.environ.get(name)
    if value is None:
        raise RuntimeError(f"Missing required environment variable: {name}")
    return value


@asynccontextmanager
async def mythic_lifespan(_server: FastMCP):
    host = _require_env("MYTHIC_HOST")
    port = _require_env("MYTHIC_PORT")
    username = _require_env("MYTHIC_USERNAME")
    password = _require_env("MYTHIC_PASSWORD")

    client = mythicclient.MythicClient(host, int(port), username, password)
    await client.connect()

    if client.mythic_instance is None:
        raise RuntimeError("Failed to connect to Mythic server")

    yield {"client": client}


mcp = FastMCP("Mythic C2", lifespan=mythic_lifespan)


@mcp.tool()
async def check_access(ctx: Context) -> dict:
    """Check if the MCP server can connect to the Mythic server."""
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    return {"success": client.mythic_instance is not None}


@mcp.tool()
async def get_registered_agents(ctx: Context) -> dict:
    """List all registered agent types on the Mythic server."""
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    agents = await client.get_registered_agents()
    return {"success": True, "data": agents}


@mcp.tool()
async def get_commands_for_agent(ctx: Context, agent_name: str) -> dict:
    """Get all commands for a specific agent type.

    Args:
        agent_name: The name of the agent type to get commands for.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    commands = await client.get_commands_for_agent(agent_name)
    return {"success": True, "data": commands}


@mcp.tool()
async def list_callbacks(
    ctx: Context, active_only: bool = True, max_results: int = 10
) -> dict:
    """List callbacks from the Mythic server.

    Args:
        active_only: If true, only return active callbacks.
        max_results: Maximum number of callbacks to return.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]

    if active_only:
        callbacks = await client.get_active_callbacks()
    else:
        callbacks = await client.get_all_callbacks()

    callbacks.sort(key=lambda x: x["id"], reverse=True)
    callbacks = callbacks[:max_results]

    return {"success": True, "data": callbacks}


@mcp.tool()
async def create_task(
    ctx: Context,
    command: str,
    parameters: Dict[str, Any],
    callback_display_id: int,
) -> dict:
    """Create a new task on a callback.

    Args:
        command: The command to execute.
        parameters: Command parameters as a dictionary.
        callback_display_id: The display ID of the callback to task.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    task_id = await client.create_task(command, parameters, callback_display_id)
    return {"success": True, "data": {"task_id": task_id}}


@mcp.tool()
async def get_task_output(ctx: Context, task_id: int) -> dict:
    """Get output for a specific task.

    Args:
        task_id: The display ID of the task to get output for.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    output = await client.get_task_output(task_id)
    return {"success": True, "data": {"output": output}}


@mcp.tool()
async def upload_file(ctx: Context, filename: str, local_path: str) -> dict:
    """Upload a file to the Mythic server. This file can then be referenced in commands.

    Args:
        filename: The remote filename to use on the Mythic server.
        local_path: The local path to the file to upload.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]

    with open(local_path, "rb") as f:
        file_data = f.read()

    file_id = await client.register_file(filename, file_data)
    return {"success": True, "data": {"file_id": file_id}}


@mcp.tool()
async def download_file(ctx: Context, file_id: str, local_path: str) -> dict:
    """Download a file from the Mythic server which has been downloaded by an agent.

    Args:
        file_id: The ID of the file to download.
        local_path: The local path to save the downloaded file.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    file_data = await client.download_file(file_id)

    with open(local_path, "wb") as f:
        f.write(file_data)

    return {"success": True, "data": {"local_path": local_path}}

@mcp.tool()
async def get_c2_profiles(ctx: Context) -> dict:
    """Get all C2 profiles registered on the Mythic server."""
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    c2_profiles = await client.get_c2_profiles()
    return {"success": True, "data": c2_profiles}

@mcp.tool()
async def get_agent_build_parameters(ctx: Context, agent_name: str) -> dict:
    """Get all build parameters for a specific agent type.

    Args:
        agent_name: The name of the agent type to get build parameters for.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    build_parameters = await client.get_agent_build_parameters(agent_name)
    return {"success": True, "data": build_parameters}

@mcp.tool()
async def create_payload(
    ctx: Context,
    agent_name: str,
    c2_profiles: List[Dict[str, Any]],
    build_parameters: List[Dict[str, Any]],
    filename: str,
    operating_system: str,
    description: str = "Created via MythicClient",
) -> dict:
    """Create a new payload on the Mythic server.

    Args:
        agent_name: The name of the agent type to build.
        c2_profiles: List of C2 profile configurations. Each entry should have "c2_profile" (name like "http") and "c2_profile_parameters" (dict of parameter name/value pairs).
        build_parameters: List of build parameter dicts, each with "name" and "value" keys.
        filename: The filename for the generated payload.
        operating_system: Target OS (windows/linux/macOS).
        description: Optional description for the payload.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    payload_id = await client.create_payload(
        agent_name,
        c2_profiles,
        build_parameters,
        filename,
        operating_system,
        description,
        False,
    )
    return {"success": True, "data": {"payload_id": payload_id}}


@mcp.tool()
async def get_payload_by_id(ctx: Context, payload_id: str) -> dict:
    """Get detailed information about a payload by its UUID.

    Args:
        payload_id: The UUID of the payload to look up.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    payload_info = await client.get_payload_by_id(payload_id)
    return {"success": True, "data": payload_info}


@mcp.tool()
async def download_payload(ctx: Context, payload_id: str, local_path: str) -> dict:
    """Download a payload from the Mythic server.

    Args:
        payload_id: The UUID of the payload to download.
        local_path: The local path to save the downloaded payload.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    file_data = await client.download_payload(payload_id)

    with open(local_path, "wb") as f:
        f.write(file_data)

    return {"success": True, "data": {"local_path": local_path}}


@mcp.tool()
async def get_payload_build_status(ctx: Context, payload_id: str) -> dict:
    """Get the build status of a payload.

    Args:
        payload_id: The UUID of the payload to check.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    build_status = await client.get_payload_build_status(payload_id)
    return {"success": True, "data": build_status}


@mcp.tool()
async def get_callback_by_payload_id(ctx: Context, payload_id: str) -> dict:
    """Get callback information for a specific payload.

    Args:
        payload_id: The UUID of the payload to find a callback for.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    callback = await client.get_callback_by_payload_id(payload_id)
    return {"success": True, "data": callback}


@mcp.tool()
async def create_payload_and_wait(
    ctx: Context,
    agent_name: str,
    c2_profiles: List[Dict[str, Any]],
    build_parameters: List[Dict[str, Any]],
    filename: str,
    operating_system: str,
    description: str = "Created via MythicClient",
    timeout: int = 120,
) -> dict:
    """Create a new payload on the Mythic server and wait for the build to complete.

    Args:
        agent_name: The name of the agent type to build.
        c2_profiles: List of C2 profile configurations. Each entry should have "c2_profile" (name like "http") and "c2_profile_parameters" (dict of parameter name/value pairs).
        build_parameters: List of build parameter dicts, each with "name" and "value" keys.
        filename: The filename for the generated payload.
        operating_system: Target OS (windows/linux/macOS).
        description: Optional description for the payload.
        timeout: How long to wait for the build to complete in seconds.
    """
    client: mythicclient.MythicClient = ctx.request_context.lifespan_context["client"]
    payload_info = await client.create_payload_and_wait(
        agent_name,
        c2_profiles,
        build_parameters,
        filename,
        operating_system,
        description,
        timeout,
    )
    return {"success": True, "data": payload_info}


if __name__ == "__main__":
    mcp.run()
