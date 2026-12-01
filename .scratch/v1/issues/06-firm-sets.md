# 06: Firm sets

**What to build:** A student steers the pipeline by editing a plain firm lists file: closed firms, B-list, special and aliases. `bpe firm <name>` tells them, and every later gate, what state a firm is in and why. The same firm written three different ways resolves to one firm.

Port from: the old `firmset.py` (key, `same`, precedence) and the hand-kept `firms.md` format. Firm state the student writes lives in the plain file. The machine-learned firm fields (domain, ATS slug, hiring signal date) live in a `firms` table in the database.

**Blocked by:** 01 (Tracer), 02 (Profile)

**Status:** ready-for-agent

- [ ] The firm lists file has sections `## closed`, `## B`, `## special` and `## aliases`, with one `- Name: reason` per line. A last-year list (company, role) and the first placement day date sit in the profile too.
- [ ] Firm key: lowercase words minus stopwords (the, pvt, ltd, llp, inc, co, india, group, and, …), joined, with aliases applied.
- [ ] Two names are the same firm when their keys are equal, or one name's words are a prefix of the other's, or both share a first word of 5+ chars that isn't generic (general, global, capital, first, united, national, international, american, indian, quant).
- [ ] State precedence: special > closed > campus > B > notice ("posted on campus portal this year") > last year. Campus sources here are the store's campus-channel applications, and the college plug-in adds grid and notice firms later. A `closed:rejected` campus application makes the firm closed, and a "not shortlisted" one makes it B. An off-campus rejection makes it closed.
- [ ] A last-year firm whose roles all match the hardware/core pattern is C. Any other last-year firm is `protected` before the first placement day and C after it. A firm on no list is C with the reason "never on campus".
- [ ] `bpe firm <name>` prints `state: reason`. `bpe firms <state>` lists the firms in that state. Both refuse with an `error:` line if the store isn't set up.
- [ ] Tests cover: each state, alias variants, prefix matching, a short name not absorbing a longer different firm, and the state flipping on the first placement day (via the fake clock).

## Comments
