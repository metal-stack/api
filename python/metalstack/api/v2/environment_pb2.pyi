from buf.validate import validate_pb2 as _validate_pb2
from metalstack.api.v2 import common_pb2 as _common_pb2
from metalstack.api.v2 import predefined_rules_pb2 as _predefined_rules_pb2
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class Environment(_message.Message):
    __slots__ = ("uuid", "name", "description", "meta", "contact_details", "metal_console_port", "after_login_url")
    UUID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    META_FIELD_NUMBER: _ClassVar[int]
    CONTACT_DETAILS_FIELD_NUMBER: _ClassVar[int]
    METAL_CONSOLE_PORT_FIELD_NUMBER: _ClassVar[int]
    AFTER_LOGIN_URL_FIELD_NUMBER: _ClassVar[int]
    uuid: str
    name: str
    description: str
    meta: _common_pb2.Meta
    contact_details: str
    metal_console_port: int
    after_login_url: str
    def __init__(self, uuid: _Optional[str] = ..., name: _Optional[str] = ..., description: _Optional[str] = ..., meta: _Optional[_Union[_common_pb2.Meta, _Mapping]] = ..., contact_details: _Optional[str] = ..., metal_console_port: _Optional[int] = ..., after_login_url: _Optional[str] = ...) -> None: ...

class EnvironmentServiceInfoRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class EnvironmentServiceInfoResponse(_message.Message):
    __slots__ = ("environment",)
    ENVIRONMENT_FIELD_NUMBER: _ClassVar[int]
    environment: Environment
    def __init__(self, environment: _Optional[_Union[Environment, _Mapping]] = ...) -> None: ...
