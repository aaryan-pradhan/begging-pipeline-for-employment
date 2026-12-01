# 02: Profile, lookups and setup diagnostics

**What to build:** A student fills in one small details file plus a few plain files in `profile/`, guided by a committed example profile. The agent asks `bpe` for one field or one saved answer at a time instead of reading whole files. `bpe setup` prepares the profile (it extracts CV text), and `bpe check` tells the student in plain words what is missing.

Port from: the `apply` repo's `answer` and `answer-map` commands and `save_answer`, plus the hand-kept `cv.md`, `answers.md` and `stories.md` shapes. The answers move from the database to a plain file, as the spec says.

**Blocked by:** 01 (Tracer)

**Status:** ready-for-agent

- [ ] A committed example profile shows the shape of every file a student fills in:
  - a TOML details file: name, emails and the role of each mail account (off-campus sending and forms, campus forms, placement mail), phone, links, date of birth, CGPA, degree, roll number, college, city and time zone;
  - an answers file;
  - a stories file;
  - a lessons file;
  - a firm lists file;
  - CV variants that the student names, as PDFs;
  - a secrets env example.
  It uses only made-up people at example domains.
- [ ] `bpe get <field>` prints one field from the details file. An unknown or empty field is an `error:` line.
- [ ] `bpe answer <topic>` prints the single best saved answer, or `error: no answer for <topic>`.
- [ ] `bpe answer add <question> <answer>` adds the answer to the answers file. It collapses newlines and replaces an existing answer to the same question. The file stays readable and editable by hand.
- [ ] `bpe answer-map <label>...` prints JSON `{label: answer|null}`. Matching is word overlap after removing stopwords, needs at least 0.5 coverage, and breaks ties by the closest wording.
- [ ] Secrets (mail app passwords) are read only from a gitignored env file in `profile/`, never from the details file.
- [ ] `bpe setup` extracts each CV PDF's text with `pdftotext` and saves it beside the PDF. If `pdftotext` is missing, it says so in one plain line and says how to install it.
- [ ] `bpe check` also checks the student's setup. It prints one plain line per missing file, missing required field, CV without extracted text, missing secret or missing `pdftotext`. It passes on a copy of the example profile.
- [ ] Tests go through the entry point with a fake profile and cover: get, answer, answer add (including replacing an existing answer), answer-map coverage and tie-break, and each check diagnostic.

## Comments
