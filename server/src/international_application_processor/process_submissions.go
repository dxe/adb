package international_application_processor

import (
	"fmt"
	"log"
	"time"

	"github.com/dxe/adb/model"
	"github.com/pkg/errors"

	"github.com/jmoiron/sqlx"
)

// Sends emails every 60 minutes.
// Should be run in a goroutine.
func RunProcessor(db *sqlx.DB) {
	for {
		log.Println("Starting international mailer")
		ProcessFormSubmissions(db)
		log.Println("Finished international mailer")

		time.Sleep(60 * time.Minute)
	}
}

func ProcessFormSubmissions(db *sqlx.DB) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered from panic in international mailer:", r)
		}
	}()

	records, err := model.GetInternationalFormSubmissionsToEmail(db)
	if err != nil {
		log.Println("Failed to get int'l form submissions to email:", err)
	}
	log.Printf("Int'l form mailer found %d records to process", len(records))

	for _, rec := range records {
		if err := processFormSubmission(db, rec); err != nil {
			log.Printf("Error processing int'l form submission with ID %v: %v", rec.ID, err)
		}
	}
}

func processFormSubmission(db *sqlx.DB, formDataUnsanitized model.InternationalFormData) error {
	chapters, err := getChapters(db, formDataUnsanitized)
	if err != nil {
		return errors.Wrap(err, "error getting chapters")
	}

	// Email the person who submitted the form.
	err = sendOnboardingEmail(formDataUnsanitized, chapters)
	if err != nil {
		return errors.Wrap(err, "failed to send onboarding email")
	}

	// Mark submission as procesed.
	err = model.UpdateInternationalFormSubmissionEmailStatus(db, formDataUnsanitized.ID)
	if err != nil {
		return errors.Wrap(err, "error updating status: %w")
	}

	return nil
}

// getChapters returns the chapter to connect the responder with, which is the one they chose or else the nearest one,
// followed by its main chapter if it's a branch. It returns an empty slice if they didn't choose one and none is nearby.
func getChapters(db *sqlx.DB, formData model.InternationalFormData) ([]onboardingChapter, error) {
	chapterID := formData.ChapterID
	if chapterID == nil {
		nearestChapter, err := getNearestChapterOrNil(db, formData)
		if err != nil {
			return nil, err
		}
		if nearestChapter == nil {
			return nil, nil
		}
		chapterID = &nearestChapter.ID
	}

	var chapters []onboardingChapter
	for chapterID != nil && len(chapters) < 2 {
		// The admin query returns details that the public ones don't, such as organizers.
		chapter, err := model.GetAdminChapterById(db, *chapterID)
		if err != nil {
			return nil, fmt.Errorf("error fetching chapter %d: %w", *chapterID, err)
		}
		nextEvent, err := getNextEventOrNil(db, &chapter)
		if err != nil {
			log.Printf("error getting next event of chapter %d: %v", *chapterID, err)
		}
		chapters = append(chapters, onboardingChapter{&chapter, nextEvent})
		chapterID = chapter.ParentChapterID
	}
	return chapters, nil
}

func getNearestChapterOrNil(db *sqlx.DB, formData model.InternationalFormData) (*model.Chapter, error) {
	nearestChapters, err := model.FindNearestChaptersSortedByDistance(db, formData.Lat, formData.Lng)
	if err != nil {
		return nil, errors.Wrap(err, "error fetching nearby chapters: %w")
	}

	return pickNearestChapterOrNil(nearestChapters, formData.Country), nil
}

// pickNearestChapterOrNil picks the first chapter that is within 100 miles and in
// the same country.
//
// `nearestChapters` MUST be sorted by distance in ascending order.
func pickNearestChapterOrNil(nearestChapters []model.Chapter, country string) *model.Chapter {
	for _, chapter := range nearestChapters {
		if chapter.Distance > 100 {
			break
		}
		if chapter.Country != country {
			continue
		}

		return &chapter
	}

	return nil
}
