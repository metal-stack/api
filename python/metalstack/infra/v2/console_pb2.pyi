from buf.validate import validate_pb2 as _validate_pb2
from metalstack.api.v2 import common_pb2 as _common_pb2
from metalstack.api.v2 import predefined_rules_pb2 as _predefined_rules_pb2
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ConsoleAttachErrorReason(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    CONSOLE_ATTACH_ERROR_REASON_UNSPECIFIED: _ClassVar[ConsoleAttachErrorReason]
    CONSOLE_ATTACH_ERROR_REASON_MACHINE_NOT_IN_PARTITION: _ClassVar[ConsoleAttachErrorReason]
    CONSOLE_ATTACH_ERROR_REASON_SOL_BUSY: _ClassVar[ConsoleAttachErrorReason]
    CONSOLE_ATTACH_ERROR_REASON_BMC_UNREACHABLE: _ClassVar[ConsoleAttachErrorReason]
    CONSOLE_ATTACH_ERROR_REASON_INTERNAL: _ClassVar[ConsoleAttachErrorReason]
CONSOLE_ATTACH_ERROR_REASON_UNSPECIFIED: ConsoleAttachErrorReason
CONSOLE_ATTACH_ERROR_REASON_MACHINE_NOT_IN_PARTITION: ConsoleAttachErrorReason
CONSOLE_ATTACH_ERROR_REASON_SOL_BUSY: ConsoleAttachErrorReason
CONSOLE_ATTACH_ERROR_REASON_BMC_UNREACHABLE: ConsoleAttachErrorReason
CONSOLE_ATTACH_ERROR_REASON_INTERNAL: ConsoleAttachErrorReason

class WaitForConsoleSessionRequest(_message.Message):
    __slots__ = ("partition",)
    PARTITION_FIELD_NUMBER: _ClassVar[int]
    partition: str
    def __init__(self, partition: _Optional[str] = ...) -> None: ...

class WaitForConsoleSessionResponse(_message.Message):
    __slots__ = ("open", "keepalive")
    OPEN_FIELD_NUMBER: _ClassVar[int]
    KEEPALIVE_FIELD_NUMBER: _ClassVar[int]
    open: OpenConsoleSession
    keepalive: ConsoleKeepalive
    def __init__(self, open: _Optional[_Union[OpenConsoleSession, _Mapping]] = ..., keepalive: _Optional[_Union[ConsoleKeepalive, _Mapping]] = ...) -> None: ...

class OpenConsoleSession(_message.Message):
    __slots__ = ("session_id", "machine_uuid", "initial_size", "force")
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    MACHINE_UUID_FIELD_NUMBER: _ClassVar[int]
    INITIAL_SIZE_FIELD_NUMBER: _ClassVar[int]
    FORCE_FIELD_NUMBER: _ClassVar[int]
    session_id: str
    machine_uuid: str
    initial_size: TerminalSize
    force: bool
    def __init__(self, session_id: _Optional[str] = ..., machine_uuid: _Optional[str] = ..., initial_size: _Optional[_Union[TerminalSize, _Mapping]] = ..., force: _Optional[bool] = ...) -> None: ...

class ConsoleKeepalive(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ConsoleServiceSessionRequest(_message.Message):
    __slots__ = ("attach", "data", "exit")
    ATTACH_FIELD_NUMBER: _ClassVar[int]
    DATA_FIELD_NUMBER: _ClassVar[int]
    EXIT_FIELD_NUMBER: _ClassVar[int]
    attach: ConsoleAttach
    data: ConsoleData
    exit: ConsoleExit
    def __init__(self, attach: _Optional[_Union[ConsoleAttach, _Mapping]] = ..., data: _Optional[_Union[ConsoleData, _Mapping]] = ..., exit: _Optional[_Union[ConsoleExit, _Mapping]] = ...) -> None: ...

class ConsoleServiceSessionResponse(_message.Message):
    __slots__ = ("data", "resize")
    DATA_FIELD_NUMBER: _ClassVar[int]
    RESIZE_FIELD_NUMBER: _ClassVar[int]
    data: ConsoleData
    resize: TerminalSize
    def __init__(self, data: _Optional[_Union[ConsoleData, _Mapping]] = ..., resize: _Optional[_Union[TerminalSize, _Mapping]] = ...) -> None: ...

class ConsoleAttach(_message.Message):
    __slots__ = ("session_id", "error")
    SESSION_ID_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    session_id: str
    error: ConsoleAttachError
    def __init__(self, session_id: _Optional[str] = ..., error: _Optional[_Union[ConsoleAttachError, _Mapping]] = ...) -> None: ...

class ConsoleAttachError(_message.Message):
    __slots__ = ("reason", "message")
    REASON_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    reason: ConsoleAttachErrorReason
    message: str
    def __init__(self, reason: _Optional[_Union[ConsoleAttachErrorReason, str]] = ..., message: _Optional[str] = ...) -> None: ...

class ConsoleData(_message.Message):
    __slots__ = ("data",)
    DATA_FIELD_NUMBER: _ClassVar[int]
    data: bytes
    def __init__(self, data: _Optional[bytes] = ...) -> None: ...

class TerminalSize(_message.Message):
    __slots__ = ("width", "height")
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_FIELD_NUMBER: _ClassVar[int]
    width: int
    height: int
    def __init__(self, width: _Optional[int] = ..., height: _Optional[int] = ...) -> None: ...

class ConsoleExit(_message.Message):
    __slots__ = ("code",)
    CODE_FIELD_NUMBER: _ClassVar[int]
    code: int
    def __init__(self, code: _Optional[int] = ...) -> None: ...
