# Auto-apply job tool: design and build plan

Dec 17, 2026 · @Justin Clevenger

## Approach

Build it as a **local Claude Code project on your own computer**: a folder of Claude Code skills plus a small Go helper CLI, driving your own visible Chrome through Claude in Chrome. Your skill-with-agents idea is the right shape; it needs a Go helper beside it, a review session that loops until the resume is ready, and a foreground form filler.

Why this approach:

- **It runs on your Pro plan legally.** Anthropic’s docs say subscription sign-in is for ordinary, individual use of Claude Code; a hosted website or SaaS has to use API keys. A personal tool on your machine fits; Callback as a product for other people does not.
- **You see everything live.** Claude Code’s Chrome integration acts in a visible Chrome window in real time and can save screenshots and GIF recordings.
- **It respects the bans that matter.** Indeed’s terms prohibit bots on Indeed Apply, and Glassdoor’s terms, as a third-party copy quotes them, bar automated gathering. The tool uses Indeed only through its official MCP, never opens LinkedIn or Glassdoor itself, and applies only on the employer’s own careers page, one application at a time, with you pressing Submit.
- **Deterministic parts stay out of the model.** The Go helper does filtering, de-duplication, the tracker database, resume rendering and the claim check, so Pro usage goes only to judgment work.

What it cannot be: fully hands-off. Claude Code pauses at login pages and CAPTCHAs for you by design, attestations and EEO answers are yours, and Pro publishes no hard usage numbers. The design batches your touches into one short review queue instead.

Build on Callback’s design (ATS adapters, review-before-send gate) but not its SaaS shape for now. Keep the adapters in a Go package you can lift into Callback later, where it would need its own API key.

## Job sources and what each allows

Indeed’s MCP and employer careers boards are usable; LinkedIn and Glassdoor are read by you, not by the tool.

| Source | What the tool may do | Ban risk | Evidence |
| --- | --- | --- | --- |
| Indeed MCP (connected here) | Search jobs, read job details, read your Indeed resume, read company ratings and salaries. It does not apply. | Low, it is Indeed’s own connector | [Indeed MCP docs](https://docs.indeed.com/mcp) list four tools: job search, job detail, get resume, get company data. No apply tool. |
| Indeed Apply (indeed.com) | Nothing automated. The tool follows the job to the employer’s own site, or leaves it for you to apply by hand. | High if automated | [Indeed Terms](https://www.indeed.com/legal?hl=en), section A.3 item 5: “Use of any automation, scripting, or bots to automate the Indeed Apply process ... outside of Indeed’s official vendors and tooling is prohibited.” Indeed “may disable any account”. |
| LinkedIn | Nothing automated; the tool never opens linkedin.com. You paste a LinkedIn job link, and the tool looks for the same job on the employer’s own careers board and applies there. No match means the job is yours to apply to by hand. | High if automated | LinkedIn publishes [Prohibited software and extensions](https://www.linkedin.com/help/linkedin/answer/a1341387) and a [User Agreement](https://www.linkedin.com/legal/user-agreement). LinkedIn blocks automated reading, so neither was read from here. The design does not depend on them, since it never touches LinkedIn. |
| Glassdoor | Nothing automated. Each vetting card carries a Glassdoor search link; you read it during review and can paste a line of notes. | High if automated | Glassdoor’s own [Terms of Use](https://www.glassdoor.com/about/terms.htm) page would not load from here. A third-party copy on [ConductAtlas](https://conductatlas.com/platform/glassdoor/glassdoor-terms-of-use/prohibition-on-scraping-and-commercial-use/) (terms last updated May 5, 2026) quotes them as barring users to “collect, scrape, crawl, or otherwise gather information from the Services using automated means” and to “use any data mining, robots, spiders, or similar data gathering and extraction tools”. |
| Greenhouse | Read every open job of a company you list (public GET). Apply through the employer’s page in the browser. | Low for reading; an employer can flag or block an applicant | [Greenhouse Job Board API](https://docs.greenhouse.io/job-board.html): “Only the application submission endpoint” needs auth, and that key is the employer’s. Greenhouse’s [fraud detection FAQ](https://support.greenhouse.io/hc/en-us/articles/45397232315035-Fraud-Detection-and-Spam-Blocklist-Security-Privacy-FAQ) (updated January 13, 2026): employers can “automatically reject applications from user-specified email domains, email addresses, and/or IP addresses”, and a fraud report gives recruiters warning signals. It does not mention bot detection. |
| Ashby | Read jobs (public GET, includes an applyUrl). Apply in the browser. | Low for reading | [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api) example uses no credentials and returns `applyUrl`. |
| Lever | Read jobs (public GET). Apply in the browser. | Low for reading | [Lever Postings API](https://github.com/lever/postings-api): “all job postings in the published state are publicly viewable”; the application POST needs the employer’s API key. |
| Workday | Apply in the browser only. Each employer’s site is separate; creating the account and clicking its verification email are yours. | Medium (logins, verification email) | Workday’s [Candidate Profile](https://blog.workday.com/en-us/workday-candidate-profile.html) is expected in early 2027. Workday’s [career site admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html) lets employers require a Candidate Home Account or a candidate verification email. |
| SmartRecruiters | Apply in the browser only; no board reader. | Unknown: candidate terms not read | Its [Posting API](https://developers.smartrecruiters.com/docs/posting-api) “supports both API Key and OAuth 2.0 Client Credentials authentication”, so it is not open to applicants. |
| iCIMS, Taleo, SuccessFactors, custom pages | Apply in the browser only, with the generic filler and its stricter read-back. No board reader. | Unknown: candidate terms not read | None found from here. Treated as unverified until each is tried in Phase 3. |

What I saw testing the Indeed MCP today: searching “golang developer” and “senior golang engineer” with location “remote” returned no results, while “software engineer” in Charlotte, NC returned 10 jobs, each with job type (Full-time, Contract, Permanent) and posted pay. So remote filtering through this tool is unreliable from two tries; the tool should also pull from ATS boards of companies you pick.

## Running on Claude Pro without an API key

Pro can run this through Claude Code on your own machine; how many applications per day it supports is not published and has to be measured.

- **Headless and SDK use draw on Pro.** Anthropic’s support article [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan) (dated October 30, 2026) says “Claude Agent SDK, `claude -p`, and third-party app usage still draw from your subscription limits.”
- **But only for your own use.** The Claude Code [Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance) page says OAuth sign-in supports “ordinary use of Claude Code and other native Anthropic applications”, that developers building products should use API keys, and that “Advertised usage limits for Pro, Max, and Ultra plans assume ordinary, individual usage.” A website or hosted service for others would need an API key.
- **The general rule.** Anthropic’s [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) (effective October 8, 2025), section 3 item 7, bar automated access “Except when you are accessing our Services via an Anthropic API Key or where we otherwise explicitly permit it”. Claude Code and `claude -p` on a subscription are the explicit permission.
- **Limits.** [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan) says Pro has “a five-hour session limit and a weekly limit”, shared with Claude chat, and gives no numbers. `/status` shows what is left. When you hit a limit you wait, buy usage credits, or upgrade.
- **Claude in Chrome is on Pro.** [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome) lists Pro as eligible, requires `/login` sign-in (not an API key or `setup-token`), runs “in a visible Chrome window in real time”, and “When Claude encounters a login page or CAPTCHA, it pauses and asks you to handle it manually.” It can upload files up to 10 MB and record GIFs.

Not verified: whether `claude -p` can drive Chrome. The [Chrome docs](https://code.claude.com/docs/en/chrome) describe interactive sessions and do not say either way. The design does not need it: scheduled `claude -p` runs do search, vetting and review sessions, which use no browser, and every fill runs in an interactive `claude --chrome` session that you watch. Phase 0 test T4 records the answer.

Inferred, not measured: a full application (read posting, tailor, verify, fill a multi-page form with screenshots) is a long agent turn. Expect single digits per five-hour window on Pro rather than dozens. Phase 0 measures this with `/status` before you build more.

## Filters, vetting and review gates

Six gates run in order; you touch two of them.

1. **Your criteria (asked once, edited any time).** The tool asks for and stores in `profile.yaml`: minimum base salary and minimum hourly rate, full-time and/or contract, remote and/or named cities with a commute radius, target titles and stack, and deal-breakers. Nothing runs until this file exists.
2. **Hard filter (Go, no model).** Drops jobs whose posted pay is below your floor, whose type or location does not match, or that you already applied to. Jobs with no posted pay are kept but flagged “pay unknown”, since the Indeed results today often show N/A.
3. **Employer vetting.** For each company the tool calls Indeed’s company data and records employee ratings, “recommend to a friend”, CEO approval and the average salary for the title. Example from today: Stripe, Senior Software Engineer, US average $207,635 over 18 reports, 10 of 25 would recommend to a friend. Red flags: posted pay below Indeed’s average for the title, low recommend share, ratings missing, staffing agency as the poster (signals contract or pass-through), and a job reposted for months. Each job gets a short vetting card with the company page link and a Glassdoor search link for you to check by hand.
4. **Resume and cover letter review session.** Your resume becomes a fact bank: every true bullet, date, title and skill with an ID. Tailoring may only choose, order and reword facts from the bank. The Go helper then checks that every line maps to a fact ID, no bullet repeats, no skill appears that is not in the bank, and the page count stays at your limit. Then the reviewer agent reads it as a critic for exaggeration, duplication and over-engineering and returns comments, the tailor revises, and the check and review run again. The session repeats until the reviewer returns no blocking comments and the Go check passes. Cover letters go through the same session with their own writer agent and the same reviewer. One guard, not a cap: if the same comment comes back three rounds running, or the two agents keep undoing each other, the session stops and shows you the disagreement, so a stuck loop cannot burn your Pro usage.
5. **Your quick review (gate 1).** One card per job: fit score, vetting card, salary versus your floor, and a diff of the resume against your master. You either approve, skip, or type a free-text instruction (for example “lead with the Go work, drop the SQL Server line”). Your instruction goes back into the same review session, which loops until it is ready again, and returns to you. This repeats until you say approved; nothing reaches the form filler before that. Batch these so one sitting covers a day’s jobs.
6. **Fill, read back, stop (gate 2).** Claude in Chrome opens the employer’s apply page in your Chrome, uploads the approved resume, and fills fields from your profile. After each page it reads every field back from the page and writes a log: field label, value it meant to enter, value actually in the field, plus a screenshot. Any mismatch stops the run. It never presses Submit; you check the log against the screen and press Submit yourself.

Fields the tool leaves for you, every time: EEO and demographic questions, disability and veteran status, work authorization and sponsorship, “I certify this is true” boxes, signatures, background-check consent, and any new-account sign-up. These are your own statements, and a wrong automated answer can void an application. They are highlighted in the log so they take seconds.

Glassdoor stays a manual check. Having Claude in Chrome read Glassdoor for you fits the wording the third-party copy of its terms quotes (see the sources table), so no agent opens Glassdoor. Each vetting card carries a Glassdoor search link for the company; you open it in your review sitting and can paste a line of notes, which the card keeps. Indeed company data stays the automated source. Glassdoor’s own terms page did not load from here, so read it yourself before relying on this.

## Ban and account risk

No design can promise you will never be flagged, rejected or banned. Sites set and change their own rules, and none of them publishes what its bot detection looks for. The design stays inside the rules that are published and acts like one careful person.

| Where | Risk | What the design does | What remains |
| --- | --- | --- | --- |
| Indeed | Account disabled for automating Indeed Apply (in its terms) | Uses only Indeed’s own MCP; never opens Indeed Apply | Low |
| LinkedIn | Account restriction (terms not read from here) | Never opens linkedin.com | None from the tool |
| Glassdoor | Terms bar automated gathering (third-party copy) | Manual link on the vetting card only | None from the tool |
| Employer careers sites | Rejection, a fraud flag, or a block on your email or IP; Greenhouse documents all three | Your real Chrome, home connection and true details; one application at a time; a daily cap and a pause between fills, both set in `profile.yaml`; no second application to the same job; a fact-bank resume with no invented claims; you press Submit | An employer can still flag or reject you. No ATS bot-detection rules were found or verified. |
| Login pages and CAPTCHAs | Being treated as a bot | Claude in Chrome pauses at login pages and CAPTCHAs and hands them to you, per the [Chrome docs](https://code.claude.com/docs/en/chrome). The tool never tries to solve or get around a check. | A site that keeps challenging you is marked blocked and left to you |
| Anthropic and your Pro plan | Usage outside “ordinary, individual usage” | A personal tool on your machine, signed in with `/login`; bulk work runs in Go, not the model; daily cap | Anthropic publishes no line where heavy personal automation stops counting as ordinary. Inferred, not verified. |
| Claude in Chrome | It can step in on sites it judges high risk, per [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome) | Treated as a stop, never worked around | You finish that application by hand |

The daily cap defaults to 10 applications and the pause to 10 minutes. Both are design choices, not safe numbers any site published. `CLAUDE.md` also bars: solving or bypassing a CAPTCHA, creating accounts, running fills in parallel tabs, using a second account, VPN or another network to get past a block, and continuing on any page that warns about automated activity.

## Architecture: your multi-agent skill, checked

Your design (research agent, resume agent, reviewer agent looping until they agree, your approval, then a form-filling agent) works in Claude Code as written, with four changes.

What the [subagents docs](https://code.claude.com/docs/en/sub-agents) confirm:

- Subagents are Markdown files in `.claude/agents/`, each with its own system prompt, tool list and `model`, and each runs in its own context window.
- They inherit the session’s MCP tools, so the research agent can use the Indeed MCP. Foreground subagents pass permission prompts through to you, and a server referenced by name shares the parent session’s connection. The docs do not name Claude in Chrome. Phase 0 test T2 checks that the form-filler subagent can drive it; if it cannot, the /apply skill fills forms in the main session and the other agents stay subagents.
- They can spawn subagents up to three levels deep, and a skill with `context: fork` runs inside a subagent.
- Their requests “count toward the same usage limits as your main conversation”, and each spends its own tokens.

The four changes:

1. **Run the tailor and reviewer as a review session, not a single pass.** They loop until the reviewer has no blocking comments, then you approve or send back an instruction that restarts the session. Each round re-reads the job post and fact bank in fresh contexts, so the stuck-loop guard in the gates section stops a loop that repeats itself.
2. **Put a deterministic check before the reviewer agent.** The Go helper catches invented skills, duplicates and length in milliseconds. The reviewer agent then judges only tone and over-engineering, which is the part a model is good at.
3. **Use cheaper models where judgment is light.** Set `model: haiku` on research and fit scoring, `sonnet` on tailoring and review. The table below gives each agent’s model.
4. **Run the form filler in the foreground.** It needs you for logins, CAPTCHAs and the fields you own, so it should not run as a background agent.

Model per agent. Each subagent file takes a `model` field (`haiku`, `sonnet`, `opus`), per the subagents docs.

| Agent | Work | Model | Why |
| --- | --- | --- | --- |
| job-researcher | Indeed MCP calls, ATS board reads, fit score | haiku | Structured reading and matching |
| employer-vetter | Indeed company data, red flags, vetting card with a Glassdoor link for you | haiku | Extraction and scoring, no writing |
| resume-tailor | Pick and reword facts for one job | sonnet | Writing quality matters |
| resume-reviewer | Tone and over-engineering critic | sonnet | Judgment, but a narrow brief |
| form-filler | Multi-page forms, read-back log | sonnet, opus if Workday fails | A wrong field costs the application |
| Go helper | Filter, dedupe, claim check, docx, tracker | none | Code, no usage |

No haiku agent uses the browser, since Glassdoor is manual. Only the form filler touches Chrome.

The layout:

```
SlopApply/                       Claude Code project (your Git repo)
  CLAUDE.md                      rules: never press Submit, never answer owned fields,
                                 never solve CAPTCHAs or create accounts, never /clear mid-fill
  profile.yaml                   salary floors, job types, remote or cities, deal-breakers,
                                 daily cap, pause between fills, per-company limit
  facts.yaml                     resume fact bank with IDs
  answers.yaml                   contact, links, start date, references, screening answers
  .claude/skills/apply/SKILL.md  entry point: /apply runs, /apply resume continues
  .claude/agents/
    job-researcher.md            Indeed MCP + ATS boards, fit score (haiku)
    employer-vetter.md           Indeed company data, red flags, vetting card (haiku)
    resume-tailor.md             picks and rewords facts only (sonnet)
    cover-letter-writer.md       cover letter from the same facts (sonnet)
    resume-reviewer.md           critic for resumes and cover letters (sonnet)
    form-filler.md               Claude in Chrome, field log, stops before Submit (sonnet)
  cmd/jobctl/                    Go helper: doctor, filter, dedupe, SQLite tracker and states,
                                 docx and pdf render, claim check, ATS board readers
  runs/<date>/<job>/             resume.docx, resume.pdf, cover letter, field-log.md,
                                 screenshots, GIF
  docs/                          design docs
```

Usage per application on Pro: not published. Inferred: four agents each loading the job post plus a loop of several rounds for both resume and cover letter make that step several times the cost of one pass. Phase 0 measures it.

## Data the forms need

Applications ask for more than a resume. The tool keeps the rest in `answers.yaml`, which you fill once and which grows as new questions appear.

- **Contact and links:** name, email, phone, city, LinkedIn, GitHub and portfolio URLs.
- **Logistics:** earliest start date or notice period, relocation, travel, time zone and hours.
- **Pay answer:** your expectation for each job type, taken from `profile.yaml`. The filler never enters a figure below your floor.
- **Experience and education:** years per skill and degrees, taken from `facts.yaml` so the form matches the resume.
- **References:** the people you choose, sent only on forms that ask for them.
- **Where you heard of the job:** filled from the job’s source in the tracker.
- **Screening questions:** question and approved answer pairs, matched on normalized question text. A question without an exact match is never guessed: the job waits for you, shows any close match for you to approve, and your answer joins the bank.
- **Files:** the approved resume and cover letter are rendered to both .docx and .pdf. The filler reads which file types the upload field accepts and attaches that one; Phase 0 test T8 checks this on Greenhouse, Ashby and Lever.

The fields you own (EEO, disability, veteran status, work authorization, sponsorship, attestations, signatures, background-check consent, new accounts) are never stored in `answers.yaml`.

## Job states and duplicates

The Go helper keeps one row per job in the tracker, and only it changes a job’s state, so any new session can pick up where the last one stopped.

*Diagram: A job reaches Submitted only after your approval and your press (job states · 10 states, 2 loops back)*

Your instruction sends a job back into the review session; a login, CAPTCHA or unknown question parks it in needs you until you act.

Duplicates are caught three ways before a job is shortlisted:

1. **Same job ID:** the ATS job or requisition ID, when the source gives one.
2. **Same apply link:** the employer’s apply URL with tracking parameters removed.
3. **Same company, title and location:** catches one job seen on Indeed and on the employer’s board. A near match is shown on the card as a possible duplicate instead of being dropped silently.

The tracker refuses a second fill of any job already submitted. An optional per-company limit in `profile.yaml` (off by default) caps how many roles you apply to at one employer in a set number of days.

## Failures and resuming

Every finished step is written to the tracker and `runs/<date>/<job>/` before the next starts, so a lost session loses at most the step in progress. `/apply resume` continues from the tracker.

| Failure | How the tool notices | What it does |
| --- | --- | --- |
| Pro session or weekly limit reached mid-run | Claude Code shows “Usage limit reached · wrapping up” and may finish the current step; on Pro that grace applies once per weekly period ([Pro plan article](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)) | The job keeps its state. You wait for the reset, or choose usage credits; the tool never buys them. Then `/apply resume`. |
| Session ends with a form half filled | Tracker shows the job as filling; the field log holds the last page | Exiting Claude Code or switching sessions closes the Chrome tab group only if it holds nothing but empty tabs, so the form stays open ([Chrome docs](https://code.claude.com/docs/en/chrome)). The next filler re-reads every field against the log and carries on; if the tab is gone it restarts the form. `/clear` closes open pages, so `CLAUDE.md` forbids it during a fill. |
| Chrome extension drops after idle time | “Receiving end does not exist” or “Browser extension is not connected” | The fill stops and asks you to run `/chrome` and choose Reconnect extension, then re-reads the page. |
| A page dialog blocks the browser | Browser commands stop responding | The fill stops; you dismiss the dialog and say continue. |
| Your Mac sleeps | “Connection lost while your computer was asleep” ([error reference](https://code.claude.com/docs/en/errors)) | Keep the Mac awake during a fill sitting; otherwise resume as above. |
| Network or server errors | Claude Code retries transient failures up to 10 times with backoff ([error reference](https://code.claude.com/docs/en/errors)) | If they persist, the job keeps its state for `/apply resume`. |
| Login, MFA, CAPTCHA, new account or verification email | The page shows it | The job moves to needs you, naming the step. You do it in the same tab and say continue. |
| Unknown screening question or a field that reads back wrong | Not in `answers.yaml`, or a log mismatch | The job moves to needs you with that one field. |
| Upload refused | Over 10 MB in one upload, or a file name the Chrome docs list as credential-like | Files are plain copies under `runs/`, named after the job, far under 10 MB. |
| Posting closed | The board no longer lists it, or the page says closed | The job moves to expired. |
| Review session stuck | Same blocking comment three rounds running, or edits undoing each other | The session stops and shows you the disagreement. |
| A subagent stops partway | The step is not marked done in the tracker | The skill resumes it, which keeps its history per the [subagents docs](https://code.claude.com/docs/en/sub-agents), or reruns the step from the tracker. |

## What it depends on

`jobctl doctor` checks each item at the start of `/apply` and names what is missing.

| Dependency | Needed for | If it is missing or drops |
| --- | --- | --- |
| Claude Code signed in with `/login` on your Pro plan | Everything | Nothing runs. With an API key or `setup-token`, Claude Code keeps Chrome off. |
| Pro usage left (`/status`) | Every agent step | Agent steps wait; Go steps still run. |
| Chrome or Edge running, Claude in Chrome extension 1.0.36 or later, signed in to the same Claude account and organization | Form filling | Fills stop; search, vetting and review sessions still run. |
| Chrome turned on for the session with `claude --chrome`, or as your default through `/chrome` | Form filling | A project’s own settings cannot turn it on, per the Chrome docs, so the repo cannot do it for you. |
| Network access to `bridge.claudeusercontent.com` | The Chrome connection | “No browsers are connected”. |
| Indeed MCP connector | Search and company data | Search uses only the ATS boards of companies you list; the vetting card says Indeed data is missing. |
| Go toolchain and the `jobctl` binary | Filter, dedupe, tracker, render, claim check | `/apply` refuses to start. |
| A PDF renderer, chosen in Phase 1 | PDF uploads | Only .docx is offered to the form. |
| `profile.yaml`, `facts.yaml`, `answers.yaml` | Gates 1, 4 and 6 | `/apply` stops and asks for the missing file. |
| Your email inbox | Verification links from employers | The job waits in needs you. |
| ATS board endpoints | Job discovery | That source is skipped and logged for the day. |

## Build plan

1. **Phase 0, spike (one weekend).** Install the Claude in Chrome extension, run `claude --chrome`, and run tests T1 to T10 below while you watch, recording `/status` before and after each fill. Exit: a measured cost per application and a recorded answer, with its fallback chosen, for every test.
2. **Phase 1, resume pipeline.** Turn `Justin-Clevenger-Resume.docx` into `facts.yaml`, build the docx and pdf renderer and the claim check in Go, write the tailor, cover-letter and reviewer agents, the review session with its stuck-loop guard, and your approve-or-instruct step. Fill `answers.yaml`. Exit: five tailored resumes and cover letters you approved, with no invented claims.
3. **Phase 2, search, vetting and tracker.** `profile.yaml` intake, Indeed MCP plus Greenhouse, Ashby and Lever board readers, hard filter, the three duplicate checks, Indeed company data vetting card with the Glassdoor link, the SQLite tracker with job states, `jobctl doctor`. Exit: a daily shortlist of vetted, de-duplicated jobs that meet your salary floor.
4. **Phase 3, form filling.** Form-filler agent with read-back field log, screenshots, the stop-before-Submit rule, daily cap and pause, needs-you hand-offs and `/apply resume`. Greenhouse and Ashby first, then Lever, then Workday, then SmartRecruiters, iCIMS, Taleo and SuccessFactors with the generic filler. Exit: ten applications filled to Submit with zero field mismatches, and one resumed after a deliberate mid-form stop.
5. **Phase 4, batching.** One review sitting per day: approve resumes in a batch, then let the filler work the queue while you watch and press Submit. Optional scheduled `claude -p` run for search, vetting and review sessions only. Later, lift the board readers and adapters into Callback.

Phase 0 tests and the fallback the build uses if a test fails:

| Test | What it checks | If it fails |
| --- | --- | --- |
| T1 | The main `claude --chrome` session fills one real Greenhouse application up to Submit | Stop the build: the browser route does not work for you |
| T2 | The form-filler subagent, in the foreground, can drive Chrome | `/apply` fills forms in the main session; the other agents stay subagents |
| T3 | `/status` before and after one full application gives its share of the five-hour limit | Lower the daily cap in `profile.yaml` to what fits one window |
| T4 | `claude -p --chrome` can drive Chrome | No change: scheduled runs never fill forms |
| T5 | Stopping mid-form, starting a new session and `/apply resume` continues with every field read back correctly | Resume restarts the form from the first page |
| T6 | `/chrome` Reconnect restores browser tools after an idle drop | The fill asks you to restart Chrome and Claude Code, then resumes |
| T7 | Lever’s public postings endpoint returns jobs for one company you choose | Lever jobs come only through Indeed or links you paste |
| T8 | The filler reads each upload field’s accepted file types on Greenhouse, Ashby and Lever | Upload the PDF by default and stop on any rejection |
| T9 | Indeed MCP returns remote jobs when “remote” is in the keywords instead of the location | Remote search uses ATS boards only; Indeed is searched by city |
| T10 | A pasted LinkedIn link is matched to the employer’s own posting by company and title | Unmatched LinkedIn jobs go to you to apply by hand |

## Sources

Pages opened on December 17, 2026, unless a cached copy date is noted.

- [Indeed Terms of Service](https://www.indeed.com/legal?hl=en) (copy from December 8, 2026)
- [Indeed MCP documentation](https://docs.indeed.com/mcp)
- [LinkedIn Prohibited software and extensions](https://www.linkedin.com/help/linkedin/answer/a1341387) (not readable from here)
- [LinkedIn User Agreement](https://www.linkedin.com/legal/user-agreement) (not readable from here)
- [Glassdoor Terms of Use](https://www.glassdoor.com/about/terms.htm) (did not load from here)
- [ConductAtlas copy of the Glassdoor Terms of Use](https://conductatlas.com/platform/glassdoor/glassdoor-terms-of-use/prohibition-on-scraping-and-commercial-use/), third-party
- [Greenhouse Job Board API](https://docs.greenhouse.io/job-board.html)
- [Greenhouse Fraud Detection and Spam Blocklist FAQ](https://support.greenhouse.io/hc/en-us/articles/45397232315035-Fraud-Detection-and-Spam-Blocklist-Security-Privacy-FAQ) (cached copy from November 27, 2026)
- [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api)
- [Lever Postings API](https://github.com/lever/postings-api) (cached copy from December 3, 2026)
- [Workday Candidate Profile announcement](https://blog.workday.com/en-us/workday-candidate-profile.html)
- [Workday career site setup, admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html)
- [SmartRecruiters Posting API](https://developers.smartrecruiters.com/docs/posting-api)
- [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan)
- [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)
- [Claude Code legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)
- [Anthropic Consumer Terms](https://www.anthropic.com/legal/consumer-terms)
- [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome)
- [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome)
- [Claude Code subagents](https://code.claude.com/docs/en/sub-agents)
- [Claude Code error reference](https://code.claude.com/docs/en/errors)
- [Does Glassdoor have an API? (jobspipe)](https://jobspipe.dev/blog/does-glassdoor-have-an-api), third-party, unverified
