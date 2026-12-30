# International Application Processor

This package reads form submissions from https://dxe.io/join and sends emails
to the person who responded to the form inviting them to get involved, called
the "**onboarding**" email, as well as to existing organizers or coordinators,
called the "**notification**" email.

The responder is connected with the chapter they chose, if the form was submitted
with one, or else the nearest chapter. If it's a branch, the email goes to the
organizers of both the branch and its main chapter, and includes both chapters'
information.

Please keep the logic in this package in sync with [this Google Doc][doc] for
email authors to see the emails that are sent and to suggest changes.

Further related documentation for this mechanism can be found in [Coda][coda].

[doc]: https://docs.google.com/document/d/1tgtxGONu86XN0KBvOx9-OXmh3mDKpvzkAyQGFoHOdkM/edit?tab=t.0#heading=h.qsu6qdtc3163

[coda]: https://coda.io/d/Tech-Team_dR-UIgVShEf/ADB-Forms_suuKCpXS

## Manual testing

The `/dev-testing/process-intl-app-forms` endpoint can be used to manually process form submissions in non-production
environments.
