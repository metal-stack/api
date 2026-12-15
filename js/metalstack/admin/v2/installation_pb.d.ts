import type { GenFile, GenMessage, GenService } from "@bufbuild/protobuf/codegenv2";
import type { UpdateMeta } from "../../api/v2/common_pb";
import type { Message } from "@bufbuild/protobuf";
/**
 * Describes the file metalstack/admin/v2/installation.proto.
 */
export declare const file_metalstack_admin_v2_installation: GenFile;
/**
 * Installation describes this metal-stack installation
 *
 * @generated from message metalstack.admin.v2.Installation
 */
export type Installation = Message<"metalstack.admin.v2.Installation"> & {
    /**
     * UUID of this installation, is generated once during installation.
     *
     * @generated from field: string uuid = 1;
     */
    uuid: string;
    /**
     * Description of this installation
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
};
/**
 * Describes the message metalstack.admin.v2.Installation.
 * Use `create(InstallationSchema)` to create a new message.
 */
export declare const InstallationSchema: GenMessage<Installation>;
/**
 * InstallationServiceGetRequest is the request payload to get the installation details.
 *
 * @generated from message metalstack.admin.v2.InstallationServiceGetRequest
 */
export type InstallationServiceGetRequest = Message<"metalstack.admin.v2.InstallationServiceGetRequest"> & {};
/**
 * Describes the message metalstack.admin.v2.InstallationServiceGetRequest.
 * Use `create(InstallationServiceGetRequestSchema)` to create a new message.
 */
export declare const InstallationServiceGetRequestSchema: GenMessage<InstallationServiceGetRequest>;
/**
 * InstallationServiceGetResponse returns the actual installation.
 *
 * @generated from message metalstack.admin.v2.InstallationServiceGetResponse
 */
export type InstallationServiceGetResponse = Message<"metalstack.admin.v2.InstallationServiceGetResponse"> & {
    /**
     * Installation details
     *
     * @generated from field: metalstack.admin.v2.Installation installation = 1;
     */
    installation?: Installation | undefined;
};
/**
 * Describes the message metalstack.admin.v2.InstallationServiceGetResponse.
 * Use `create(InstallationServiceGetResponseSchema)` to create a new message.
 */
export declare const InstallationServiceGetResponseSchema: GenMessage<InstallationServiceGetResponse>;
/**
 * InstallationServiceUpdateRequest is the request payload to update the installation details.
 * UUID can not be updated because it is generated once on initial installation.
 *
 * @generated from message metalstack.admin.v2.InstallationServiceUpdateRequest
 */
export type InstallationServiceUpdateRequest = Message<"metalstack.admin.v2.InstallationServiceUpdateRequest"> & {
    /**
     * Description of this installation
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
 * Describes the message metalstack.admin.v2.InstallationServiceUpdateRequest.
 * Use `create(InstallationServiceUpdateRequestSchema)` to create a new message.
 */
export declare const InstallationServiceUpdateRequestSchema: GenMessage<InstallationServiceUpdateRequest>;
/**
 * InstallationServiceUpdateRequest is the response payload to a update installation request.
 *
 * @generated from message metalstack.admin.v2.InstallationServiceUpdateResponse
 */
export type InstallationServiceUpdateResponse = Message<"metalstack.admin.v2.InstallationServiceUpdateResponse"> & {
    /**
     * Installation details
     *
     * @generated from field: metalstack.admin.v2.Installation installation = 1;
     */
    installation?: Installation | undefined;
};
/**
 * Describes the message metalstack.admin.v2.InstallationServiceUpdateResponse.
 * Use `create(InstallationServiceUpdateResponseSchema)` to create a new message.
 */
export declare const InstallationServiceUpdateResponseSchema: GenMessage<InstallationServiceUpdateResponse>;
/**
 * InstallationService provides details about the actual metal-stack installation.
 *
 * @generated from service metalstack.admin.v2.InstallationService
 */
export declare const InstallationService: GenService<{
    /**
     * Get the current installation details
     *
     * @generated from rpc metalstack.admin.v2.InstallationService.Get
     */
    get: {
        methodKind: "unary";
        input: typeof InstallationServiceGetRequestSchema;
        output: typeof InstallationServiceGetResponseSchema;
    };
    /**
     * Update the current installation details
     *
     * @generated from rpc metalstack.admin.v2.InstallationService.Update
     */
    update: {
        methodKind: "unary";
        input: typeof InstallationServiceUpdateRequestSchema;
        output: typeof InstallationServiceUpdateResponseSchema;
    };
}>;
