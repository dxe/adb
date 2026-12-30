package model

import (
	"fmt"

	"github.com/dxe/adb/mailing_list_signup"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

type ApplicationFormData struct {
	Name            string `json:"name" db:"name"`
	Email           string `json:"email" db:"email"`
	Address         string `json:"address" db:"address"`
	City            string `json:"city" db:"city"`
	Zip             string `json:"zip" db:"zip"`
	Phone           string `json:"phone" db:"phone"`
	Birthday        string `json:"birthday" db:"birthday"`
	Pronouns        string `json:"pronouns" db:"pronouns"`
	Referral        string `json:"referral" db:"referral_apply"`
	Language        string `json:"language" db:"language"`
	Accessibility   string `json:"accessibility" db:"accessibility"`
	ApplicationType string `json:"applicationType" db:"application_type"`
}

type InterestFormData struct {
	ChapterId                 int    `json:"chapterId" db:"chapter_id"`
	Form                      string `json:"form" db:"form"`
	Name                      string `json:"name" db:"name"`
	Email                     string `json:"email" db:"email"`
	Zip                       string `json:"zip" db:"zip"`
	Phone                     string `json:"phone" db:"phone"`
	ReferralFriends           string `json:"referralFriends" db:"referral_friends"`
	ReferralApply             string `json:"referralApply" db:"referral_apply"`
	ReferralOutlet            string `json:"referralOutlet" db:"referral_outlet"`
	Interests                 string `json:"interests" db:"interests"`
	SubmittedViaSignupService bool   `json:"submitted_via_signup_service"`
}

type InternationalFormData struct {
	ID          int     `json:"id" db:"id"`
	FirstName   string  `json:"firstName" db:"first_name"`
	LastName    string  `json:"lastName" db:"last_name"`
	Email       string  `json:"email" db:"email"`
	Phone       string  `json:"phone" db:"phone"`
	Skills      string  `json:"skills" db:"skills"`           // Deprecated
	Involvement string  `json:"involvement" db:"involvement"` // skills and interests
	City        string  `json:"city" db:"city"`
	State       string  `json:"state" db:"state"`
	Country     string  `json:"country" db:"country"`
	Lat         float64 `json:"lat" db:"lat"`
	Lng         float64 `json:"lng" db:"lng"`

	// The chapter the responder chose to contact, or nil to use the nearest one, if any. Clients may provide either its
	// ID or its slug, but only the ID is stored.
	ChapterID   *int   `json:"chapterId" db:"chapter_id"`
	ChapterSlug string `json:"chapterSlug"`
}

func SubmitApplicationForm(db *sqlx.DB, formData ApplicationFormData) error {
	_, err := db.NamedExec(`INSERT INTO form_application
		(email, name, pronouns, phone, address, city, zip, birthday, application_type, referral_apply, language, accessibility)
		VALUES
		(:email, :name, :pronouns, :phone, :address, :city, :zip, :birthday, :application_type, :referral_apply, :language, :accessibility)
		`, formData)

	if err != nil {
		return errors.Wrap(err, "failed to insert application data")
	}

	signup := mailing_list_signup.Signup{
		Source: "adb-application-form",
		Name:   formData.Name,
		Email:  formData.Email,
		Phone:  formData.Phone,
		City:   formData.City,
		Zip:    formData.Zip,
	}
	err = mailing_list_signup.Enqueue(signup)
	if err != nil {
		// Don't fail the HTTP request since at least the user's response was added to the database.
		log.Printf("ERROR adding application form submission to mailing list: %v", err)
	}
	log.Printf("Enqueued email for sign-up: %v", formData.Email)

	return nil
}

func SubmitInterestForm(db *sqlx.DB, formData InterestFormData) error {
	_, err := db.NamedExec(`INSERT INTO form_interest
		(chapter_id, form, email, name, phone, zip, referral_friends, referral_apply, referral_outlet, interests)
		VALUES
		(:chapter_id, :form, :email, :name, :phone, :zip, :referral_friends, :referral_apply, :referral_outlet, :interests)
		`, formData)

	if err != nil {
		return errors.Wrap(err, "failed to insert interest data")
	}
	log.Printf("Saved interest form response for %v", formData.Email)

	if !formData.SubmittedViaSignupService {
		signup := mailing_list_signup.Signup{
			Source: "adb-interest-form",
			// Subscribe responder to the chapter that owns the form in addition to any chapter
			// near the responder's zip code.
			SourceChapterId: formData.ChapterId,
			Name:            formData.Name,
			Email:           formData.Email,
			Phone:           formData.Phone,
			Zip:             formData.Zip,
		}
		err = mailing_list_signup.Enqueue(signup)
		if err != nil {
			// Don't fail the HTTP request since at least the user's response was added to the database.
			log.Error().Msgf("ERROR adding interest form submission to mailing list: %v", err)
		}
		log.Printf("Enqueued email for sign-up: %v; source chapter id: %v; target chapter zip code: %v", formData.Email, formData.ChapterId, formData.Zip)
	}

	return nil
}

// ErrInvalidChapterChoice means that a form submission's chapter doesn't exist or is ambiguous.
var ErrInvalidChapterChoice = errors.New("invalid chapter")

// getChosenChapterOrNil returns the chapter that the responder chose to contact, or nil if they didn't choose one.
func getChosenChapterOrNil(db *sqlx.DB, formData InternationalFormData) (*Chapter, error) {
	var chapter Chapter
	var err error
	switch {
	case formData.ChapterID != nil && formData.ChapterSlug != "":
		return nil, fmt.Errorf("%w: only one of chapterId and chapterSlug may be provided", ErrInvalidChapterChoice)
	case formData.ChapterID != nil:
		chapter, err = GetChapterById(db, *formData.ChapterID)
	case formData.ChapterSlug != "":
		chapter, err = GetChapterBySlug(db, formData.ChapterSlug)
	default:
		return nil, nil
	}
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidChapterChoice, err)
	}
	if err != nil {
		return nil, err
	}
	return &chapter, nil
}

// SubmitInternationalForm returns ErrInvalidChapterChoice, without saving the form, if the chosen chapter is invalid.
func SubmitInternationalForm(db *sqlx.DB, formData InternationalFormData) error {
	chapter, err := getChosenChapterOrNil(db, formData)
	if err != nil {
		return err
	}
	var targetChapterIDs []int
	if chapter != nil {
		formData.ChapterID = &chapter.ID
		targetChapterIDs = append(targetChapterIDs, chapter.ID)
		if chapter.ParentChapter != nil {
			targetChapterIDs = append(targetChapterIDs, chapter.ParentChapter.ID)
		}
	}

	_, err = db.NamedExec(`INSERT INTO form_international
		(first_name, last_name, email, phone, skills, involvement, city, state, country, lat, lng, chapter_id)
		VALUES
		(:first_name, :last_name, :email, :phone, :skills, :involvement, :city, :state, :country, :lat, :lng, :chapter_id)
		`, formData)

	if err != nil {
		return errors.Wrap(err, "failed to insert international form data")
	}

	signup := mailing_list_signup.Signup{
		Source:  "international-form",
		Name:    formData.FirstName + " " + formData.LastName,
		Email:   formData.Email,
		City:    formData.City,
		State:   formData.State,
		Country: formData.Country,
		Coords:  fmt.Sprintf("%.6f", formData.Lat) + "," + fmt.Sprintf("%.6f", formData.Lng),
		// If empty, the signup service uses the nearest chapter.
		TargetChapterIds: targetChapterIDs,
	}
	err = mailing_list_signup.Enqueue(signup)
	if err != nil {
		// Don't return this error because we still want to indicate successfully updating the database.
		log.Printf("ERROR adding international application form submission to mailing list: %v", err.Error())
	}
	log.Printf("Enqueued email for sign-up: %v", formData.Email)

	return nil
}

func GetInternationalFormSubmissionsToEmail(db *sqlx.DB) ([]InternationalFormData, error) {
	query := `SELECT id, first_name, last_name, email, phone, involvement, city, state, country, lat, lng, chapter_id
from form_international WHERE form_submitted is not null AND email_sent is null`

	var submissions []InternationalFormData
	err := db.Select(&submissions, query)
	if err != nil {
		// error
		return nil, errors.Wrap(err, "failed to select int'l form submissions")
	}

	return submissions, nil
}

func UpdateInternationalFormSubmissionEmailStatus(db *sqlx.DB, id int) error {
	_, err := db.Exec(`UPDATE form_international
		SET email_sent = CURRENT_TIMESTAMP
		WHERE id = ?
		`, id)

	if err != nil {
		return errors.Wrap(err, "failed to update international form submission email status")
	}

	return nil
}
