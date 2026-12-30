package international_application_processor

import (
	"context"
	"testing"

	"github.com/dxe/adb/model"
	"github.com/dxe/adb/testdb"
	"github.com/dxe/adb/testfixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPickNearestChapterOrNil(t *testing.T) {
	// Define test cases
	tests := []struct {
		name            string
		nearestChapters []model.Chapter
		country         string
		expectedChapter *model.Chapter
	}{
		{
			name: "Select nearest chapter",
			nearestChapters: []model.Chapter{
				{ID: 1, Distance: 50, Country: "US"},
				{ID: 2, Distance: 80, Country: "US"},
			},
			country: "US",
			expectedChapter: &model.Chapter{
				ID: 1, Distance: 50, Country: "US",
			},
		},
		{
			name: "No chapter within 100 miles",
			nearestChapters: []model.Chapter{
				{ID: 1, Distance: 150, Country: "US"},
				{ID: 2, Distance: 200, Country: "US"},
			},
			country:         "US",
			expectedChapter: nil,
		},
		{
			name: "No matching country",
			nearestChapters: []model.Chapter{
				{ID: 1, Distance: 50, Country: "CA"},
				{ID: 2, Distance: 80, Country: "CA"},
			},
			country:         "US",
			expectedChapter: nil,
		},
		{
			name: "Skip different country",
			nearestChapters: []model.Chapter{
				{ID: 1, Distance: 10, Country: "CA"},
				{ID: 3, Distance: 20, Country: "US"},
				{ID: 2, Distance: 30, Country: "US"},
			},
			country: "US",
			expectedChapter: &model.Chapter{
				ID: 3, Distance: 20, Country: "US",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pickNearestChapterOrNil(tt.nearestChapters, tt.country)
			assert.Equal(t, tt.expectedChapter, result)
		})
	}
}

func TestGetChapters(t *testing.T) {
	// Not started in TestMain because this package's other tests don't need a database.
	stopMySQL, err := testdb.StartMySQLContainer(context.Background())
	require.NoError(t, err)
	defer stopMySQL()
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	insert := func(name string, lat float64, parentID *int) int {
		id, err := model.InsertChapter(db, model.ChapterWithToken{
			Name: name, Slug: name, Country: "US", Lat: lat, Lng: 10, ParentChapterID: parentID,
			Organizers: model.Organizers{{Email: name + "@example.org"}},
		})
		require.NoError(t, err)
		return id
	}
	mainID := insert("main", 10, nil)
	branchID := insert("branch", 20, &mainID)
	form := testfixtures.NewInternationalFormDataBuilder().WithCountry("US").WithLng(10)

	requireChapters := func(formData model.InternationalFormData, wantIDs ...int) {
		t.Helper()
		chapters, err := getChapters(db, formData)
		require.NoError(t, err)
		var ids []int
		for _, chapter := range chapters {
			ids = append(ids, chapter.ChapterID)
			require.Len(t, chapter.Organizers, 1)
		}
		require.Equal(t, wantIDs, ids)
	}
	requireChapters(form.WithLat(40).Build())
	requireChapters(form.WithLat(10).Build(), mainID)
	requireChapters(form.WithLat(20).Build(), branchID, mainID)
	requireChapters(form.WithLat(20).WithChapterID(mainID).Build(), mainID)
	requireChapters(form.WithLat(40).WithChapterID(branchID).Build(), branchID, mainID)
}
