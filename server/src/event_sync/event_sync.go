package event_sync

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/dxe/adb/model"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

func SyncFacebookEvents(db *sqlx.DB) {
	defer func() {
		if r := recover(); r != nil {
			log.Info().Msgf("Recovered from panic in Facebook event sync: %v", r)
		}
	}()

	// get chapters from database
	chapters, err := model.GetChaptersWithFacebookTokens(db)
	if err != nil {
		log.Error().Msgf("Error getting chapters with Facebook tokens from database: %v", err)
		return
	}
	if chapters == nil {
		log.Info().Msg("There are no chapters with Facebook tokens to sync.")
		return
	}
	for _, chapter := range chapters {
		err := syncFacebookEventsForChapter(db, chapter)
		if err != nil {
			log.Error().Msgf("Sync failed for chapter %v: %v", chapter.Name, err.Error())
		}
	}
}

func syncFacebookEventsForChapter(db *sqlx.DB, chapter model.ChapterWithToken) error {
	log.Debug().Msgf("Getting FB events from %v (%v)", chapter.Name, chapter.FacebookPageID)
	events, err := getFacebookEvents(chapter) // gets events from FB API
	if err != nil {
		return fmt.Errorf("failed to fetch events: %v", err)
	}
	if len(events) == 0 {
		log.Info().Msgf("No events returned from Facebook for %v.", chapter.Name)
		return nil
	}

	for _, event := range events {
		err := parseAndUpsertFacebookEvent(db, event, chapter)
		if err != nil {
			// print the error, but keep trying for the rest of the events
			log.Error().Msgf("Error parsing/upserting event %v (%v): %v", event.Name, event.ID, err.Error())

		}
	}
	log.Info().Msgf("Processed %v events for %v", len(events), chapter.Name)
	return nil
}

func parseAndUpsertFacebookEvent(db *sqlx.DB, event FacebookEvent, chapter model.ChapterWithToken) error {
	// if event has event_times, then insert the sub-events instead
	if event.EventTimes != nil {
		for _, subEvent := range event.EventTimes {
			err := parseAndUpsertFacebookEvent(db, subEvent, chapter)
			if err != nil {
				return errors.New("failed to insert FB sub-events for: " + event.Name + ": " + err.Error())
			}
		}
		return nil
	}

	// if event has no event_times (sub-events), then just insert the event
	parsedEvent, err := parseFacebookEvent(event, chapter)
	if err != nil {
		return errors.New("failed to parse FB event: " + event.Name + ": " + err.Error())
	}
	err = model.UpsertExternalEvent(db, parsedEvent)
	if err != nil {
		return errors.New("failed to insert event into database: " + event.Name + ": " + err.Error())
	}
	return nil
}

func parseFacebookEvent(fbEvent FacebookEvent, chapter model.ChapterWithToken) (model.ExternalEvent, error) {
	fbTimeLayout := "2006-01-02T15:04:05-0700"
	startTime, err := time.Parse(fbTimeLayout, fbEvent.StartTime)
	if err != nil {
		return model.ExternalEvent{}, fmt.Errorf("error parsing start time: %v", err)
	}
	startTime = startTime.UTC()
	var endTime time.Time
	if len(fbEvent.EndTime) > 0 {
		endTime, err = time.Parse(fbTimeLayout, fbEvent.EndTime)
		if err != nil {
			return model.ExternalEvent{}, fmt.Errorf("error parsing end time: %v", err)
		}
		endTime = endTime.UTC()
	}
	placeName := fbEvent.Place.Name
	if fbEvent.IsOnline {
		placeName = "Online"
	}
	eventId, err := strconv.ParseInt(fbEvent.ID, 10, 64)
	if err != nil {
		return model.ExternalEvent{}, err
	}
	parsedEvent := model.ExternalEvent{
		ID:              strconv.FormatInt(eventId, 10),
		PageID:          chapter.FacebookPageID,
		Name:            fbEvent.Name,
		Description:     fbEvent.Description,
		StartTime:       startTime,
		EndTime:         endTime,
		LocationName:    placeName,
		LocationCity:    fbEvent.Place.Location.City,
		LocationCountry: fbEvent.Place.Location.Country,
		LocationState:   fbEvent.Place.Location.State,
		LocationAddress: fbEvent.Place.Location.Street,
		LocationZip:     fbEvent.Place.Location.Zip,
		Lat:             fbEvent.Place.Location.Lat,
		Lng:             fbEvent.Place.Location.Lng,
		Cover:           fbEvent.Cover.Source,
		AttendingCount:  fbEvent.AttendingCount,
		InterestedCount: fbEvent.InterestedCount,
		IsCanceled:      fbEvent.IsCanceled,
	}
	return parsedEvent, nil
}

func syncEventbriteEvents(db *sqlx.DB) {
	defer func() {
		if r := recover(); r != nil {
			log.Info().Msgf("Recovered from panic in Eventbrite sync: %v", r)
		}
	}()

	now := time.Now().UTC()

	// get chapters from database
	chapters, err := model.GetChaptersWithEventbriteTokens(db)
	if err != nil {
		log.Error().Msg("ERROR: Failed to get chapters with Eventbrite tokens from database.")
		return
	}
	if chapters == nil {
		// stop if no chapters in database
		log.Info().Msg("There are no chapters with Eventbrite tokens to sync.")
		return
	}
	// for each chapter
	for _, chapter := range chapters {

		log.Info().Msgf("Starting Eventbrite sync for %v (%v)", chapter.Name, chapter.EventbriteID)

		ebEvents, err := getUpcomingEventsFromEventbrite(chapter)
		if err != nil {
			// Warn instead of Error until we can fix known issue:
			// Error getting upcoming events from Eventbrite: failed to get upcoming events from Eventbrite: GET request failed. Status: 502
			log.Warn().Msgf("Error getting upcoming events from Eventbrite: %v", err)
		}

		dbEvents, err := model.GetExternalEvents(db, chapter.FacebookPageID, now, time.Time{})
		if err != nil {
			log.Error().Msgf("Error getting external events: %v", err)
		}

		err = addEventbriteDataToExistingEvents(db, ebEvents, dbEvents)
		if err != nil {
			log.Error().Msgf("Error adding eventbrite data to existing events: %v", err)
		}

		// read events from db again since we may have just added the EB information to them
		dbEvents, err = model.GetExternalEvents(db, chapter.FacebookPageID, now, time.Time{})
		if err != nil {
			log.Error().Msgf("Error getting external events: %v", err)
		}

		err = createOrUpdateEventbriteEvents(db, chapter, dbEvents, ebEvents)
		if err != nil {
			// Warn instead of Error until we can fix known issue:
			// "error creating venue: request failed: POST request failed. Status: 502; Body: ..."
			log.Warn().Msgf("Error syncing Eventbrite events for chapter %v: %v", chapter.Name, err)
		}
	}
}

func getUpcomingEventsFromEventbrite(chapter model.ChapterWithToken) ([]EventbriteEvent, error) {
	path := eventbriteAPIBaseURL + "/organizations/" + chapter.EventbriteID +
		"/events?status=live&page_size=200&token=" + chapter.EventbriteToken

	var events EventbriteEvents
	err := getAPI(path, &events)
	if err != nil {
		return []EventbriteEvent{}, errors.New("failed to get upcoming events from Eventbrite: " + err.Error())
	}
	return events.Events, nil
}

// addEventbriteDataToExistingEvents attempts to add the Eventbrite URL and Eventbrite ID to events in the database that
// have a matching name and date but do not already have an Eventbrite URL and ID.
func addEventbriteDataToExistingEvents(db *sqlx.DB, ebEvents []EventbriteEvent, dbEvents []model.ExternalEvent) error {
	// create a map of the Facebook events to quickly look an event up by Eventbrite URL
	fbEventsMap := make(map[string]model.ExternalEvent)
	for _, fbEvent := range dbEvents {
		if fbEvent.EventbriteURL != "" {
			fbEventsMap[fbEvent.EventbriteURL] = fbEvent
		}
	}
	// loop through events
	for _, ebEvent := range ebEvents {
		if _, ok := fbEventsMap[ebEvent.URL]; !ok {
			log.Info().Msgf("Attempting to add Eventbrite details to DB for: %v", ebEvent.Name.Text)
			startTime, err := time.Parse(time.RFC3339, ebEvent.Start.UTC)
			if err != nil {
				return errors.New("failed to parse eventbrite start time: " + err.Error())
			}
			event := model.ExternalEvent{
				Name:          ebEvent.Name.Text,
				StartTime:     startTime,
				EventbriteURL: ebEvent.URL,
				EventbriteID:  ebEvent.ID,
			}
			err = model.AddEventbriteDetailsToEventByNameAndDate(db, event)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func createOrUpdateEventbriteEvents(db *sqlx.DB, chapter model.ChapterWithToken, dbEvents []model.ExternalEvent, ebEvents []EventbriteEvent) error {

	// create a map of the Eventbrite events to quickly look an event up by URL
	ebEventsMap := make(map[string]EventbriteEvent)
	for _, ebEvent := range ebEvents {
		if ebEvent.URL != "" {
			ebEventsMap[ebEvent.URL] = ebEvent
		}
	}

	hasError := false
	for _, dbEvent := range dbEvents {
		singleEventErr := createOrUpdateEventbriteEvent(db, chapter, dbEvent, ebEventsMap)
		if singleEventErr != nil {
			// Warn instead of err until known issues are fixed.
			log.Warn().Msgf("Error syncing event %v '%v': %v", dbEvent.ID, dbEvent.Name, singleEventErr)
			hasError = true
		}
	}

	if hasError {
		return errors.New("encountered at least one error syncing events")
	}

	return nil
}

func createOrUpdateEventbriteEvent(db *sqlx.DB, chapter model.ChapterWithToken, dbEvent model.ExternalEvent, ebEventsMap map[string]EventbriteEvent) error {
	// if there is no Eventbrite URL in the database, we need to create the event on Eventbrite
	if dbEvent.EventbriteURL == "" {
		ebEvent, err := createEventbriteEvent(dbEvent, chapter)
		if err != nil {
			return fmt.Errorf("error creating event on Eventbrite: %v", err)
		}
		// update the database w/ the information from Eventbrite
		event := model.ExternalEvent{
			ID:            dbEvent.ID,
			EventbriteURL: ebEvent.URL,
			EventbriteID:  ebEvent.ID,
		}
		err = model.AddEventbriteDetailsToEventByID(db, event)
		if err != nil {
			return fmt.Errorf("error adding details: %v", err)
		}
		return nil
	}

	// event has Eventbrite URL in the database, so first make sure that it's still listed on Eventbrite
	if _, ok := ebEventsMap[dbEvent.EventbriteURL]; !ok {
		log.Warn().Msgf("Event was deleted by a human on Eventbrite, but an Eventbrite URL still exists in our database! Event: %v", dbEvent.Name)
		// TODO: We should probably remove the Eventbrite ID & URL from the database since it no longer exists.
		return nil
	}

	// event still exists on Eventbrite where we expect it, so check if it need any updates
	// TODO: move this to an updateEventbriteEvent function
	ebEvent := ebEventsMap[dbEvent.EventbriteURL]
	if ebEvent.Name.Text != dbEvent.Name || ebEvent.Start.UTC != dbEvent.StartTime.Format(time.RFC3339) {
		log.Warn().Msgf("We need to update the event name & start time on Eventbrite for %v", ebEvent.Name)
		// TODO: update the event name, summary (w/ the name), and start time
	}
	// TODO: check if location changed
	// TODO: Compare description (Create new structured content version is it doesn't match)
	// TODO: Check if there are any cancelled events in the database. If they are still on Eventbrite, cancel them.
	return nil
}

func createEventbriteEvent(event model.ExternalEvent, chapter model.ChapterWithToken) (EventbriteEvent, error) {
	log.Info().Msgf("Creating event on Eventbrite: %v", event.Name)

	var ebEvent EventbriteEvent

	// create venue
	venueID, err := createEventbriteVenue(event, chapter)
	if err != nil {
		return ebEvent, fmt.Errorf("error creating venue: %v", err)
	}

	imageID, err := createEventbriteImage(event, chapter)
	if err != nil {
		return ebEvent, fmt.Errorf("error creating image: %v", err)
	}

	ebEvent, err = addEventToEventbrite(event, chapter, venueID, imageID)
	if err != nil {
		return ebEvent, fmt.Errorf("error adding event to Eventbrite: %v", err)
	}

	// add ticket class
	err = addEventTicketClass(ebEvent.ID, chapter.EventbriteToken)
	if err != nil {
		return ebEvent, fmt.Errorf("error adding ticket class: %v", err)
	}

	// add description
	err = updateEventDescription(ebEvent.ID, event.Description, chapter.EventbriteToken)
	if err != nil {
		return ebEvent, fmt.Errorf("error updating description: %v", err)
	}

	// publish event
	err = publishEvent(ebEvent.ID, chapter.EventbriteToken)
	if err != nil {
		return ebEvent, fmt.Errorf("error publishing: %v", err)
	}

	return ebEvent, nil
}

// Sync events every 60 minutes.
// Should be run in a goroutine.
func StartExternalEventSync(db *sqlx.DB) {

	for {
		log.Info().Msg("Starting Facebook event sync")
		SyncFacebookEvents(db)
		log.Info().Msg("Finished Facebook event sync")

		log.Info().Msg("Starting Eventbrite event sync")
		syncEventbriteEvents(db)
		log.Info().Msg("Finished Eventbrite event sync")

		time.Sleep(60 * time.Minute)
	}
}
