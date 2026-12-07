from buf.validate import validate_pb2 as _validate_pb2
from metalstack.api.v2 import common_pb2 as _common_pb2
from metalstack.api.v2 import predefined_rules_pb2 as _predefined_rules_pb2
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from typing import ClassVar as _ClassVar, Optional as _Optional

DESCRIPTOR: _descriptor.FileDescriptor

class EnvironmentServiceInfoRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class EnvironmentServiceInfoResponse(_message.Message):
    __slots__ = ("description", "metal_console_port", "after_login_url")
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    METAL_CONSOLE_PORT_FIELD_NUMBER: _ClassVar[int]
    AFTER_LOGIN_URL_FIELD_NUMBER: _ClassVar[int]
    description: str
    metal_console_port: str
    after_login_url: str
    def __init__(self, description: _Optional[str] = ..., metal_console_port: _Optional[str] = ..., after_login_url: _Optional[str] = ...) -> None: ...
