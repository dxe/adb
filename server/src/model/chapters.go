package model

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"regexp"
	"slices"
	"strings"

	"github.com/dxe/adb/pkg/shared"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
)

// Chapter is a chapter's public information, plus the mailing list details used by the signup service. Queries may
// select only some of the fields. It's converted to a response type in the transport package before being sent to API
// clients.
type Chapter struct {
	ID             int `db:"chapter_id"`
	FacebookPageID int `db:"facebook_page_id"`

	Name string `db:"name"`
	Slug string `db:"slug"`
	Flag string `db:"flag"`

	FbURL      string `db:"fb_url"`
	TwitterURL string `db:"twitter_url"`
	InstaURL   string `db:"insta_url"`
	Email      string `db:"email"`

	Region  string  `db:"region"`
	Country string  `db:"country"`
	Lat     float64 `db:"lat"`
	Lng     float64 `db:"lng"`

	Distance float32 `db:"distance"`

	MailingListType   string `db:"ml_type"`
	MailingListRadius int    `db:"ml_radius"`
	MailingListID     string `db:"ml_id"`
	// Whether organizers regularly send emails to the mailing list.
	MailingListIsRegularlyUsed bool `db:"ml_is_regularly_used"`

	// Nil unless this chapter is a branch.
	ParentChapter *ParentChapter `db:"parent_chapter"`
}

// ParentChapter identifies the main chapter of a branch.
type ParentChapter struct {
	ID   int
	Slug string
	Name string
}

func (p *ParentChapter) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into ParentChapter", value)
	}
	return json.Unmarshal(b, p)
}

// parentChapterColumn selects a ParentChapter, or NULL if the chapter isn't a branch.
const parentChapterColumn = `(
		SELECT JSON_OBJECT('ID', parent.chapter_id, 'Slug', parent.slug, 'Name', parent.name)
		FROM chapters parent
		WHERE parent.chapter_id = chapters.parent_chapter_id
	) AS parent_chapter`

// publicChapterColumns selects the fields of Chapter that all public endpoints return.
const publicChapterColumns = `chapter_id, facebook_page_id, name, slug, flag, fb_url, twitter_url, insta_url, email, region, country, lat, lng, ml_type, ml_is_regularly_used, ` + parentChapterColumn

// mailingListColumns selects the other details needed to subscribe someone to a chapter's mailing list.
const mailingListColumns = `ml_radius, ml_id`

// ChapterWithToken is used for the internal Chapters page on ADB and for syncing with FB and Eventbrite. It holds tokens,
// so it must not be used for the public API; use `Chapter` instead.
type ChapterWithToken struct {
	FacebookPageID       int          `db:"facebook_page_id" json:"ID"`
	ChapterID            int          `db:"chapter_id"`
	Name                 string       `db:"name"`
	Flag                 string       `db:"flag"`
	FbURL                string       `db:"fb_url"`
	TwitterURL           string       `db:"twitter_url"`
	InstaURL             string       `db:"insta_url"`
	Email                string       `db:"email"`
	Region               string       `db:"region"`
	Lat                  float64      `db:"lat"`
	Lng                  float64      `db:"lng"`
	Distance             float32      `db:"distance"`
	MailingListType      string       `db:"ml_type"`
	MailingListRadius    int          `db:"ml_radius"`
	MailingListID        string       `db:"ml_id"`
	Token                string       `db:"token,omitempty"`
	LastFBSync           string       `db:"last_update"`
	LastFBEvent          string       `db:"last_fb_event"`
	EventbriteID         string       `db:"eventbrite_id"`
	EventbriteToken      string       `db:"eventbrite_token"`
	Mentor               string       `db:"mentor"`
	Country              string       `db:"country"`
	Notes                string       `db:"notes"`
	LastContact          string       `db:"last_contact"`
	LastAction           string       `db:"last_action"`
	Organizers           Organizers   `db:"organizers"`
	LastCheckinEmailSent sql.NullTime `db:"last_checkin_email_sent"`
	EmailToken           string       `db:"email_token"`
	// ID of this branch's main chapter, or nil if this isn't a branch. Only selected for the admin page.
	ParentChapterID *int `db:"parent_chapter_id" json:",omitempty"`
	// Identifies the chapter in website URLs. Only selected for the admin page.
	Slug string `db:"slug" json:",omitempty"`
	// Whether organizers regularly send emails to the mailing list. Only selected for the admin page.
	MailingListIsRegularlyUsed bool `db:"ml_is_regularly_used" json:",omitempty"`
}

type Organizer struct {
	Name      string
	Email     string
	Phone     string
	Facebook  string
	Instagram string
	Twitter   string
	Website   string
}

type Organizers []*Organizer

const SFBayChapterName = shared.SFBayChapterName
const SFBayChapterId = shared.SFBayChapterId
const SFBayChapterIdStr = shared.SFBayChapterIdStr
const SFBayChapterIdDevTest = shared.SFBayChapterIdDevTest
const SFBayChapterIdDevTestStr = shared.SFBayChapterIdDevTestStr

func (o Organizers) Value() (driver.Value, error) {
	return json.Marshal(o)
}

func (o *Organizers) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, &o)
}

// used for making api calls to facebook, not for responding to our api requests
func GetChaptersWithFacebookTokens(db *sqlx.DB) ([]ChapterWithToken, error) {
	query := `SELECT facebook_page_id, name, lat, lng, token FROM chapters WHERE token <> '' and facebook_page_id <> 0`

	var chapters []ChapterWithToken
	err := db.Select(&chapters, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select chapters")
	}

	return chapters, nil
}

func GetChaptersWithEventbriteTokens(db *sqlx.DB) ([]ChapterWithToken, error) {
	query := `SELECT facebook_page_id, name, eventbrite_id, eventbrite_token FROM chapters
		WHERE eventbrite_token <> '' and eventbrite_id <> ''`

	var chapters []ChapterWithToken
	err := db.Select(&chapters, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select chapters")
	}

	return chapters, nil
}

// for the chapter management admin page on the ADB itself – NOTE THAT THIS RETURNS TOKENS, SO IT SHOULD NOT BE MADE PUBLIC
func GetAllChapters(db *sqlx.DB) ([]ChapterWithToken, error) {
	query := `SELECT chapter_id, chapters.name, flag, fb_url, twitter_url, insta_url, email, region, chapters.lat, chapters.lng,

		@last_update := IFNULL((
		  SELECT MAX(last_update) AS last_update
		  FROM fb_events
		  WHERE chapters.facebook_page_id = fb_events.page_id
		), "") AS last_update,

		@last_fb_event := IFNULL((
		  SELECT DATE(MAX(fb_events.start_time)) AS start_time
		  FROM fb_events
		  WHERE chapters.facebook_page_id = fb_events.page_id
		  AND fb_events.start_time < NOW()
		), "") AS last_fb_event,

		mentor, country, notes, last_contact, last_action, organizers, last_checkin_email_sent, IFNULL(email_token,"") as email_token, parent_chapter_id, slug, ml_type, ml_is_regularly_used

		FROM chapters
		ORDER BY name`
	var chapters []ChapterWithToken
	err := db.Select(&chapters, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select chapters")
	}

	return chapters, nil
}

// for the chapter management admin page on the ADB itself
func GetAdminChapterById(db *sqlx.DB, id int) (ChapterWithToken, error) {
	query := `SELECT chapter_id, chapters.name, flag, fb_url, twitter_url, insta_url, email, region, chapters.lat, chapters.lng,

		@last_update := IFNULL((
		  SELECT MAX(last_update) AS last_update
		  FROM fb_events
		  WHERE chapters.facebook_page_id = fb_events.page_id
		), "") AS last_update,

		@last_fb_event := IFNULL((
		  SELECT DATE(MAX(fb_events.start_time)) AS start_time
		  FROM fb_events
		  WHERE chapters.facebook_page_id = fb_events.page_id
		  AND fb_events.start_time < NOW()
		), "") AS last_fb_event,

		mentor, country, notes, last_contact, last_action, organizers, last_checkin_email_sent, IFNULL(email_token,"") as email_token, parent_chapter_id, slug, ml_type, ml_is_regularly_used

		FROM chapters
		WHERE chapter_id = ?`
	var chapters []ChapterWithToken
	err := db.Select(&chapters, query, id)
	if err != nil {
		return ChapterWithToken{}, errors.Wrap(err, "failed to select chapter")
	}
	if len(chapters) == 0 {
		return ChapterWithToken{}, errors.New("could not find chapter")
	}
	if len(chapters) > 1 {
		return ChapterWithToken{}, errors.New("found too many chapters")
	}
	return chapters[0], nil
}

// validateParentChapter checks that a new chapter's parent, if any, exists and isn't itself a branch.
func validateParentChapter(db *sqlx.DB, parentID *int) error {
	if parentID == nil {
		return nil
	}
	var parentIsBranch bool
	err := db.Get(&parentIsBranch, `SELECT parent_chapter_id IS NOT NULL FROM chapters WHERE chapter_id = ?`, *parentID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("parent chapter %d does not exist", *parentID)
	}
	if err != nil {
		return fmt.Errorf("failed to get parent chapter %d: %w", *parentID, err)
	}
	if parentIsBranch {
		return fmt.Errorf("the parent chapter cannot be a branch of another chapter")
	}
	return nil
}

// checkParentChapterUnchanged returns an error if the update would change the chapter's parent. The parent can only be
// set when creating a chapter, so that the tech team can review later changes and plan a migration of activists if
// needed.
func checkParentChapterUnchanged(db *sqlx.DB, chapter ChapterWithToken) error {
	var unchanged bool
	err := db.Get(&unchanged, `SELECT parent_chapter_id <=> ? FROM chapters WHERE chapter_id = ?`,
		chapter.ParentChapterID, chapter.ChapterID)
	if err != nil {
		return fmt.Errorf("failed to get parent of chapter %d: %w", chapter.ChapterID, err)
	}
	if !unchanged {
		return fmt.Errorf("the parent chapter can't be changed after creation; please contact the tech team")
	}
	return nil
}

const maxSlugLength = 100

var (
	slugRegexp   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	numberRegexp = regexp.MustCompile(`^[0-9]+$`)
)

// validateSlug checks that a new chapter's slug is safe to use in URLs and can't be confused with a chapter ID.
func validateSlug(slug string) error {
	if slug == "" {
		return fmt.Errorf("URL slug is required")
	}
	if len(slug) > maxSlugLength {
		return fmt.Errorf("URL slug can't be longer than %d characters", maxSlugLength)
	}
	if !slugRegexp.MatchString(slug) {
		return fmt.Errorf("URL slug can only contain lowercase letters and numbers, separated by single dashes")
	}
	if numberRegexp.MatchString(slug) {
		return fmt.Errorf("URL slug can't be a number")
	}
	return nil
}

// checkSlugUnchanged returns an error if the update would change the chapter's slug, which would break links to it.
func checkSlugUnchanged(db *sqlx.DB, chapter ChapterWithToken) error {
	var slug string
	err := db.Get(&slug, `SELECT slug FROM chapters WHERE chapter_id = ?`, chapter.ChapterID)
	if err != nil {
		return fmt.Errorf("failed to get slug of chapter %d: %w", chapter.ChapterID, err)
	}
	if chapter.Slug != slug {
		return fmt.Errorf("the URL slug can't be changed after creation")
	}
	return nil
}

var errRegularlyUsedWithoutMailingList = errors.New("the mailing list can't be regularly used because the chapter doesn't have one")

// validateMailingListIsRegularlyUsed checks that an existing chapter has a mailing list if it's being marked as regularly used.
func validateMailingListIsRegularlyUsed(db *sqlx.DB, chapter ChapterWithToken) error {
	if !chapter.MailingListIsRegularlyUsed {
		return nil
	}
	// The type is read from the database because it can't be changed on the admin page.
	var mailingListType string
	err := db.Get(&mailingListType, `SELECT ml_type FROM chapters WHERE chapter_id = ?`, chapter.ChapterID)
	if err != nil {
		return fmt.Errorf("failed to get mailing list type of chapter %d: %w", chapter.ChapterID, err)
	}
	if mailingListType == "" {
		return errRegularlyUsedWithoutMailingList
	}
	return nil
}

func chapterHasBranches(db *sqlx.DB, chapterID int) (bool, error) {
	var hasBranches bool
	err := db.Get(&hasBranches, `SELECT EXISTS (SELECT 1 FROM chapters WHERE parent_chapter_id = ?)`, chapterID)
	if err != nil {
		return false, fmt.Errorf("failed to check for branches of chapter %d: %w", chapterID, err)
	}
	return hasBranches, nil
}

// for the chapter management admin page on the ADB itself
func UpdateChapter(db *sqlx.DB, chapter ChapterWithToken) (int, error) {
	if err := checkParentChapterUnchanged(db, chapter); err != nil {
		return 0, err
	}
	if err := checkSlugUnchanged(db, chapter); err != nil {
		return 0, err
	}
	if err := validateMailingListIsRegularlyUsed(db, chapter); err != nil {
		return 0, err
	}

	_, err := db.NamedExec(`UPDATE chapters
		SET name = :name,
		flag = :flag,
		fb_url = :fb_url,
		insta_url = :insta_url,
		twitter_url = :twitter_url,
		email = :email,
		region = :region,
		lat = :lat,
		lng = :lng,
		mentor = :mentor,
		country = :country,
		notes = :notes,
		last_contact = :last_contact,
		last_action = :last_action,
		organizers = :organizers,
		email_token = :email_token,
		ml_is_regularly_used = :ml_is_regularly_used,
		last_checkin_email_sent = :last_checkin_email_sent
		WHERE chapter_id = :chapter_id`, chapter)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to update chapter %d", chapter.ChapterID)
	}
	log.Printf("Updated chapter %d", chapter.ChapterID)
	return chapter.ChapterID, nil
}

// for the chapter management admin page on the ADB itself
func DeleteChapter(db *sqlx.DB, chapter int) error {
	// first make sure that there are no users associated w/ the chapter
	var userCount int
	err := db.QueryRow(`SELECT COUNT(*) from adb_users
		WHERE chapter_id = ?`, chapter).Scan(&userCount)
	if err != nil {
		return errors.Wrapf(err, "failed to count users for chapter %d", chapter)
	}
	if userCount > 0 {
		return errors.New("cannot delete chapter because users are associated with it")
	}

	hasBranches, err := chapterHasBranches(db, chapter)
	if err != nil {
		return err
	}
	if hasBranches {
		return fmt.Errorf("cannot delete chapter because it has branches")
	}

	_, err = db.Exec(`DELETE FROM chapters
		WHERE chapter_id = ?`, chapter)
	if err != nil {
		return errors.Wrapf(err, "failed to delete chapter %d", chapter)
	}
	log.Printf("Deleted chapter %d", chapter)
	return nil
}

// for the chapter management admin page on the ADB itself
func InsertChapter(db *sqlx.DB, chapter ChapterWithToken) (int, error) {
	if err := validateParentChapter(db, chapter.ParentChapterID); err != nil {
		return 0, err
	}
	if err := validateSlug(chapter.Slug); err != nil {
		return 0, err
	}
	// New chapters never have a mailing list; it's set up later with the CLI.
	if chapter.MailingListIsRegularlyUsed {
		return 0, errRegularlyUsedWithoutMailingList
	}

	res, err := db.NamedExec(`INSERT INTO chapters ( name, flag, fb_url, insta_url, twitter_url, email, region, lat, lng, mentor, country, notes, last_contact, last_action, organizers, email_token, parent_chapter_id, slug )
		VALUES ( :name, :flag, :fb_url, :insta_url, :twitter_url, :email, :region, :lat, :lng, :mentor, :country, :notes, :last_contact, :last_action, :organizers, :email_token, :parent_chapter_id, :slug )`, chapter)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to insert chapter %q", chapter.Name)
	}
	insertedID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error getting ID after insert: %w", err)
	}
	log.Printf("Inserted chapter %d (%s)", insertedID, chapter.Name)
	return int(insertedID), nil
}

// returns all public chapter data for public API consumption
func GetAllChapterInfo(db *sqlx.DB) ([]Chapter, error) {
	query := `SELECT ` + publicChapterColumns + `
		FROM chapters
		ORDER BY name`
	var chapters []Chapter
	err := db.Select(&chapters, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select chapters")
	}
	return chapters, nil
}

func CleanChapterData(db *sqlx.DB, body io.Reader) (ChapterWithToken, error) {
	var chapter ChapterWithToken
	err := json.NewDecoder(body).Decode(&chapter)
	if err != nil {
		return ChapterWithToken{}, err
	}

	chapter.Name = strings.TrimSpace(chapter.Name)
	chapter.Slug = strings.TrimSpace(chapter.Slug)

	// TODO: trim space off more fields

	return chapter, nil
}

func FindNearestChaptersSortedByDistance(db *sqlx.DB, lat float64, lng float64) ([]Chapter, error) {
	query := `SELECT ` + publicChapterColumns + `, ` + mailingListColumns + `,
		(3959*acos(cos(radians(?))*cos(radians(lat))*cos(radians(lng)-radians(?))+sin(radians(?))*sin(radians(lat)))) AS distance
		FROM chapters
		WHERE region <> 'Online'
		ORDER BY distance
		LIMIT 3`
	var chapters []Chapter
	err := db.Select(&chapters, query, lat, lng, lat)
	if err != nil {
		return nil, errors.Wrap(err, "failed to select chapters")
	}
	return chapters, nil
}

// returns chapters grouped by region
func GetAllChaptersByRegion(db *sqlx.DB) (map[string][]Chapter, error) {
	query := `SELECT ` + publicChapterColumns + `
		FROM chapters
		ORDER BY name`
	var chapters []Chapter
	err := db.Select(&chapters, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select chapters")
	}
	regions := make(map[string][]Chapter)
	for _, chapter := range chapters {
		regions[chapter.Region] = append(regions[chapter.Region], chapter)
	}
	return regions, nil
}

// GetChapterById returns ErrNotFound if there's no such chapter.
func GetChapterById(db *sqlx.DB, id int) (Chapter, error) {
	return getChapterWhere(db, "chapter_id = ?", id)
}

// GetChapterBySlug returns ErrNotFound if there's no such chapter.
func GetChapterBySlug(db *sqlx.DB, slug string) (Chapter, error) {
	return getChapterWhere(db, "slug = ?", slug)
}

func getChapterWhere(db *sqlx.DB, condition string, arg any) (Chapter, error) {
	query := `SELECT ` + publicChapterColumns + `, ` + mailingListColumns + `
		FROM chapters
		WHERE ` + condition
	var chapter Chapter
	err := db.Get(&chapter, query, arg)
	if errors.Is(err, sql.ErrNoRows) {
		return Chapter{}, fmt.Errorf("chapter %v: %w", arg, ErrNotFound)
	}
	if err != nil {
		return Chapter{}, fmt.Errorf("failed to select chapter %v: %w", arg, err)
	}
	return chapter, nil
}

// GetRelatedPageIDsByPageID returns the Facebook page IDs of the chapter with the given page and its related chapters (see
// getRelatedPageIDs). If no chapter has the page, it returns just the given ID.
func GetRelatedPageIDsByPageID(db *sqlx.DB, pageID int) ([]int, error) {
	if pageID == 0 {
		// Chapters without a page have ID 0, so this doesn't identify a chapter.
		return nil, nil
	}
	pageIDs, err := getRelatedPageIDs(db, "facebook_page_id", pageID)
	if errors.Is(err, ErrNotFound) {
		return []int{pageID}, nil
	}
	return pageIDs, err
}

// GetRelatedPageIDsBySlug returns the Facebook page IDs of the chapter with the given slug and its related chapters (see
// getRelatedPageIDs). It returns ErrNotFound if there's no such chapter.
func GetRelatedPageIDsBySlug(db *sqlx.DB, slug string) ([]int, error) {
	return getRelatedPageIDs(db, "slug", slug)
}

// getRelatedPageIDs returns the Facebook page IDs of a main chapter and all its branches, given any one of them. Chapters
// without a page are left out. It returns ErrNotFound if no chapter matches.
func getRelatedPageIDs(db *sqlx.DB, column string, value any) ([]int, error) {
	// Branches can't have branches, so a chapter's main chapter is either its parent or itself.
	query := `SELECT DISTINCT related.facebook_page_id
		FROM chapters requested
		JOIN chapters related ON COALESCE(related.parent_chapter_id, related.chapter_id) =
			COALESCE(requested.parent_chapter_id, requested.chapter_id)
		WHERE requested.` + column + ` = ?`
	var pageIDs []int
	if err := db.Select(&pageIDs, query, value); err != nil {
		return nil, fmt.Errorf("failed to select page IDs related to chapter %v: %w", value, err)
	}
	if len(pageIDs) == 0 {
		return nil, fmt.Errorf("chapter %v: %w", value, ErrNotFound)
	}
	return slices.DeleteFunc(pageIDs, func(id int) bool { return id == 0 }), nil
}

const SFBayPageID = 1377014279263790
const AlcPageID = 287332515138353
