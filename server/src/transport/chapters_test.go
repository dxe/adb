package transport

import (
	"encoding/json"
	"testing"

	"github.com/dxe/adb/model"
	"github.com/stretchr/testify/require"
)

// API clients depend on these JSON keys.
func TestChapterJSONKeys(t *testing.T) {
	toJSON := func(v any) string {
		b, err := json.Marshal(v)
		require.NoError(t, err)
		return string(b)
	}

	main := model.Chapter{
		ID:             1,
		FacebookPageID: 999,

		Name: "Main",
		Slug: "main",

		MailingListType:            "Sendy",
		MailingListID:              "abc",
		MailingListIsRegularlyUsed: true,
	}
	branch := model.Chapter{ID: 2, ParentChapter: &model.ParentChapter{ID: 1, Slug: "main", Name: "Main"}}

	const mailingListFields = `"HasMailingList":true,"MailingListIsRegularlyUsed":true,"ParentChapter":null`

	list := toJSON(NewChaptersJSON([]model.Chapter{main}))
	require.Contains(t, list, `"ID":1,"FacebookID":999,"Name":"Main","Slug":"main",`)
	require.Contains(t, list, mailingListFields)
	require.NotContains(t, list, "MailingListID")

	mainJSON := toJSON(NewChapterWithMailingListJSON(main))
	require.Contains(t, mainJSON, `"ID":1,"FacebookID":999,`)
	require.Contains(t, mainJSON, mailingListFields)
	require.Contains(t, mainJSON, `"MailingListType":"Sendy","MailingListRadius":0,"MailingListID":"abc"`)
	require.Contains(t, toJSON(NewChapterWithMailingListJSON(branch)), `"HasMailingList":false,"MailingListIsRegularlyUsed":false,"ParentChapter":{"ID":1,"Slug":"main","Name":"Main"}`)

	regions := toJSON(NewDeprecatedRegionsJSON(map[string][]model.Chapter{"Europe": {main}}))
	require.Contains(t, regions, `{"Europe":[{"ID":999,"ChapterID":1,"Name":"Main","Slug":"main",`)
	require.Contains(t, regions, mailingListFields)
	require.Contains(t, regions, `"MailingListType":""`)
}
