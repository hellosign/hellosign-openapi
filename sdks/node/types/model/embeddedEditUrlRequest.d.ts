import { AttributeTypeMap } from "./";
import { SubEditorOptions } from "./subEditorOptions";
import { SubMergeField } from "./subMergeField";
import { SubSenderOptions } from "./subSenderOptions";
export declare class EmbeddedEditUrlRequest {
    "allowEditCcs"?: boolean;
    "ccRoles"?: Array<string>;
    "editorOptions"?: SubEditorOptions;
    "forceSignerRoles"?: boolean;
    "forceSubjectMessage"?: boolean;
    "mergeFields"?: Array<SubMergeField>;
    "previewOnly"?: boolean;
    "showPreview"?: boolean;
    "showProgressStepper"?: boolean;
    "testMode"?: boolean;
    "senderOptions"?: SubSenderOptions;
    static discriminator: string | undefined;
    static attributeTypeMap: AttributeTypeMap;
    static getAttributeTypeMap(): AttributeTypeMap;
    static init(data: any): EmbeddedEditUrlRequest;
}
