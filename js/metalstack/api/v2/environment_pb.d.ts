import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/api/v2/environment.proto.
 */
export declare const file_metalstack_api_v2_environment: GenFile;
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
     * Description of this environment.
     *
     * @generated from field: string description = 1;
     */
    description: string;
    /**
     * ConsolePort is the port in the control plane where the metal-console is exposed.
     *
     * @generated from field: optional string metal_console_port = 2;
     */
    metalConsolePort?: string | undefined;
    /**
     * AfterLoginURL is the URL to redirect clients to after successful login.
     *
     * @generated from field: optional string after_login_url = 3;
     */
    afterLoginUrl?: string | undefined;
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
