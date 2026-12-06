package dto

import "testing"

func FuzzProfilePatchRequestUnmarshal(f *testing.F) {
	for _, seed := range []string{
		`{}`,
		`null`,
		`[]`,
		`{"display_name":"Example"}`,
		`{"display_name":null}`,
		`{"bio":""}`,
		`{"business_phone":""}`,
		`{"category_ids":[]}`,
		`{"category_ids":[1,2]}`,
		`{"category_ids":[0]}`,
		`{"unknown":1}`,
		`{"display_name":123}`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		var req ProfilePatchRequest
		if err := req.UnmarshalJSON(body); err != nil {
			return
		}
		if req.Has("display_name") && req.DisplayName == nil {
			t.Fatal("display_name marked present but nil")
		}
		if req.Has("business_phone") && req.BusinessPhone == nil {
			t.Fatal("business_phone marked present but nil")
		}
		if req.Has("bio") && req.Bio == nil {
			t.Fatal("bio marked present but nil")
		}
		if req.Has("category_ids") && req.CategoryIDs == nil {
			t.Fatal("category_ids marked present but nil")
		}
	})
}
