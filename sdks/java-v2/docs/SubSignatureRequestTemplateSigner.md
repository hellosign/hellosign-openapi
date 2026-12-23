

# SubSignatureRequestTemplateSigner



## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
| `role`<sup>*_required_</sup> | ```String``` |  Must match an existing role in chosen Template(s). It&#39;s case-sensitive.  |  |
| `name`<sup>*_required_</sup> | ```String``` |  The name of the signer.  |  |
| `emailAddress`<sup>*_required_</sup> | ```String``` |  The email address of the signer.  |  |
| `pin` | ```String``` |  The 4- to 12-character access code that will secure this signer&#39;s signature page.  |  |
| `smsPhoneNumber` | ```String``` |  An E.164 formatted phone number.<br><br>By using the feature, you agree you are responsible for obtaining a signer&#39;s consent to receive text messages from Dropbox Sign related to this signature request and confirm you have obtained such consent from all signers prior to enabling SMS delivery for this signature request. [Learn more](https://faq.hellosign.com/hc/en-us/articles/15815316468877-Dropbox-Sign-SMS-tools-add-on).<br><br>**NOTE:** Not available in test mode and requires a Standard plan or higher.  |  |
| `smsPhoneNumberType` | [```SmsPhoneNumberTypeEnum```](#SmsPhoneNumberTypeEnum) |  Specifies the feature used with the `sms_phone_number`. Default `authentication`.<br><br>If `authentication`, signer is sent a verification code via SMS that is required to access the document.<br><br>If `delivery`, a link to complete the signature request is delivered via SMS (_and_ email).  |  |
| `whatsappPhoneNumber` | ```String``` |  An E.164-formatted phone number for receiving a link to complete the signature request via WhatsApp.<br><br>By using this feature, you agree that you are responsible for obtaining each signer&#39;s consent to receive WhatsApp messages from Dropbox Sign about this signature request. Obtain consent from all signers who will receive WhatsApp messages before enabling WhatsApp delivery.<br><br>**Note:** WhatsApp delivery requires the Multi-Channel Delivery add-on and is unavailable in test mode.  |  |



## Enum: SmsPhoneNumberTypeEnum

| Name | Value |
---- | -----
| AUTHENTICATION | &quot;authentication&quot; |
| DELIVERY | &quot;delivery&quot; |



