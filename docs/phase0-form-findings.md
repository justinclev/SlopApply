# Phase 0 form survey (read-only)

Read on December 18, 2026 with the built-in browser. One real application page per system. Nothing was typed, uploaded or submitted. These are single examples, not a full test.

| | Greenhouse (job-boards.greenhouse.io) | Lever (jobs.lever.co, `/apply`) | Ashby (jobs.ashbyhq.com, `/application`) |
| --- | --- | --- | --- |
| Where the fields are | Inside one `<form>` | Inside one `<form>` | No `<form>` element at all; fields sit directly in the page and load after the page |
| Standard fields | First name, last name, email, phone, country, website, LinkedIn, personal preferences | Full name, email, phone, current location, current company | Name, email, LinkedIn profile |
| Resume upload | `.pdf,.doc,.docx,.txt,.rtf` | Not read (field present, accept list empty) | `.pdf,.doc,.docx,.odt,.rtf,.txt,.md`; a second "autofill from resume" upload sits above the form |
| Custom questions | About 12, mostly required: in-person work, visa sponsorship (asked twice), relocation, "why us" essay, an AI-use policy acknowledgement, earlier interviews | None on this job | About 12: work authorization, sponsorship, English level, notice period, salary expectation, years of Go, contractor option, identity-verification acknowledgement |
| Dropdowns | Look like text inputs (React comboboxes), so a plain "set value" will not work | None | Mostly radio buttons, which read cleanly |
| CAPTCHA | Not seen | Present on the page | Present (a reCAPTCHA response field) |

What this means for the filler:

- **Resume upload.** A `.docx` is accepted on both systems where the list was readable, and a `.pdf` on all three. The filler should read each upload field's accept list and attach the file type it allows.
- **Fields that are always the user's.** Every form here asks for work authorization or sponsorship, and Ashby adds salary, notice period and an identity-verification agreement. These cannot be filled from the fact bank. The design already reserves them for the user.
- **Fields the tool cannot fill from facts.** Free-text essays such as "Why Anthropic?" would be new claims in the user's name. They need the user's own words or a drafted answer the user approves, checked by the same claim check.
- **CAPTCHA.** Lever and Ashby show one. The design says CAPTCHAs are always the user's. A fill can get a form ready but the user will have to finish it.
- **Ashby is the hardest to read.** No form element, delayed loading, and checkbox and radio groups whose labels are only the option text. The filler needs to find each question's text from the page, not from the field.
- **Greenhouse's dropdowns** need clicking and choosing an option, not typing a value.

Not tested yet: typing into any field, uploading a file, reading values back, conditional questions, multi-page forms, Workday and SmartRecruiters, and Claude in Chrome (this survey used the built-in browser).

## Fill test with fake values (December 18, 2026)

Same three pages, built-in browser. Fake values only (`Testfill`, `testfill@example.com`), no resume, no file uploaded, and Submit was never pressed. Each page was closed afterwards.

| | Typing | Dropdown or radio | Read back |
| --- | --- | --- | --- |
| Greenhouse | Text fields filled and read back exactly | The country selector is a custom dropdown: click it, then click the option. Typing a value does not work | Text values read back from the inputs. The chosen country showed only as visible text (a flag and "+1"), not as an input value. A required field turns red once it is touched and left empty |
| Lever | Name and email filled and read back exactly | Not tested (none on this job) | Values read directly from the inputs by name |
| Ashby | The search tool could not see the name input, only its label. Clicking the label and typing worked | Clicking a radio's label selected it | A radio's own value is just "on". The chosen option is found through the label that points at it, and the question through its enclosing group, so the filler has to read back by label, not by value |

What this adds to the first survey:

- **Fills work.** Plain text fields can be filled and verified on all three systems.
- **One approach does not fit all three.** Greenhouse needs click-to-choose dropdowns, Lever is plain, and Ashby needs label-based reading and clicking. The filler needs a small per-system routine, with the generic one as a fallback that reads everything back before the send.
- **Read-back must be by what the user sees.** For dropdowns and radios the check has to compare the visible chosen option to the planned answer.
- **Greenhouse's resume upload** offers Attach, Dropbox, Google Drive or entering the resume as text. The filler should use Attach.

Still not tested: uploading a file (not done on purpose, since an upload can reach the employer's storage before Submit), multi-page forms, conditional questions that appear after an answer, Workday and SmartRecruiters, Claude in Chrome itself, and the dedicated Chrome profile.
