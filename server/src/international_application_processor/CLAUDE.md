# International application processor

See [README.md](README.md) for what this package does.

## Email tests

- `onboarding_mailer_test.go` (`TestBuildOnboardingEmailMessage`): ordinary
  unit tests of `buildOnboardingEmailMessage`; run by default.
- `mailer_integration_test.go` (`TestMailIntegration`): renders each onboarding
  email variant (SF Bay, nearby chapter, branch, CA/non-CA with no nearby chapter) to
  an HTML file for visual review. It is skipped unless this flag is passed:

  ```bash
  cd server/src/international_application_processor && go test . -run TestMailIntegration -v --intl-application-mailer-integration-test-enable
  ```

- Output goes to `test-output/<TestName>__<Subtest>.html` (gitignored): a
  table of message headers followed by the HTML body. Open in a browser, or
  screenshot with Playwright (`require('playwright')`, `page.goto('file://...')`,
  `fullPage: true`).
- Per the repo rule, delegate `go test` runs to a subagent when running the
  wider suite (testcontainer logs are noisy). This flag-gated test needs no DB.
