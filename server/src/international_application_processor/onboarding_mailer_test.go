package international_application_processor

import (
	"strings"
	"testing"
	"time"

	"github.com/dxe/adb/model"
	"github.com/dxe/adb/testfixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildOnboardingEmailMessage(t *testing.T) {
	t.Run("ForSFBayChapter", func(t *testing.T) {
		t.Run("ContainsBasicInfo", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithFirstName("John").
				WithLastName("Doe").
				WithEmail("john.doe@example.com").
				Build()

			chapter := testfixtures.NewChapterBuilder().
				WithChapterID(model.SFBayChapterId).
				WithName("SF Bay").
				WithFbURL("https://facebook.com/test-chapter").
				WithInstaURL("https://instagram.com/test-chapter").
				WithTwitterURL("https://twitter.com/test-chapter").
				WithEmail("chapter-email@example.org").
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, sfBayCoordinator.Name, msg.FromName)
			assert.Equal(t, sfBayCoordinator.Address, msg.FromAddress)
			assert.Contains(t, msg.BCC, sfBayCoordinator.Address)
			assert.Equal(t, []string{"development@directactioneverywhere.com"}, msg.CC)
			assert.Equal(t, "John Doe", msg.ToName)
			assert.Equal(t, "john.doe@example.com", msg.ToAddress)
			assert.Equal(t, "Join your local Direct Action Everywhere chapter!", msg.Subject)
			assert.Contains(t, msg.BodyHTML, "Hey John!")
			assert.Contains(t, msg.BodyHTML, "you're near the SF Bay Area chapter")
			assert.Contains(t, msg.BodyHTML, "https://dxe.io/events")
		})

		t.Run("ContainsNextEventLink", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().Build()
			chapter := testfixtures.NewChapterBuilder().Build()
			nextEvent := &model.ExternalEvent{
				ID:        "555500",
				Name:      "Test Event",
				StartTime: time.Now().Add(48 * time.Hour),
			}

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nextEvent}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Contains(t, msg.BodyHTML, "Test Event")
			assert.Contains(t, msg.BodyHTML, "https://facebook.com/events/555500")
		})
	})

	t.Run("ForNonSFBayChapter", func(t *testing.T) {
		t.Run("ContainsBasicInfo", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithFirstName("John").
				WithLastName("Doe").
				WithEmail("john.doe@example.com").
				Build()

			chapter := testfixtures.NewChapterBuilder().
				WithName("Test Chapter").
				WithFbURL("https://facebook.com/test-chapter").
				WithInstaURL("https://instagram.com/test-chapter").
				WithTwitterURL("https://twitter.com/test-chapter").
				WithEmail("chapter-email@example.org").
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, globalCoordinator.Name, msg.FromName)
			assert.Equal(t, globalCoordinator.Address, msg.FromAddress)
			assert.Contains(t, msg.BCC, globalCoordinator.Address)
			assert.Equal(t, "John Doe", msg.ToName)
			assert.Equal(t, "john.doe@example.com", msg.ToAddress)
			assert.Equal(t, "Join your local Direct Action Everywhere chapter!", msg.Subject)
			assert.Contains(t, msg.BodyHTML, "Hey John!")
			assert.Contains(t, msg.BodyHTML, "there is a DxE chapter near you")
			assert.Contains(t, msg.BodyHTML, "Test Chapter")
			assert.Contains(t, msg.BodyHTML, "https://facebook.com/test-chapter")
			assert.Contains(t, msg.BodyHTML, "https://instagram.com/test-chapter")
			assert.Contains(t, msg.BodyHTML, "https://twitter.com/test-chapter")
			assert.Contains(t, msg.BodyHTML, "mailto:chapter-email@example.org")
		})

		t.Run("ContainsNextEventLink", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().Build()
			chapter := testfixtures.NewChapterBuilder().Build()
			nextEvent := &model.ExternalEvent{
				ID:        "555500",
				Name:      "Test Event",
				StartTime: time.Now().Add(48 * time.Hour),
			}

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nextEvent}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Contains(t, msg.BodyHTML, "Test Event")
			assert.Contains(t, msg.BodyHTML, "https://facebook.com/events/555500")
		})

		t.Run("CCsChapterEmailAndOrganizers", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().Build()

			chapter := testfixtures.NewChapterBuilder().
				WithEmail("test-email@example.org").
				WithOrganizers([]*model.Organizer{
					{Name: "Test Organizer", Email: "organizer1@example.org"},
					{Name: "Test Organizer 2", Email: "organizer2@example.org"},
				}).
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Contains(t, msg.CC, "test-email@example.org")
			assert.Contains(t, msg.CC, "organizer1@example.org")
			assert.Contains(t, msg.CC, "organizer2@example.org")
			assert.Equal(t, 3, len(msg.CC))
		})

		t.Run("CCsGlobalCoordinator", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithState("ZZ").
				Build()

			chapter := testfixtures.NewChapterBuilder().
				WithEmail("").
				WithOrganizers([]*model.Organizer{}).
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Contains(t, msg.CC, globalCoordinator.Address)
		})

		t.Run("CCsCACoordinator", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithState("CA").
				Build()

			chapter := testfixtures.NewChapterBuilder().
				WithEmail("").
				WithOrganizers([]*model.Organizer{}).
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Contains(t, msg.CC, californiaCoordinator.Address)
		})
	})

	t.Run("ForBranch", func(t *testing.T) {
		newBranch := func() *model.ChapterWithToken {
			return testfixtures.NewChapterBuilder().
				WithName("Branchville").
				WithFbURL("https://facebook.com/branchville").
				WithEmail("branch@example.org").
				WithOrganizers(model.Organizers{{Email: "shared@example.org"}}).
				Build()
		}
		formData := testfixtures.NewInternationalFormDataBuilder().Build()

		t.Run("CombinesBothChapters", func(t *testing.T) {
			mainChapter := testfixtures.NewChapterBuilder().
				WithName("Maintown").
				WithFbURL("https://facebook.com/maintown").
				WithEmail("main@example.org").
				WithOrganizers(model.Organizers{{Email: "Shared@example.org"}}).
				Build()

			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{
				{newBranch(), &model.ExternalEvent{ID: "1", Name: "Branch Event"}},
				{mainChapter, &model.ExternalEvent{ID: "2", Name: "Main Event"}},
			})

			require.NoError(t, err)
			require.Equal(t, []string{"branch@example.org", "shared@example.org", "main@example.org"}, msg.CC)
			require.Contains(t, msg.BodyHTML, "DxE Branchville is a branch of DxE Maintown")
			require.Contains(t, msg.BodyHTML, "Nearby chapter: Branchville (branch of Maintown)")
			_, sections, _ := strings.Cut(msg.BodyHTML, "<strong>DxE Branchville</strong>")
			branchSection, mainSection, found := strings.Cut(sections, "<strong>DxE Maintown</strong>")
			require.True(t, found)
			for _, want := range []string{"facebook.com/branchville", "branch@example.org", "Branch Event"} {
				require.Contains(t, branchSection, want)
				require.NotContains(t, mainSection, want)
			}
			for _, want := range []string{"facebook.com/maintown", "main@example.org", "Main Event"} {
				require.Contains(t, mainSection, want)
				require.NotContains(t, branchSection, want)
			}
		})

		t.Run("CCsSFBayContactsForSFBayBranch", func(t *testing.T) {
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{newBranch(), nil}, {makeSfBayChapter(), nil}})

			require.NoError(t, err)
			require.Equal(t, globalCoordinator.Address, msg.FromAddress)
			require.Equal(t, []string{"branch@example.org", "shared@example.org", sfBayCoordinator.Address, developmentEmail}, msg.CC)
		})
	})

	t.Run("ForChosenChapter", func(t *testing.T) {
		for _, chapter := range []*model.ChapterWithToken{testfixtures.NewChapterBuilder().Build(), makeSfBayChapter()} {
			formData := testfixtures.NewInternationalFormDataBuilder().WithChapterID(chapter.ChapterID).Build()

			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			require.NoError(t, err)
			require.NotContains(t, msg.BodyHTML, "near you")
			require.NotContains(t, msg.BodyHTML, "you're near")
			require.Contains(t, msg.BodyHTML, "Chosen chapter: "+chapter.Name)
		}
	})

	t.Run("ForCaOrganizerNotNearAnyChapter", func(t *testing.T) {
		t.Run("ContainsBasicInfo", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithFirstName("John").
				WithLastName("Doe").
				WithEmail("john.doe@example.com").
				WithState("CA").
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, nil)

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, californiaCoordinator.Name, msg.FromName)
			assert.Equal(t, californiaCoordinator.Address, msg.FromAddress)
			assert.Contains(t, msg.BCC, californiaCoordinator.Address)
			assert.Equal(t, "John Doe", msg.ToName)
			assert.Equal(t, "john.doe@example.com", msg.ToAddress)
			assert.Equal(t, "Getting involved with Direct Action Everywhere", msg.Subject)
			assert.Contains(t, msg.BodyHTML, "Hi John,")
			assert.Contains(t, msg.BodyHTML, "There is no active chapter in your area")
		})
	})

	t.Run("ForNonCaOrganizerNotNearAnyChapter", func(t *testing.T) {
		t.Run("ContainsBasicInfo", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithFirstName("John").
				WithLastName("Doe").
				WithEmail("john.doe@example.com").
				WithState("ZZ").
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, nil)

			// Assert
			assert.NoError(t, err)
			assert.NotNil(t, msg)
			assert.Equal(t, globalCoordinator.Name, msg.FromName)
			assert.Equal(t, globalCoordinator.Address, msg.FromAddress)
			assert.Contains(t, msg.BCC, globalCoordinator.Address)
			assert.Equal(t, "John Doe", msg.ToName)
			assert.Equal(t, "john.doe@example.com", msg.ToAddress)
			assert.Equal(t, "Getting involved with Direct Action Everywhere", msg.Subject)
			assert.Contains(t, msg.BodyHTML, "Hi John,")
			assert.Contains(t, msg.BodyHTML, "I am part of the international coordination (IC) team")
		})
	})

	t.Run("ResponderInfo", func(t *testing.T) {
		t.Run("ContainsInfo", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().
				WithEmail("test@example.com").
				WithFirstName("John").
				WithLastName("Doe").
				WithPhone("123-456-7890").
				WithCity("City1").
				WithState("NY").
				WithCountry("USA").
				Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, nil)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, msg)
			require.Contains(t, msg.BodyHTML, "Name: John Doe")
			require.Contains(t, msg.BodyHTML, "Email: test@example.com")
			require.Contains(t, msg.BodyHTML, "Phone: 123-456-7890")
			require.Contains(t, msg.BodyHTML, "City: City1, NY, USA")
			require.Contains(t, msg.BodyHTML, "Nearby chapter: none")
			require.NotContains(t, msg.BodyHTML, "Interest:")
		})

		t.Run("ContainsNearbyChapter", func(t *testing.T) {
			// Arrange
			formData := testfixtures.NewInternationalFormDataBuilder().Build()

			chapter := testfixtures.NewChapterBuilder().WithName("EsperantoLand").Build()

			// Act
			msg, err := buildOnboardingEmailMessage(formData, []onboardingChapter{{chapter, nil}})

			// Assert
			require.NoError(t, err)
			require.NotNil(t, msg)
			require.Contains(t, msg.BodyHTML, "Nearby chapter: EsperantoLand")
		})
	})
}
