import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Meta } from "./common_pb";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/api/v2/environment.proto.
 */
export declare const file_metalstack_api_v2_environment: GenFile;
/**
 * Environment describes this metal-stack installation.
 *
 * @generated from message metalstack.api.v2.Environment
 */
export type Environment = Message<"metalstack.api.v2.Environment"> & {
    /**
     * UUID of this environment, is generated once during installation.
     * only the admin endpoint will return the uuid.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * Name of this environment
     *
     * @generated from field: string name = 2;
     */
    name: string;
    /**
     * Description of this environment.
     *
     * @generated from field: string description = 3;
     */
    description: string;
    /**
     * Meta for this environment.
     *
     * @generated from field: metalstack.api.v2.Meta meta = 4;
     */
    meta?: Meta | undefined;
    /**
     * ContactDetails contains contact information for support purposes.
     * only the admin endpoint will return the contactDetails.
     *
     * @generated from field: optional string contact_details = 5;
     */
    contactDetails?: string | undefined;
    /**
     * ConsolePort is the port in the control plane where the metal-console is exposed.
     *
     * @generated from field: optional uint32 metal_console_port = 6;
     */
    metalConsolePort?: number | undefined;
    /**
     * AfterLoginURL is the URL to redirect clients to after successful login.
     *
     * @generated from field: optional string after_login_url = 7;
     */
    afterLoginUrl?: string | undefined;
};
/**
 * Describes the message metalstack.api.v2.Environment.
 * Use `create(EnvironmentSchema)` to create a new message.
 */
export declare const EnvironmentSchema: GenMessage<Environment>;
/**
 * EnvironmentServiceInfoRequest is the request payload to retrieve info about the environment.
 *
 * @generated from message metalstack.api.v2.EnvironmentServiceInfoRequest
 */
export type EnvironmentServiceInfoRequest = Message<"metalstack.api.v2.EnvironmentServiceInfoRequest"> & {};
/**
 * Describes the message metalstack.api.v2.EnvironmentServiceInfoRequest.
 * Use `create(EnvironmentServiceInfoRequestSchema)` to create a new message.
 */
export declare const EnvironmentServiceInfoRequestSchema: GenMessage<EnvironmentServiceInfoRequest>;
/**
 * EnvironmentServiceInfoResponse is the response payload which contains the info about the environment.
 *
 * @generated from message metalstack.api.v2.EnvironmentServiceInfoResponse
 */
export type EnvironmentServiceInfoResponse = Message<"metalstack.api.v2.EnvironmentServiceInfoResponse"> & {
    /**
     * Environment details.
     *
     * @generated from field: metalstack.api.v2.Environment environment = 1;
     */
    environment?: Environment | undefined;
};
/**
 * Describes the message metalstack.api.v2.EnvironmentServiceInfoResponse.
 * Use `create(EnvironmentServiceInfoResponseSchema)` to create a new message.
 */
export declare const EnvironmentServiceInfoResponseSchema: GenMessage<EnvironmentServiceInfoResponse>;
/**
 * EnvironmentService serves environment related functions.
 *
 * @generated from service metalstack.api.v2.EnvironmentService
 */
export declare const EnvironmentService: GenService<{
    /**
     * Info returns information on the installation environment of the metal-stack installation.
     *
     * @generated from rpc metalstack.api.v2.EnvironmentService.Info
     */
    info: {
        methodKind: "unary";
        input: typeof EnvironmentServiceInfoRequestSchema;
        output: typeof EnvironmentServiceInfoResponseSchema;
    };
}>;
