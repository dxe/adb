package model

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dxe/adb/testdb"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func TestGetAdminChapterByID(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	id, insErr := InsertChapter(db, ChapterWithToken{
		Name: "FooChapter",
		Slug: "foo-chapter",
	})
	if insErr != nil {
		t.Fatalf("error inserting chapter: %v", insErr)
	}

	chapter, getErr := GetAdminChapterById(db, id)
	if getErr != nil {
		t.Fatalf("error getting chapter: %v", getErr)
	}

	require.Equal(t, "FooChapter", chapter.Name)
}

func TestGetChapterByID(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	id, insErr := InsertChapter(db, ChapterWithToken{
		Name:       "FooChapter",
		Slug:       "foo-chapter",
		Flag:       "x",
		FbURL:      "fb-foo",
		TwitterURL: "tw-foo",
		InstaURL:   "ig-foo",
		Email:      "foo@example.org",
		Region:     "North America",
		Lat:        0.01,
		Lng:        0.02,
	})
	if insErr != nil {
		t.Fatalf("error inserting chapter: %v", insErr)
	}

	// InsertChapter does not set Facebook page ID and mailing list fields as it
	// is designed for the UI.
	_, err := db.Exec(
		`UPDATE chapters SET facebook_page_id = 999, ml_type = 'mailfoo', ml_radius = 10, ml_id = '12348' WHERE chapter_id = ?`,
		id,
	)
	if err != nil {
		t.Fatalf("error setting chapter fields: %v", err)
	}

	chapter, getErr := GetChapterById(db, id)
	if getErr != nil {
		t.Fatalf("error getting chapter: %v", getErr)
	}

	require.Equal(t, 999, chapter.FacebookPageID)
	require.Equal(t, "FooChapter", chapter.Name)
	require.Equal(t, "x", chapter.Flag)
	require.Equal(t, "fb-foo", chapter.FbURL)
	require.Equal(t, "tw-foo", chapter.TwitterURL)
	require.Equal(t, "ig-foo", chapter.InstaURL)
	require.Equal(t, "foo@example.org", chapter.Email)
	require.Equal(t, "North America", chapter.Region)
	require.Equal(t, 0.01, chapter.Lat)
	require.Equal(t, 0.02, chapter.Lng)
	require.Equal(t, "mailfoo", chapter.MailingListType)
	require.Equal(t, 10, chapter.MailingListRadius)
	require.Equal(t, "12348", chapter.MailingListID)
}

func insertChapters(db *sqlx.DB, chapters []ChapterWithToken) []int {
	ids := []int{}
	for _, chapter := range chapters {
		id, err := InsertChapter(db, chapter)
		if err != nil {
			panic(fmt.Errorf("error inserting chapter: %v", err))
		}
		ids = append(ids, id)
	}
	return ids
}

func TestFindNearestChaptersSortedByDistance(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	ids := insertChapters(db, []ChapterWithToken{
		{
			Name: "ChapterA",
			Slug: "chapter-a",
			Lat:  -50,
			Lng:  -25,
		},
		{
			Name: "ChapterB",
			Slug: "chapter-b",
			Lat:  -50,
			Lng:  -50,
		},
	})

	chapters, err := FindNearestChaptersSortedByDistance(db, -50.01, -50.01)
	require.NoError(t, err)

	require.Equal(t, chapters[0].ID, ids[1])
	require.Equal(t, chapters[1].ID, ids[0])
}

func TestParentChapterInPublicChapters(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	mainID := insertChapters(db, []ChapterWithToken{{Name: "Main", Slug: "main", Lat: -50, Lng: -25}})[0]
	branchID := insertChapters(db, []ChapterWithToken{{Name: "Branch", Slug: "branch", Lat: -50, Lng: -50, ParentChapterID: &mainID}})[0]
	wantParent := &ParentChapter{ID: mainID, Slug: "main", Name: "Main"}

	branch, err := GetChapterById(db, branchID)
	require.NoError(t, err)
	require.Equal(t, wantParent, branch.ParentChapter)

	main, err := GetChapterById(db, mainID)
	require.NoError(t, err)
	require.Nil(t, main.ParentChapter)

	nearest, err := FindNearestChaptersSortedByDistance(db, -50.01, -50.01)
	require.NoError(t, err)
	require.Equal(t, branchID, nearest[0].ID)
	require.Equal(t, wantParent, nearest[0].ParentChapter)
	require.Equal(t, mainID, nearest[1].ID)
	require.Nil(t, nearest[1].ParentChapter)
}

func TestParentChapterValidation(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	ids := insertChapters(db, []ChapterWithToken{{Name: "Main", Slug: "main"}, {Name: "Other", Slug: "other"}})
	mainID, otherID := ids[0], ids[1]
	branchID := insertChapters(db, []ChapterWithToken{{Name: "Branch", Slug: "branch", ParentChapterID: &mainID}})[0]
	missingID := 999999

	_, err := InsertChapter(db, ChapterWithToken{Name: "New", Slug: "new", ParentChapterID: &branchID})
	require.ErrorContains(t, err, "cannot be a branch")
	_, err = InsertChapter(db, ChapterWithToken{Name: "New", Slug: "new", ParentChapterID: &missingID})
	require.ErrorContains(t, err, "does not exist")

	setParent := func(chapterID int, parentID *int) error {
		chapter, err := GetAdminChapterById(db, chapterID)
		require.NoError(t, err)
		chapter.ParentChapterID = parentID
		_, err = UpdateChapter(db, chapter)
		return err
	}
	require.ErrorContains(t, setParent(otherID, &mainID), "can't be changed")
	require.ErrorContains(t, setParent(branchID, &otherID), "can't be changed")
	require.ErrorContains(t, setParent(branchID, nil), "can't be changed")
	require.NoError(t, setParent(branchID, &mainID))
	require.NoError(t, setParent(otherID, nil))
	branch, err := GetAdminChapterById(db, branchID)
	require.NoError(t, err)
	require.Equal(t, &mainID, branch.ParentChapterID)

	require.ErrorContains(t, DeleteChapter(db, mainID), "has branches")
	require.NoError(t, DeleteChapter(db, branchID))
	require.NoError(t, DeleteChapter(db, mainID))
}

func TestSlugValidation(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	for slug, wantErr := range map[string]string{
		"":                       "is required",
		"123":                    "can't be a number",
		"Foo":                    "can only contain",
		"foo bar":                "can only contain",
		"foo/bar":                "can only contain",
		"méxico":                 "can only contain",
		"-foo":                   "can only contain",
		"foo--bar":               "can only contain",
		strings.Repeat("a", 101): "can't be longer",
	} {
		_, err := InsertChapter(db, ChapterWithToken{Name: "Foo", Slug: slug})
		require.ErrorContains(t, err, wantErr, "slug %q", slug)
	}

	id, err := InsertChapter(db, ChapterWithToken{Name: "Foo", Slug: "foo-2"})
	require.NoError(t, err)
	_, err = InsertChapter(db, ChapterWithToken{Name: "Bar", Slug: "foo-2"})
	require.ErrorContains(t, err, "Duplicate entry")

	chapter, err := GetAdminChapterById(db, id)
	require.NoError(t, err)
	require.Equal(t, "foo-2", chapter.Slug)
	_, err = UpdateChapter(db, chapter)
	require.NoError(t, err)
	chapter.Slug = "bar"
	_, err = UpdateChapter(db, chapter)
	require.ErrorContains(t, err, "can't be changed")
}

func TestMailingListIsRegularlyUsedValidation(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	_, err := InsertChapter(db, ChapterWithToken{Name: "Foo", Slug: "foo", MailingListIsRegularlyUsed: true})
	require.ErrorContains(t, err, "can't be regularly used")

	id := insertChapters(db, []ChapterWithToken{{Name: "Foo", Slug: "foo"}})[0]
	chapter, err := GetAdminChapterById(db, id)
	require.NoError(t, err)
	require.False(t, chapter.MailingListIsRegularlyUsed)

	chapter.MailingListIsRegularlyUsed = true
	_, err = UpdateChapter(db, chapter)
	require.ErrorContains(t, err, "can't be regularly used")

	_, err = db.Exec(`UPDATE chapters SET ml_type = 'Sendy' WHERE chapter_id = ?`, id)
	require.NoError(t, err)
	_, err = UpdateChapter(db, chapter)
	require.NoError(t, err)
	chapter, err = GetAdminChapterById(db, id)
	require.NoError(t, err)
	require.True(t, chapter.MailingListIsRegularlyUsed)
}

func TestPublicChapterFields(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	mainID := insertChapters(db, []ChapterWithToken{{Name: "Main", Slug: "main", Country: "US", Region: "Europe"}})[0]
	insertChapters(db, []ChapterWithToken{{Name: "Branch", Slug: "branch", Country: "US", Region: "Europe", ParentChapterID: &mainID}})
	_, err := db.Exec(`UPDATE chapters SET ml_type = 'Sendy', ml_is_regularly_used = 1 WHERE chapter_id = ?`, mainID)
	require.NoError(t, err)

	requireFields := func(main, branch Chapter) {
		t.Helper()
		require.Equal(t, mainID, main.ID)
		require.Equal(t, "main", main.Slug)
		require.Equal(t, "US", main.Country)
		require.Equal(t, "Sendy", main.MailingListType)
		require.True(t, main.MailingListIsRegularlyUsed)
		require.Nil(t, main.ParentChapter)
		require.Equal(t, "branch", branch.Slug)
		require.Empty(t, branch.MailingListType)
		require.False(t, branch.MailingListIsRegularlyUsed)
		require.Equal(t, &ParentChapter{ID: mainID, Slug: "main", Name: "Main"}, branch.ParentChapter)
	}

	main, err := GetChapterBySlug(db, "main")
	require.NoError(t, err)
	branch, err := GetChapterBySlug(db, "branch")
	require.NoError(t, err)
	requireFields(main, branch)

	all, err := GetAllChapterInfo(db)
	require.NoError(t, err)
	require.Len(t, all, 3) // Includes the SF Bay chapter that every test database has.
	requireFields(all[1], all[0])

	regions, err := GetAllChaptersByRegion(db)
	require.NoError(t, err)
	require.Len(t, regions["Europe"], 2)
	requireFields(regions["Europe"][1], regions["Europe"][0])

	_, err = GetChapterBySlug(db, "missing")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = GetChapterById(db, 999999)
	require.ErrorIs(t, err, ErrNotFound)
}
