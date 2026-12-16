import { AttributeTypeMap } from "./";
import { SubSignerExperience } from "./subSignerExperience";
export declare class SubSenderOptions {
    "signerExperienceControl"?: SubSenderOptions.SignerExperienceControlEnum;
    "signerExperience"?: SubSignerExperience;
    static discriminator: string | undefined;
    static attributeTypeMap: AttributeTypeMap;
    static getAttributeTypeMap(): AttributeTypeMap;
    static init(data: any): SubSenderOptions;
}
export declare namespace SubSenderOptions {
    enum SignerExperienceControlEnum {
        Editable = "editable",
        Readonly = "readonly",
        Hidden = "hidden"
    }
}
