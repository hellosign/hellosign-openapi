import { AttributeTypeMap } from "./";
export declare class SubSignatureRequestTemplateSigner {
    "role": string;
    "name": string;
    "emailAddress": string;
    "pin"?: string;
    "smsPhoneNumber"?: string;
    "smsPhoneNumberType"?: SubSignatureRequestTemplateSigner.SmsPhoneNumberTypeEnum;
    "whatsappPhoneNumber"?: string;
    static discriminator: string | undefined;
    static attributeTypeMap: AttributeTypeMap;
    static getAttributeTypeMap(): AttributeTypeMap;
    static init(data: any): SubSignatureRequestTemplateSigner;
}
export declare namespace SubSignatureRequestTemplateSigner {
    enum SmsPhoneNumberTypeEnum {
        Authentication = "authentication",
        Delivery = "delivery"
    }
}
