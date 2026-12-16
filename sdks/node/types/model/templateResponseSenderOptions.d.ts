import { AttributeTypeMap } from "./";
import { SignatureRequestSignerExperience } from "./signatureRequestSignerExperience";
export declare class TemplateResponseSenderOptions {
    "signerExperienceControl"?: TemplateResponseSenderOptions.SignerExperienceControlEnum;
    "signerExperience"?: SignatureRequestSignerExperience;
    static discriminator: string | undefined;
    static attributeTypeMap: AttributeTypeMap;
    static getAttributeTypeMap(): AttributeTypeMap;
    static init(data: any): TemplateResponseSenderOptions;
}
export declare namespace TemplateResponseSenderOptions {
    enum SignerExperienceControlEnum {
        Editable = "editable",
        Readonly = "readonly",
        Hidden = "hidden"
    }
}
