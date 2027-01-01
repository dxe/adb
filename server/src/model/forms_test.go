package model

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dxe/adb/config"
	"github.com/dxe/adb/mailing_list_signup"
	"github.com/dxe/adb/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type interestFormTest struct {
	server         *httptest.Server
	receivedSignup *mailing_list_signup.Signup
}

func newInterestFormTest(t *testing.T) *interestFormTest {
	test := &interestFormTest{}
	test.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var signup mailing_list_signup.Signup
		err := json.NewDecoder(r.Body).Decode(&signup)
		assert.NoError(t, err)
		test.receivedSignup = &signup
		w.WriteHeader(http.StatusOK)
	}))
	return test
}

func (test *interestFormTest) Close() {
	test.server.Close()
}

func TestSubmitInterestForm_SendsCorrectSignupServiceRequest(t *testing.T) {
	test := newInterestFormTest(t)
	config.SignupURI = test.server.URL + "/foo"
	config.SignupAPIKey = "foo"

	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	form := InterestFormData{
		ChapterId: 42,
		Form:      "interest",
		Name:      "Test User",
		Email:     "test@example.com",
		Zip:       "12345",
		Phone:     "510-555-5555",
	}

	err := SubmitInterestForm(db, form)
	assert.NoError(t, err)
	receivedSignup := test.receivedSignup

	if receivedSignup == nil {
		t.Fatal("No signup request found")
	}

	assert.Equal(t, 42, receivedSignup.SourceChapterId, "ChapterId should propagate to Enqueue")
	assert.Equal(t, "adb-interest-form", receivedSignup.Source)
	assert.Equal(t, "Test User", receivedSignup.Name)
	assert.Equal(t, "test@example.com", receivedSignup.Email)
	assert.Equal(t, "510-555-5555", receivedSignup.Phone)
}

func TestSubmitInternationalForm_Chapter(t *testing.T) {
	test := newInterestFormTest(t)
	defer test.Close()
	config.SignupURI = test.server.URL + "/foo"
	config.SignupAPIKey = "foo"

	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	mainID := insertChapters(db, []ChapterWithToken{{Name: "Main", Slug: "main"}})[0]
	branchID := insertChapters(db, []ChapterWithToken{{Name: "Branch", Slug: "branch", ParentChapterID: &mainID}})[0]

	for name, tt := range map[string]struct {
		chapterJSON   string
		wantChapterID *int
		wantTargetIDs []int
	}{
		"none":        {`{}`, nil, nil},
		"null":        {`{"chapterId": null, "chapterSlug": ""}`, nil, nil},
		"main by ID":  {fmt.Sprintf(`{"chapterId": %d}`, mainID), &mainID, []int{mainID}},
		"branch slug": {`{"chapterSlug": "branch"}`, &branchID, []int{branchID, mainID}},
	} {
		t.Run(name, func(t *testing.T) {
			var form InternationalFormData
			require.NoError(t, json.Unmarshal([]byte(tt.chapterJSON), &form))
			require.NoError(t, SubmitInternationalForm(db, form))

			submissions, err := GetInternationalFormSubmissionsToEmail(db)
			require.NoError(t, err)
			require.Len(t, submissions, 1)
			require.Equal(t, tt.wantChapterID, submissions[0].ChapterID)
			require.Equal(t, tt.wantTargetIDs, test.receivedSignup.TargetChapterIds)
			require.NoError(t, UpdateInternationalFormSubmissionEmailStatus(db, submissions[0].ID))
		})
	}

	missingID := 999999
	for name, form := range map[string]InternationalFormData{
		"missing ID":   {ChapterID: &missingID},
		"missing slug": {ChapterSlug: "missing"},
		"both":         {ChapterID: &mainID, ChapterSlug: "main"},
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, SubmitInternationalForm(db, form), ErrInvalidChapterChoice)
			submissions, err := GetInternationalFormSubmissionsToEmail(db)
			require.NoError(t, err)
			require.Empty(t, submissions)
		})
	}
}
