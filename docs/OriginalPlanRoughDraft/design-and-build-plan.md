# Auto-apply job tool: design and build plan

Dec 17, 2026 · @Justin Clevenger

## Approach

Build it as a **local Claude Code project on your own computer**: a folder of Claude Code skills plus a small Go helper, driving your own visible Chrome through Claude in Chrome. The Go helper also serves a small page on your Mac where you say what you want, check the jobs to apply to, and approve each one.

The flow, in order: you fill in what you want, the tool searches, you check jobs in a list, and you press Apply. Then, one job at a time, it researches the job, tailors the resume and cover letter, runs the review session, asks for your final say, fills the form in Chrome while you watch, and waits for your approval before submitting. [The workflow](#the-workflow) defines each step.

Why this approach:

- **It runs on your Pro plan legally.** Anthropic’s docs say subscription sign-in is for ordinary, individual use of Claude Code; a hosted website or SaaS has to use API keys. A personal tool on your machine fits; Callback as a product for other people does not.
- **You see everything live.** Claude Code’s Chrome integration acts in a visible Chrome window in real time and can save screenshots and GIF recordings.
- **It respects the bans that matter.** Indeed’s terms prohibit bots on Indeed Apply, and Glassdoor’s terms, as a third-party copy quotes them, bar automated gathering. The tool uses Indeed only through its official MCP, never opens LinkedIn or Glassdoor itself, and applies only on the employer’s own careers page, one application at a time, submitting only with your approval unless you turn on auto-approve.
- **Deterministic parts stay out of the model.** The Go helper does filtering, de-duplication, the tracker database, resume rendering and the claim check, so Pro usage goes only to judgment work.

What it cannot be: fully hands-off, even with auto-approve on. Claude Code pauses at login pages and CAPTCHAs for you by design, attestations, work authorization and EEO answers are yours, and Pro publishes no hard usage numbers.

Build on Callback’s design (ATS adapters, review-before-send gate) but not its SaaS shape for now. Keep the adapters in a Go package you can lift into Callback later, where it would need its own API key.

## Job sources and what each allows

Indeed’s MCP and employer careers boards are usable; LinkedIn and Glassdoor are read by you, not by the tool.

| Source | What the tool may do | Ban risk | Evidence |
| --- | --- | --- | --- |
| Indeed MCP (connected here) | Search jobs, read job details, read your Indeed resume, read company ratings and salaries. It does not apply, and its links go to Indeed, not to the employer. | Low, it is Indeed’s own connector | [Indeed MCP docs](https://docs.indeed.com/mcp) list four tools: job search, job detail, get resume, get company data. No apply tool. |
| Indeed Apply (indeed.com) | Nothing automated. The tool looks for the same job on the employer’s own site, or leaves it for you to apply by hand. | High if automated | [Indeed Terms](https://www.indeed.com/legal?hl=en), section A.3 item 5: “Use of any automation, scripting, or bots to automate the Indeed Apply process ... outside of Indeed’s official vendors and tooling is prohibited.” Indeed “may disable any account”. |
| LinkedIn | Nothing automated; the tool never opens linkedin.com. You paste a LinkedIn job link, and the tool looks for the same job on the employer’s own careers board and applies there. No match means the job is yours to apply to by hand. | High if automated | LinkedIn publishes [Prohibited software and extensions](https://www.linkedin.com/help/linkedin/answer/a1341387) and a [User Agreement](https://www.linkedin.com/legal/user-agreement). LinkedIn blocks automated reading, so neither was read from here. The design does not depend on them, since it never touches LinkedIn. |
| Glassdoor | Nothing automated. The company research carries a Glassdoor search link; you read it before your final say and can paste a line of notes. | High if automated | Glassdoor’s own [Terms of Use](https://www.glassdoor.com/about/terms.htm) page would not load from here. A third-party copy on [ConductAtlas](https://conductatlas.com/platform/glassdoor/glassdoor-terms-of-use/prohibition-on-scraping-and-commercial-use/) (terms last updated May 5, 2026) quotes them as barring users to “collect, scrape, crawl, or otherwise gather information from the Services using automated means” and to “use any data mining, robots, spiders, or similar data gathering and extraction tools”. |
| Greenhouse | Read every open job of a company you list (public GET). Apply through the employer’s page in the browser. | Low for reading; an employer can flag or block an applicant | [Greenhouse Job Board API](https://docs.greenhouse.io/job-board.html): “Only the application submission endpoint” needs auth, and that key is the employer’s. Greenhouse’s [fraud detection FAQ](https://support.greenhouse.io/hc/en-us/articles/45397232315035-Fraud-Detection-and-Spam-Blocklist-Security-Privacy-FAQ) (updated January 13, 2026): employers can “automatically reject applications from user-specified email domains, email addresses, and/or IP addresses”, and a fraud report gives recruiters warning signals. It does not mention bot detection. |
| Ashby | Read jobs (public GET, includes an applyUrl). Apply in the browser. | Low for reading | [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api) example uses no credentials and returns `applyUrl`. |
| Lever | Read jobs (public GET). Apply in the browser. | Low for reading | [Lever Postings API](https://github.com/lever/postings-api): “all job postings in the published state are publicly viewable”; the application POST needs the employer’s API key. |
| Workday | Apply in the browser only. Each employer’s site is separate; creating the account and clicking its verification email are yours. | Medium (logins, verification email) | Workday’s [Candidate Profile](https://blog.workday.com/en-us/workday-candidate-profile.html) is expected in early 2027. Workday’s [career site admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html) lets employers require a Candidate Home Account or a candidate verification email. |
| SmartRecruiters | Apply in the browser only; no board reader. | Unknown: candidate terms not read | Its [Posting API](https://developers.smartrecruiters.com/docs/posting-api) “supports both API Key and OAuth 2.0 Client Credentials authentication”, so it is not open to applicants. |
| iCIMS, Taleo, SuccessFactors, custom pages | Apply in the browser only, with the generic filler and its stricter read-back. No board reader. | Unknown: candidate terms not read | None found from here. Treated as unverified until each is tried in Phase 3. |

What I saw testing the sources on December 17, 2026:

- **Indeed MCP, remote:** searching “golang developer” and “senior golang engineer” with location “remote” returned no results. Putting “remote” in the keywords with Charlotte, NC returned 10 jobs, mostly part-time “AI Trainer” gigs from one company. Remote filtering here is unreliable, and an exclude list is needed.
- **Indeed MCP, count:** each search that worked returned 10 jobs, and the tool has no paging or result-count option. More results means more searches (each title, city and job type).
- **Indeed MCP, fields:** results carry title, company, location, posted date, job type and pay. The full description takes a second call per job. The one job opened this way had no employer link, and its Indeed job ID looked like a per-session number, so neither can be relied on.
- **Greenhouse:** one board returned all 743 open jobs in one public call, with descriptions when asked. A job’s detail call also lists its application questions, so the tool can see them before it opens the form. Pay was empty on the job checked.
- **Ashby:** returns description, workplace type, employment type, apply link and pay when the employer publishes it.
- **Lever:** its public demo board returned description, workplace type, commitment, apply link and salary range.

No source returns a tech stack field; the tool extracts it from the description. The board readers need to know which companies to read, so they cover only companies you list, not every employer on that system.

## Running on Claude Pro without an API key

Pro can run this through Claude Code on your own machine; how many applications per day it supports is not published and has to be measured.

- **Headless and SDK use draw on Pro.** Anthropic’s support article [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan) (dated October 30, 2026) says “Claude Agent SDK, `claude -p`, and third-party app usage still draw from your subscription limits.”
- **But only for your own use.** The Claude Code [Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance) page says OAuth sign-in supports “ordinary use of Claude Code and other native Anthropic applications”, that developers building products should use API keys, and that “Advertised usage limits for Pro, Max, and Ultra plans assume ordinary, individual usage.” A website or hosted service for others would need an API key.
- **The general rule.** Anthropic’s [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) (effective October 8, 2025), section 3 item 7, bar automated access “Except when you are accessing our Services via an Anthropic API Key or where we otherwise explicitly permit it”. Claude Code and `claude -p` on a subscription are the explicit permission.
- **Limits.** [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan) says Pro has “a five-hour session limit and a weekly limit”, shared with Claude chat, and gives no numbers. `/status` shows what is left. When you hit a limit you wait, buy usage credits, or upgrade.
- **Claude in Chrome is on Pro.** [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome) lists Pro as eligible, requires `/login` sign-in (not an API key or `setup-token`), runs “in a visible Chrome window in real time”, and “When Claude encounters a login page or CAPTCHA, it pauses and asks you to handle it manually.” It can upload files up to 10 MB and record GIFs.

Not verified: whether `claude -p` can drive Chrome. The [Chrome docs](https://code.claude.com/docs/en/chrome) describe interactive sessions and do not say either way. The design does not need it: every fill runs in an interactive `claude --chrome` session that you watch, and the only optional scheduled run is search, which uses no browser. Phase 0 test T4 records the answer.

Inferred, not measured: a full application (read posting, tailor, verify, fill a multi-page form with screenshots) is a long agent turn. Expect single digits per five-hour window on Pro rather than dozens. Phase 0 measures this with `/status` before you build more.

## The workflow

`/apply` starts the Go helper’s page and opens it in your Chrome. You work from that page; Claude Code does the agent work behind it and must stay open. `/apply resume` picks up an unfinished run.

### 1. Say what you want

The first screen is a short form, filled in with your last answers. Saving writes `profile.yaml`, and you can change it any time.

| You are asked for | Notes |
| --- | --- |
| Job titles | One or more, plus words or companies to exclude |
| Target pay | Minimum salary and minimum hourly rate, kept separate |
| Engagement | Contract, direct hire, or both |
| Workplace | Remote, hybrid, office, or any mix |
| Location | Cities and commute distance, for hybrid and office |
| Tech stack and deal-breakers | Used to rank and flag jobs |
| Companies to watch | Whose Greenhouse, Ashby or Lever boards to read |

Titles, pay, engagement and workplace are required. Search does not start without them.

### 2. Search

1. The tool searches the Indeed MCP for each title and city, and reads the Greenhouse, Ashby and Lever boards of the companies you listed. You can also paste a job link, including a LinkedIn one, to add a job.
2. The Go helper removes duplicates, pulls the tech stack out of each description, and checks each job against your answers.
3. Jobs that fail your pay, engagement, workplace or location answers are held back, not lost. The page says how many and why, and a toggle shows them with the reason flagged. Jobs that do not state one of these stay in the list, marked unknown.
4. The rest are ranked by fit, and the top results are shown.

### 3. Pick from the checkbox list

Each job is one row with a checkbox. Nothing is checked for you.

| On the row | Detail |
| --- | --- |
| Title and company | With a link to the posting |
| Pay | As posted, against your minimum, or “pay unknown” |
| Engagement, workplace, location | Contract or direct hire; remote, hybrid or office |
| Tech stack | Your matches highlighted, gaps listed |
| Description | Short summary, full text when expanded |
| Fit score | With the main reason |
| How it would be applied to | The application system and its ban risk, or “by hand” |
| Warnings | Pay below your minimum, staffing agency, posted long ago or reposted, possible duplicate, already applied, low or missing company ratings |
| Questions it asks | Where the board publishes them (Greenhouse does), including any only you can answer |

A job marked **by hand** has no employer posting the tool could find, or can be applied to only through Indeed or LinkedIn. You can still check it: the tool prepares the resume and cover letter, and you send them yourself.

**Why a local page.** The list is a web page served by the Go helper on your own Mac. Ten jobs with descriptions, pay, stack and warnings do not fit well in a terminal, and Claude Code’s built-in question prompt holds only a few choices. The same page later shows the resume, the changes and the approve buttons. It needs no hosting or extra software, and Chrome has to be open anyway.

**How it connects.** The page writes your choices to the tracker. Claude Code runs `jobctl wait` in the background, which ends when you press a button, and that wakes the session (Phase 0 test T11). If it does not wake, you type “continue”.

**Keeping it private.** The page listens only on `127.0.0.1`, needs a random key made for each run, and refuses requests from other sites. Job descriptions are shown as plain text, and agents treat them as data, never as instructions.

### 4. How many results

`results.limit` is **10** by default. You can change it on the page or in `profile.yaml`, up to `all`, which shows everything the search returned. The page always says how many were found, for example “10 of 57”. A higher limit costs more Pro usage, since each Indeed job needs its own detail call. It does not raise the daily application cap, which is a separate setting.

### 5. Press Apply: one job at a time

Apply queues the checked jobs in the order shown. The first job goes all the way through to submitted, skipped or parked before the second one starts. For each job:

1. **Read the job.** Re-read the full description, confirm it is still open, and note what it asks for.
2. **Research the company and role.** Indeed company data (employee ratings, “recommend to a friend”, CEO approval, average salary for the title), the employer’s own site, and the red flags. A Glassdoor search link is included for you to open by hand.
3. **Tailor the resume.** Your resume is a fact bank: every true bullet, date, title and skill with an ID. Tailoring may only choose, order and reword facts from the bank.
4. **Write the cover letter.** The same fact bank, checks, reviewer and approval, with its own writer agent.
5. **Run the review session** on both documents:
   - The Go helper checks that every claim maps to a fact ID, nothing repeats, no skill appears that is not in the bank, and the length stays within your limit.
   - The reviewer agent reads as a critic for exaggeration, duplication and over-engineering, and returns comments.
   - The writer revises, and both checks run again until the Go check passes and the reviewer has no blocking comments.
   - One guard, not a cap: if the same comment comes back three rounds running, or the agents keep undoing each other, the session stops and shows you the disagreement.

### 6. Your final say on the documents

The page shows the finished resume and cover letter, what changed from your master resume, the company research, and pay against your minimum. You can:

- **Approve**, and Chrome opens.
- **Send a fix**, in your own words (for example “lead with the Go work, drop the SQL Server line”). It goes back into the same review session and returns to you when it is ready again, as many times as you want.
- **Skip** the job.

Each document is approved separately, and a fix to one does not reopen the other.

### 7. Chrome fills the application on your screen

Claude in Chrome opens the employer’s apply page in your visible Chrome, uploads the approved files, and fills the fields from `answers.yaml` and `facts.yaml`. After each page it reads every field back and logs the label, the value it meant to enter and the value actually there, plus a screenshot. Any mismatch stops the fill.

These fields are always yours, in every mode: EEO and demographic questions, disability and veteran status, work authorization and sponsorship, “I certify this is true” boxes, signatures, background-check consent, sign-ins, CAPTCHAs and new accounts. They are your own statements, and a wrong automated answer can void an application.

### 8. Submit

Two settings control where the tool waits for you. Both start at `need`, and the page always shows the current mode.

| Setting | `need` (default) | `auto` |
| --- | --- | --- |
| `approval.submit` | The fill stops on the last page. You check the form and the log, then press **Approve submit** and the tool presses Submit, or you press it yourself. | The tool presses Submit without asking, if every check below passes. |
| `approval.documents` | You give the final say in step 6. | Documents that pass the review session go straight to Chrome. |

They are separate so you can let submits run while still reading every resume. For a run that continues without stopping, set both to `auto`.

Before any Submit, in either mode, the filler must get a yes from `jobctl submit-gate`. It says yes only when:

- the approval is recorded, or that setting is `auto`
- every field read back correctly and no required field is empty
- you have answered the fields that are yours
- the files attached are the versions that passed review, and that you approved if approval is on
- the job was not already submitted, and the daily cap and pause allow it

Submit is pressed once. The tool then looks for the confirmation page and saves a screenshot. If it cannot tell whether the application went through, the job is marked unclear and is never retried on its own.

The gate is code, but the filler obeying it is an instruction to a model, not a lock on the button. That is one more reason to watch, and to start with `need`.

**When a job needs you.** With `approval.submit` on `need`, the queue waits for you, and **Park it** moves on. On `auto`, the job is parked with its tab left open and the next job starts. You finish parked jobs at the end.

**What auto still cannot skip.** Claude in Chrome asks for your permission before entering potentially sensitive information, whatever mode it is in, and is not allowed to create accounts ([permissions guide](https://support.claude.com/en/articles/12902446-claude-in-chrome-permissions-guide)). Many applications also ask for work authorization: the Stripe posting checked on Greenhouse requires both that and a sponsorship answer. Expect auto runs to park many jobs for a quick answer from you.

### Settings

```yaml
# profile.yaml
search:
  titles: []
  pay: { salary_min: null, hourly_min: null }
  engagement: []        # contract, direct_hire
  workplace: []         # remote, hybrid, office
  locations: []         # city and commute distance
  stack: []
  deal_breakers: []
  companies: []         # boards to read
  exclude: []           # companies or words to leave out
results:
  limit: 10             # a number, or all
approval:
  documents: need       # need or auto
  submit: need          # need or auto
pace:
  daily_cap: 10
  pause_minutes: 10
  per_company: off
```

## Ban and account risk

No design can promise you will never be flagged, rejected or banned. Sites set and change their own rules, and none of them publishes what its bot detection looks for. The design stays inside the rules that are published and acts like one careful person.

| Where | Risk | What the design does | What remains |
| --- | --- | --- | --- |
| Indeed | Account disabled for automating Indeed Apply (in its terms) | Uses only Indeed’s own MCP; never opens Indeed Apply | Low |
| LinkedIn | Account restriction (terms not read from here) | Never opens linkedin.com | None from the tool |
| Glassdoor | Terms bar automated gathering (third-party copy) | Manual link in the company research only | None from the tool |
| Employer careers sites | Rejection, a fraud flag, or a block on your email or IP; Greenhouse documents all three | Your real Chrome, home connection and true details; one application at a time; a daily cap and a pause between submits, both set in `profile.yaml`; no second application to the same job; a fact-bank resume with no invented claims; your approval before each submit by default | An employer can still flag or reject you. No ATS bot-detection rules were found or verified, and individual employers’ site terms were not read. Auto-approve raises this risk (below). |
| Login pages and CAPTCHAs | Being treated as a bot | Claude in Chrome pauses at login pages and CAPTCHAs and hands them to you in every mode, per the [Chrome docs](https://code.claude.com/docs/en/chrome). The tool never tries to solve or get around a check. | A site that keeps challenging you is marked blocked and left to you |
| Anthropic and your Pro plan | Usage outside “ordinary, individual usage” | A personal tool on your machine, signed in with `/login`; bulk work runs in Go, not the model; daily cap | Anthropic publishes no line where heavy personal automation stops counting as ordinary. Inferred, not verified. |
| Claude in Chrome | It can step in on sites it judges high risk, per [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome) | Treated as a stop, never worked around | You finish that application by hand |

The daily cap defaults to 10 submitted applications and the pause to 10 minutes between submits. Time spent preparing the next job counts toward the pause. Both are design choices, not safe numbers any site published.

**What auto-approve changes.** Turning on `approval.submit: auto` raises the risk in these ways:

- **Nobody checks the last page.** A wrong answer that reads back as entered goes out under your name, and a submitted application usually cannot be taken back.
- **It looks more automated.** Submits come at a steadier pace with no human pause, which is the kind of pattern bot and spam checks may look for. Inferred; no site publishes its rules.
- **It is clearly automated submission.** A site whose terms bar automated applications has a stronger case against you when no person approved the submit. Check an employer’s terms if you care about that employer.
- **Volume is easier to reach.** More applications in less time raises the chance of a fraud flag, or a block on your email or IP, and uses Pro faster.

With `approval.documents: auto` as well, resumes you have not read go to employers. The daily cap, the pause, the submit checks and the fields that are yours stay on in auto. Indeed Apply, LinkedIn and Glassdoor stay off limits in every mode. Use `need` until the form filling has proven itself in Phase 3.

`CLAUDE.md` also bars: solving or bypassing a CAPTCHA, creating accounts, running fills in parallel tabs, using a second account, VPN or another network to get past a block, turning off Claude’s own permission checks to keep a run moving, and continuing on any page that warns about automated activity.

## Architecture: your multi-agent skill, checked

Your design (research agent, resume agent, reviewer agent looping until they agree, your approval, then a form-filling agent) works in Claude Code as written, with four changes.

What the [subagents docs](https://code.claude.com/docs/en/sub-agents) confirm:

- Subagents are Markdown files in `.claude/agents/`, each with its own system prompt, tool list and `model`, and each runs in its own context window.
- They inherit the session’s MCP tools, so the research agent can use the Indeed MCP. Foreground subagents pass permission prompts through to you, and a server referenced by name shares the parent session’s connection. The docs do not name Claude in Chrome. Phase 0 test T2 checks that the form-filler subagent can drive it; if it cannot, the /apply skill fills forms in the main session and the other agents stay subagents.
- They can spawn subagents up to three levels deep, and a skill with `context: fork` runs inside a subagent.
- Their requests “count toward the same usage limits as your main conversation”, and each spends its own tokens.

The four changes:

1. **Run the writers and reviewer as a review session, not a single pass.** They loop until the reviewer has no blocking comments, then you approve or send back a fix that restarts the session. Each round re-reads the job post and fact bank in fresh contexts, so the stuck-loop guard in the workflow stops a loop that repeats itself.
2. **Put a deterministic check before the reviewer agent.** The Go helper catches invented skills, duplicates and length in milliseconds. The reviewer agent then judges only tone and over-engineering, which is the part a model is good at.
3. **Use cheaper models where judgment is light.** Set `model: haiku` on research and fit scoring, `sonnet` on tailoring and review. The table below gives each agent’s model.
4. **Run the form filler in the foreground.** It needs you for logins, CAPTCHAs and the fields you own, so it should not run as a background agent.

Model per agent. Each subagent file takes a `model` field (`haiku`, `sonnet`, `opus`), per the subagents docs.

| Agent | Work | Model | Why |
| --- | --- | --- | --- |
| job-researcher | Indeed MCP searches and job details, fit score, finding the employer’s own posting | haiku | Structured reading and matching |
| employer-vetter | After Apply: Indeed company data, the employer’s site, red flags, Glassdoor link for you | haiku | Extraction and scoring, no writing |
| resume-tailor | Pick and reword facts for one job | sonnet | Writing quality matters |
| cover-letter-writer | Cover letter for one job from the same facts | sonnet | Writing quality matters |
| resume-reviewer | Tone and over-engineering critic | sonnet | Judgment, but a narrow brief |
| form-filler | Multi-page forms, read-back log | sonnet, opus if Workday fails | A wrong field costs the application |
| Go helper | Local page, board readers, filter, dedupe, tech stack, claim check, docx and pdf, tracker, submit gate | none | Code, no usage |

No haiku agent uses the browser, since Glassdoor is manual. Only the form filler touches Chrome.

The layout:

```
SlopApply/                       Claude Code project (your Git repo)
  CLAUDE.md                      rules: never press Submit without a yes from submit-gate,
                                 never answer the fields that are yours, never solve CAPTCHAs
                                 or create accounts, never /clear mid-fill
  profile.yaml                   search answers, results limit, approval modes, pace
  facts.yaml                     resume fact bank with IDs
  answers.yaml                   contact, links, start date, references, screening answers
  .claude/skills/apply/SKILL.md  entry point: /apply runs, /apply resume continues
  .claude/agents/
    job-researcher.md            Indeed MCP, fit score, employer posting match (haiku)
    employer-vetter.md           company research and red flags (haiku)
    resume-tailor.md             picks and rewords facts only (sonnet)
    cover-letter-writer.md       cover letter from the same facts (sonnet)
    resume-reviewer.md           critic for resumes and cover letters (sonnet)
    form-filler.md               Claude in Chrome, field log, submit gate (sonnet)
  cmd/jobctl/                    Go helper commands: doctor, serve, wait, search, submit-gate
  internal/
    web/                         the local page: intake, job list, approvals, progress
    boards/                      Greenhouse, Ashby and Lever readers
    tracker/                     SQLite jobs, states, approvals, duplicates
    documents/                   docx and pdf render, claim check
  runs/<date>/<job>/             resume and cover letter (.docx, .pdf), research, field-log.md,
                                 screenshots, GIF
  docs/                          design docs
```

`runs/`, the tracker database, `profile.yaml`, `facts.yaml` and `answers.yaml` hold your personal details, so they go in `.gitignore`. The repo keeps blank example copies.

Usage per application on Pro: not published. Inferred: four agents each loading the job post plus a loop of several rounds for both resume and cover letter make that step several times the cost of one pass. Phase 0 measures it.

## Data the forms need

Applications ask for more than a resume. The tool keeps the rest in `answers.yaml`, which you fill once and which grows as new questions appear.

- **Contact and links:** name, email, phone, city, LinkedIn, GitHub and portfolio URLs.
- **Logistics:** earliest start date or notice period, relocation, travel, time zone and hours.
- **Pay answer:** your expectation for each job type, taken from `profile.yaml`. The filler never enters a figure below your minimum.
- **Experience and education:** years per skill and degrees, taken from `facts.yaml` so the form matches the resume.
- **References:** the people you choose, sent only on forms that ask for them.
- **Where you heard of the job:** filled from the job’s source in the tracker.
- **Screening questions:** question and approved answer pairs, matched on normalized question text. A question without an exact match is never guessed: the job moves to needs you, shows any close match for you to approve, and your answer joins the bank. Where the board publishes its questions, unknown ones are shown with the final documents, before Chrome opens.
- **Files:** the approved resume and cover letter are rendered to both .docx and .pdf. The filler reads which file types the upload field accepts and attaches that one; Phase 0 test T8 checks this on Greenhouse, Ashby and Lever.

The fields you own (EEO, disability, veteran status, work authorization, sponsorship, attestations, signatures, background-check consent, new accounts) are never stored in `answers.yaml`.

## Job states and duplicates

The Go helper keeps one row per job in the tracker, and only it changes a job’s state, so any new session can pick up where the last one stopped.

```mermaid
stateDiagram-v2
    state "Held back" as HeldBack
    state "In review" as InReview
    state "Final approval" as FinalApproval
    state "Submit gate" as SubmitGate
    state "Needs you" as NeedsYou
    state "By hand" as ByHand
    state "Submit unclear" as Unclear

    [*] --> Found
    Found --> HeldBack: fails your answers
    HeldBack --> Listed: you show it
    Found --> Listed: passes
    Listed --> Queued: you check it and press Apply
    Queued --> Researching: its turn
    Researching --> InReview: documents drafted
    InReview --> InReview: reviewer comments
    InReview --> FinalApproval: agents agree
    InReview --> NeedsYou: loop is stuck
    FinalApproval --> InReview: you send a fix
    FinalApproval --> Filling: you approve, or auto
    FinalApproval --> ByHand: no employer form
    FinalApproval --> Skipped: you skip
    Filling --> SubmitGate: form complete
    Filling --> NeedsYou: login, CAPTCHA, your fields, mismatch
    NeedsYou --> InReview: you settle the review
    NeedsYou --> Filling: you act and continue
    NeedsYou --> Skipped: you skip
    SubmitGate --> Filling: you ask for a change
    SubmitGate --> Skipped: you skip
    SubmitGate --> Submitted: you approve, or auto
    SubmitGate --> NeedsYou: a check fails
    SubmitGate --> Unclear: no confirmation seen
    Unclear --> Submitted: you confirm it went through
    Unclear --> Filling: you confirm it did not
    ByHand --> Submitted: you say you applied
    Submitted --> [*]
    Skipped --> [*]
```

To keep the diagram readable, it leaves out one state: a job moves to **Expired** from any state before Submitted if the posting closes. Only one job at a time is between Researching and Submit gate. Parked jobs wait in Needs you.

Duplicates are caught three ways before a job is listed:

1. **Same job ID:** the ATS job or requisition ID, when the source gives one. Indeed’s job IDs are not used, since they looked like per-session numbers.
2. **Same apply link:** the employer’s apply URL with tracking parameters removed.
3. **Same company, title and location:** catches one job seen on Indeed and on the employer’s board. A near match is shown on the row as a possible duplicate instead of being dropped silently.

The tracker refuses a second fill of any job already submitted. Jobs you skipped or already applied to are marked in later searches. An optional per-company limit in `profile.yaml` (off by default) caps how many roles you apply to at one employer in a set number of days.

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
| Login, MFA, CAPTCHA, new account or verification email | The page shows it | The job moves to needs you, naming the step. You do it in the same tab and press Continue. |
| Submit pressed but no confirmation seen | No confirmation page or message after Submit | The job is marked unclear and never retried on its own. You check the page or your email and say which it was. |
| The local page closes or its server stops | The page stops loading; `jobctl wait` ends with an error | Your choices are already in the tracker. `/apply resume` starts the page again. |
| Claude Code closed while the page is open | No agent has checked in with the tracker | The page says Claude Code is not running and to start `/apply resume`. Button presses are kept. |
| Search finds nothing, or a source fails | Empty result or error from that source | The page says which sources failed and which answers held jobs back, so you can loosen them. |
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
| Chrome or Edge running, Claude in Chrome extension 1.0.36 or later, signed in to the same Claude account and organization | Form filling | Fills stop; search, research and review sessions still run. |
| Chrome turned on for the session with `claude --chrome`, or as your default through `/chrome` | Form filling | A project’s own settings cannot turn it on, per the Chrome docs, so the repo cannot do it for you. |
| Network access to `bridge.claudeusercontent.com` | The Chrome connection | “No browsers are connected”. |
| Indeed MCP connector | Search and company data | Search uses only the ATS boards of companies you list; the research says Indeed data is missing. |
| Go toolchain and the `jobctl` binary | Local page, filter, dedupe, tracker, render, claim check, submit gate | `/apply` refuses to start. |
| A free port on `127.0.0.1` | The local page | `jobctl serve` picks another port. |
| The Claude Code session staying open | All agent work after a button press | The page says so; `/apply resume` carries on. |
| A PDF renderer, chosen in Phase 1 | PDF uploads | Only .docx is offered to the form. |
| `profile.yaml`, `facts.yaml`, `answers.yaml` | Search, documents and form filling | A missing `profile.yaml` opens the intake form; `/apply` stops and asks for the other two. |
| Your email inbox | Verification links from employers | The job waits in needs you. |
| ATS board endpoints | Job discovery | That source is skipped and logged for the day. |

## Build plan

1. **Phase 0, spike (one weekend).** Install the Claude in Chrome extension, run `claude --chrome`, and run tests T1 to T14 below while you watch, recording `/status` before and after each fill. Exit: a measured cost per application and a recorded answer, with its fallback chosen, for every test.
2. **Phase 1, resume pipeline.** Turn `Justin-Clevenger-Resume.docx` into `facts.yaml`, build the docx and pdf renderer and the claim check in Go, write the tailor, cover-letter and reviewer agents, the review session with its stuck-loop guard, and your approve-or-instruct step. Fill `answers.yaml`. Exit: five tailored resumes and cover letters you approved, with no invented claims.
3. **Phase 2, intake, search and the checkbox list.** The local page with the intake form, checkbox list and Apply button; Indeed MCP plus Greenhouse, Ashby and Lever board readers; filter, tech stack extraction, the three duplicate checks, the results limit; the SQLite tracker with job states; `jobctl doctor`. Move the Phase 1 final approval onto the page, and run the queue one job at a time up to that point. Exit: from your answers, a list of 10 jobs with pay, stack and warnings, and three checked jobs taken one after another to your final approval.
4. **Phase 3, form filling.** Form-filler agent with read-back field log, screenshots, the submit gate in `need` mode, daily cap and pause, needs-you hand-offs, parking and `/apply resume`. Greenhouse and Ashby first, then Lever, then Workday, then SmartRecruiters, iCIMS, Taleo and SuccessFactors with the generic filler. Exit: ten applications submitted with your approval and zero field mismatches, and one resumed after a deliberate mid-form stop.
5. **Phase 4, auto-approve and scale.** Turn on the two `auto` settings, first for submits only, and watch the first runs. Raise the results limit. Optional scheduled `claude -p` run for search only, so a fresh list is waiting. Exit: a run of five jobs in auto where every submit passed the gate and every job that needed you was parked correctly. Later, lift the board readers and adapters into Callback.

Phase 0 tests and the fallback the build uses if a test fails:

| Test | What it checks | If it fails |
| --- | --- | --- |
| T1 | The main `claude --chrome` session fills one real Greenhouse application up to Submit | Stop the build: the browser route does not work for you |
| T2 | The form-filler subagent, in the foreground, can drive Chrome | `/apply` fills forms in the main session; the other agents stay subagents |
| T3 | `/status` before and after one full application gives its share of the five-hour limit | Lower the daily cap in `profile.yaml` to what fits one window |
| T4 | `claude -p --chrome` can drive Chrome | No change: scheduled runs never fill forms |
| T5 | Stopping mid-form, starting a new session and `/apply resume` continues with every field read back correctly | Resume restarts the form from the first page |
| T6 | `/chrome` Reconnect restores browser tools after an idle drop | The fill asks you to restart Chrome and Claude Code, then resumes |
| T7 | Lever’s public postings endpoint returns jobs for one company you choose (its demo board already worked) | Lever jobs come only through Indeed or links you paste |
| T8 | The filler reads each upload field’s accepted file types on Greenhouse, Ashby and Lever | Upload the PDF by default and stop on any rejection |
| T9 | Indeed MCP returns useful remote jobs for your titles with “remote” in the keywords and an exclude list (one try returned mostly part-time gigs) | Remote search uses ATS boards only; Indeed is searched by city |
| T10 | Jobs from Indeed and pasted LinkedIn links are matched to the employer’s own posting by company and title; record the share that match | Unmatched jobs are marked by hand: documents prepared, you apply |
| T11 | Pressing a button on the local page ends `jobctl wait` and wakes the Claude Code session, including after an hour idle | You type “continue” in Claude Code after pressing Apply or Approve |
| T12 | After your recorded approval, Claude in Chrome presses Submit on a real application you want to send | You press Submit yourself, and `approval.submit: auto` is dropped |
| T13 | How often Claude in Chrome asks permission while entering name, email, phone and address | You answer its prompts as it fills; auto runs wait on them too |
| T14 | With `approval.submit: auto`, a job that needs you is parked with its tab open and the next job starts | Auto runs stop at the first job that needs you |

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
- Live calls to the Indeed MCP and the public Greenhouse (Stripe), Ashby (Ashby) and Lever (demo) job boards
- [Workday Candidate Profile announcement](https://blog.workday.com/en-us/workday-candidate-profile.html)
- [Workday career site setup, admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html)
- [SmartRecruiters Posting API](https://developers.smartrecruiters.com/docs/posting-api)
- [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan)
- [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)
- [Claude Code legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)
- [Anthropic Consumer Terms](https://www.anthropic.com/legal/consumer-terms)
- [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome)
- [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome)
- [Claude in Chrome permissions guide](https://support.claude.com/en/articles/12902446-claude-in-chrome-permissions-guide)
- [Claude Code subagents](https://code.claude.com/docs/en/sub-agents)
- [Claude Code error reference](https://code.claude.com/docs/en/errors)
- [Does Glassdoor have an API? (jobspipe)](https://jobspipe.dev/blog/does-glassdoor-have-an-api), third-party, unverified
