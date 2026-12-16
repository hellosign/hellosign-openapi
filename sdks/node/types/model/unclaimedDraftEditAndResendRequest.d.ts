import { AttributeTypeMap } from "./";
import { SubEditorOptions } from "./subEditorOptions";
import { SubSenderOptions } from "./subSenderOptions";
export declare class UnclaimedDraftEditAndResendRequest {
    "clientId": string;
    "editorOptions"?: SubEditorOptions;
    "isForEmbeddedSigning"?: boolean;
    "requesterEmailAddress"?: string;
    "requestingRedirectUrl"?: string;
    "showProgressStepper"?: boolean;
    "signingRedirectUrl"?: string;
    "testMode"?: boolean;
    "senderOptions"?: SubSenderOptions;
    static discriminator: string | undefined;
    static attributeTypeMap: AttributeTypeMap;
    static getAttributeTypeMap(): AttributeTypeMap;
    static init(data: any): UnclaimedDraftEditAndResendRequest;
}
