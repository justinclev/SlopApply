# Auto-apply job tool: design and build plan

Dec 17, 2026 · @Justin Clevenger

Revised December 17, 2026 with everything agreed in two rounds of review with Codex. The findings, replies and decisions are in [codex-design-audit.md](codex-design-audit.md).

## Approach

Build it as a **local Claude Code project on your own computer**: a folder of Claude Code skills plus a small Go helper, driving your own visible Chrome through Claude in Chrome. The Go helper also serves a small page on your Mac where you say what you want, check the jobs to apply to, and approve each one.

The flow, in order: you fill in what you want, the tool searches, you check jobs in a list, and you press Apply. Then, one job at a time, it researches the job, tailors the resume and cover letter, runs the review session, asks for your final say on one application packet, fills the form in Chrome while you watch, and waits for your approval before submitting. [The workflow](#the-workflow) defines each step.

Why this approach:

- **It fits Pro’s published terms for personal use.** Anthropic’s docs say subscription sign-in is for ordinary, individual use of Claude Code; a hosted website or SaaS has to use API keys. A personal tool on your machine fits that description; Callback as a product for other people does not. Anthropic publishes no line where heavy personal automation stops counting as ordinary.
- **You see everything live.** Claude Code’s Chrome integration acts in a visible Chrome window in real time and can save screenshots and GIF recordings.
- **It stays inside the published rules found so far.** Indeed’s terms prohibit bots on Indeed Apply, LinkedIn’s prohibited-software page bars AI agents that automate activity on its site, and Glassdoor’s own terms restrict deep-linking and, per Codex’s reading, automated gathering. The tool uses Indeed only through its official MCP, never opens LinkedIn, Glassdoor or Indeed Apply itself, and applies only on the employer’s own careers page, one application at a time. Submitting needs your approval unless you turn on auto submit, which is offered only on form types that passed the submit tests. These are the rules that were found and read; they are not a promise that no site will flag you.
- **The AI provider can be swapped.** Claude Code is the only provider built now, but everything Claude-specific lives in `.claude/` (skills and agent files). Agents reach the system only through `jobctl` commands with plain YAML or JSON in and out, and the Go code never names a model or provider. Adding ChatGPT later means writing its own prompt folder that calls the same commands; nothing in Go changes. (Decided December 17, 2026: keep it this simple, build no second provider now.)
- **Deterministic parts stay out of the model.** The Go helper does filtering, de-duplication, the tracker database, resume rendering and the claim check, so Pro usage goes only to judgment work.
- **It has to earn its build.** A pilot first measures whether it finds jobs worth applying to and saves you time, before the full build (see [Build plan](#build-plan)).

What it cannot be: fully hands-off, even with auto-approve on. Claude Code pauses at login pages and CAPTCHAs for you by design, attestations, work authorization and EEO answers are yours, and Pro publishes no hard usage numbers.

Build on Callback’s design (ATS adapters, review-before-send gate) but not its SaaS shape for now. Keep the adapters in a Go package you can lift into Callback later, where it would need its own API key.

## Job sources and what each allows

Discovery draws on several permitted inputs, and none of them is required on its own:

- **Employer boards**, read through their public data (Greenhouse, Ashby, Lever and SmartRecruiters), for the companies in one company registry built from the Companies to watch field.
- **The Indeed MCP**, which is optional. Search and import keep working without it, and the page shows each source’s health: working, failed, or hit its result ceiling.
- **Jobs you bring in yourself**: an employer link or details you enter, including jobs from LinkedIn job alerts, which arrive by email or app notification and which you paste in by hand (see [Add a job you found yourself](#add-a-job-you-found-yourself)).

LinkedIn and Glassdoor are manual-only: the tool never opens, reads or scrapes either site, and gives you links to open yourself. If another source later offers a documented, permitted integration, it is judged on how many relevant jobs it adds.

| Source | What the tool may do | Ban risk | Evidence |
| --- | --- | --- | --- |
| Indeed MCP (optional) | Search jobs, read job details, read your Indeed resume, read company ratings and salaries. It does not apply, and its links go to Indeed, not to the employer. | Low, it is Indeed’s own connector | [Indeed MCP docs](https://docs.indeed.com/mcp) list four tools: job search, job detail, get resume, get company data. No apply tool. Setup is documented only for Claude.ai and Claude Desktop, it “works only with Claude connectors”, and it is a beta. It worked in a Claude Code session in the Claude desktop app on December 17, 2026; the terminal CLI, a fresh sign-in, stable job IDs and background runs are untested (T17). |
| Indeed Apply (indeed.com) | Nothing automated. The tool looks for the same job on the employer’s own site, or leaves it for you to apply by hand. | High if automated | [Indeed Terms](https://www.indeed.com/legal?hl=en), section A.3 item 5: “Use of any automation, scripting, or bots to automate the Indeed Apply process ... outside of Indeed’s official vendors and tooling is prohibited.” Indeed “may disable any account”. |
| LinkedIn | Nothing automated; the tool never opens, reads or scrapes linkedin.com. Each job row has a LinkedIn search link for you to click. To add a job you found there, paste the employer’s own posting or apply link (see [Add a job you found yourself](#add-a-job-you-found-yourself)); a LinkedIn link is refused, never fetched. Without an employer link, you enter its title, company and location, and the tool looks for the same job on the employer’s own careers board. No match means the job is yours to apply to by hand. | High if automated | LinkedIn’s [Prohibited software and extensions](https://www.linkedin.com/help/linkedin/answer/a1341387) page, read December 17, 2026, bars “AI agents that copy data, modify the appearance of, or automate activity on LinkedIn’s website”. Its [User Agreement](https://www.linkedin.com/legal/user-agreement) was not read. |
| Glassdoor | Nothing automated; the tool never opens, reads or scrapes glassdoor.com. Each job row and the company research carry a link to Glassdoor’s home page, with the company name shown to copy; you can paste a line of notes. | High if automated | Glassdoor’s own [Terms of Use](https://www.glassdoor.com/about/terms/) (revised July 1, 2026) were read in a browser on December 17, 2026 by the coordinating Claude session and by Codex: §4.3 restricts deep-linking without Glassdoor’s permission, and Codex reads them as also restricting automated gathering. A third-party copy on [ConductAtlas](https://conductatlas.com/platform/glassdoor/glassdoor-terms-of-use/prohibition-on-scraping-and-commercial-use/) quotes users being barred to “collect, scrape, crawl, or otherwise gather information from the Services using automated means”. |
| Greenhouse | Read every open job of a company you list (public GET). Apply through the employer’s page in the browser. | Low for reading; an employer can flag or block an applicant | [Greenhouse Job Board API](https://docs.greenhouse.io/job-board.html): “Only the application submission endpoint” needs auth, and that key is the employer’s. Greenhouse’s [fraud detection FAQ](https://support.greenhouse.io/hc/en-us/articles/45397232315035-Fraud-Detection-and-Spam-Blocklist-Security-Privacy-FAQ) (updated January 13, 2026): employers can “automatically reject applications from user-specified email domains, email addresses, and/or IP addresses”, and a fraud report gives recruiters warning signals. It does not mention bot detection. |
| Ashby | Read jobs (public GET, includes an applyUrl). Apply in the browser. | Low for reading | [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api) example uses no credentials and returns `applyUrl`. |
| Lever | Read jobs (public GET). Apply in the browser. | Low for reading | [Lever Postings API](https://github.com/lever/postings-api): “all job postings in the published state are publicly viewable”; the application POST needs the employer’s API key. |
| Workday | Apply in the browser only. Each employer’s site is separate; creating the account and clicking its verification email are yours. | Medium (logins, verification email) | Workday’s [Candidate Profile](https://blog.workday.com/en-us/workday-candidate-profile.html) is expected in early 2027. Workday’s [career site admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html) lets employers require a Candidate Home Account or a candidate verification email. |
| SmartRecruiters | Read a company’s open postings (public GET, with `offset` and `limit` paging). Apply in the browser only. | Low for reading; applying unknown: candidate terms not read | The [customer API overview](https://developers.smartrecruiters.com/docs/customer-overview) lists unauthenticated public posting endpoints, and a live unauthenticated GET of `/v1/companies/smartrecruiters/postings` returned HTTP 200 on December 17, 2026. Its separate [Posting API](https://developers.smartrecruiters.com/docs/posting-api) needs an API key or OAuth. Reading postings says nothing about the application workflow, which gets its own check in Phase 3. |
| iCIMS, Taleo, SuccessFactors, custom pages | Apply in the browser only, with the generic filler and its stricter read-back. No board reader. | Unknown: candidate terms not read | None found from here. Treated as unverified until each is tried in Phase 3. |

What I saw testing the sources on December 17, 2026:

- **Indeed MCP, remote:** searching “golang developer” and “senior golang engineer” with location “remote” returned no results. Putting “remote” in the keywords with Charlotte, NC returned 10 jobs, mostly part-time “AI Trainer” gigs from one company. Remote filtering here is unreliable, and an exclude list is needed.
- **Indeed MCP, count:** each search that worked returned 10 jobs, and the tool has no paging or result-count option. More results means more searches (each title, city and job type).
- **Indeed MCP, fields:** results carry title, company, location, posted date, job type and pay. The full description takes a second call per job. The one job opened this way had no employer link, and its Indeed job ID looked like a per-session number, so neither can be relied on.
- **Greenhouse:** one board returned all 743 open jobs in one public call, with descriptions when asked. A job’s detail call also lists its application questions, so the tool can see them before it opens the form. Pay was empty on the job checked. Each job carries a job-post `id`, an `internal_job_id` and a `requisition_id`.
- **Ashby:** returns description, workplace type, employment type, apply link and pay when the employer publishes it.
- **Lever:** its public demo board returned description, workplace type, commitment, apply link and salary range.
- **SmartRecruiters:** an unauthenticated call to one company’s public postings list returned HTTP 200 with a total count and posting fields (name, location, employment type, experience level). Paging and employer identifiers are still to be tested (T7).

No source returns a tech stack field; the tool extracts it from the description. The board readers need to know which companies to read, so they cover only companies in the registry, not every employer on that system.

## Running on Claude Pro without an API key

Pro can run this through Claude Code on your own machine; how many applications per day it supports is not published and has to be measured.

- **Headless and SDK use draw on Pro.** Anthropic’s support article [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan) (dated October 30, 2026) says “Claude Agent SDK, `claude -p`, and third-party app usage still draw from your subscription limits.”
- **But only for your own use.** The Claude Code [Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance) page says OAuth sign-in supports “ordinary use of Claude Code and other native Anthropic applications”, that developers building products should use API keys, and that “Advertised usage limits for Pro, Max, and Ultra plans assume ordinary, individual usage.” A website or hosted service for others would need an API key.
- **The general rule.** Anthropic’s [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) (effective October 8, 2025), section 3 item 7, bar automated access “Except when you are accessing our Services via an Anthropic API Key or where we otherwise explicitly permit it”. Claude Code and `claude -p` on a subscription are the explicit permission.
- **Limits.** [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan) says Pro has “a five-hour session limit and a weekly limit”, shared with Claude chat, and gives no numbers. Claude in Chrome counts against the same limits and, being more compute-intensive, uses more of them ([Claude in Chrome troubleshooting](https://support.claude.com/en/articles/12902405-claude-in-chrome-troubleshooting), Usage limits section). `/status` shows what is left. When you hit a limit you wait, buy usage credits, or upgrade.
- **Claude in Chrome is on Pro.** [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome) lists Pro as eligible, requires `/login` sign-in (not an API key or `setup-token`), runs “in a visible Chrome window in real time”, and “When Claude encounters a login page or CAPTCHA, it pauses and asks you to handle it manually.” It can upload files up to 10 MB and record GIFs.

Not verified: whether `claude -p` can drive Chrome. The [Chrome docs](https://code.claude.com/docs/en/chrome) describe interactive sessions and do not say either way. The design does not need it: every fill runs in an interactive `claude --chrome` session that you watch, and the only optional scheduled run is search, which uses no browser. Phase 0 test T4 records the answer.

Inferred, not measured: a full application (read posting, tailor, verify, fill a multi-page form with screenshots) is a long agent turn. Expect single digits per five-hour window on Pro rather than dozens. Phase 0 measures this with `/status` before you build more. Every throughput and capacity figure in this doc stays provisional until the pilot.

## The workflow

The command is `/slopapply`, not a generic name like `/apply`: a project skill can replace a built-in Claude Code command of the same name, so a name only this tool uses avoids a clash if Claude Code adds one later (decided December 17, 2026).

`/slopapply` starts the Go helper’s page and opens it in your Chrome. You work from that page; Claude Code does the agent work behind it and must stay open. `/slopapply resume` picks up an unfinished run.

### 1. Say what you want

The first time you run `/slopapply`, Claude asks for these answers in conversation, one topic at a time, turns loose answers into the settings below, and reads them back. If you already have a profile, it shows each answer and asks only what to change. It saves through `jobctl profile save`, which checks the required answers and refuses a profile missing one, so the checks are code, not instructions to the model. The profile is saved as `profile.yaml` in the private data folder, and you can change it any time. (Decided December 17, 2026, in place of a form on the local page.)

| You are asked for | Notes |
| --- | --- |
| Job titles | One or more, plus words or companies to exclude |
| Pay | Minimum salary and minimum hourly rate, kept separate, plus the expectation you want entered on forms. The minimum filters; the expectation is what you ask for. |
| Employment terms | Full-time or part-time, and contract, contract-to-hire or direct hire |
| Workplace | Remote, hybrid, office, or any mix; for remote, the countries or time zones you can work from |
| Location | Cities and commute distance, for hybrid and office |
| Tech stack and deal-breakers | Used to rank and flag jobs |
| Companies to watch | The company registry: whose Greenhouse, Ashby, Lever or SmartRecruiters boards to read |

Titles, pay minimums, employment terms and workplace are required. Search does not start without them. Each answer can be marked required or preferred, and the rest of the rules start from defaults you can edit later in `profile.yaml`.

After the search answers, the first run asks for your resume (a .docx, .txt or .md file) and saves it in the private data folder with `jobctl resume import`, readable only by your account. Claude then drafts the fact bank from it with `jobctl resume text`, and you confirm each fact before it can be used; see [Data the forms need](#data-the-forms-need).

Defaults guide ranking and display only. They never invent a pay expectation, never assume you are eligible for something, and never turn an unclear posting into a rejection. Each rule has separate outcomes: passes, unknown (the posting does not say), and fails. A pay range that straddles your minimum, such as $100k–$150k against a $130k floor, is its own outcome, “overlaps your minimum”, not a fail.

### 2. Search

1. The tool searches the Indeed MCP for each title and city, and reads the boards of the companies in the registry. You can also add a job you found yourself; see [Add a job you found yourself](#add-a-job-you-found-yourself).
2. The Go helper removes duplicates (see [Job states and duplicates](#job-states-and-duplicates)), pulls the tech stack out of each description, and checks each job against your answers.
3. A light company lookup runs before the list, once per employer: one Indeed company-data call, cached by the verified employer rather than the display name. Company data the tool could not get shows as unknown.
4. Jobs that fail a required answer are held back, not lost. The page says how many and why, and a toggle shows them with the reason flagged. Jobs marked unknown or “overlaps your minimum” stay in the list. Staffing-agency postings are flagged, never rejected for that alone.
5. The rest are ranked by fit. Each score shows its evidence (which answers and stack items matched, and where each fact came from), and unknown never counts against a job.

**Search coverage.** The page shows four counts: found, after duplicates, eligible, and shown. A source that returned its full ceiling (Indeed returns 10 per search) is marked as possibly cut off, with the search that hit it.

### Add a job you found yourself

A goal of the tool: you find a job on LinkedIn (or anywhere else) yourself, open the company’s own posting, and give SlopApply that link. From there the job takes the normal path from step 5: read the posting, research the company, tailor the resume and cover letter, review, your final say, and the Chrome walkthrough.

The page has two ways in, side by side:

- **Paste a link:** the employer’s own posting or apply page. That can be a Greenhouse, Lever, Ashby, SmartRecruiters or Workday page, or a company careers site.
- **Enter by hand:** title, company and location, when you have no employer link. The tool then looks for the posting on the employer’s board, as in [Job sources](#job-sources-and-what-each-allows).

Either way, you also pick where you found the job (LinkedIn, Glassdoor, a referral, the company site or other). It is saved on the job as `found_via`: where you found it, kept apart from the employer’s posting, the application system and where the application is sent. On the form, “How did you hear about us?” is filled from it only when one of the form’s own choices clearly matches and you have approved that match; otherwise the job asks you. The tool never picks “referral” or another misleading answer just to fill the field.

**Built (Phase 2, first piece).** `jobctl job check-url`, `job add` and `job list` implement this host check and the job record (`jobs.yaml` in the private folder; `/slopapply` uses them when you give it a link). Adding the same address twice returns the existing job. The check is tested against LinkedIn, Glassdoor and Indeed links and their country domains, `lnkd.in`, `http`, user names in addresses, local and private addresses, and hosts that resolve to private addresses. **Built (board readers).** `jobctl board read` reads the public Greenhouse, Ashby and Lever boards of a company you name: it returns title, location, workplace type, pay when published, apply link and the description as plain text, and can filter by whole words. A redirect off the board is refused. There is no built-in company list: `jobctl board from-url` learns boards from job addresses (such as web search results for each vendor's own domain), `board find` looks a company up by its likely board names (used for the Indeed MCP's company names), and `jobctl search` reads every board learned so far, filters by title words and by words in the description, removes duplicates and reports how many boards were read or failed. The `/slopapply` skill drives the web search and the Indeed connector. SmartRecruiters is still to build. Still to build for pasted links: running the same check on every redirect and on the connected address during a fetch, since no fetching is built yet.

**Host check.** Before anything is fetched, the Go helper parses the pasted address and checks its actual host name, after normalizing international domain names and trailing dots. It accepts only `https` addresses and refuses:

- `linkedin.com` and any subdomain, including LinkedIn’s own redirect links that wrap an employer address
- `lnkd.in` short links
- `glassdoor.com` and its country domains (such as `glassdoor.co.uk`)
- `indeed.com` and its country domains, since Indeed is used only through its MCP
- addresses with a user name or password in them, any other scheme, `localhost`, and any host that resolves to a private, loopback or link-local address

For the job sites, it asks you to paste the employer’s own address instead. The check runs again on every redirect and on the address actually connected to, so a host that resolves to a blocked address during the request is refused. This matters because the same Go helper serves your review page on this Mac. If an employer link leads to a refused site, the fetch stops and the job is marked by hand.

**Fetching.** Board IDs and employer-verified direct links come first: Greenhouse, Lever, Ashby and SmartRecruiters links are read through their public board data when the link identifies the board and job. Other pages are read once, the same way the researcher reads any job page, subject to that site’s access rules, and the page text is treated as data, never as instructions. The employer and the job are then confirmed (see [Matching a job to its employer posting](#matching-a-job-to-its-employer-posting)) before anything is prepared. If the page is closed, needs a sign-in to view, lists several roles, or conflicts with what you entered, the job goes to the exception inbox or is marked by hand, and you are told why. A failed fetch never loses the job: it is saved and can still be prepared by hand.

### Matching a job to its employer posting

Before anything is prepared, the tool must know the exact employer posting a job is for. In testing, Indeed job details carried no employer link, so many jobs start with only a title and a company.

- A match is exact (the same board job ID or employer apply link) or confirmed by you. Title and company alone are never enough.
- The match evidence is stored on the job: what matched and where it came from. The original source (Indeed, a pasted link, a LinkedIn alert) is kept alongside the employer posting.
- An uncertain match goes to the exception inbox (see step 8) for you to confirm or reject.
- The posting is checked again before the fill starts and again before the send.
- A job with no verifiable employer posting can still get a manual packet: the documents are prepared, and you apply.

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
| How it would be applied to | The application system, its support level for this form type (see the [capability matrix](#ban-and-account-risk)) and its ban risk, or “by hand” |
| Warnings | Pay below your minimum, staffing agency, posted long ago or reposted, possible duplicate, already applied, low or missing company ratings |
| Questions it asks | Where the board publishes them (Greenhouse does), including any only you can answer |
| Check it yourself | A LinkedIn jobs search link and a link to Glassdoor’s home page, opened by you |

A job marked **by hand** has no employer posting the tool could find, or can be applied to only through Indeed or LinkedIn. You can still check it: the tool prepares the application packet, and you send it yourself.

**LinkedIn and Glassdoor links.** The Go helper builds both links from the company name and job title, URL-encoded, without fetching either site:

- LinkedIn jobs search: `https://www.linkedin.com/jobs/search/?keywords=<title> <company>`
- Glassdoor: its home page, `https://www.glassdoor.com/`, with the company name shown beside it to copy

Glassdoor’s own Terms of Use (§4.3) restrict deep-linking without Glassdoor’s permission, so the Glassdoor link goes to the home page by default (decided December 17, 2026). `links.glassdoor: search` is kept only for the day Glassdoor’s permission is confirmed.

Each link opens in your own Chrome profile, never in the profile Claude in Chrome uses. The LinkedIn pattern has not been checked against the live site yet (Phase 0 test T15). If it stops working, the tool falls back to LinkedIn’s home page and shows the company name for you to search.

**Why a local page.** The list is a web page served by the Go helper on your own Mac. Ten jobs with descriptions, pay, stack and warnings do not fit well in a terminal, and Claude Code’s built-in question prompt holds only a few choices. The same page later shows the resume, the changes and the approve buttons. It needs no hosting or extra software, and Chrome has to be open anyway.

**How it connects.** The Go helper owns the workflow: the queue, each job’s state, retries and leases. The Claude Code session runs a small dispatcher that asks `jobctl claim` for one typed task at a time (research, write, review, fill), sends a heartbeat while it works, and reports a structured result. Your button presses are written to the tracker, and `jobctl claim` returns when there is work, which wakes the session (Phase 0 test T11). An expired lease never lets a second browser worker take over a job that is filling or whose submission is unclear. If the session does not wake, type “continue” in Claude Code; the state is already saved.

**Decision, December 18, 2026: no review page for now.** A first version of the local page (checkbox list, then an approval screen signed with a passphrase) was built and then removed on the user's decision. For one person reading every document, picking jobs from a numbered list in chat and approving by saying so in chat is simpler and does the job. `jobctl search` now returns the fit (how many of the user's confirmed skill terms the description mentions, and which), warnings (pay unknown, posted over 60 days ago, possible recruiting intermediary) and the pay and workplace on each job, and the skill shows them in chat with a LinkedIn search link and Glassdoor's home page. The page and its passphrase approval are the right design for the unattended `auto` modes, where an agent must not be able to approve its own work; the sections below describe that design and stay as the plan for it. They are not built.

**Keeping it private.** Approvals happen on this page, so the agent must not be able to press its buttons:

- It listens only on `127.0.0.1`, checks the Host and Origin headers, takes actions only by POST with CSRF protection, escapes everything it shows, and sends a strict content security policy. Job descriptions are shown as plain text, and agents treat them as data, never as instructions.
- Approvals need a session key that only you hold. It is set up by a step you run yourself, outside the Claude Code session, and never appears in a prompt, in command output or in any file an agent can read. Phase 2 picks the exact mechanism.
- The agents use a separate worker API with their own limited key, which cannot record an approval.
- Claude Code’s Bash sandbox blocks the agent’s shell from the key’s file and the review port. A `Read` deny rule alone is not enough: Claude Code’s permissions docs say those rules reach shell commands only on a best-effort basis.
- The review page opens in a different Chrome profile from the one Claude in Chrome works in. That protects your session, but it is one control among these: both profiles can reach the same local address.

Phase 0 test T19 tries to approve from the agent side, and every attempt must fail.

### 4. How many results

Three separate limits, so showing more rows does not quietly cost more Pro usage:

| Setting | What it limits | Starts at |
| --- | --- | --- |
| `results.retrieve` | Results gathered across sources before ranking | 100 |
| `results.details` | Full-description calls (each Indeed job needs its own) | 20 |
| `results.show` | Rows on the list, up to `all` | 10 |

Showing more rows reuses what was already retrieved. The page always says how many were found, for example “10 of 57”. The starting numbers are guesses for the pilot to correct. None of them raises the daily application cap, which is a separate setting.

### 5. Press Apply: one job at a time

Apply queues the checked jobs in the order shown. Each job goes through to submitted, skipped or parked before the next job reaches the browser. For each job:

1. **Read the job.** Re-read the full description, confirm it is still open and is the matched employer posting, and note what it asks for.
2. **Research the company and role.** Indeed company data (employee ratings, “recommend to a friend”, CEO approval, average salary for the title), the employer’s own site, and the red flags. The same LinkedIn and Glassdoor links are included for you to open by hand.
3. **Edit the resume.** Your resume is a fact bank (see [Data the forms need](#data-the-forms-need)), and the tailored resume is your real resume with light edits, not a new one. Every confirmed fact stays: no job, project, bullet or skill is dropped (unless you mark a fact `optional`). The tailor may swap in the job’s own keywords for things a fact already says, move the most relevant bullets, projects and skills up, and lightly reword a line. Go enforces this on every draft: each line must keep at least 60% of its original words and gain at most 8, and each bullet must stay under its own job or project heading. You decided this on December 17, 2026, after a first version cut a job and three projects.
4. **Write the cover letter.** Every job gets one by default (`documents.cover_letter: always`; `when_asked` writes one only when the form asks). It uses the same fact bank, checks, reviewer and approval, with its own writer agent.
5. **Collect the questions.** Where the board publishes the application questions (Greenhouse does), the tool reads them now and proposes answers from your answer library, so unknown ones reach you with the documents instead of halfway through the form.
6. **Run the review session** on both documents:
   - On every revision, the Go helper checks that every claim maps to a fact, nothing repeats, no skill appears that is not in the bank, no achievement figure appears without a backed metric fact, and the length stays within your limit. Ordinary dates, durations and version numbers are not flagged.
   - The reviewer agent checks that each sentence is supported by its facts and credited to the right role, and reads as a critic for exaggeration, duplication and over-engineering.
   - The writer revises, and both checks run again. The session stops as soon as the Go check passes and the reviewer has no blocking comments.
   - Backstops, not a quality target: a round limit (`review.max_rounds`, starting at 4), a time and usage budget, and a check for the same objection coming back in different words. If a blocker remains when a backstop is hit, the packet goes to the exception inbox, naming the unresolved claim or requirement. It is never shown as approved because the loop ended. The pilot compares this with fewer rounds on real jobs, and the default changes only if the results support it.

**Look-ahead.** While one job is in Chrome, the tool may prepare the next job’s packet (`queue.look_ahead`, 1 by default, 0 turns it off). It runs only if it does not race the browser worker, stays within the usage budget and does not slow the current job. A prepared packet authorizes nothing: it waits for your approval like any other, and no second application is started. With look-ahead off or unavailable, jobs simply run one after another.

**Batch approval** is an opt-in mode (`queue.batch_approval: on`) for preparing several packets and approving them in one sitting. It is off by default, so each job gets its own final say.

### 6. Your final say: one application packet

Each job comes to you as one **application packet**: the finished resume and cover letter, what changed from your master resume, the proposed answers to the published questions, the company research, pay against your minimum, any risks, and the exact files that will be uploaded. You can:

- **Approve** the packet, and Chrome opens.
- **Send a fix**, in your own words (for example “lead with the Go work, drop the SQL Server line”). It goes back into the same review session and returns to you when it is ready again, as many times as you want.
- **Skip** the job, **park** it, or **stop** the queue.

A packet has an ID and a content hash for each file and answer, and once approved it does not change. Editing one document makes a new packet: approvals of the parts that did not change stay valid, but the packet approval and any send approval are void until you approve again. Uploads use only the approved packet’s files. When a setting is on `auto`, the tracker records a policy decision, never an approval by you.

### 7. Chrome fills the application on your screen

Claude in Chrome opens the employer’s apply page in your visible Chrome, in a dedicated Chrome profile used only for applications and signed in to nothing else you care about, as Anthropic’s [safety page](https://support.claude.com/en/articles/12902428-use-claude-in-chrome-safely) recommends. It uploads the approved packet’s files and fills the fields from a **form plan**: each field mapped to a typed answer, with where that answer came from (`answers.yaml`, `facts.yaml` or the packet).

After each page it checks the form against the plan:

- every value reads back as planned, and the answer means what was intended; a correctly typed wrong answer is a mapping fault and stops the fill
- conditional questions that appeared or changed are handled
- fields the site filled in from the uploaded resume are checked, not trusted
- before the send, the whole form is scanned again from the top

Any mismatch stops the fill. The field log records each field’s label, its status and where its answer came from, plus screenshots, but not the values of personal answers. A required answer that cannot be verified blocks auto submit. Claude in Chrome asks your permission before entering potentially sensitive information, in every mode; Phase 0 counts how often (T13).

**Where the browser may go.** The browser agent works only on the employer’s and application system’s pages for the matched job. LinkedIn, Glassdoor and Indeed, including Indeed Apply, are refused at every point the browser tools let the tool check: explicit navigation, and the page the browser reaches after a click, form, script or redirect. A move to an unexpected site stops the fill. A PreToolUse hook catches only explicit navigation, so where the browser tools cannot enforce the rest on a layout, that part is handed to you, and that form type gets no automatic run.

These fields are always yours, in every mode: EEO and demographic questions, disability and veteran status, work authorization and sponsorship, “I certify this is true” boxes, signatures, background-check consent, sign-ins, CAPTCHAs and new accounts. They are your own statements, and a wrong automated answer can void an application.

**Built (first version of the filler, December 18, 2026).** The decisions are in Go and the clicking is the agent's. `jobctl form plan` takes the form as the browser agent read it and sorts every field: filled from your saved contact details or the approved files, yours (sponsorship, work authorization, demographic questions, agreements, salary, notice period, signatures, CAPTCHAs: matched before any other rule, so nothing can fill them), a written answer still to draft, unknown, a library answer you confirm, or skipped when optional. `form answer` records your answer, `form check` compares what the page shows with the plan (different value, wrong file, a required field empty, a skipped field the site filled in) and `form gate` says yes only when the job is approved, no field waits for you and the page passed a check against the current plan. Nothing in the tool presses Submit; the user does. Tested with fake values on the three systems\' real pages (see `docs/phase0-form-findings.md`) but not yet end to end on a real application, and not with file uploads.

### 8. Submit

Two settings control where the tool waits for you. Both start at `need`, and the page always shows the current mode.

| Setting | `need` (default) | `auto` |
| --- | --- | --- |
| `approval.submit` | The fill stops on the last page. You check the form and the log, then press **Approve submit** and the tool presses Submit, or you press it yourself. | The tool presses Submit without asking, if every check below passes. Offered only on form types validated by T18. |
| `approval.documents` | You give the final say in step 6. | Documents that pass the review session go straight to Chrome. |

They are separate so you can let submits run while still reading every resume. For a run that continues without stopping, set both to `auto`.

Before any Submit, in either mode, the filler must get a yes from `jobctl submit-gate`. It says yes only when:

- the packet approval is recorded, or that setting is `auto` and the form type is validated for it
- the packet’s hashes match the files and answers on the form
- every field matches the form plan and no required field is empty
- you have answered the fields that are yours
- the posting still matches the approved job
- the job has no earlier attempt, and the daily cap (counting unresolved attempts) and the pause allow it

**Sending once.** In one transaction, the gate records a single-use attempt and moves the job to **Submitting** before Submit is pressed. Submit is pressed once. The tool then looks for the confirmation page and saves a screenshot. If it cannot tell whether the application went through, the job is marked unclear and is never retried on its own. At startup, any job left in Submitting is moved to unclear for you to check. Unclear attempts count against the daily cap until you settle them.

**What the gate can and cannot hold.** The gate is code, but the filler obeying it is an instruction to a model, not a lock on the button. A PreToolUse hook can refuse browser calls unless the tracker holds a fresh grant, but a click arrives as a position or an element reference, so the hook cannot tell Submit from an ordinary button, and Enter in a field can send a form. So:

- With `approval.submit: need`, you press Submit yourself, or you approve and watch the tool press it.
- Your authorization comes before any step that sends data to the employer, which on some forms includes an upload or a Continue button, not just the final Submit.
- `auto` is offered only for a form type where tests on instrumented mock forms showed the fill cannot send by accident (T18). Showing that the tool can click Submit (T12) is not enough.
- Where the browser tools cannot hold that line on a layout, that step is handed to you.

**When a job needs you: the exception inbox.** Every reason a job stops goes to one inbox as a typed task: a login or CAPTCHA, a field that is yours, an unknown question, a field mismatch, an uncertain employer match, a review blocker, or an unclear submission. Each task names the reason, what the job was doing, and what happens when you resolve it.

- With `approval.submit` on `need`, the queue waits for you, and **Park it** moves on.
- On `auto`, the job is parked and the next job starts. Only one job is in the browser at a time, at most `queue.max_parked` tabs (3 by default) stay open, and parked jobs expire after a set time.
- Packets for later jobs can still be prepared while a job is parked, within the look-ahead and usage limits.
- On resume, the tool checks that the page is still the same employer and job, that the site session is still signed in, and that the packet is the approved one, and settles any unclear submission first.
- **Pause** stops the queue after the current step.

If parked tabs prove unsafe in T14, the tool keeps preparing later jobs and does the browser work after you resolve the parked one.

**What auto still cannot skip.** Claude in Chrome asks for your permission before entering potentially sensitive information, whatever mode it is in, and is not allowed to create accounts ([permissions guide](https://support.claude.com/en/articles/12902446-claude-in-chrome-permissions-guide)). Many applications also ask for work authorization: the Stripe posting checked on Greenhouse requires both that and a sponsorship answer. Expect auto runs to park many jobs for a quick answer from you.

### Settings

```yaml
# profile.yaml (in the private data folder, not the repo)
search:
  titles: []
  pay: { salary_min: null, hourly_min: null, expectation: null }
  employment: []        # full_time, part_time; contract, contract_to_hire, direct_hire
  workplace: []         # remote, hybrid, office
  remote_regions: []    # countries or time zones you can work from
  locations: []         # city and commute distance
  stack: []
  deal_breakers: []
  companies: []         # the company registry: boards to read
  exclude: []           # companies or words to leave out
  required: [titles, pay, employment, workplace]   # the rest are preferred
results:
  retrieve: 100         # gathered across sources before ranking
  details: 20           # full-description calls
  show: 10              # rows on the list, or all
links:
  glassdoor: home       # home; search only once Glassdoor's permission is confirmed
documents:
  cover_letter: always  # always or when_asked
review:
  max_rounds: 4         # a backstop, alongside a time and usage budget
approval:
  documents: need       # need or auto
  submit: need          # need, or auto on validated form types only
queue:
  look_ahead: 1         # 0 turns it off
  batch_approval: off
  max_parked: 3
pace:
  daily_cap: 10         # counts attempts, including unclear ones
  pause_minutes: 10
  per_company: off
```

## Ban and account risk

No design can promise you will never be flagged, rejected or banned. Sites set and change their own rules, and none of them publishes what its bot detection looks for. The design stays inside the rules that are published and acts like one careful person.

| Where | Risk | What the design does | What remains |
| --- | --- | --- | --- |
| Indeed | Account disabled for automating Indeed Apply (in its terms) | Uses only Indeed’s own MCP; never opens Indeed Apply; refuses indeed.com in the browser and in pasted links | Low |
| LinkedIn | Account restriction; its prohibited-software page bars AI agents that automate activity on the site | Never opens, reads or scrapes linkedin.com; links only, opened by you in your own profile | None from the tool’s own visits. A click or redirect during an employer application could still land there; the browser checks stop the fill when they can see it |
| Glassdoor | Its terms restrict deep-linking without permission (§4.3) and, per Codex’s reading, automated gathering | Never opens, reads or scrapes glassdoor.com; a home-page link, opened by you | Low: a link to the home page |
| Employer careers sites | Rejection, a fraud flag, or a block on your email or IP; Greenhouse documents all three | Your real Chrome, home connection and true details; one application at a time; a daily cap and a pause between submits, both set in `profile.yaml`; no second application to the same job; a fact-bank resume with no invented claims; your approval before each submit by default; a per-site record of whether the tool may fill and whether it may send | An employer can still flag or reject you. No ATS bot-detection rules were found or verified, and individual employers’ site terms were not read. Auto-approve raises this risk (below). |
| Login pages and CAPTCHAs | Being treated as a bot | Claude in Chrome pauses at login pages and CAPTCHAs and hands them to you in every mode, per the [Chrome docs](https://code.claude.com/docs/en/chrome). The tool never tries to solve or get around a check. | A site that keeps challenging you is marked blocked and left to you |
| Anthropic and your Pro plan | Usage outside “ordinary, individual usage” | A personal tool on your machine, signed in with `/login`; bulk work runs in Go, not the model; daily cap | Anthropic publishes no line where heavy personal automation stops counting as ordinary. Inferred, not verified. |
| Claude in Chrome | It can step in on sites it judges high risk, per [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome) | Treated as a stop, never worked around | You finish that application by hand |

The daily cap defaults to 10 application attempts, counting unclear ones, and the pause to 10 minutes between submits. Time spent preparing the next job counts toward the pause. Both are design choices, not safe numbers any site published.

**Capability matrix.** Support is recorded per application system and form family, not per brand. For each, the tracker records whether the tool may read jobs, fill the form and send it, the evidence for each, and when it was last checked. The list shows each job’s level and the reason. Unsupported is a declared state, “by hand”, not a failure. One Greenhouse employer passing does not prove every Greenhouse form, and a form whose layout changes materially is tested again. Which systems get support first follows which ones actually bring you the most relevant jobs and save the most effort.

**What auto-approve changes.** Turning on `approval.submit: auto` raises the risk in these ways:

- **Nobody checks the last page.** A wrong answer that reads back as entered goes out under your name, and a submitted application usually cannot be taken back.
- **It looks more automated.** Submits come at a steadier pace with no human pause, which is the kind of pattern bot and spam checks may look for. Inferred; no site publishes its rules.
- **It is clearly automated submission.** A site whose terms bar automated applications has a stronger case against you when no person approved the submit. Check an employer’s terms if you care about that employer.
- **Volume is easier to reach.** More applications in less time raises the chance of a fraud flag, or a block on your email or IP, and uses Pro faster.

With `approval.documents: auto` as well, resumes you have not read go to employers. The daily cap, the pause, the submit checks and the fields that are yours stay on in auto. Indeed Apply, LinkedIn and Glassdoor stay off limits in every mode. Use `need` until the form filling has proven itself in Phase 3.

`CLAUDE.md` also bars: solving or bypassing a CAPTCHA, creating accounts, running fills in parallel tabs, using a second account, VPN or another network to get past a block, turning off Claude’s own permission checks to keep a run moving, and continuing on any page that warns about automated activity. It also bars opening linkedin.com, glassdoor.com or indeed.com in the browser. A PreToolUse hook on the Claude in Chrome tools refuses any explicit navigation to those sites. A hook sees only the address it is given, so it does not cover a click, form, script or redirect that leads there; the browser checks in step 7 cover those where the tools allow.

## Architecture: your multi-agent skill, checked

Your design (research agent, resume agent, reviewer agent looping until they agree, your approval, then a form-filling agent) works in Claude Code as written, with the changes below.

What the [subagents docs](https://code.claude.com/docs/en/sub-agents) confirm:

- Subagents are Markdown files in `.claude/agents/`, each with its own system prompt, tool list and `model`, and each runs in its own context window.
- They inherit the session’s MCP tools, so the research agent can use the Indeed MCP. Foreground subagents pass permission prompts through to you, and a server referenced by name shares the parent session’s connection. The docs do not name Claude in Chrome. Phase 0 test T2 checks that the form-filler subagent can drive it; if it cannot, the /slopapply skill fills forms in the main session and the other agents stay subagents.
- They can spawn subagents up to three levels deep, and a skill with `context: fork` runs inside a subagent.
- Their requests “count toward the same usage limits as your main conversation”, and each spends its own tokens.

The changes:

1. **Run the writers and reviewer as a review session, not a single pass.** They loop until the reviewer has no blocking comments, within the backstops in step 5, then you approve the packet or send back a fix that restarts the session. Each round reuses the job snapshot and research instead of fetching them again.
2. **Put a deterministic check before the reviewer agent.** The Go helper catches invented skills, duplicates and length in milliseconds. The reviewer agent then judges only tone and over-engineering, which is the part a model is good at.
3. **Use cheaper models where judgment is light.** Set `model: haiku` on research and fit scoring, `sonnet` on tailoring and review. The table below gives each agent’s model.
4. **Run the form filler in the foreground.** It needs you for logins, CAPTCHAs and the fields you own, so it should not run as a background agent.
5. **Let Go own the workflow.** The queue, states, leases and retries live in Go; each agent receives one typed task and returns a typed result. Research and writing may run headless (`claude -p`) only after Phase 0 shows that works on your plan (T4).
6. **Give each agent only the tools it needs.** A subagent with no `tools` list inherits every tool, including MCP tools, per the [subagents docs](https://code.claude.com/docs/en/sub-agents), so every agent file lists its tools explicitly. The researchers and writers get no browser, no shell and no broad file access; only the form filler gets Claude in Chrome. Phase 0 checks the tools each agent actually has in the installed client (T19). A subagent with an empty tool list fails to launch, per the same docs, so the writers and the reviewer get `Read` only. `.claude/settings.json` denies `Read` on the private data folder, and the orchestrator passes each agent its inputs in the prompt, so the facts reach it through `jobctl`, not through files. Destination checks are also enforced in the Go helper and the browser checks, because instructions in a prompt cannot contain a malicious page.

The Go packages (board readers, matching, tracker, documents, submit gate) work without Claude, and the Claude side reaches them only through typed tasks. That keeps a later move into Callback cheap without building a multi-user service now.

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
  examples/                      blank profile.yaml, facts.yaml and answers.yaml to copy
  .claude/settings.json          hooks, Bash sandbox and deny rules
  .claude/skills/slopapply/SKILL.md  entry point: /slopapply runs, /slopapply resume continues
  .claude/agents/                each file lists its tools explicitly
    job-researcher.md            Indeed MCP, fit score, employer posting match (haiku)
    employer-vetter.md           company research and red flags (haiku)
    resume-tailor.md             picks and rewords facts only (sonnet)
    cover-letter-writer.md       cover letter from the same facts (sonnet)
    resume-reviewer.md           critic for resumes and cover letters (sonnet)
    form-filler.md               Claude in Chrome, form plan, field log, submit gate (sonnet)
  cmd/jobctl/                    Go helper commands: doctor, serve, claim, search,
                                 submit-gate, export
  internal/
    web/                         the local page: intake, job list, packets, inbox, progress
    boards/                      Greenhouse, Ashby, Lever and SmartRecruiters readers
    resolve/                     link host check, matching jobs to employer postings
    tracker/                     SQLite jobs, states, attempts, approvals, outcomes
    documents/                   docx and pdf render, claim check, packets and hashes
  docs/                          design docs

~/Library/Application Support/SlopApply/   your private data, never in the repo
  profile.yaml, facts.yaml, answers.yaml
  tracker.db
  runs/<date>/<job>/             packet files, research, field log, screenshots, GIF
```

Your personal details live in that private data folder, outside the repo, so nothing depends on `.gitignore`; the repo keeps blank examples. The design also states what leaves your Mac: job pages, facts and answers are sent to Claude to do the work, and anything visible in Claude in Chrome’s tabs can be captured in screenshots and become part of the conversation, per Anthropic’s [safety page](https://support.claude.com/en/articles/12902428-use-claude-in-chrome-safely). Diagnostics keep only what is needed, and `jobctl export` and `jobctl delete` make exporting and removing your data explicit.

Usage per application on Pro: not published. Inferred: four agents each loading the job post plus a loop of several rounds for both resume and cover letter make that step several times the cost of one pass. Phase 0 measures it.

## Data the forms need

Applications ask for more than a resume. The tool keeps the rest in `answers.yaml`, which you fill once and which grows as new questions appear.

- **Contact and links:** name, email, phone, city, LinkedIn, GitHub and portfolio URLs. These are saved once in `answers.yaml` (`jobctl contact save`), confirmed by you, and never written by an agent: code puts your name and contact line at the top of every resume exactly as saved, and refuses to show or save a resume without them.
- **Logistics:** earliest start date or notice period, relocation, travel, time zone and hours.
- **Pay answer:** the expectation you set in `profile.yaml` for each job type. The filler never enters a figure below your minimum and never makes one up: with no expectation set, the job asks you.
- **Experience and education:** years per skill and degrees, taken from `facts.yaml` so the form matches the resume.
- **The fact bank (`facts.yaml`):** drafted from your resume by Claude and saved through `jobctl facts save`, which checks the structure. A fact is usable only once you have confirmed it is true. A role or achievement must carry its employer, title and start date, so it cannot be attached to the wrong job. Personal projects (employer “Personal Project”, title the project’s name) carry no dates, because a resume shows none for them; the summary paragraph is a fact too. Nothing in the bank is lost by accident: `jobctl facts save` refuses a save that removes a fact or changes or unconfirms a confirmed one unless you explicitly ask for that exact change, and every save first keeps a copy of the previous bank. A fact that is not yet confirmed blocks building a resume until you confirm it or mark it optional, so it is never left off silently. Each fact has an ID, the role and dates it belongs to, and where it comes from. Outcome, metric and evidence fields are optional, so the first version can be filled in one sitting. Titles, dates and figures are kept exactly as entered.
- **References:** the people you choose, sent only on forms that ask for them.
- **Where you heard of the job:** from the job’s `found_via` field, only when one of the form’s choices clearly matches and you have approved that match (see [Add a job you found yourself](#add-a-job-you-found-yourself)); otherwise the job asks you.
- **Screening questions:** a typed answer library. Each answer records the exact question and its context, the answer type and the options it was given for, the scope it applies to (any job, one employer, one kind of job), and when it expires. Only answers you approved, and only non-sensitive ones, are reused, and only within their scope. A question with no match is never guessed: it goes to the inbox with any close match for you to approve, and your answer joins the library. Where the board publishes its questions, they are handled in step 5, before Chrome opens.
- **Files:** the approved resume and cover letter are rendered to both .docx and .pdf. The filler reads which file types the upload field accepts and attaches that one; Phase 0 test T8 checks this on Greenhouse, Ashby and Lever. Phase 1 picks one tested rendering route on macOS (and also shows your contact line, which comes from `answers.yaml`, not from the fact bank), checks that the .docx and .pdf say the same thing and that their text extracts cleanly, and shows a preview in the packet.

The fields you own (EEO, disability, veteran status, work authorization, sponsorship, attestations, signatures, background-check consent, new accounts) are never stored in `answers.yaml` or the answer library, and are kept out of screenshots where the tool can manage it.

## Job states and duplicates

The Go helper keeps one row per job in the tracker, and only it changes a job’s state, so any new session can pick up where the last one stopped.

```mermaid
stateDiagram-v2
    state "Held back" as HeldBack
    state "In review" as InReview
    state "Packet approval" as FinalApproval
    state "Submit gate" as SubmitGate
    state "Needs you (inbox)" as NeedsYou
    state "Submitting" as Submitting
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
    InReview --> NeedsYou: backstop hit, blocker left
    Researching --> NeedsYou: uncertain employer match
    NeedsYou --> Researching: you confirm the match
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
    SubmitGate --> Submitting: you approve, or auto, and the attempt is recorded
    Submitting --> Submitted: confirmation seen
    Submitting --> Unclear: no confirmation, or a restart
    SubmitGate --> NeedsYou: a check fails
    Unclear --> Submitted: you confirm it went through
    Unclear --> Filling: you confirm it did not
    ByHand --> Submitted: you say you applied
    Submitted --> [*]
    Skipped --> [*]
```

To keep the diagram readable, it leaves out one state: a job moves to **Expired** from any state before Submitting if the posting closes, and only on evidence (the board no longer lists it, or the page says closed). Only one job at a time is in the browser (Filling through Submitting); with look-ahead on, the next job may be in Researching or In review meanwhile. Parked jobs wait in Needs you, which is the exception inbox. Every state change is a transaction that checks the job’s version first, so two workers can never move the same job.

Each job has one canonical identity: the employer posting, keyed by the application system and its public posting ID (for Greenhouse, the job-post `id`). Other IDs are stored in their own fields as evidence: Greenhouse’s `internal_job_id` and `requisition_id`, the apply link, and the source that found the job. A uniqueness constraint in the tracker stops the same posting being stored twice.

Duplicates are caught three ways before a job is listed:

1. **Same posting ID:** the application system’s public posting ID, when the source gives one. Indeed’s job IDs are not used, since they looked like per-session numbers.
2. **Same apply link:** the employer’s apply URL with tracking parameters removed.
3. **Same company, title and location:** catches one job seen on Indeed and on the employer’s board. A near match is shown on the row as a possible duplicate, never merged silently. Two postings with different requisitions are not merged because their titles match.

The tracker refuses a second fill of any job already submitted. Jobs you skipped or already applied to are marked in later searches. An optional per-company limit in `profile.yaml` (off by default) caps how many roles you apply to at one employer in a set number of days.

**After you apply.** Submitted is where the tool’s work on a job ends, but not your search. Each job keeps the exact files and answers that were sent, and you can record what happened next by hand (heard back, interview, rejected, offer, withdrawn, no response). Jobs you applied to by hand are recorded the same way. Submission history and later outcomes are kept apart. The page searches all of it, and `jobctl export` writes it to CSV.

## Failures and resuming

Every finished step is written to the tracker and `runs/<date>/<job>/` before the next starts, so a lost session loses at most the step in progress. `/slopapply resume` continues from the tracker.

| Failure | How the tool notices | What it does |
| --- | --- | --- |
| Pro session or weekly limit reached mid-run | Claude Code shows “Usage limit reached · wrapping up” and may finish the current step; on Pro that grace applies once per weekly period ([Pro plan article](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)) | The job keeps its state. You wait for the reset, or choose usage credits; the tool never buys them. Then `/slopapply resume`. |
| Session ends with a form half filled | Tracker shows the job as filling; the field log holds the last page | Exiting Claude Code or switching sessions closes the Chrome tab group only if it holds nothing but empty tabs, so the form stays open ([Chrome docs](https://code.claude.com/docs/en/chrome)). The next filler re-reads every field against the form plan and carries on; if the tab is gone it restarts the form. `/clear` closes open pages, so `CLAUDE.md` forbids it during a fill. |
| Chrome extension drops after idle time | “Receiving end does not exist” or “Browser extension is not connected” | The fill stops and asks you to run `/chrome` and choose Reconnect extension, then re-reads the page. |
| A page dialog blocks the browser | Browser commands stop responding | The fill stops; you dismiss the dialog and say continue. |
| Your Mac sleeps | “Connection lost while your computer was asleep” ([error reference](https://code.claude.com/docs/en/errors)) | Keep the Mac awake during a fill sitting; otherwise resume as above. |
| Network or server errors | Claude Code retries transient failures up to 10 times with backoff ([error reference](https://code.claude.com/docs/en/errors)) | If they persist, the job keeps its state for `/slopapply resume`. |
| Login, MFA, CAPTCHA, new account or verification email | The page shows it | The job moves to needs you, naming the step. You do it in the same tab and press Continue. |
| Submit pressed but no confirmation seen | No confirmation page or message after Submit | The job is marked unclear and never retried on its own. You check the page or your email and say which it was. |
| The Mac or Claude Code stops right after Submit | A job left in Submitting at startup | It moves to unclear for you to check, and counts toward the daily cap until you do. |
| A worker stops while holding a task | Its heartbeat stops and the lease expires | Research and writing tasks go back to the queue. A job that was filling or submitting is never handed to another browser worker: it goes to the inbox to be checked. |
| The local page closes or its server stops | The page stops loading; `jobctl claim` ends with an error | Your choices are already in the tracker. `/slopapply resume` starts the page again. |
| Claude Code closed while the page is open | No agent has checked in with the tracker | The page says Claude Code is not running and to start `/slopapply resume`. Button presses are kept. |
| Search finds nothing, or a source fails | Empty result or error from that source | The page says which sources failed and which answers held jobs back, so you can loosen them. |
| Unknown screening question or a field that reads back wrong | Not in the answer library, or a form-plan mismatch | The job moves to needs you with that one field. |
| Upload refused | Over 10 MB in one upload, or a file name the Chrome docs list as credential-like | Files are plain copies under `runs/`, named after the job, far under 10 MB. |
| Posting closed | The board no longer lists it, or the page says closed | The job moves to expired. |
| Review session hits a backstop | Round limit, time or usage budget, or the same objection in different words | If a blocker remains, the packet goes to the inbox naming it; it is never shown as approved. |
| A subagent stops partway | The step is not marked done in the tracker | The skill resumes it, which keeps its history per the [subagents docs](https://code.claude.com/docs/en/sub-agents), or reruns the step from the tracker. |

## What it depends on

`jobctl doctor` checks each item at the start of `/slopapply` and names what is missing.

| Dependency | Needed for | If it is missing or drops |
| --- | --- | --- |
| Claude Code signed in with `/login` on your Pro plan | Everything | Nothing runs. With an API key or `setup-token`, Claude Code keeps Chrome off. |
| Pro usage left (`/status`) | Every agent step | Agent steps wait; Go steps still run. |
| Chrome or Edge running, Claude in Chrome extension 1.0.36 or later, signed in to the same Claude account and organization | Form filling | Fills stop; search, research and review sessions still run. |
| Chrome turned on for the session with `claude --chrome`, or as your default through `/chrome` | Form filling | A project’s own settings cannot turn it on, per the Chrome docs, so the repo cannot do it for you. |
| A dedicated Chrome profile for Claude in Chrome, and a different profile for the review page | Form filling and approvals | `jobctl doctor` refuses to start a fill. |
| Claude Code’s Bash sandbox, with the review key’s file and the review port blocked | Keeping approvals out of the agent’s reach | `/slopapply` refuses to start. |
| Network access to `bridge.claudeusercontent.com` | The Chrome connection | “No browsers are connected”. |
| Indeed MCP connector (optional) | Search and company data | Search uses the registry’s boards and the jobs you add; the research says Indeed data is missing. Verified only in a Claude Code session in the desktop app (T17). |
| Go toolchain and the `jobctl` binary | Local page, filter, dedupe, tracker, render, claim check, submit gate | `/slopapply` refuses to start. |
| A free port on `127.0.0.1` | The local page | `jobctl serve` picks another port. |
| The Claude Code session staying open | All agent work after a button press | The page says so; `/slopapply resume` carries on. |
| A PDF renderer, chosen in Phase 1 | PDF uploads | Only .docx is offered to the form. |
| `profile.yaml`, `facts.yaml`, `answers.yaml` | Search, documents and form filling | A missing `profile.yaml` opens the intake form; `/slopapply` stops and asks for the other two. |
| Your email inbox | Verification links from employers | The job waits in needs you. |
| ATS board endpoints | Job discovery | That source is skipped and logged for the day. |

## Build plan

1. **Phase 0a, pilot (before building).** Measure whether the tool is worth building. With your real search answers, run discovery by hand for a set period: searches through Claude Code and the public boards, logged in a spreadsheet, including the time you spend finding and importing jobs. Record how many relevant jobs each source finds. The targets for time saved and job yield stay provisional until this is done. The assisted-application half of the pilot comes with the first working slice in Phase 2.
2. **Phase 0b, spike (one weekend).** Install the Claude in Chrome extension in a dedicated profile, run `claude --chrome`, and run tests T1 to T19 below while you watch, recording `/status` before and after each fill. Exit: a measured cost per application and a recorded answer, with its fallback chosen, for every test. If T1 fails, the project switches to the manual-submit workflow: the tool prepares packets and tracks jobs, and you apply.
3. **Phase 1, resume pipeline.** Turn `Justin-Clevenger-Resume.docx` into a typed `facts.yaml`, simple enough to fill in one sitting. Build one tested rendering route with parity and text-extraction checks, the claim check with its achievement-figure rule, the tailor, cover-letter and reviewer agents, the review session with its backstops, and the packet with its hashes and your approve-or-instruct step. Start the answer library. Exit: five packets you approved, with no invented claims, compared against one-pass reviews of the same jobs.
4. **Phase 2, intake, search, list and a working slice.** The local page with the intake form, checkbox list, Apply button, packet screen and inbox, with the security controls in step 3; the Go-owned queue and dispatcher; the Indeed MCP (optional) plus the Greenhouse, Ashby, Lever and SmartRecruiters readers and the company registry; the add-a-job intake with its host check; employer matching; the filter with its separate outcomes, the light company lookup, tech stack extraction, duplicates and the three result limits; the SQLite tracker with transactions, outcomes and CSV export; `jobctl doctor`. Run the queue one job at a time, with look-ahead, up to packet approval, then apply from the packet yourself. Exit: three checked jobs taken one after another to your packet approval, with the next one prepared ahead, and applied by you from their packets.
5. **Phase 3, form filling.** First on instrumented mock forms: the submit gate, Submitting and restart recovery, and the accidental-send checks (T18), before any real send. Then the form filler with its form plan, redacted log, browser destination checks, screenshots, `need` mode, daily cap and pause, inbox, parking and `/slopapply resume`. Greenhouse and Ashby first, then the systems that bring you the most relevant jobs; each form family gets its capability-matrix entry. Exit: ten applications submitted with your approval and zero field mismatches, and one resumed after a deliberate mid-form stop.
6. **Phase 4, automatic modes, validated separately.** `approval.documents: auto` and `approval.submit: auto` are each validated on their own, and auto submit is turned on only for form families that passed T18. Watch the first runs. Raise the limits. Optional scheduled `claude -p` run for search only, so a fresh list is waiting. Exit: a run of five jobs in auto where every submit passed the gate and every job that needed you was parked correctly. Later, lift the Go packages into Callback.

Phase 0 tests and the fallback the build uses if a test fails. The audit’s CA-01 to CA-20 tests are the fuller list behind these.

| Test | What it checks | If it fails |
| --- | --- | --- |
| T1 | The main `claude --chrome` session fills one real Greenhouse application up to Submit | The project switches to the manual-submit workflow: packets and tracking, and you apply |
| T2 | The form-filler subagent, in the foreground, can drive Chrome | `/slopapply` fills forms in the main session; the other agents stay subagents |
| T3 | `/status` before and after one full application gives its share of the five-hour limit | Lower the daily cap in `profile.yaml` to what fits one window |
| T4 | `claude -p --chrome` can drive Chrome | No change: scheduled runs never fill forms |
| T5 | Stopping mid-form, starting a new session and `/slopapply resume` continues with every field read back correctly | Resume restarts the form from the first page |
| T6 | `/chrome` Reconnect restores browser tools after an idle drop | The fill asks you to restart Chrome and Claude Code, then resumes |
| T7 | Lever’s public postings endpoint returns jobs for one company you choose (its demo board already worked), and SmartRecruiters’ public postings list pages correctly with real employer identifiers | That system’s jobs come only through Indeed or links you paste |
| T8 | The filler reads each upload field’s accepted file types on Greenhouse, Ashby and Lever | Upload the PDF by default and stop on any rejection |
| T9 | Indeed MCP returns useful remote jobs for your titles with “remote” in the keywords and an exclude list (one try returned mostly part-time gigs) | Remote search uses ATS boards only; Indeed is searched by city |
| T10 | Jobs from Indeed and jobs you add by hand are matched to the employer’s own posting, exactly (posting ID or apply link) or with your confirmation. Include ambiguous cases, such as the same title in two cities and a reposted job with a new requisition, and record the share that match | Unmatched jobs are marked by hand: packet prepared, you apply |
| T11 | Pressing a button on the local page makes `jobctl claim` return and wakes the Claude Code session, including after an hour idle | You type “continue” in Claude Code after pressing Apply or Approve |
| T12 | After your recorded approval, Claude in Chrome presses Submit on a real application you want to send (this alone does not make auto submit safe; see T18) | You press Submit yourself, and `approval.submit: auto` is dropped |
| T13 | How often Claude in Chrome asks permission while entering name, email, phone and address | You answer its prompts as it fills; auto runs wait on them too |
| T14 | With `approval.submit: auto`, a job that needs you is parked with its tab open and the next job starts | Auto runs stop at the first job that needs you |
| T15 | You click the LinkedIn search link and the Glassdoor home-page link on five job rows. LinkedIn opens a search for the right company and title, Glassdoor opens its home page with the company name shown to copy, and both open in your own Chrome profile | The LinkedIn link falls back to its home page, with the company name shown to copy |
| T16 | You paste employer links for five jobs found on LinkedIn (at least one each from Greenhouse, Lever or Ashby, Workday, and a company careers site). Links that must be refused before any fetch: a `linkedin.com` job link, an `lnkd.in` link, a LinkedIn redirect link, `glassdoor.com` and a country domain, `indeed.com` and a country domain, a look-alike or malformed address, an address with a user name in it, and employer links that redirect to `127.0.0.1`, a private address or a refused site. One job’s requisition is changed or ambiguous. The employer links reach your packet approval with `found_via` set; every refused link is refused; a job whose fetch fails is still saved and can be prepared by hand; the changed or ambiguous one goes to the inbox | Pages the tool cannot read are marked by hand with the reason; the refused links stay refused |
| T17 | The Indeed MCP from the terminal `claude` CLI, after a fresh sign-in, from a background or scheduled run, and whether its job IDs stay the same across sessions | Indeed is used only where it works; the rest runs from the boards and your imports |
| T18 | On instrumented mock forms: the fill cannot send by Enter, Continue, an upload or any other action before the grant; the gate refuses without a valid packet; a restart between Submit and the confirmation leaves the job unclear, never ready to fill again | No auto submit for that form type; you press Submit |
| T19 | From the agent side, approving fails: from Claude in Chrome’s profile, by direct HTTP from the agent’s shell, by replaying a request, and by looking for the review key. Each agent has only the tools its file lists | Approvals stay off, and the tool only prepares packets, until the gap is closed |

## Sources

Pages opened on December 17, 2026, unless a cached copy date is noted.

- [Indeed Terms of Service](https://www.indeed.com/legal?hl=en) (copy from December 8, 2026)
- [Indeed MCP documentation](https://docs.indeed.com/mcp)
- [LinkedIn Prohibited software and extensions](https://www.linkedin.com/help/linkedin/answer/a1341387)
- [LinkedIn User Agreement](https://www.linkedin.com/legal/user-agreement) (not readable from here)
- [Glassdoor Terms of Use](https://www.glassdoor.com/about/terms/) (revised July 1, 2026; read in a browser by the coordinating Claude session and by Codex; did not load for this session’s requests)
- [ConductAtlas copy of the Glassdoor Terms of Use](https://conductatlas.com/platform/glassdoor/glassdoor-terms-of-use/prohibition-on-scraping-and-commercial-use/), third-party
- [Greenhouse Job Board API](https://docs.greenhouse.io/job-board.html)
- [Greenhouse Fraud Detection and Spam Blocklist FAQ](https://support.greenhouse.io/hc/en-us/articles/45397232315035-Fraud-Detection-and-Spam-Blocklist-Security-Privacy-FAQ) (cached copy from November 27, 2026)
- [Ashby Job Postings API](https://developers.ashbyhq.com/docs/public-job-posting-api)
- [Lever Postings API](https://github.com/lever/postings-api) (cached copy from December 3, 2026)
- Live calls to the Indeed MCP and the public Greenhouse (Stripe), Ashby (Ashby) and Lever (demo) job boards
- [Workday Candidate Profile announcement](https://blog.workday.com/en-us/workday-candidate-profile.html)
- [Workday career site setup, admin guide](https://doc.workday.com/admin-guide/en-us/human-capital-management/recruiting/career-sites/gtv1538650489786.html)
- [SmartRecruiters customer API overview](https://developers.smartrecruiters.com/docs/customer-overview)
- [SmartRecruiters Posting API](https://developers.smartrecruiters.com/docs/posting-api)
- [LinkedIn job alerts](https://www.linkedin.com/help/linkedin/answer/a511279)
- [Use the Claude Agent SDK with your Claude plan](https://support.claude.com/en/articles/15036540-use-the-claude-agent-sdk-with-your-claude-plan)
- [Use Claude Code with your Pro, Max, or Ultra plan](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)
- [Claude Code legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)
- [Anthropic Consumer Terms](https://www.anthropic.com/legal/consumer-terms)
- [Use Claude Code with Chrome](https://code.claude.com/docs/en/chrome)
- [Getting started with Claude in Chrome](https://support.claude.com/en/articles/12012173-getting-started-with-claude-in-chrome)
- [Claude in Chrome permissions guide](https://support.claude.com/en/articles/12902446-claude-in-chrome-permissions-guide)
- [Use Claude in Chrome safely](https://support.claude.com/en/articles/12902428-use-claude-in-chrome-safely)
- [Claude in Chrome troubleshooting](https://support.claude.com/en/articles/12902405-claude-in-chrome-troubleshooting)
- [Claude Code subagents](https://code.claude.com/docs/en/sub-agents)
- [Claude Code hooks](https://code.claude.com/docs/en/hooks)
- [Claude Code permissions](https://code.claude.com/docs/en/permissions)
- [Claude Code sandboxing](https://code.claude.com/docs/en/sandboxing)
- [Claude Code error reference](https://code.claude.com/docs/en/errors)
- [Does Glassdoor have an API? (jobspipe)](https://jobspipe.dev/blog/does-glassdoor-have-an-api), third-party, unverified
- [Codex design audit with Claude’s comments](codex-design-audit.md), rounds 1 and 2


## Built: resume quality (December 2026)

Research notes and sources are in `docs/research/resume-quality.md`. What it added, all in code that never names a skill, company or tool:

- **Keyword plan** (`jobctl gaps`). The model reads the posting and proposes terms; code drops any that are not in the posting, then sorts them into covered (a confirmed fact shows it), unconfirmed, and gaps. Covered terms go to the writers with the posting's own wording. Gaps are put to the user; a yes becomes a confirmed fact in their words. A gap is never written into a draft.
- **Fact coach** (`jobctl facts coach|amend|add`). Finds facts a resume can do little with (no number, no starting point, weak opening, no tools named, duplicates) and asks the user. Only the user's answer can change a fact, and a confirmed fact changes only with `--allow-changes` after they approve the exact wording. Findings can be dismissed.
- **Reviewer** (`jobctl review score|signals`). Six scored dimensions for a resume (four for a cover letter), a comment required for every mark down, and `ready` computed in code: no blocking comment and no zero. Code also measures what a model would guess at: runs of posting words copied into a line, what the first screen shows, and cover letter length.
- **Reviewer tests** (`evals/reviewer/`, `jobctl review eval-prompt|grade`). Seven seeded drafts with a made-up person: a stronger verb, an invented tool, wider scope, a copied phrase, unstated admiration, plus a fair keyword swap and a clean cover letter that must not be blocked. A Go test checks every seeded draft passes the code check (so the reviewer sees it) and that a reviewer who approves everything fails. Running the real reviewer against them is a manual step in the skill after any prompt or model change.
- **Cover letter**: about half a page, addressed to the company, hard limit 260 words.
- **Not done**: a reviewer from a different model family than the tailor (both are Sonnet), and a measured score of how the reviewer compares with human labels.
