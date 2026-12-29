package model

import (
	"database/sql"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/dxe/adb/pkg/shared"
	"github.com/dxe/adb/testdb"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type activistPatchRepoSpy struct {
	t          *testing.T
	patchCalls int
	lastID     int
	lastPatch  ActivistPatchData
	patchErr   error
}

func (s *activistPatchRepoSpy) QueryActivists(options QueryActivistOptions) (QueryActivistResult, error) {
	s.t.Fatalf("unexpected call to QueryActivists")
	return QueryActivistResult{}, nil
}

func (s *activistPatchRepoSpy) StreamActivists(options QueryActivistOptions, fn func(ActivistExtra) error) error {
	s.t.Fatalf("unexpected call to StreamActivists")
	return nil
}

func (s *activistPatchRepoSpy) CountActivists(filters QueryActivistFilters) (int, error) {
	s.t.Fatalf("unexpected call to CountActivists")
	return 0, nil
}

func (s *activistPatchRepoSpy) AssignActivists(activistIDs []int, userID int, authorize func([]ActivistAssignInfo) error) error {
	s.t.Fatalf("unexpected call to AssignActivists")
	return nil
}

func (s *activistPatchRepoSpy) PatchActivist(id int, patch ActivistPatchData) error {
	s.patchCalls++
	s.lastID = id
	s.lastPatch = patch
	return s.patchErr
}

func (s *activistPatchRepoSpy) DebugActivistQuery(options QueryActivistOptions, username string) (int64, error) {
	s.t.Fatalf("unexpected call to DebugActivistQuery")
	return 0, nil
}

func stringListToMap(l []string) map[string]struct{} {
	m := map[string]struct{}{}
	for _, i := range l {
		m[i] = struct{}{}
	}
	return m
}

func TestAutocompleteActivistsHandler(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	_, err := GetOrCreateActivist(db, "Activist One", SFBayChapterIdDevTest)
	if err != nil {
		t.Fatal(err)
	}

	_, err = GetOrCreateActivist(db, "Activist Two", SFBayChapterIdDevTest)
	if err != nil {
		t.Fatal(err)
	}

	gotNames := GetAutocompleteNames(db, SFBayChapterIdDevTest)
	wantNames := []string{"Activist One", "Activist Two"}

	if len(gotNames) != len(wantNames) {
		t.Fatalf("gotNames and wantNames must have the same length.")
	}

	require.Equal(t, stringListToMap(gotNames), stringListToMap(wantNames),
		"gotNames and wantNames must be equal")
}

func TestGetActivistEventData(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	a1, err := GetOrCreateActivist(db, "Test Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d1, err := time.Parse("2006-01-02", "2017-04-15")
	require.NoError(t, err)
	d2, err := time.Parse("2006-01-02", "2017-04-16")
	require.NoError(t, err)
	d3, err := time.Parse("2006-01-02", "2017-04-17")
	require.NoError(t, err)

	// These events are intentionally out of order
	insertEvents := []Event{{
		ID:             1,
		EventName:      "event one",
		EventDate:      d2,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}, {
		ID:             2,
		EventName:      "event two",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}, {
		ID:             3,
		EventName:      "event three",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}, {
		ID:             4,
		EventName:      "event four",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}}
	mustInsertAllEvents(t, db, insertEvents)

	d, err := a1.GetActivistEventData(db)
	require.NoError(t, err)

	require.Equal(t, true, d.FirstEvent.Valid)
	assert.Equal(t, d1, d.FirstEvent.Time)
	require.Equal(t, true, d.LastEvent.Valid)
	assert.Equal(t, d3, d.LastEvent.Time)
	require.Equal(t, 4, d.TotalEvents)
}

func TestGetActivistEventData_noEvents(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	a1, err := GetOrCreateActivist(db, "Test Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d, err := a1.GetActivistEventData(db)
	require.NoError(t, err)

	require.Equal(t, d, ActivistEventData{
		FirstEvent:  mysql.NullTime{},
		LastEvent:   mysql.NullTime{},
		TotalEvents: 0,
	})
}

func mustInsertAllEvents(t *testing.T, db *sqlx.DB, events []Event) {
	for _, e := range events {
		_, err := InsertUpdateEvent(db, Event{
			EventName:      e.EventName,
			EventDate:      e.EventDate,
			EventType:      e.EventType,
			AddedAttendees: e.AddedAttendees,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestGetActivistsJSON_RestrictDates(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	a1, err := GetOrCreateActivist(db, "A", SFBayChapterIdDevTest)
	require.NoError(t, err)

	a2, err := GetOrCreateActivist(db, "B", SFBayChapterIdDevTest)
	require.NoError(t, err)

	a3, err := GetOrCreateActivist(db, "C", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d1, err := time.Parse("2006-01-02", "2017-04-15")
	require.NoError(t, err)
	d2, err := time.Parse("2006-01-02", "2017-04-16")
	require.NoError(t, err)
	d3, err := time.Parse("2006-01-02", "2017-04-17")
	require.NoError(t, err)

	insertEvents := []Event{{
		ID:             1,
		EventName:      "event one",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1, a3},
	}, {
		ID:             2,
		EventName:      "event two",
		EventDate:      d2,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a2, a3},
	}, {
		ID:             3,
		EventName:      "event three",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a2},
	}}
	mustInsertAllEvents(t, db, insertEvents)

	activists, err := GetActivistsJSON(db, GetActivistOptions{
		Order: DescOrder,
	})
	require.NoError(t, err)
	assertActivistJSONSliceContainsNames(t, activists, []string{"A", "B", "C"})

	activists, err = GetActivistsJSON(db, GetActivistOptions{
		Order:             DescOrder,
		LastEventDateFrom: "2017-04-17",
	})
	require.NoError(t, err)
	assertActivistJSONSliceContainsNames(t, activists, []string{"B"})

	activists, err = GetActivistsJSON(db, GetActivistOptions{
		Order:             DescOrder,
		LastEventDateFrom: "2017-04-16",
		LastEventDateTo:   "2017-04-17",
	})
	require.NoError(t, err)
	assertActivistJSONSliceContainsNames(t, activists, []string{"B", "C"})
}

func TestGetActivistsJSON_OrderField(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	a1, err := GetOrCreateActivist(db, "A", SFBayChapterIdDevTest)
	require.NoError(t, err)

	a2, err := GetOrCreateActivist(db, "B", SFBayChapterIdDevTest)
	require.NoError(t, err)

	a3, err := GetOrCreateActivist(db, "C", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d1, err := time.Parse("2006-01-02", "2017-04-15")
	require.NoError(t, err)
	d2, err := time.Parse("2006-01-02", "2017-04-16")
	require.NoError(t, err)
	d3, err := time.Parse("2006-01-02", "2017-04-17")
	require.NoError(t, err)

	insertEvents := []Event{{
		ID:             1,
		EventName:      "event one",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1, a3},
	}, {
		ID:             2,
		EventName:      "event two",
		EventDate:      d2,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a2, a3},
	}, {
		ID:             3,
		EventName:      "event three",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a2},
	}}
	mustInsertAllEvents(t, db, insertEvents)

	activists, err := GetActivistsJSON(db, GetActivistOptions{
		Order:      AscOrder,
		OrderField: "a.name",
	})
	require.NoError(t, err)
	assertActivistJSONSliceContainsOrderedNames(t, activists, []string{"A", "B", "C"})

	activists, err = GetActivistsJSON(db, GetActivistOptions{
		Order:      DescOrder,
		OrderField: "last_event",
	})
	require.NoError(t, err)
	assertActivistJSONSliceContainsOrderedNames(t, activists, []string{"B", "C", "A"})
}

func TestGetActivistsJSON_FirstAndLastEvent(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	a1, err := GetOrCreateActivist(db, "A", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d1, err := time.Parse("2006-01-02", "2017-04-15")
	require.NoError(t, err)
	d2, err := time.Parse("2006-01-02", "2017-04-16")
	require.NoError(t, err)
	d3, err := time.Parse("2006-01-02", "2017-04-17")
	require.NoError(t, err)

	insertEvents := []Event{{
		EventName:      "event one",
		EventDate:      d2,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}, {
		EventName:      "yo yo yo",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{},
	}, {
		EventName:      "heyo",
		EventDate:      d3,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}, {
		EventName:      "hello",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{},
	}, {
		EventName:      "hi there",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1},
	}}
	mustInsertAllEvents(t, db, insertEvents)

	activists, err := GetActivistsJSON(db, GetActivistOptions{})
	require.NoError(t, err)

	gotActivist := activists[0]
	require.Equal(t, gotActivist.FirstEvent, "2017-04-15")
	require.Equal(t, gotActivist.LastEvent, "2017-04-17")

	require.Equal(t, gotActivist.FirstEventName, "2017-04-15 hi there")
	require.Equal(t, gotActivist.LastEventName, "2017-04-17 heyo")
}

func TestGetActivistsExtra(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	insertTestActivists(t, db, []string{"Alex Taylor"})

	activists, err := GetActivistsExtra(db, GetActivistOptions{})
	require.NoError(t, err)
	require.Equal(t, len(activists), 1)
	assert.Equal(t, "Alex Taylor", activists[0].Name)
}

func TestInsertActivist(t *testing.T) {
	t.Run("Minimum", func(t *testing.T) {
		db := testdb.NewDB()
		defer func() { _ = db.Close() }()

		var activist ActivistExtra
		// Only Chapter and Name are set.
		// Time fields all have 0 values, which should not underflow SQL timestamp/date fields.
		activist.ChapterID = SFBayChapterId
		activist.Name = "Alex Taylor"
		id, errCreate := CreateActivist(db, activist)
		require.NoError(t, errCreate)
		assert.NotZero(t, id)

		inserted, errGet := GetActivistExtra(db, id)
		require.NoError(t, errGet)
		assert.Equal(t, "Alex Taylor", inserted.Name)
		assert.Equal(t, SFBayChapterId, inserted.ChapterID)
	})

	t.Run("Basic", func(t *testing.T) {
		db := testdb.NewDB()
		defer func() { _ = db.Close() }()

		activist := NewActivistBuilder().
			WithChapterID(SFBayChapterId).
			WithName("Alexander Taylor").
			WithEmail("ataylor@example.org").
			WithPhone("510-555-5555").
			WithAddress("5 Animal Rights Way", "Berkeley", "CA").
			WithLocation(sql.NullString{String: "94103", Valid: true}).
			WithCoords(1, -1).
			Build()
		id, errCreate := CreateActivist(db, *activist)
		require.NoError(t, errCreate)
		assert.NotZero(t, id)

		inserted, errGet := GetActivistExtra(db, id)
		require.NoError(t, errGet)
		assert.Equal(t, "Alexander Taylor", inserted.Name)
		assert.Equal(t, SFBayChapterId, inserted.ChapterID)
		assert.Equal(t, "ataylor@example.org", inserted.Email)
		assert.Equal(t, "510-555-5555", inserted.Phone)
		assert.Equal(t, "5 Animal Rights Way", inserted.StreetAddress)
		assert.Equal(t, "Berkeley", inserted.City)
		assert.Equal(t, "CA", inserted.State)
		assert.Equal(t, sql.NullString{String: "94103", Valid: true}, inserted.Location)
		assert.Equal(t, Coords{Lat: 1, Lng: -1}, inserted.Coords)
	})
}

func TestUpdateActivist(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	activist := NewActivistBuilder().
		WithChapterID(SFBayChapterId).
		WithName("Alexander Taylor").
		WithEmail("ataylor@example.org").
		WithPhone("510-555-5555").
		WithAddress("5 Animal Rights Way", "Berkeley", "CA").
		WithLocation(sql.NullString{String: "94103", Valid: true}).
		WithCoords(1, -1).
		Build()
	id, errCreate := CreateActivist(db, *activist)
	require.NoError(t, errCreate)

	activist.ID = id
	activist.Name = "Alex Taylor"
	activist.Email = "ataylor2@example.org"
	activist.Phone = "510-111-1234"
	activist.ActivistAddress = ActivistAddress{
		StreetAddress: "6 Animal Rights Way", City: "New York", State: "NY",
	}
	activist.Location = sql.NullString{String: "90001", Valid: true}
	activist.Coords = Coords{Lat: 1, Lng: 2}

	u := MakeUserRepoStub(t, nil)
	authedUser := ADBUser{ID: DevTestUserId, Email: DevTestUserEmail, Roles: []string{shared.RoleAdmin}}
	updatedID, err := UserUpdateActivist(db, *activist, authedUser, u)
	require.NoError(t, err)
	require.Equal(t, id, updatedID)

	updatedActivist, err := GetActivistExtra(db, id)
	require.NoError(t, err)

	assert.Equal(t, SFBayChapterId, updatedActivist.ChapterID)
	assert.Equal(t, "Alex Taylor", updatedActivist.Name)
	assert.Equal(t, "ataylor2@example.org", updatedActivist.Email)
	assert.Equal(t, "510-111-1234", updatedActivist.Phone)
	assert.Equal(t, ActivistAddress{StreetAddress: "6 Animal Rights Way", City: "New York", State: "NY"}, updatedActivist.ActivistAddress)
	assert.Equal(t, sql.NullString{String: "90001", Valid: true}, updatedActivist.Location)
	assert.Equal(t, Coords{Lat: 1, Lng: 2}, updatedActivist.Coords)
}

func TestHideActivist(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	// Test that deleting activists works
	a1, err := GetOrCreateActivist(db, "Test Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	a2, err := GetOrCreateActivist(db, "Another Test Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	d1, err := time.Parse("2006-01-02", "2017-01-15")
	require.NoError(t, err)

	eventID, err := InsertUpdateEvent(db, Event{
		EventName:      "my event",
		EventDate:      d1,
		EventType:      "Working Group",
		AddedAttendees: []Activist{a1, a2},
	})
	require.NoError(t, err)

	authedAdmin := ADBUser{ID: DevTestUserId, Email: DevTestUserEmail, Roles: []string{shared.RoleAdmin}}
	require.NoError(t, HideActivist(db, authedAdmin, a1.ID))

	// Hidden activists should not show up in the autocompleted names
	names := GetAutocompleteNames(db, SFBayChapterIdDevTest)
	require.Equal(t, len(names), 1)
	require.Equal(t, names[0], a2.Name)

	// Hidden activists should not show up in GetActivistsJSON unless
	// Hidden = true.
	unhiddenActivists, err := GetActivistsJSON(db, GetActivistOptions{})
	require.NoError(t, err)
	require.Equal(t, len(unhiddenActivists), 1)
	require.Equal(t, unhiddenActivists[0].ID, a2.ID)

	hiddenActivists, err := GetActivistsJSON(db, GetActivistOptions{Hidden: true})
	require.NoError(t, err)
	require.Equal(t, len(hiddenActivists), 1)
	require.Equal(t, hiddenActivists[0].ID, a1.ID)

	// Hidden activists should show up in GetActivistJSON
	a1JSON, err := GetActivistJSON(db, GetActivistOptions{ID: a1.ID})
	require.NoError(t, err)
	require.Equal(t, a1JSON.ID, a1.ID)

	// ID is appended to name once hidden
	a1Name := a1.Name + " " + strconv.Itoa(a1.ID)

	// Hidden activists *should* show up in the event attendance
	event, err := GetEvent(db, GetEventOptions{EventID: eventID})
	require.NoError(t, err)
	assertStringsSliceUnorderedEquals(t, event.Attendees, []string{a1Name, a2.Name})

	attendanceNames, err := GetEventAttendance(db, eventID)
	require.NoError(t, err)
	assertStringsSliceUnorderedEquals(t, attendanceNames, []string{a1Name, a2.Name})
}

func mustParseTime(t *testing.T, s string) time.Time {
	time, err := time.Parse("2006-01-02", s)
	require.NoError(t, err)
	return time
}

func TestGetActivistJSON_ChapterScopedByID(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	sfBayActivist, err := GetOrCreateActivist(db, "SF Bay Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	otherChapterID := 9999

	_, err = GetActivistJSON(db, GetActivistOptions{
		ID:        sfBayActivist.ID,
		ChapterID: otherChapterID,
	})
	require.ErrorIs(t, err, ErrNotFound)

	activistJSON, err := GetActivistJSON(db, GetActivistOptions{
		ID:        sfBayActivist.ID,
		ChapterID: SFBayChapterIdDevTest,
	})
	require.NoError(t, err)
	require.Equal(t, sfBayActivist.ID, activistJSON.ID)
}

func TestGetActivistJSONForUser_RejectsNonAdminWithoutChapter(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	activist, err := GetOrCreateActivist(db, "SF Bay Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	_, err = GetActivistJSONForUser(db, ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: 0,
	}, GetActivistOptions{ID: activist.ID})
	require.ErrorIs(t, err, ErrValidation)
}

func TestGetActivistJSONForUser_ChapterScopedByID(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	sfBayActivist, err := GetOrCreateActivist(db, "SF Bay Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)

	otherChapterID, err := InsertChapter(db, ChapterWithToken{
		Name: "Other Chapter",
		Slug: "other-chapter",
	})
	require.NoError(t, err)
	require.NotEqual(t, SFBayChapterIdDevTest, otherChapterID)

	_, err = GetActivistJSONForUser(db, ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: otherChapterID,
	}, GetActivistOptions{ID: sfBayActivist.ID})
	require.ErrorIs(t, err, ErrNotFound)
}

func TestPatchActivist_OrganizerCanOnlyPatchOwnChapter(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	otherChapterID, err := InsertChapter(db, ChapterWithToken{
		Name: "Other Chapter",
		Slug: "other-chapter",
	})
	require.NoError(t, err)
	require.NotEqual(t, SFBayChapterIdDevTest, otherChapterID)

	ownChapterActivist, err := GetOrCreateActivist(db, "Own Chapter Activist", SFBayChapterIdDevTest)
	require.NoError(t, err)
	otherChapterActivist, err := GetOrCreateActivist(db, "Other Chapter Activist", otherChapterID)
	require.NoError(t, err)

	repo := &activistPatchRepoSpy{t: t}
	userRepo := &UserRepoStub{t: t}
	authedOrganizer := ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: SFBayChapterIdDevTest,
	}

	err = PatchActivist(db, repo, userRepo, authedOrganizer, ownChapterActivist.ID, ActivistPatchData{
		Fields: []ActivistPatchField{
			{Name: ColPreferredName, Value: "Updated Name"},
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, repo.patchCalls)
	require.Equal(t, ownChapterActivist.ID, repo.lastID)

	err = PatchActivist(db, repo, userRepo, authedOrganizer, otherChapterActivist.ID, ActivistPatchData{
		Fields: []ActivistPatchField{
			{Name: ColPreferredName, Value: "Should Fail"},
		},
	})
	require.ErrorIs(t, err, ErrValidation)
	require.Contains(t, err.Error(), "does not belong to your chapter")
	require.Equal(t, 1, repo.patchCalls)
}

func TestPatchActivist_RejectsChapterPatchField(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	activist, err := GetOrCreateActivist(db, "Cannot Change Chapter", SFBayChapterIdDevTest)
	require.NoError(t, err)

	repo := &activistPatchRepoSpy{t: t}
	userRepo := &UserRepoStub{t: t}
	authedOrganizer := ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: SFBayChapterIdDevTest,
	}

	before, err := GetActivistJSON(db, GetActivistOptions{ID: activist.ID})
	require.NoError(t, err)

	err = PatchActivist(db, repo, userRepo, authedOrganizer, activist.ID, ActivistPatchData{
		Fields: []ActivistPatchField{
			{Name: ColChapterID, Value: before.ChapterID + 1},
		},
	})
	require.ErrorIs(t, err, ErrValidation)
	require.Contains(t, err.Error(), "patching chapter_id is not implemented")
	require.Equal(t, 0, repo.patchCalls)

	after, err := GetActivistJSON(db, GetActivistOptions{ID: activist.ID})
	require.NoError(t, err)
	require.Equal(t, before.ChapterID, after.ChapterID)
}

func TestPatchActivist_ValidatesAssignedTo(t *testing.T) {
	// Use real database to read activist and write activist history during
	// migration to ActivistRepo interface.
	// Actual patch uses activistRepoStub for better performance.
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	activist := NewActivistBuilder().Build()
	MustInsertActivist(t, db, activist)

	const validUserID = 42
	knownUsers := []ADBUser{{
		ID:        validUserID,
		Email:     "assignee@example.org",
		Name:      "Assignee",
		ChapterID: SFBayChapterIdDevTest,
	}}

	authedOrganizer := ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: SFBayChapterIdDevTest,
	}

	tests := []struct {
		name           string
		assignedTo     int
		wantErr        bool
		wantPatchCalls int
	}{
		{
			name:           "ValidAssignedTo",
			assignedTo:     validUserID,
			wantErr:        false,
			wantPatchCalls: 1,
		},
		{
			name:           "InvalidAssignedTo",
			assignedTo:     999,
			wantErr:        true,
			wantPatchCalls: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &activistRepoStub{t: t}
			userRepo := MakeUserRepoStub(t, knownUsers)

			err := PatchActivist(db, repo, userRepo, authedOrganizer, activist.ID, ActivistPatchData{
				Fields: []ActivistPatchField{
					{Name: ColAssignedTo, Value: tc.assignedTo},
				},
			})
			if tc.wantErr {
				require.ErrorIs(t, err, ErrValidation)
				require.Contains(t, err.Error(), "invalid assigned_to value")
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.wantPatchCalls, repo.patchCalls)
		})
	}
}

// TestAssignActivists covers the authorization and validation rules. Related
// tests may exist in the repository package.
func TestAssignActivists(t *testing.T) {
	const (
		assigneeID     = 42
		otherChapterID = SFBayChapterIdDevTest + 1
	)

	knownUsers := []ADBUser{{
		ID:        assigneeID,
		Email:     "assignee@example.org",
		Name:      "Assignee",
		ChapterID: SFBayChapterIdDevTest,
	}}

	organizer := ADBUser{
		ID:        1,
		Email:     "organizer@example.org",
		Name:      "Organizer",
		Roles:     []string{shared.RoleOrganizer},
		ChapterID: SFBayChapterIdDevTest,
	}

	// The activists the stub repository knows about.
	ownChapterIDs := []int{101, 102}
	const (
		otherChapterActivistID       = 103
		hiddenActivistID             = 104
		otherChapterHiddenActivistID = 105
		unknownActivistID            = 999
	)
	knownActivists := []ActivistAssignInfo{
		{ID: ownChapterIDs[0], ChapterID: SFBayChapterIdDevTest},
		{ID: ownChapterIDs[1], ChapterID: SFBayChapterIdDevTest},
		{ID: otherChapterActivistID, ChapterID: otherChapterID},
		{ID: hiddenActivistID, ChapterID: SFBayChapterIdDevTest, Hidden: true},
		{ID: otherChapterHiddenActivistID, ChapterID: otherChapterID, Hidden: true},
	}

	newRepo := func(t *testing.T) *activistRepoStub {
		return &activistRepoStub{t: t, assignInfos: knownActivists}
	}

	t.Run("AssignsWholeSet", func(t *testing.T) {
		repo := newRepo(t)

		err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), organizer, ownChapterIDs, assigneeID)
		require.NoError(t, err)
		require.Equal(t, 1, repo.assignCalls)
		require.Equal(t, ownChapterIDs, repo.lastAssignIDs)
		require.Equal(t, assigneeID, repo.lastAssignUserID)
	})

	t.Run("UnassignsWithZero", func(t *testing.T) {
		repo := newRepo(t)

		err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), organizer, ownChapterIDs[:1], 0)
		require.NoError(t, err)
		require.Equal(t, 0, repo.lastAssignUserID)
	})

	t.Run("AdminCanAssignAcrossChapters", func(t *testing.T) {
		repo := newRepo(t)
		admin := ADBUser{
			ID:        2,
			Email:     "admin@example.org",
			Name:      "Admin",
			Roles:     []string{shared.RoleAdmin},
			ChapterID: SFBayChapterIdDevTest,
		}

		err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), admin,
			[]int{ownChapterIDs[0], otherChapterActivistID}, assigneeID)
		require.NoError(t, err)
		require.Equal(t, 1, repo.assignCalls)
	})

	t.Run("RejectsNonOrganizer", func(t *testing.T) {
		repo := newRepo(t)
		attendanceUser := ADBUser{
			ID:        3,
			Email:     "attendance@example.org",
			Name:      "Attendance",
			Roles:     []string{shared.RoleAttendance},
			ChapterID: SFBayChapterIdDevTest,
		}

		err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), attendanceUser, ownChapterIDs, assigneeID)
		require.ErrorIs(t, err, ErrValidation)
		require.Contains(t, err.Error(), "lacking permission")
		require.Equal(t, 0, repo.assignCalls)
	})

	// A single inaccessible, hidden, or unknown activist must block the whole
	// request: every id is checked before anything is written.
	blockedCases := []struct {
		name        string
		activistIDs []int
		wantErr     error
		wantMsg     string
	}{
		{
			// An activist outside the user's chapter is reported exactly as an
			// unknown id, so the error says nothing about it existing.
			name:        "OtherChapterActivistBlocksWholeSet",
			activistIDs: append(append([]int{}, ownChapterIDs...), otherChapterActivistID),
			wantErr:     ErrNotFound,
			wantMsg:     fmt.Sprintf("activist %d not found", otherChapterActivistID),
		},
		{
			name:        "HiddenActivistBlocksWholeSet",
			activistIDs: append(append([]int{}, ownChapterIDs...), hiddenActivistID),
			wantErr:     ErrNotFound,
			wantMsg:     "cannot assign hidden activist",
		},
		{
			name:        "UnknownActivistBlocksWholeSet",
			activistIDs: append(append([]int{}, ownChapterIDs...), unknownActivistID),
			wantErr:     ErrNotFound,
			wantMsg:     fmt.Sprintf("not found: %d", unknownActivistID),
		},
		{
			// Hidden is only reported for activists the user may access:
			// a hidden activist in another chapter reads as an unknown id.
			name:        "HiddenActivistInOtherChapterReadsAsNotFound",
			activistIDs: append(append([]int{}, ownChapterIDs...), otherChapterHiddenActivistID),
			wantErr:     ErrNotFound,
			wantMsg:     fmt.Sprintf("activist %d not found", otherChapterHiddenActivistID),
		},
	}
	for _, tc := range blockedCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t)

			err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), organizer, tc.activistIDs, assigneeID)
			require.ErrorIs(t, err, tc.wantErr)
			require.Contains(t, err.Error(), tc.wantMsg)
			require.Equal(t, 0, repo.assignCalls)
		})
	}

	inputCases := []struct {
		name        string
		activistIDs []int
		assignedTo  int
		wantMsg     string
	}{
		{
			name:        "RejectsUnknownAssignee",
			activistIDs: ownChapterIDs,
			assignedTo:  999,
			wantMsg:     "invalid assigned_to value",
		},
		{
			name:        "RejectsEmptyActivistList",
			activistIDs: nil,
			assignedTo:  assigneeID,
			wantMsg:     "no activists to assign",
		},
		{
			name:        "RejectsInvalidActivistID",
			activistIDs: []int{0},
			assignedTo:  assigneeID,
			wantMsg:     "invalid activist id",
		},
		{
			// Duplicates are rejected rather than deduplicated, so a caller
			// that sends n ids and gets no error assigned exactly n activists.
			name:        "RejectsDuplicateActivistID",
			activistIDs: []int{ownChapterIDs[0], ownChapterIDs[1], ownChapterIDs[0]},
			assignedTo:  assigneeID,
			wantMsg:     fmt.Sprintf("duplicate activist id: %d", ownChapterIDs[0]),
		},
		{
			name:        "RejectsTooManyActivists",
			activistIDs: make([]int, MaxBulkAssignActivists+1),
			assignedTo:  assigneeID,
			wantMsg:     "cannot assign more than",
		},
	}
	for _, tc := range inputCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t)

			err := AssignActivists(repo, MakeUserRepoStub(t, knownUsers), organizer, tc.activistIDs, tc.assignedTo)
			require.ErrorIs(t, err, ErrValidation)
			require.Contains(t, err.Error(), tc.wantMsg)
			require.Equal(t, 0, repo.assignCalls)
		})
	}
}

func TestMergeActivist(t *testing.T) {
	db := testdb.NewDB()
	defer func() { _ = db.Close() }()

	t.Run("ContactInfo", func(t *testing.T) {
		t.Run("MergesNewerValues", func(t *testing.T) {

			a1 := NewActivistBuilder().
				WithEmail("berkeley@example.org").
				WithPhone("510-555-5555").
				Build()
			a1.EmailUpdated = mustParseTime(t, "2025-01-02")
			a1.PhoneUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithEmail("old@example.org").
				WithPhone("510-555-0000").
				Build()
			a2.EmailUpdated = mustParseTime(t, "2025-01-01")
			a2.PhoneUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "berkeley@example.org", a2.Email)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.EmailUpdated)
			assert.Equal(t, "510-555-5555", a2.Phone)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.PhoneUpdated)
		})

		t.Run("DoesNotMergeNewerButEmptyValues", func(t *testing.T) {
			a1 := NewActivistBuilder().
				WithEmail("").
				WithPhone("").
				Build()
			a1.EmailUpdated = mustParseTime(t, "2025-01-02") // Newer
			a1.PhoneUpdated = mustParseTime(t, "2025-01-02") // Newer
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithEmail("old@example.org").
				WithPhone("510-555-0000").
				Build()
			a2.EmailUpdated = mustParseTime(t, "2025-01-01")
			a2.PhoneUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "old@example.org", a2.Email)
			assert.Equal(t, mustParseTime(t, "2025-01-01"), a2.EmailUpdated)
			assert.Equal(t, "510-555-0000", a2.Phone)
			assert.Equal(t, mustParseTime(t, "2025-01-01"), a2.PhoneUpdated)
		})

		t.Run("DoesNotMergeOlderValues", func(t *testing.T) {
			a1 := NewActivistBuilder().
				WithEmail("old@example.org").
				WithPhone("510-555-0000").
				Build()
			a1.EmailUpdated = mustParseTime(t, "2025-01-01")
			a1.PhoneUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithEmail("berkeley@example.org").
				WithPhone("510-555-5555").
				Build()
			a2.EmailUpdated = mustParseTime(t, "2025-01-02")
			a2.PhoneUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "berkeley@example.org", a2.Email)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.EmailUpdated)
			assert.Equal(t, "510-555-5555", a2.Phone)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.PhoneUpdated)
		})
	})

	t.Run("Name", func(t *testing.T) {
		t.Run("MergeNameTrueMergesNewerNameOntoTarget", func(t *testing.T) {
			a1 := NewActivistBuilder().WithName("Alex Barnes").Build()
			a1.NameUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().WithName("Alex Davis").Build()
			a2.NameUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, true))

			merged := MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "Alex Barnes", merged.Name)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), merged.NameUpdated)

			var hidden struct {
				Name   string `db:"name"`
				Hidden bool   `db:"hidden"`
			}
			require.NoError(t, db.Get(&hidden, "SELECT name, hidden FROM activists WHERE id = ?", a1.ID))
			assert.True(t, hidden.Hidden)
			assert.Equal(t, "Alex Barnes "+strconv.Itoa(a1.ID), hidden.Name)
		})

		t.Run("MergeNameTrueSourceIsOlderPreservesTargetName", func(t *testing.T) {
			a1 := NewActivistBuilder().WithName("Alex Older").Build()
			a1.NameUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().WithName("Alex Newer").Build()
			a2.NameUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, true))

			merged := MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "Alex Newer", merged.Name)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), merged.NameUpdated)

			var hidden struct {
				Name   string `db:"name"`
				Hidden bool   `db:"hidden"`
			}
			require.NoError(t, db.Get(&hidden, "SELECT name, hidden FROM activists WHERE id = ?", a1.ID))
			assert.True(t, hidden.Hidden)
			assert.Equal(t, "Alex Older "+strconv.Itoa(a1.ID), hidden.Name)
		})

		t.Run("MergeNameFalsePreservesTargetName", func(t *testing.T) {
			a1 := NewActivistBuilder().WithName("Alex Duplicate").Build()
			a1.NameUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().WithName("Alex Target").Build()
			a2.NameUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))

			merged := MustGetActivist(t, db, a2.ID)
			assert.Equal(t, "Alex Target", merged.Name)
			assert.Equal(t, mustParseTime(t, "2025-01-01"), merged.NameUpdated)

			var hidden struct {
				Name   string `db:"name"`
				Hidden bool   `db:"hidden"`
			}
			require.NoError(t, db.Get(&hidden, "SELECT name, hidden FROM activists WHERE id = ?", a1.ID))
			assert.True(t, hidden.Hidden)
			assert.Equal(t, "Alex Duplicate "+strconv.Itoa(a1.ID), hidden.Name)
		})
	})

	t.Run("Address", func(t *testing.T) {
		t.Run("MergesNewerValues", func(t *testing.T) {
			a1 := NewActivistBuilder().
				WithAddress("100 Berkeley Way", "Berkeley", "CA").
				WithCoords(1, 2).
				Build()
			a1.AddressUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithAddress("200 Berkeley Way", "Berkeley", "CA").
				WithCoords(3, 4).
				Build()
			a2.AddressUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.AddressUpdated)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.LocationUpdated)
			assert.Equal(t, "100 Berkeley Way", a2.StreetAddress)
			assert.Equal(t, Coords{Lat: 1, Lng: 2}, a2.Coords)
		})

		t.Run("DoesNotMergeNewerButEmptyValues", func(t *testing.T) {
			a1 := NewActivistBuilder().
				WithAddress("", "", "").
				WithCoords(0, 0).
				Build()
			a1.AddressUpdated = mustParseTime(t, "2025-01-02") // Newer
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithAddress("200 Berkeley Way", "Berkeley", "CA").
				WithCoords(3, 4).
				Build()
			a2.AddressUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, mustParseTime(t, "2025-01-01"), a2.AddressUpdated)
			assert.Equal(t, "200 Berkeley Way", a2.StreetAddress)
			assert.Equal(t, Coords{Lat: 3, Lng: 4}, a2.Coords)
		})

		t.Run("DoesNotMergeOlderValues", func(t *testing.T) {
			a1 := NewActivistBuilder().
				WithAddress("100 Berkeley Way", "Berkeley", "CA").
				WithCoords(1, 2).
				Build()
			a1.AddressUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().
				WithAddress("200 Berkeley Way", "Berkeley", "CA").
				WithCoords(3, 4).
				Build()
			a2.AddressUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.AddressUpdated)
			assert.Equal(t, "200 Berkeley Way", a2.StreetAddress)
			assert.Equal(t, Coords{Lat: 3, Lng: 4}, a2.Coords)
		})

		t.Run("MergesAddressWhenCityMatches", func(t *testing.T) {
			a1 := NewActivistBuilder().WithAddress("100 Berkeley Way", "Berkeley", "CA").Build()
			a1.AddressUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().WithAddress("", "Berkeley", "CA").Build()
			a2.AddressUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.AddressUpdated)
			assert.Equal(t, "100 Berkeley Way", a2.StreetAddress)
		})

		t.Run("DoesNotMergeAddressWhenCityNotMatched", func(t *testing.T) {
			a1 := NewActivistBuilder().WithAddress("100 Berkeley Way", "Berkeley", "CA").Build()
			a1.AddressUpdated = mustParseTime(t, "2025-01-01")
			MustInsertActivistWithTimestamps(t, db, a1)

			a2 := NewActivistBuilder().WithAddress("", "New York", "NY").Build()
			a2.AddressUpdated = mustParseTime(t, "2025-01-02")
			MustInsertActivistWithTimestamps(t, db, a2)

			require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))
			a2 = MustGetActivist(t, db, a2.ID)
			assert.Equal(t, mustParseTime(t, "2025-01-02"), a2.AddressUpdated)
			assert.Equal(t, "", a2.StreetAddress)
		})
	})

	t.Run("MergesEvents", func(t *testing.T) {
		// Test that deleting activists works
		a1, err := GetOrCreateActivist(db, "Test Activist", SFBayChapterIdDevTest)
		require.NoError(t, err)

		a2, err := GetOrCreateActivist(db, "Another Test Activist", SFBayChapterIdDevTest)
		require.NoError(t, err)

		a3, err := GetOrCreateActivist(db, "A Third Test Activist", SFBayChapterIdDevTest)
		require.NoError(t, err)

		d1 := mustParseTime(t, "2017-04-15")
		d2 := mustParseTime(t, "2017-04-16")
		d3 := mustParseTime(t, "2017-04-17")

		insertEvents := []Event{{
			ID:             1,
			EventName:      "event one",
			EventDate:      d1,
			EventType:      "Working Group",
			AddedAttendees: []Activist{a1, a3},
		}, {
			ID:             2,
			EventName:      "event two",
			EventDate:      d2,
			EventType:      "Working Group",
			AddedAttendees: []Activist{a1, a2, a3},
		}, {
			ID:             3,
			EventName:      "event three",
			EventDate:      d3,
			EventType:      "Working Group",
			AddedAttendees: []Activist{a2, a3},
		}}
		mustInsertAllEvents(t, db, insertEvents)

		require.NoError(t, MergeActivist(db, a1.ID, a2.ID, false))

		e1, err := GetEvent(db, GetEventOptions{EventID: 1})
		require.NoError(t, err)
		require.Equal(t, len(e1.Attendees), 2)
		require.Equal(t, e1.Attendees[0], a2.Name)
		require.Equal(t, e1.Attendees[1], a3.Name)

		e2, err := GetEvent(db, GetEventOptions{EventID: 2})
		require.NoError(t, err)
		require.Equal(t, len(e2.Attendees), 2)
		require.Equal(t, e2.Attendees[0], a2.Name)
		require.Equal(t, e2.Attendees[1], a3.Name)

		e3, err := GetEvent(db, GetEventOptions{EventID: 3})
		require.NoError(t, err)
		require.Equal(t, len(e3.Attendees), 2)
		require.Equal(t, e3.Attendees[0], a2.Name)
		require.Equal(t, e3.Attendees[1], a3.Name)
	})
}

func assertStringsSliceUnorderedEquals(t *testing.T, s0, s1 []string) {
	m0 := map[string]struct{}{}
	for _, s := range s0 {
		m0[s] = struct{}{}
	}
	m1 := map[string]struct{}{}
	for _, s := range s1 {
		m1[s] = struct{}{}
	}
	require.Equalf(t, m0, m1,
		"expected s0 and s1 to be equal:\ns0: %v\ns1: %v",
		s0, s1)
}

func assertActivistJSONSliceContainsNames(t *testing.T, activists []ActivistJSON, names []string) {
	activistNames := map[string]struct{}{}
	for _, a := range activists {
		activistNames[a.Name] = struct{}{}
	}
	namesMap := map[string]struct{}{}
	for _, n := range names {
		namesMap[n] = struct{}{}
	}
	require.Equalf(t, activistNames, namesMap,
		"expected names to exist in activist map:\nactivists: %v\nnames: %v",
		activists, names)
}

func assertActivistJSONSliceContainsOrderedNames(t *testing.T, activists []ActivistJSON, names []string) {
	activistNames := []string{}
	for _, a := range activists {
		activistNames = append(activistNames, a.Name)
	}
	require.Equalf(t, activistNames, names,
		"expected names to equal activists names\nactivists: %v\nnames: %v",
		activists, names)
}

func insertTestActivists(t *testing.T, db *sqlx.DB, names []string) []Activist {
	activists := make([]Activist, len(names))
	for idx, name := range names {
		activist, err := GetOrCreateActivist(db, name, SFBayChapterIdDevTest)
		require.NoError(t, err)
		activists[idx] = activist
	}
	return activists
}
