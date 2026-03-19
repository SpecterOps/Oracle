import asyncio

from mythic import mythic, mythic_classes
from typing import Optional, List, Dict, Any

from base64 import b64encode, b64decode

class MythicClient:
    host: str
    port: int
    username: str
    password: str
    mythic_instance: Any
    
    def __init__(self, host: str, port: int, username: str, password: str):
        self.host = host
        self.port = port
        self.username = username
        self.password = password

    async def connect(self):
        try:
            self.mythic_instance = await mythic.login(
                    username=self.username,
                    password=self.password,
                    server_ip=self.host,
                    server_port=self.port
                )
        except Exception as e:
            print(f"Failed to connect to Mythic server: {e}")

    async def get_registered_agents(self) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        graphql_query = """
        query GetPayloadTypes {
            payloadtype {
                agent_type
                author
                id
                name
                supported_c2
                supported_os
                file_extension
            }
        }
        """
        
        agents = await mythic.execute_custom_query(
            mythic=self.mythic_instance,
            query=graphql_query
        )
        
        return agents
        
        
    async def get_commands_for_agent(self, agent_name: str) -> List[Dict[str, Any]]:
        agent_commands = await mythic.get_all_commands_for_payloadtype(
            mythic=self.mythic_instance,
            payload_type_name=agent_name
        )
        
        return agent_commands
        
    async def register_file(self, filename: str, data: bytes) -> str:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        file_id = await mythic.register_file(
            mythic=self.mythic_instance,
            filename=filename,
            contents=data
        )
        
        return file_id
    
    async def download_file(self, file_id: str) -> bytes:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        file_data = await mythic.download_file(
            mythic=self.mythic_instance,
            file_uuid=file_id
        )
        
        return file_data
    
    async def download_payload(self, payload_id: str) -> bytes:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        payload_data = await mythic.download_payload(
            mythic=self.mythic_instance,
            payload_uuid=payload_id
        )
        
        return payload_data
    
    async def create_task(self, command: str, parameters: Dict[str, Any], callback_display_id: int) -> str:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        task_id = await mythic.issue_task(
            mythic=self.mythic_instance,
            command_name=command,
            parameters=parameters,
            callback_display_id=callback_display_id,
        )
        
        return task_id['display_id']
    
    async def create_task_and_get_output(self, command: str, parameters: Dict[str, Any], callback_display_id: int) -> bytes:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        task_result = await mythic.issue_task_and_waitfor_task_output(
            mythic=self.mythic_instance, 
            command_name=command, 
            parameters=parameters, 
            callback_display_id=callback_display_id,
            timeout=60
        )
        
        return task_result
    
    async def get_callback_info(self, callback_display_id: int) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        active_callbacks = await mythic.get_all_callbacks(
            mythic=self.mythic_instance
        )
        
        for callback in active_callbacks:
            if callback['display_id'] == callback_display_id:
                return callback
            
        return None
    
    async def get_active_callbacks(self) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        active_callbacks = await mythic.get_all_active_callbacks(
            mythic=self.mythic_instance,
        )
        
        return active_callbacks
    
    async def get_payload_by_id(self, payload_id: str) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")

        payload_info = await mythic.execute_custom_query(
            mythic=self.mythic_instance,
            query="""
            query GetPayloadById($payload_id: String!) {
                payload(where: {uuid: {_eq: $payload_id}}) {
                    uuid
                    build_phase
                    build_message
                    build_stdout
                    build_stderr
                    os
                    description
                    creation_time
                    payloadtype {
                        name
                        agent_type
                        supported_os
                    }
                    filemetum {
                        filename_text
                        agent_file_id
                    }
                    c2profileparametersinstances {
                        c2profile {
                            name
                        }
                        c2profileparameter {
                            name
                        }
                        value
                    }
                    buildparameterinstances {
                        buildparameter {
                            name
                        }
                        value
                    }
                }
            }
            """,
            variables={"payload_id": payload_id}
        )

        return payload_info

    async def get_payload_build_status(self, payload_id: str) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        build_status = await mythic.execute_custom_query(
            mythic=self.mythic_instance,
            query="""
            query GetPayloadBuildStatus($payload_id: String!) {
                payload(where: {uuid: {_eq: $payload_id}}) {
                    uuid
                    build_phase
                    build_message
                    build_stdout
                    build_stderr
                }
            }
            """,
            variables={"payload_id": payload_id}
        )
        
        return build_status
    
    async def get_all_callbacks(self) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        all_callbacks = await mythic.get_all_callbacks(
            mythic=self.mythic_instance
        )
        
        return all_callbacks
    
    async def get_callback_by_payload_id(self, payload_id: str) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        all_callbacks = await mythic.get_all_callbacks(
            mythic=self.mythic_instance
        )
        
        for callback in all_callbacks:
            if callback['payload']['uuid'] == payload_id:
                return callback
            
        return None
    
    async def get_task_output(self, task_display_id: int) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        task_output = await mythic.get_all_task_output_by_id(
            mythic=self.mythic_instance,
            task_display_id=task_display_id
        )

        if not task_output:
            raise Exception(f"No output found for task with display ID {task_display_id}")

        if len(task_output) < 1:
            raise Exception(f"No output entries found for task with display ID {task_display_id}")
            raise Exception(f"Output field missing in task output for task with display ID {task_display_id}")

        response_text_encoded = task_output[0]['response_text']
        response_text = b64decode(response_text_encoded).decode('utf-8')
        task_output[0]['response_text'] = response_text
        
        return task_output
    
    async def get_c2_profiles(self) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        c2_profiles = await mythic.execute_custom_query(
            mythic=self.mythic_instance,
            query="""
            query GetC2Profiles {
                c2profile {
                    name
                    description
                    container_running
                    running
                    
                    c2profileparameters {
                    name
                    description
                    parameter_type
                    choices
                    default_value
                    required
                    verifier_regex
                    }
                }
            }
            """
        )
        
        return c2_profiles
    
    async def get_agent_build_parameters(self, payload_type_name: str) -> Any:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        build_parameters = await mythic.execute_custom_query(
            mythic=self.mythic_instance,
            query="""
            query GetBuildParameters($payload_type_name: String!) {
                payloadtype(where: {name: {_like: $payload_type_name}}) {
                    agent_type
                    author
                    id
                    name
                    supported_c2
                    supported_os
                    file_extension
                    buildparameters {
                    choices
                    name
                    description
                    default_value
                    verifier_regex
                    }
                }
            }
            """,
            variables={"payload_type_name": payload_type_name}
        )
        
        return build_parameters

    async def create_payload(self, payload_type_name: str, c2_profiles: List[Dict[str, Any]], build_parameters: List[Dict[str, Any]], filename: str, operating_system: str, description: str = "Created via MythicClient") -> str:
        if not self.mythic_instance:
            raise Exception("Not connected to Mythic server.")
        
        payload = await mythic.create_payload(
            mythic=self.mythic_instance,
            payload_type_name=payload_type_name,
            c2_profiles=c2_profiles,
            filename=filename,
            operating_system=operating_system,
            build_parameters=build_parameters,
            description=description,
            return_on_complete=False
        )
        
        if payload.get('status') != 'success':
            raise Exception(f"Failed to create payload: {payload.get('error', 'Unknown error')}")
        
        return payload.get('uuid', '')
    
    async def create_payload_and_wait(self, payload_type_name: str, c2_profiles: List[Dict[str, Any]], build_parameters: List[Dict[str, Any]], filename: str, operating_system: str, description: str = "Created via MythicClient", timeout: int = 120) -> Dict[str, Any]:
        payload_id = await self.create_payload(
            payload_type_name=payload_type_name,
            c2_profiles=c2_profiles,
            build_parameters=build_parameters,
            filename=filename,
            operating_system=operating_system,
            description=description
        )

        start_time = asyncio.get_event_loop().time()
        
        # Wait for the payload build to complete
        build = await self.get_payload_build_status(payload_id)
        build_status = build['payload'][0]['build_phase']
        while build_status != 'success' and build_status != 'error':
            if asyncio.get_event_loop().time() - start_time > timeout:
                raise TimeoutError(f"Payload build did not complete within {timeout} seconds.")
            await asyncio.sleep(1)
            build = await self.get_payload_build_status(payload_id)
            build_status = build['payload'][0]['build_phase']
        
        return build