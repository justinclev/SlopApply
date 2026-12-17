---
name: slopapply
description: Run SlopApply. Start here with /slopapply. The first run asks for the job search answers and your resume, then builds your fact bank with you.
---

# /slopapply

SlopApply's rules, state and checks live in the Go helper `jobctl`. This skill only talks to it through its commands. Never write the user's data files directly.

Build `jobctl` if needed: `go build -o bin/jobctl ./cmd/jobctl`.

## Step 1: the search answers (intake)

Run `bin/jobctl profile show`. It prints JSON: `saved`, `missing` (problems that block search) and `profile` (saved answers, or defaults).

If `saved` is false or `missing` is not empty, ask the user for the answers in conversation, one topic at a time. If a profile exists, show the current answer and ask only what to change.

1. **Job titles**, plus any words or companies to leave out.
2. **Pay:** minimum salary and minimum hourly rate (either or both, kept separate), and the pay expectation to put on forms. Never invent an expectation; leave it empty if they give none.
3. **Employment terms:** `full_time`, `part_time`, `contract`, `contract_to_hire`, `direct_hire`.
4. **Workplace:** `remote`, `hybrid`, `office`, or a mix. For remote, the countries or time zones they can work from.
5. **Locations:** cities and commute distance, needed for hybrid or office.
6. **Tech stack** and **deal-breakers.**
7. **Companies to watch**, whose job boards to read.
8. Which answers are **required** and which only **preferred**. Default: titles, pay, employment and workplace are required.

Turn loose answers into the listed values and read them back before saving, for example: "remote, or hybrid near Charlotte" → `workplace: [remote, hybrid]`, `locations: [Charlotte, NC]`, then ask the commute distance. If an answer is unclear, ask; do not guess.

Save by piping the whole profile as YAML, in the same shape `profile show` printed, to `bin/jobctl profile save`. It replies with JSON `saved` and `problems`. If there are problems, ask the user about each one and save again. Do not change the other settings (results, links, approval, queue, pace) unless the user asks.

## Step 2: the master resume

Run `bin/jobctl resume show`. If `saved` is false, ask the user where their resume file is (a `.docx`, `.txt` or `.md` file; for a PDF, ask for a Word copy or the text pasted into a `.txt` file). Save it with `bin/jobctl resume import <path>`. If it refuses the file, tell the user why and ask again. If a resume is already saved, say which file and ask only whether to replace it. Never copy the resume anywhere else or into the repo.

## Step 3: the fact bank

Run `bin/jobctl facts show`. If the bank has no facts, or the user asks to redo it, draft one from the resume:

1. Read the resume with `bin/jobctl resume text`.
2. Draft `facts.yaml` content: one fact per role (type `role`), per achievement bullet (`achievement`), per skill (`skill`), education and certification. Every `achievement` and `role` needs `employer`, `title` and `start` copied from the resume, and `end` (or `present`). Put the resume's words in `text`; put figures only in `metric`, exactly as written. Set `source: resume`. Give IDs F001, F002, and so on.
3. Never add anything the resume does not say: no inferred skills, titles, dates or numbers. If something is unclear, such as a missing date, leave the fact out of the draft and ask the user.
4. Save the draft with every fact `confirmed: false`, through `bin/jobctl facts save`.
5. Go through the facts with the user in groups (one role at a time). Ask them to confirm, correct or delete each one. Set `confirmed: true` only on a fact the user has said is true, and save again after each group.

Only confirmed facts may be used later. When `facts show` reports every fact confirmed, say so and stop.

## Later steps

Search, the checkbox list, packets and filling are not built yet. Say so and stop after the intake, the resume and the fact bank.
