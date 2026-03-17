import json
from typing import Any

def dataclass_from_json(cls, json_data) -> Any:
    if isinstance(json_data, str):
        json_data = json.loads(json_data)
    
    if not isinstance(json_data, dict):
        raise ValueError("JSON data must be a dictionary to convert to dataclass.")
    
    field_names = {field.name for field in cls.__dataclass_fields__.values()}
    filtered_data = {key: value for key, value in json_data.items() if key in field_names}
    
    return cls(**filtered_data)
    