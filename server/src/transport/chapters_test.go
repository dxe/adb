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

	main := model.Chapter{ID: 1, FacebookPageID: 999, Name: "Main", MailingListType: "Sendy", MailingListID: "abc",
		Slug: "main", HasMailingList: true, MailingListIsRegularlyUsed: true}
	branch := model.Chapter{ID: 2, ParentChapter: &model.ParentChapter{ID: 1, Slug: "main", Name: "Main"}}

	const publicFields = `"Slug":"main","HasMailingList":true,"MailingListIsRegularlyUsed":true,"ParentChapter":null`

	list := toJSON(NewChaptersJSON([]model.Chapter{main}))
	require.Contains(t, list, `"ID":1,"FacebookID":999,"Name":"Main",`)
	require.Contains(t, list, publicFields)
	require.NotContains(t, list, "MailingListID")

	mainJSON := toJSON(NewChapterWithMailingListJSON(main))
	require.Contains(t, mainJSON, `"ID":1,"FacebookID":999,`)
	require.Contains(t, mainJSON, publicFields)
	require.Contains(t, mainJSON, `"MailingListType":"Sendy","MailingListRadius":0,"MailingListID":"abc"`)
	require.Contains(t, toJSON(NewChapterWithMailingListJSON(branch)), `"ParentChapter":{"ID":1,"Slug":"main","Name":"Main"}`)

	regions := toJSON(NewDeprecatedRegionsJSON(map[string][]model.Chapter{"Europe": {main}}))
	require.Contains(t, regions, `{"Europe":[{"ID":999,"ChapterID":1,"Name":"Main",`)
	require.Contains(t, regions, publicFields)
}
