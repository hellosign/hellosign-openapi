/**
 * The MIT License (MIT)
 *
 * Copyright (C) 2023 dropbox.com
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */

import { AttributeTypeMap, ObjectSerializer } from "./";
import { SubSignerExperience } from "./subSignerExperience";

/**
 * Controls which signer experience settings the sender can change and sets defaults for the signing experience. Omitted values inherit saved settings where available.
 */
export class SubSenderOptions {
  /**
   * Use `editable` to show the controls and let the sender change the settings, `readonly` to show the controls without allowing changes, or `hidden` to hide the controls while applying the configured settings. When omitted, the control mode inherits the saved setting. If there is no saved setting, the controls are editable for drafts without templates and read-only for drafts with templates, subject to existing visibility restrictions. Conflicting control modes across templates use `readonly` and return a warning.
   */
  "signerExperienceControl"?: SubSenderOptions.SignerExperienceControlEnum;
  /**
   * Default settings for the signing experience. Each omitted setting inherits the saved template or draft setting where available. For a draft that combines templates, form view must be supported by all templates. If they support form view but have different defaults and you omit `form_view`, the signer starts with form view off and may turn it on. The response includes a warning.
   */
  "signerExperience"?: SubSignerExperience;

  static discriminator: string | undefined = undefined;

  static attributeTypeMap: AttributeTypeMap = [
    {
      name: "signerExperienceControl",
      baseName: "signer_experience_control",
      type: "SubSenderOptions.SignerExperienceControlEnum",
    },
    {
      name: "signerExperience",
      baseName: "signer_experience",
      type: "SubSignerExperience",
    },
  ];

  static getAttributeTypeMap(): AttributeTypeMap {
    return SubSenderOptions.attributeTypeMap;
  }

  /** Attempt to instantiate and hydrate a new instance of this class */
  static init(data: any): SubSenderOptions {
    return ObjectSerializer.deserialize(data, "SubSenderOptions");
  }
}

export namespace SubSenderOptions {
  export enum SignerExperienceControlEnum {
    Editable = "editable",
    Readonly = "readonly",
    Hidden = "hidden",
  }
}
