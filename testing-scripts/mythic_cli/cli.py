from dataclasses import dataclass
from typing import Optional, List, Dict, Any
import json
import asyncio
import argparse
from lib import mythicclient, utils

@dataclass
class CreateTaskParameters:
    command: str
    parameters: Dict[str, Any]
    callback_display_id: int
    
@dataclass
class UploadFileParameters:
    filename: str
    local_path: str
    
@dataclass
class DownloadFileParameters:
    file_id: str
    local_path: str
    
@dataclass
class GetTaskOutputParameters:
    task_id: int
    
@dataclass
class ListCallbacksParameters:
    active_only: bool = True
    max_results: int = 10
    
@dataclass
class GetCommandsForAgentParameters:
    agent_name: str
    
@dataclass
class GetAgentBuildParametersParameters:
    agent_name: str
    
@dataclass
class CreatePayloadParameters:
    agent_name: str
    c2_profiles: List[Dict[str, Any]]
    build_parameters: List[Dict[str, Any]]
    filename: str
    operating_system: str
    description: Optional[str] = "Created via MythicClient"
    
@dataclass
class DownloadPayloadParameters:
    payload_id: str
    local_path: str
    
@dataclass
class GetPayloadBuildStatusParameters:
    payload_id: str
    
@dataclass
class GetCallbackByPayloadIdParameters:
    payload_id: str
    
@dataclass
class CreatePayloadAndWaitParameters:
    agent_name: str
    c2_profiles: List[Dict[str, Any]]
    build_parameters: List[Dict[str, Any]]
    filename: str
    operating_system: str
    description: Optional[str] = "Created via MythicClient"
    timeout: int = 120
    
@dataclass
class GetPayloadByIdParameters:
    payload_id: str
    
@dataclass
class CommandResult:
    success: bool
    data: Optional[Any] = None
    error: Optional[str] = None
    
    def to_json(self) -> str:
        return json.dumps(self.__dict__, indent=4)

async def main():
    parser = argparse.ArgumentParser(description="Mythic CLI")
    parser.add_argument("--host", required=True, help="Mythic server host")
    parser.add_argument("--port", type=int, required=True, help="Mythic server port")
    parser.add_argument("--username", required=True, help="Mythic username")
    parser.add_argument("--password", required=True, help="Mythic password")
    parser.add_argument("--command", help="Command to execute", choices=["help", 
                                                                         "check_access", 
                                                                         "list_callbacks", 
                                                                         "create_task", 
                                                                         "get_task_output", 
                                                                         "upload_file", 
                                                                         "download_file", 
                                                                         "get_payload_by_id",
                                                                         "get_registered_agents", 
                                                                         "get_commands_for_agent",
                                                                         "get_c2_profiles",
                                                                         "get_agent_build_parameters",
                                                                         "create_payload",
                                                                         "download_payload",
                                                                         "get_payload_build_status",
                                                                         "get_callback_by_payload_id",
                                                                         "create_payload_and_wait"], required=True)
    parser.add_argument("--parameters", required=False, help="Command parameters in JSON format")
    args = parser.parse_args()
    
    cli = mythicclient.MythicClient(args.host, args.port, args.username, args.password)
    try:
        await cli.connect()
    except Exception as e:
        print(f"Error connecting to Mythic server: {e}")
        return
    
    if args.command == "help":
        help_text = """
        Available Commands:
        - check_access: Check if the CLI can connect to the Mythic server.
        - get_registered_agents: List all registered agent types on the Mythic server.
        - get_commands_for_agent: Get all commands for a specific agent type. Parameters: {"agent_name": "agent_type_name"}
        - list_callbacks: List callbacks. Parameters: {"active_only": true, "max_results": 10}
        - create_task: Create a new task. Parameters: {"command": "command_string", "parameters": {"param1": "value1"}, "callback_display_id": 1}
        - get_task_output: Get output for a specific task. Parameters: {"task_id": "task_id_string"}
        - upload_file: Upload a file to the Mythic server. This file can then be referenced in commands. Parameters: {"filename": "remote_filename", "local_path": "/path/to/local/file"}
        - download_file: Download a file from the Mythic server which has been downloaded by an agent. Parameters: {"file_id": "file_id_string", "local_path": "/path/to/save/file"}
        - download_payload: Download a payload from the Mythic server. Parameters: {"payload_id": "payload_id_string", "local_path": "/path/to/save/payload"}
        - get_c2_profiles: Get all C2 profiles registered on the Mythic server.
        - get_agent_build_parameters: Get build parameters for a specific agent type. Parameters: {"agent_name": "agent_type_name"}
        - create_payload: Create a new payload on the Mythic server. Returns instantly but build continues in background. Parameters: {"agent_name": "agent_type_name", "c2_profiles": [{"c2_profile": "profile name (like http)", "c2_profile_parameters": {"parameter_name1": "parameter_value1", "parameter_name2": "parameter_value2"}}], "build_parameters": [{"name": "parameter_name", "value": "parameter_value"}], "filename": "payload_filename", "operating_system": "windows/linux/macOS", "description": "optional description"}
        - create_payload_and_wait: Create a new payload on the Mythic server and wait for the build to complete. Parameters are the same as create_payload with an additional "timeout" parameter for how long to wait for the build to complete (default 120 seconds).
        - get_payload_build_status: Get the build status of a payload. Parameters: {"payload_id": "uuid_from_create_payload_response"}
        - get_callback_by_payload_id: Get callback information for a payload. Parameters: {"payload_id": "uuid_from_create_payload_response"}
        - get_payload_by_id: Get detailed information about a payload by its UUID. Parameters: {"payload_id": "uuid_from_create_payload_response"}
        """
        print(help_text)
        
    elif args.command == "get_payload_by_id":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetPayloadByIdParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetPayloadByIdParameters, args.parameters)
        payload_info = await cli.get_payload_by_id(params.payload_id)
        result = CommandResult(success=True, data=payload_info)
        print(result.to_json())
        
    elif args.command == "download_payload":
        if not args.parameters:
            return print("Missing Parameters: {}".format(DownloadPayloadParameters.__annotations__))
        
        params = utils.dataclass_from_json(DownloadPayloadParameters, args.parameters)
        file_data = await cli.download_payload(params.payload_id)
        with open(params.local_path, "wb") as f:
            f.write(file_data)
            
        result = CommandResult(success=True, data={"local_path": params.local_path})
        print(result.to_json())
        
    elif args.command == "create_payload_and_wait":
        if not args.parameters:
            return print("Missing Parameters: {}".format(CreatePayloadAndWaitParameters.__annotations__))
        
        params = utils.dataclass_from_json(CreatePayloadAndWaitParameters, args.parameters)
        payload_info = await cli.create_payload_and_wait(params.agent_name, 
                                                          params.c2_profiles, 
                                                          params.build_parameters, 
                                                          params.filename, 
                                                          params.operating_system, 
                                                          params.description,
                                                          params.timeout)
        result = CommandResult(success=True, data=payload_info)
        print(result.to_json())
    
    elif args.command == "check_access":
        result = CommandResult(success=cli.mythic_instance is not None)
        print(result.to_json())
        
    elif args.command == "get_c2_profiles":
        c2_profiles = await cli.get_c2_profiles()
        result = CommandResult(success=True, data=c2_profiles)
        print(result.to_json())
        
    elif args.command == "get_callback_by_payload_id":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetCallbackByPayloadIdParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetCallbackByPayloadIdParameters, args.parameters)
        payload_info = await cli.get_callback_by_payload_id(params.payload_id)
        result = CommandResult(success=True, data=payload_info)
        print(result.to_json())
        
    elif args.command == "get_payload_build_status":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetPayloadBuildStatusParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetPayloadBuildStatusParameters, args.parameters)
        build_status = await cli.get_payload_build_status(params.payload_id)
        result = CommandResult(success=True, data=build_status)
        print(result.to_json())
        
    elif args.command == "get_agent_build_parameters":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetAgentBuildParametersParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetAgentBuildParametersParameters, args.parameters)
        build_parameters = await cli.get_agent_build_parameters(params.agent_name)
        result = CommandResult(success=True, data=build_parameters)
        print(result.to_json())
        
    elif args.command == "create_payload":
        if not args.parameters:
            return print("Missing Parameters: {}".format(CreatePayloadParameters.__annotations__))
        
        params = utils.dataclass_from_json(CreatePayloadParameters, args.parameters)
        payload_id = await cli.create_payload(params.agent_name, 
                                              params.c2_profiles, 
                                              params.build_parameters, 
                                              params.filename, 
                                              params.operating_system, 
                                              params.description, 
                                              False)
        result = CommandResult(success=True, data={"payload_id": payload_id})
        print(result.to_json())
        
    elif args.command == "get_registered_agents":
        agents = await cli.get_registered_agents()
        result = CommandResult(success=True, data=agents)
        print(result.to_json())
        
    elif args.command == "get_commands_for_agent":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetCommandsForAgentParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetCommandsForAgentParameters, args.parameters)
        commands = await cli.get_commands_for_agent(params.agent_name)
        result = CommandResult(success=True, data=commands)
        print(result.to_json())
        
    elif args.command == "list_callbacks":
        params = utils.dataclass_from_json(ListCallbacksParameters, args.parameters)
        if params.active_only:
            callbacks = await cli.get_active_callbacks()
        else:
            callbacks = await cli.get_all_callbacks()
            
        callbacks.sort(key=lambda x: x["id"], reverse=True)
        callbacks = callbacks[:params.max_results]
        
        result = CommandResult(success=True, data=callbacks)
        print(result.to_json())
        
    elif args.command == "create_task":
        if not args.parameters:
            return print("Missing Parameters: {}".format(CreateTaskParameters.__annotations__))
        
        params = utils.dataclass_from_json(CreateTaskParameters, args.parameters)
        task_id = await cli.create_task(params.command, params.parameters, params.callback_display_id)
        result = CommandResult(success=True, data={"task_id": task_id})
        print(result.to_json())
        
    elif args.command == "get_task_output":
        if not args.parameters:
            return print("Missing Parameters: {}".format(GetTaskOutputParameters.__annotations__))
        
        params = utils.dataclass_from_json(GetTaskOutputParameters, args.parameters)
        output = await cli.get_task_output(params.task_id)
        result = CommandResult(success=True, data={"output": output})
        print(result.to_json())
        
    elif args.command == "upload_file":
        if not args.parameters:
            return print("Missing Parameters: {}".format(UploadFileParameters.__annotations__))
        
        params = utils.dataclass_from_json(UploadFileParameters, args.parameters)
        with open(params.local_path, "rb") as f:
            file_data = f.read()
        
        file_id = await cli.register_file(params.filename, file_data)
        result = CommandResult(success=True, data={"file_id": file_id})
        print(result.to_json())
        
    elif args.command == "download_file":
        if not args.parameters:
            return print("Missing Parameters: {}".format(DownloadFileParameters.__annotations__))
        
        params = utils.dataclass_from_json(DownloadFileParameters, args.parameters)
        file_data = await cli.download_file(params.file_id)
        with open(params.local_path, "wb") as f:
            f.write(file_data)
            
        result = CommandResult(success=True, data={"local_path": params.local_path})
        print(result.to_json())
        
    else:
        print("Unknown command")
        
if __name__ == "__main__":
    asyncio.run(main())