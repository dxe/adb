package international_application_processor

import (
	"slices"
	"strings"

	"github.com/dxe/adb/model"
)

type coordinator struct {
	Name     string
	Role     string
	Address  string
	Pronouns string
}

var (
	sfBayCoordinator = coordinator{
		Name:    "Kristina Garfinkel",
		Role:    "Organizer",
		Address: "kristina@directactioneverywhere.com",
	}
	californiaCoordinator = coordinator{
		Name:     "Almira Tanner",
		Role:     "Lead Organizer",
		Address:  "almira@directactioneverywhere.com",
		Pronouns: "she/her",
	}
	globalCoordinator = coordinator{
		Name:    "Zoe Rosenberg",
		Role:    "International Coordinator",
		Address: "internationalcoordination@directactioneverywhere.com",
	}
)

const developmentEmail = "development@directactioneverywhere.com"

func stateIsCalifornia(state string) bool {
	return state == "CA"
}

func getChapterEmailFallback(state string) string {
	if stateIsCalifornia(state) {
		return californiaCoordinator.Address
	} else {
		return globalCoordinator.Address
	}
}

// getEmailsWithFallback returns the distinct emails for all of the chapters, or the fallback if there are none.
func getEmailsWithFallback(chapters []onboardingChapter, fallback string) []string {
	var emails []string
	for _, chapter := range chapters {
		for _, email := range getChapterEmails(chapter.ChapterWithToken) {
			if !slices.ContainsFunc(emails, func(e string) bool { return strings.EqualFold(e, email) }) {
				emails = append(emails, email)
			}
		}
	}
	if len(emails) == 0 {
		return []string{fallback}
	}
	return emails
}

func getChapterEmails(chapter *model.ChapterWithToken) []string {
	// These are the people who the SF Bay chapter's own onboarding email comes from and goes to.
	if chapter.ChapterID == model.SFBayChapterId {
		return []string{sfBayCoordinator.Address, developmentEmail}
	}

	var emails []string

	if chapter.Email != "" {
		emails = append(emails, chapter.Email)
	}

	emails = append(emails, getChapterOrganizerEmails(chapter)...)

	return emails
}

func getChapterOrganizerEmails(chapter *model.ChapterWithToken) []string {
	organizers := chapter.Organizers

	emails := make([]string, 0, len(organizers))
	if len(organizers) > 0 {
		for _, o := range organizers {
			if o.Email != "" {
				emails = append(emails, o.Email)
			}
		}
	}

	return emails
}
