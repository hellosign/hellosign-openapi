package dropboxsign

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestPublicFixtures(t *testing.T) {
	for name, model := range map[string]any{
		"AccountCreateRequest":      &AccountCreateRequest{},
		"AccountCreateResponse":     &AccountCreateResponse{},
		"AccountGetResponse":        &AccountGetResponse{},
		"AccountUpdateRequest":      &AccountUpdateRequest{},
		"AccountVerifyRequest":      &AccountVerifyRequest{},
		"AccountVerifyResponse":     &AccountVerifyResponse{},
		"ApiAppCreateRequest":       &ApiAppCreateRequest{},
		"ApiAppGetResponse":         &ApiAppGetResponse{},
		"ApiAppListResponse":        &ApiAppListResponse{},
		"ApiAppUpdateRequest":       &ApiAppUpdateRequest{},
		"BulkSendJobGetResponse":    &BulkSendJobGetResponse{},
		"BulkSendJobListResponse":   &BulkSendJobListResponse{},
		"BulkSendJobSendResponse":   &BulkSendJobSendResponse{},
		"EmbeddedEditUrlRequest":    &EmbeddedEditUrlRequest{},
		"EmbeddedEditUrlResponse":   &EmbeddedEditUrlResponse{},
		"EmbeddedSignUrlResponse":   &EmbeddedSignUrlResponse{},
		"ErrorResponse":             &ErrorResponse{},
		"FileResponse":              &FileResponse{},
		"OAuthTokenGenerateRequest": &OAuthTokenGenerateRequest{},
		"OAuthTokenRefreshRequest":  &OAuthTokenRefreshRequest{},
		"OAuthTokenResponse":        &OAuthTokenResponse{},
		"ReportCreateRequest":       &ReportCreateRequest{},
		"ReportCreateResponse":      &ReportCreateResponse{},
		"SignatureRequestBulkCreateEmbeddedWithTemplateRequest": &SignatureRequestBulkCreateEmbeddedWithTemplateRequest{},
		"SignatureRequestBulkSendWithTemplateRequest":           &SignatureRequestBulkSendWithTemplateRequest{},
		"SignatureRequestCreateEmbeddedRequest":                 &SignatureRequestCreateEmbeddedRequest{},
		"SignatureRequestCreateEmbeddedWithTemplateRequest":     &SignatureRequestCreateEmbeddedWithTemplateRequest{},
		"SignatureRequestGetResponse":                           &SignatureRequestGetResponse{},
		"SignatureRequestListResponse":                          &SignatureRequestListResponse{},
		"SignatureRequestRemindRequest":                         &SignatureRequestRemindRequest{},
		"SignatureRequestSendRequest":                           &SignatureRequestSendRequest{},
		"SignatureRequestSendWithTemplateRequest":               &SignatureRequestSendWithTemplateRequest{},
		"SignatureRequestUpdateRequest":                         &SignatureRequestUpdateRequest{},
		"SubFormFieldsPerDocument":                              &SubFormFieldsPerDocumentBase{},
		"TeamAddMemberRequest":                                  &TeamAddMemberRequest{},
		"TeamCreateRequest":                                     &TeamCreateRequest{},
		"TeamGetResponse":                                       &TeamGetResponse{},
		"TeamRemoveMemberRequest":                               &TeamRemoveMemberRequest{},
		"TeamUpdateRequest":                                     &TeamUpdateRequest{},
		"TemplateAddUserRequest":                                &TemplateAddUserRequest{},
		"TemplateCreateEmbeddedDraftRequest":                    &TemplateCreateEmbeddedDraftRequest{},
		"TemplateCreateEmbeddedDraftResponse":                   &TemplateCreateEmbeddedDraftResponse{},
		"TemplateCreateRequest":                                 &TemplateCreateRequest{},
		"TemplateCreateResponse":                                &TemplateCreateResponse{},
		"TemplateGetResponse":                                   &TemplateGetResponse{},
		"TemplateListResponse":                                  &TemplateListResponse{},
		"TemplateRemoveUserRequest":                             &TemplateRemoveUserRequest{},
		"TemplateUpdateFilesRequest":                            &TemplateUpdateFilesRequest{},
		"TemplateUpdateFilesResponse":                           &TemplateUpdateFilesResponse{},
		"UnclaimedDraftCreateEmbeddedRequest":                   &UnclaimedDraftCreateEmbeddedRequest{},
		"UnclaimedDraftCreateEmbeddedWithTemplateRequest":       &UnclaimedDraftCreateEmbeddedWithTemplateRequest{},
		"UnclaimedDraftCreateRequest":                           &UnclaimedDraftCreateRequest{},
		"UnclaimedDraftCreateResponse":                          &UnclaimedDraftCreateResponse{},
		"UnclaimedDraftEditAndResendRequest":                    &UnclaimedDraftEditAndResendRequest{},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("test_fixtures/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var fixtures map[string]json.RawMessage
			if err := json.Unmarshal(data, &fixtures); err != nil {
				t.Fatal(err)
			}
			if len(fixtures) == 0 {
				t.Fatal("no test cases")
			}
			for label, data := range fixtures {
				t.Run(label, func(t *testing.T) {
					// A reused model can retain values absent in the next case.
					target := reflect.New(reflect.TypeOf(model).Elem()).Interface()
					if err := json.Unmarshal(data, target); err != nil {
						t.Fatal(err)
					}
					if _, err := json.Marshal(target); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}
