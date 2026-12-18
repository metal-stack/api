import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { MachineBMC, MachineBMCCommand, MachineBMCDetails, MachineBMCReport } from "../../api/v2/machine_pb";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/infra/v2/bmc.proto.
 */
export declare const file_metalstack_infra_v2_bmc: GenFile;
/**
 * UpdateBMCInfoRequest is the request payload for updating BMC information.
 *
 * @generated from message metalstack.infra.v2.UpdateBMCInfoRequest
 */
export type UpdateBMCInfoRequest = Message<"metalstack.infra.v2.UpdateBMCInfoRequest"> & {
    /**
     * Partition is the partition ID where metal-bmc wants to receive events.
     *
     * @generated from field: string partition = 1;
     */
    partition: string;
    /**
     * BmcReports contains bmc details of a machine.
     *
     * @generated from field: repeated metalstack.api.v2.MachineBMCReport bmc_reports = 2;
     */
    bmcReports: MachineBMCReport[];
};
/**
 * Describes the message metalstack.infra.v2.UpdateBMCInfoRequest.
 * Use `create(UpdateBMCInfoRequestSchema)` to create a new message.
 */
export declare const UpdateBMCInfoRequestSchema: GenMessage<UpdateBMCInfoRequest>;
/**
 * UpdateBMCInfoResponse is the response payload for updating BMC information.
 *
 * @generated from message metalstack.infra.v2.UpdateBMCInfoResponse
 */
export type UpdateBMCInfoResponse = Message<"metalstack.infra.v2.UpdateBMCInfoResponse"> & {
    /**
     * UpdatedMachines is a slice of machine UUIDs which were updated.
     *
     * @generated from field: repeated string updated_machines = 1;
     */
    updatedMachines: string[];
    /**
     * CreatedMachines is a slice of machine UUIDs which were created.
     *
     * @generated from field: repeated string created_machines = 2;
     */
    createdMachines: string[];
};
/**
 * Describes the message metalstack.infra.v2.UpdateBMCInfoResponse.
 * Use `create(UpdateBMCInfoResponseSchema)` to create a new message.
 */
export declare const UpdateBMCInfoResponseSchema: GenMessage<UpdateBMCInfoResponse>;
/**
 * WaitForBMCCommandRequest is the request payload for waiting for a BMC command.
 *
 * @generated from message metalstack.infra.v2.WaitForBMCCommandRequest
 */
export type WaitForBMCCommandRequest = Message<"metalstack.infra.v2.WaitForBMCCommandRequest"> & {
    /**
     * Partition is the partition ID where metal-bmc wants to receive BMC commands.
     *
     * @generated from field: string partition = 1;
     */
    partition: string;
};
/**
 * Describes the message metalstack.infra.v2.WaitForBMCCommandRequest.
 * Use `create(WaitForBMCCommandRequestSchema)` to create a new message.
 */
export declare const WaitForBMCCommandRequestSchema: GenMessage<WaitForBMCCommandRequest>;
/**
 * WaitForBMCCommandResponse is the response payload for waiting for a BMC command.
 *
 * @generated from message metalstack.infra.v2.WaitForBMCCommandResponse
 */
export type WaitForBMCCommandResponse = Message<"metalstack.infra.v2.WaitForBMCCommandResponse"> & {
    /**
     * UUID of the machine to send the command to.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * BmcCommand to execute against the BMC of the machine.
     *
     * @generated from field: metalstack.api.v2.MachineBMCCommand bmc_command = 2;
     */
    bmcCommand: MachineBMCCommand;
    /**
     * MachineBmc contains connection details of the machine to issue the BMC command to.
     *
     * @generated from field: metalstack.api.v2.MachineBMC machine_bmc = 3;
     */
    machineBmc?: MachineBMC | undefined;
    /**
     * CommandId is a unique ID which must be sent back after execution.
     * It is usually in the form: <machine-uuid>:machine-bmc-command:<command>.
     *
     * @generated from field: string command_id = 4;
     */
    commandId: string;
};
/**
 * Describes the message metalstack.infra.v2.WaitForBMCCommandResponse.
 * Use `create(WaitForBMCCommandResponseSchema)` to create a new message.
 */
export declare const WaitForBMCCommandResponseSchema: GenMessage<WaitForBMCCommandResponse>;
/**
 * BMCCommandDoneRequest must be returned after command execution.
 *
 * @generated from message metalstack.infra.v2.BMCCommandDoneRequest
 */
export type BMCCommandDoneRequest = Message<"metalstack.infra.v2.BMCCommandDoneRequest"> & {
    /**
     * CommandId is a unique ID which must be sent back after execution.
     * It is usually in the form: <machine-uuid>:machine-bmc-command.
     *
     * @generated from field: string command_id = 1;
     */
    commandId: string;
    /**
     * Error of the command execution, nil if it was successful.
     *
     * @generated from field: optional string error = 2;
     */
    error?: string | undefined;
};
/**
 * Describes the message metalstack.infra.v2.BMCCommandDoneRequest.
 * Use `create(BMCCommandDoneRequestSchema)` to create a new message.
 */
export declare const BMCCommandDoneRequestSchema: GenMessage<BMCCommandDoneRequest>;
/**
 * BMCCommandDoneResponse is the response payload for BMC command completion.
 *
 * @generated from message metalstack.infra.v2.BMCCommandDoneResponse
 */
export type BMCCommandDoneResponse = Message<"metalstack.infra.v2.BMCCommandDoneResponse"> & {};
/**
 * Describes the message metalstack.infra.v2.BMCCommandDoneResponse.
 * Use `create(BMCCommandDoneResponseSchema)` to create a new message.
 */
export declare const BMCCommandDoneResponseSchema: GenMessage<BMCCommandDoneResponse>;
/**
 * GetMachineBMCRequest is the request payload to get the BMC details of a machine.
 *
 * @generated from message metalstack.infra.v2.GetMachineBMCRequest
 */
export type GetMachineBMCRequest = Message<"metalstack.infra.v2.GetMachineBMCRequest"> & {
    /**
     * Uuid of the machine.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
};
/**
 * Describes the message metalstack.infra.v2.GetMachineBMCRequest.
 * Use `create(GetMachineBMCRequestSchema)` to create a new message.
 */
export declare const GetMachineBMCRequestSchema: GenMessage<GetMachineBMCRequest>;
/**
 * GetMachineBMCResponse is the response payload with the BMC details of a machine.
 *
 * @generated from message metalstack.infra.v2.GetMachineBMCResponse
 */
export type GetMachineBMCResponse = Message<"metalstack.infra.v2.GetMachineBMCResponse"> & {
    /**
     * BmcDetails of the machine, including its partition and BMC connection details.
     *
     * @generated from field: metalstack.api.v2.MachineBMCDetails bmc_details = 1;
     */
    bmcDetails?: MachineBMCDetails | undefined;
};
/**
 * Describes the message metalstack.infra.v2.GetMachineBMCResponse.
 * Use `create(GetMachineBMCResponseSchema)` to create a new message.
 */
export declare const GetMachineBMCResponseSchema: GenMessage<GetMachineBMCResponse>;
/**
 * BMCService provides BMC management operations.
 *
 * @generated from service metalstack.infra.v2.BMCService
 */
export declare const BMCService: GenService<{
    /**
     * Updates BMC information.
     *
     * @generated from rpc metalstack.infra.v2.BMCService.UpdateBMCInfo
     */
    updateBMCInfo: {
        methodKind: "unary";
        input: typeof UpdateBMCInfoRequestSchema;
        output: typeof UpdateBMCInfoResponseSchema;
    };
    /**
     * WaitForBMCCommand is called by the metal-bmc and returns a BMC command to execute.
     *
     * @generated from rpc metalstack.infra.v2.BMCService.WaitForBMCCommand
     */
    waitForBMCCommand: {
        methodKind: "server_streaming";
        input: typeof WaitForBMCCommandRequestSchema;
        output: typeof WaitForBMCCommandResponseSchema;
    };
    /**
     * BMCCommandDone must be called from metal-bmc after the command execution.
     *
     * @generated from rpc metalstack.infra.v2.BMCService.BMCCommandDone
     */
    bMCCommandDone: {
        methodKind: "unary";
        input: typeof BMCCommandDoneRequestSchema;
        output: typeof BMCCommandDoneResponseSchema;
    };
    /**
     * GetMachineBMC returns the BMC details of a machine, used by metal-bmc to open a machine console.
     *
     * @generated from rpc metalstack.infra.v2.BMCService.GetMachineBMC
     */
    getMachineBMC: {
        methodKind: "unary";
        input: typeof GetMachineBMCRequestSchema;
        output: typeof GetMachineBMCResponseSchema;
    };
}>;
