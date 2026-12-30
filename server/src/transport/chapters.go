package transport

import (
	"database/sql"

	"github.com/dxe/adb/model"
)

// Response types for the public chapter endpoints. They're separate from the database models so that adding a column to
// a model doesn't make it public.

// ChapterJSON is a chapter in the public API, which is polled by https://animalrightsmap.org.
type ChapterJSON struct {
	ID         int
	FacebookID int
	Name       string
	Flag       string
	FbURL      string
	TwitterURL string
	InstaURL   string
	Email      string
	Region     string
	Country    string
	Lat        float64
	Lng        float64
	// Identifies the chapter in website URLs.
	Slug           string
	HasMailingList bool
	// Whether organizers regularly send emails to the mailing list.
	MailingListIsRegularlyUsed bool
	ParentChapter              *ParentChapterJSON // Null unless this chapter is a branch.
}

// ChapterWithMailingListJSON includes the details the signup service needs to subscribe people to the mailing list.
type ChapterWithMailingListJSON struct {
	ChapterJSON
	Distance          float32 // Only set when searching by location.
	MailingListType   string
	MailingListRadius int
	MailingListID     string
}

// ParentChapterJSON identifies the main chapter of a branch.
type ParentChapterJSON struct {
	ID   int // Real chapter ID, also in DeprecatedChapterJSON.
	Slug string
	Name string
}

// DeprecatedChapterJSON has the Facebook page ID in `ID`, which older clients such as the website expect.
//
// Deprecated: use ChapterJSON, which has the real chapter ID in `ID`.
type DeprecatedChapterJSON struct {
	ID                int // Facebook page ID
	ChapterID         int
	Name              string
	Flag              string
	FbURL             string
	TwitterURL        string
	InstaURL          string
	Email             string
	Region            string
	Lat               float64
	Lng               float64
	Distance          float32
	MailingListType   string
	MailingListRadius int
	MailingListID     string
	Country           string
	// Identifies the chapter in website URLs.
	Slug           string
	HasMailingList bool
	// Whether organizers regularly send emails to the mailing list.
	MailingListIsRegularlyUsed bool
	ParentChapter              *ParentChapterJSON // Null unless this chapter is a branch.

	// Always blank. Kept in case a client expects the keys.
	Token                string
	LastFBSync           string
	LastFBEvent          string
	EventbriteID         string
	EventbriteToken      string
	Mentor               string
	Notes                string
	LastContact          string
	LastAction           string
	Organizers           []struct{}
	LastCheckinEmailSent sql.NullTime
	EmailToken           string
}

func newChapterJSON(c model.Chapter) ChapterJSON {
	return ChapterJSON{
		ID:                         c.ID,
		FacebookID:                 c.FacebookPageID,
		Name:                       c.Name,
		Flag:                       c.Flag,
		FbURL:                      c.FbURL,
		TwitterURL:                 c.TwitterURL,
		InstaURL:                   c.InstaURL,
		Email:                      c.Email,
		Region:                     c.Region,
		Country:                    c.Country,
		Lat:                        c.Lat,
		Lng:                        c.Lng,
		Slug:                       c.Slug,
		HasMailingList:             c.HasMailingList,
		MailingListIsRegularlyUsed: c.MailingListIsRegularlyUsed,
		ParentChapter:              newParentChapterJSON(c.ParentChapter),
	}
}

func NewChapterWithMailingListJSON(c model.Chapter) ChapterWithMailingListJSON {
	return ChapterWithMailingListJSON{
		ChapterJSON:       newChapterJSON(c),
		Distance:          c.Distance,
		MailingListType:   c.MailingListType,
		MailingListRadius: c.MailingListRadius,
		MailingListID:     c.MailingListID,
	}
}

func newParentChapterJSON(p *model.ParentChapter) *ParentChapterJSON {
	if p == nil {
		return nil
	}
	return &ParentChapterJSON{ID: p.ID, Slug: p.Slug, Name: p.Name}
}

func newDeprecatedChapterJSON(c model.Chapter) DeprecatedChapterJSON {
	return DeprecatedChapterJSON{
		ID:                         c.FacebookPageID,
		ChapterID:                  c.ID,
		Name:                       c.Name,
		Flag:                       c.Flag,
		FbURL:                      c.FbURL,
		TwitterURL:                 c.TwitterURL,
		InstaURL:                   c.InstaURL,
		Email:                      c.Email,
		Region:                     c.Region,
		Lat:                        c.Lat,
		Lng:                        c.Lng,
		Distance:                   c.Distance,
		MailingListType:            c.MailingListType,
		MailingListRadius:          c.MailingListRadius,
		MailingListID:              c.MailingListID,
		Country:                    c.Country,
		Slug:                       c.Slug,
		HasMailingList:             c.HasMailingList,
		MailingListIsRegularlyUsed: c.MailingListIsRegularlyUsed,
		ParentChapter:              newParentChapterJSON(c.ParentChapter),
	}
}

func NewChaptersJSON(chapters []model.Chapter) []ChapterJSON {
	return mapChapters(chapters, newChapterJSON)
}

func NewChaptersWithMailingListJSON(chapters []model.Chapter) []ChapterWithMailingListJSON {
	return mapChapters(chapters, NewChapterWithMailingListJSON)
}

func NewDeprecatedChaptersJSON(chapters []model.Chapter) []DeprecatedChapterJSON {
	return mapChapters(chapters, newDeprecatedChapterJSON)
}

func NewDeprecatedRegionsJSON(chaptersByRegion map[string][]model.Chapter) map[string][]DeprecatedChapterJSON {
	regions := make(map[string][]DeprecatedChapterJSON, len(chaptersByRegion))
	for region, chapters := range chaptersByRegion {
		regions[region] = NewDeprecatedChaptersJSON(chapters)
	}
	return regions
}

func mapChapters[T any](chapters []model.Chapter, convert func(model.Chapter) T) []T {
	result := make([]T, len(chapters))
	for i, chapter := range chapters {
		result[i] = convert(chapter)
	}
	return result
}
