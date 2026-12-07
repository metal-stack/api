import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { UpdateMeta } from "../../api/v2/common_pb";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/admin/v2/environment.proto.
 */
export declare const file_metalstack_admin_v2_environment: GenFile;
/**
 * Environment describes this metal-stack installation.
 *
 * @generated from message metalstack.admin.v2.Environment
 */
export type Environment = Message<"metalstack.admin.v2.Environment"> & {
    /**
     * UUID of this environment, is generated once during installation.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * Description of this environment.
     *
     * @generated from field: string description = 2;
     */
    description: string;
    /**
     * ContactDetails contains contact information for support purposes.
     *
     * @generated from field: string contact_details = 3;
     */
    contactDetails: string;
    /**
     * ConsolePort is the port in the control plane where the metal-console is exposed.
     *
     * @generated from field: optional string metal_console_port = 4;
     */
    metalConsolePort?: string | undefined;
    /**
     * AfterLoginURL is the URL to redirect clients to after successful login.
     *
     * @generated from field: optional string after_login_url = 5;
     */
    afterLoginUrl?: string | undefined;
};
/**
 * Describes the message metalstack.admin.v2.Environment.
 * Use `create(EnvironmentSchema)` to create a new message.
 */
export declare const EnvironmentSchema: GenMessage<Environment>;
/**
 * EnvironmentServiceGetRequest is the request payload to get the environment details.
 *
 * @generated from message metalstack.admin.v2.EnvironmentServiceGetRequest
 */
export type EnvironmentServiceGetRequest = Message<"metalstack.admin.v2.EnvironmentServiceGetRequest"> & {};
/**
 * Describes the message metalstack.admin.v2.EnvironmentServiceGetRequest.
 * Use `create(EnvironmentServiceGetRequestSchema)` to create a new message.
 */
export declare const EnvironmentServiceGetRequestSchema: GenMessage<EnvironmentServiceGetRequest>;
/**
 * EnvironmentServiceGetResponse returns the actual environment.
 *
 * @generated from message metalstack.admin.v2.EnvironmentServiceGetResponse
 */
export type EnvironmentServiceGetResponse = Message<"metalstack.admin.v2.EnvironmentServiceGetResponse"> & {
    /**
     * Environment details.
     *
     * @generated from field: metalstack.admin.v2.Environment environment = 1;
     */
    environment?: Environment | undefined;
};
/**
 * Describes the message metalstack.admin.v2.EnvironmentServiceGetResponse.
 * Use `create(EnvironmentServiceGetResponseSchema)` to create a new message.
 */
export declare const EnvironmentServiceGetResponseSchema: GenMessage<EnvironmentServiceGetResponse>;
/**
 * EnvironmentServiceUpdateRequest is the request payload to update the environment details.
 * UUID can not be updated because it is generated once on initial environment.
 *
 * @generated from message metalstack.admin.v2.EnvironmentServiceUpdateRequest
 */
export type EnvironmentServiceUpdateRequest = Message<"metalstack.admin.v2.EnvironmentServiceUpdateRequest"> & {
    /**
     * Description of this environment.
     *
     * @generated from field: optional string description = 1;
     */
    description?: string | undefined;
    /**
     * ContactDetails contains contact information for support purposes.
     *
     * @generated from field: optional string contact_details = 2;
     */
    contactDetails?: string | undefined;
    /**
     * UpdateMeta contains the timestamp and strategy to be used in this update request.
     *
     * @generated from field: metalstack.api.v2.UpdateMeta update_meta = 3;
     */
    updateMeta?: UpdateMeta | undefined;
};
/**
 * Describes the message metalstack.admin.v2.EnvironmentServiceUpdateRequest.
 * Use `create(EnvironmentServiceUpdateRequestSchema)` to create a new message.
 */
export declare const EnvironmentServiceUpdateRequestSchema: GenMessage<EnvironmentServiceUpdateRequest>;
/**
 * EnvironmentServiceUpdateRequest is the response payload to a update environment request.
 *
 * @generated from message metalstack.admin.v2.EnvironmentServiceUpdateResponse
 */
export type EnvironmentServiceUpdateResponse = Message<"metalstack.admin.v2.EnvironmentServiceUpdateResponse"> & {
    /**
     * Environment details.
     *
     * @generated from field: metalstack.admin.v2.Environment environment = 1;
     */
    environment?: Environment | undefined;
};
/**
 * Describes the message metalstack.admin.v2.EnvironmentServiceUpdateResponse.
 * Use `create(EnvironmentServiceUpdateResponseSchema)` to create a new message.
 */
export declare const EnvironmentServiceUpdateResponseSchema: GenMessage<EnvironmentServiceUpdateResponse>;
/**
 * EnvironmentService provides details about the actual metal-stack environment.
 *
 * @generated from service metalstack.admin.v2.EnvironmentService
 */
export declare const EnvironmentService: GenService<{
    /**
     * Get the current environment details
     *
     * @generated from rpc metalstack.admin.v2.EnvironmentService.Get
     */
    get: {
        methodKind: "unary";
        input: typeof EnvironmentServiceGetRequestSchema;
        output: typeof EnvironmentServiceGetResponseSchema;
    };
    /**
     * Update the current environment details
     *
     * @generated from rpc metalstack.admin.v2.EnvironmentService.Update
     */
    update: {
        methodKind: "unary";
        input: typeof EnvironmentServiceUpdateRequestSchema;
        output: typeof EnvironmentServiceUpdateResponseSchema;
    };
}>;
