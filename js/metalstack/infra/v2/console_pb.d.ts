import type { GenEnum, GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/infra/v2/console.proto.
 */
export declare const file_metalstack_infra_v2_console: GenFile;
/**
 * WaitForConsoleSessionRequest is the request payload to wait for console sessions.
 *
 * @generated from message metalstack.infra.v2.WaitForConsoleSessionRequest
 */
export type WaitForConsoleSessionRequest = Message<"metalstack.infra.v2.WaitForConsoleSessionRequest"> & {
    /**
     * Partition is the partition ID where metal-bmc is running.
     *
     * @generated from field: string partition = 1;
     */
    partition: string;
};
/**
 * Describes the message metalstack.infra.v2.WaitForConsoleSessionRequest.
 * Use `create(WaitForConsoleSessionRequestSchema)` to create a new message.
 */
export declare const WaitForConsoleSessionRequestSchema: GenMessage<WaitForConsoleSessionRequest>;
/**
 * WaitForConsoleSessionResponse is sent from metal-console to metal-bmc.
 *
 * @generated from message metalstack.infra.v2.WaitForConsoleSessionResponse
 */
export type WaitForConsoleSessionResponse = Message<"metalstack.infra.v2.WaitForConsoleSessionResponse"> & {
    /**
     * Command sent to metal-bmc.
     *
     * @generated from oneof metalstack.infra.v2.WaitForConsoleSessionResponse.command
     */
    command: {
        /**
         * Open requests metal-bmc to open a new console session.
         *
         * @generated from field: metalstack.infra.v2.OpenConsoleSession open = 1;
         */
        value: OpenConsoleSession;
        case: "open";
    } | {
        /**
         * Keepalive is sent periodically to keep the stream alive through proxies, it must be ignored.
         *
         * @generated from field: metalstack.infra.v2.ConsoleKeepalive keepalive = 2;
         */
        value: ConsoleKeepalive;
        case: "keepalive";
    } | {
        case: undefined;
        value?: undefined;
    };
};
/**
 * Describes the message metalstack.infra.v2.WaitForConsoleSessionResponse.
 * Use `create(WaitForConsoleSessionResponseSchema)` to create a new message.
 */
export declare const WaitForConsoleSessionResponseSchema: GenMessage<WaitForConsoleSessionResponse>;
/**
 * OpenConsoleSession requests metal-bmc to open a Session stream to the given machine.
 *
 * @generated from message metalstack.infra.v2.OpenConsoleSession
 */
export type OpenConsoleSession = Message<"metalstack.infra.v2.OpenConsoleSession"> & {
    /**
     * SessionId identifies this session, it must be sent back in ConsoleAttach.
     *
     * @generated from field: string session_id = 1;
     */
    sessionId: string;
    /**
     * MachineUuid of the machine to connect to.
     * metal-bmc looks up the BMC connection details itself and must reject machines outside of its partition.
     *
     * @generated from field: string machine_uuid = 2;
     */
    machineUuid: string;
    /**
     * InitialSize of the user's terminal.
     *
     * @generated from field: metalstack.infra.v2.TerminalSize initial_size = 3;
     */
    initialSize?: TerminalSize | undefined;
    /**
     * Force deactivates an already active serial-over-lan session on the machine before activating a new one.
     *
     * @generated from field: bool force = 4;
     */
    force: boolean;
};
/**
 * Describes the message metalstack.infra.v2.OpenConsoleSession.
 * Use `create(OpenConsoleSessionSchema)` to create a new message.
 */
export declare const OpenConsoleSessionSchema: GenMessage<OpenConsoleSession>;
/**
 * ConsoleKeepalive is sent periodically on the WaitForConsoleSession stream.
 *
 * @generated from message metalstack.infra.v2.ConsoleKeepalive
 */
export type ConsoleKeepalive = Message<"metalstack.infra.v2.ConsoleKeepalive"> & {};
/**
 * Describes the message metalstack.infra.v2.ConsoleKeepalive.
 * Use `create(ConsoleKeepaliveSchema)` to create a new message.
 */
export declare const ConsoleKeepaliveSchema: GenMessage<ConsoleKeepalive>;
/**
 * ConsoleServiceSessionRequest is sent from metal-bmc to metal-console.
 *
 * @generated from message metalstack.infra.v2.ConsoleServiceSessionRequest
 */
export type ConsoleServiceSessionRequest = Message<"metalstack.infra.v2.ConsoleServiceSessionRequest"> & {
    /**
     * Payload sent to metal-console.
     *
     * @generated from oneof metalstack.infra.v2.ConsoleServiceSessionRequest.payload
     */
    payload: {
        /**
         * Attach must be the first message on the stream.
         *
         * @generated from field: metalstack.infra.v2.ConsoleAttach attach = 1;
         */
        value: ConsoleAttach;
        case: "attach";
    } | {
        /**
         * Data is console output from the machine.
         *
         * @generated from field: metalstack.infra.v2.ConsoleData data = 2;
         */
        value: ConsoleData;
        case: "data";
    } | {
        /**
         * Exit is sent once the console connection on the metal-bmc side has terminated.
         *
         * @generated from field: metalstack.infra.v2.ConsoleExit exit = 3;
         */
        value: ConsoleExit;
        case: "exit";
    } | {
        case: undefined;
        value?: undefined;
    };
};
/**
 * Describes the message metalstack.infra.v2.ConsoleServiceSessionRequest.
 * Use `create(ConsoleServiceSessionRequestSchema)` to create a new message.
 */
export declare const ConsoleServiceSessionRequestSchema: GenMessage<ConsoleServiceSessionRequest>;
/**
 * ConsoleServiceSessionResponse is sent from metal-console to metal-bmc.
 *
 * @generated from message metalstack.infra.v2.ConsoleServiceSessionResponse
 */
export type ConsoleServiceSessionResponse = Message<"metalstack.infra.v2.ConsoleServiceSessionResponse"> & {
    /**
     * Payload sent to metal-bmc.
     *
     * @generated from oneof metalstack.infra.v2.ConsoleServiceSessionResponse.payload
     */
    payload: {
        /**
         * Data is console input from the user.
         *
         * @generated from field: metalstack.infra.v2.ConsoleData data = 1;
         */
        value: ConsoleData;
        case: "data";
    } | {
        /**
         * Resize is sent when the user's terminal size changes.
         *
         * @generated from field: metalstack.infra.v2.TerminalSize resize = 2;
         */
        value: TerminalSize;
        case: "resize";
    } | {
        case: undefined;
        value?: undefined;
    };
};
/**
 * Describes the message metalstack.infra.v2.ConsoleServiceSessionResponse.
 * Use `create(ConsoleServiceSessionResponseSchema)` to create a new message.
 */
export declare const ConsoleServiceSessionResponseSchema: GenMessage<ConsoleServiceSessionResponse>;
/**
 * ConsoleAttach binds a Session stream to a previously sent OpenConsoleSession.
 *
 * @generated from message metalstack.infra.v2.ConsoleAttach
 */
export type ConsoleAttach = Message<"metalstack.infra.v2.ConsoleAttach"> & {
    /**
     * SessionId from OpenConsoleSession.
     *
     * @generated from field: string session_id = 1;
     */
    sessionId: string;
    /**
     * Error is set if the console could not be attached, metal-bmc closes the stream afterwards.
     *
     * @generated from field: optional metalstack.infra.v2.ConsoleAttachError error = 2;
     */
    error?: ConsoleAttachError | undefined;
};
/**
 * Describes the message metalstack.infra.v2.ConsoleAttach.
 * Use `create(ConsoleAttachSchema)` to create a new message.
 */
export declare const ConsoleAttachSchema: GenMessage<ConsoleAttach>;
/**
 * ConsoleAttachError describes why a console could not be attached.
 *
 * @generated from message metalstack.infra.v2.ConsoleAttachError
 */
export type ConsoleAttachError = Message<"metalstack.infra.v2.ConsoleAttachError"> & {
    /**
     * Reason why attaching failed, metal-console uses it to decide whether to try another metal-bmc.
     *
     * @generated from field: metalstack.infra.v2.ConsoleAttachErrorReason reason = 1;
     */
    reason: ConsoleAttachErrorReason;
    /**
     * Message is a human readable error description.
     *
     * @generated from field: string message = 2;
     */
    message: string;
};
/**
 * Describes the message metalstack.infra.v2.ConsoleAttachError.
 * Use `create(ConsoleAttachErrorSchema)` to create a new message.
 */
export declare const ConsoleAttachErrorSchema: GenMessage<ConsoleAttachError>;
/**
 * ConsoleData carries raw console bytes.
 *
 * @generated from message metalstack.infra.v2.ConsoleData
 */
export type ConsoleData = Message<"metalstack.infra.v2.ConsoleData"> & {
    /**
     * Data is a chunk of console bytes, larger writes must be split.
     *
     * @generated from field: bytes data = 1;
     */
    data: Uint8Array;
};
/**
 * Describes the message metalstack.infra.v2.ConsoleData.
 * Use `create(ConsoleDataSchema)` to create a new message.
 */
export declare const ConsoleDataSchema: GenMessage<ConsoleData>;
/**
 * TerminalSize is the size of a terminal in characters.
 *
 * @generated from message metalstack.infra.v2.TerminalSize
 */
export type TerminalSize = Message<"metalstack.infra.v2.TerminalSize"> & {
    /**
     * Width in columns.
     *
     * @generated from field: uint32 width = 1;
     */
    width: number;
    /**
     * Height in rows.
     *
     * @generated from field: uint32 height = 2;
     */
    height: number;
};
/**
 * Describes the message metalstack.infra.v2.TerminalSize.
 * Use `create(TerminalSizeSchema)` to create a new message.
 */
export declare const TerminalSizeSchema: GenMessage<TerminalSize>;
/**
 * ConsoleExit reports the termination of the console connection on the metal-bmc side.
 *
 * @generated from message metalstack.infra.v2.ConsoleExit
 */
export type ConsoleExit = Message<"metalstack.infra.v2.ConsoleExit"> & {
    /**
     * Code is the exit code of the console process.
     *
     * @generated from field: int32 code = 1;
     */
    code: number;
};
/**
 * Describes the message metalstack.infra.v2.ConsoleExit.
 * Use `create(ConsoleExitSchema)` to create a new message.
 */
export declare const ConsoleExitSchema: GenMessage<ConsoleExit>;
/**
 * ConsoleAttachErrorReason classifies attach failures.
 *
 * @generated from enum metalstack.infra.v2.ConsoleAttachErrorReason
 */
export declare enum ConsoleAttachErrorReason {
    /**
     * CONSOLE_ATTACH_ERROR_REASON_UNSPECIFIED is not specified, treated as retryable.
     *
     * @generated from enum value: CONSOLE_ATTACH_ERROR_REASON_UNSPECIFIED = 0;
     */
    UNSPECIFIED = 0,
    /**
     * CONSOLE_ATTACH_ERROR_REASON_MACHINE_NOT_IN_PARTITION the machine is not located in the partition of this metal-bmc, final.
     *
     * @generated from enum value: CONSOLE_ATTACH_ERROR_REASON_MACHINE_NOT_IN_PARTITION = 1;
     */
    MACHINE_NOT_IN_PARTITION = 1,
    /**
     * CONSOLE_ATTACH_ERROR_REASON_SOL_BUSY a serial-over-lan session is already active on the machine, final.
     *
     * @generated from enum value: CONSOLE_ATTACH_ERROR_REASON_SOL_BUSY = 2;
     */
    SOL_BUSY = 2,
    /**
     * CONSOLE_ATTACH_ERROR_REASON_BMC_UNREACHABLE the BMC of the machine could not be reached, retryable.
     *
     * @generated from enum value: CONSOLE_ATTACH_ERROR_REASON_BMC_UNREACHABLE = 3;
     */
    BMC_UNREACHABLE = 3,
    /**
     * CONSOLE_ATTACH_ERROR_REASON_INTERNAL any other error, retryable.
     *
     * @generated from enum value: CONSOLE_ATTACH_ERROR_REASON_INTERNAL = 4;
     */
    INTERNAL = 4
}
/**
 * Describes the enum metalstack.infra.v2.ConsoleAttachErrorReason.
 */
export declare const ConsoleAttachErrorReasonSchema: GenEnum<ConsoleAttachErrorReason>;
/**
 * ConsoleService connects metal-bmc instances in the partitions with metal-console in the control plane.
 * It is served by metal-console, not by metal-apiserver.
 *
 * Every metal-bmc keeps a WaitForConsoleSession stream open. When a user requests a console for a machine,
 * metal-console sends an OpenConsoleSession on the stream of one metal-bmc of the machine's partition.
 * That metal-bmc then opens a Session stream, attaches to the serial-over-lan console of the machine
 * and both sides exchange console data until either side closes the stream.
 *
 * All connections are initiated by metal-bmc, so no listening socket is required in the partition.
 *
 * @generated from service metalstack.infra.v2.ConsoleService
 */
export declare const ConsoleService: GenService<{
    /**
     * WaitForConsoleSession must be called by metal-bmc on startup and kept open.
     * metal-console sends session open requests and keepalives over this stream.
     *
     * @generated from rpc metalstack.infra.v2.ConsoleService.WaitForConsoleSession
     */
    waitForConsoleSession: {
        methodKind: "server_streaming";
        input: typeof WaitForConsoleSessionRequestSchema;
        output: typeof WaitForConsoleSessionResponseSchema;
    };
    /**
     * Session is opened by metal-bmc in response to an OpenConsoleSession.
     * The first message sent by metal-bmc must be a ConsoleAttach.
     * Cancelling the stream from either side terminates the console session.
     *
     * @generated from rpc metalstack.infra.v2.ConsoleService.Session
     */
    session: {
        methodKind: "bidi_streaming";
        input: typeof ConsoleServiceSessionRequestSchema;
        output: typeof ConsoleServiceSessionResponseSchema;
    };
}>;
