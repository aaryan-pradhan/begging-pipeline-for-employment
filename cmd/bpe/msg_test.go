package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodEmail is a fake cold email whose numbers are all on CV_Quant.
const goodEmail = `Subject: Full-time quant role - Asha Rao (can start now)

Hi Ann,

I build trading research tools. My backtest of a momentum strategy on Asian venues returned 12.4% a year at a 3.4 Sharpe.

Are you hiring a junior quant researcher this year? My CV is attached.

Asha`

// goodDM is a fake LinkedIn DM with no claims to check.
const goodDM = "Hi Ann, I saw your post on the vol desk. Are you hiring this year? Happy to share my CV."

// cvWorld is firmsWorld plus two fake CV variants, each a PDF with its
// extracted text beside it.
func cvWorld(t *testing.T) world {
	w := firmsWorld(t)
	if err := os.Mkdir(filepath.Join(w.Profile, "cv"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"CV_Quant": "Asha Rao\nMomentum backtest: 12.4% a year, 3.4 Sharpe\n",
		"CV_Data":  "Asha Rao\nImage classifier: 99.58% accuracy\n",
	} {
		write(t, w, "cv/"+name+".pdf", "%PDF-1.4 fake")
		write(t, w, "cv/"+name+".txt", text)
	}
	return w
}

// checkDraft saves draft to a file and runs bpe msg check <channel> <firm> <file> [cv].
func checkDraft(t *testing.T, w world, channel, firm, draft string, cv ...string) (string, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "draft.txt")
	if err := os.WriteFile(path, []byte(draft), 0o644); err != nil {
		t.Fatal(err)
	}
	return bpe(w, append([]string{"msg", "check", channel, firm, path}, cv...)...)
}

func TestACleanDraftPrintsOk(t *testing.T) {
	w := cvWorld(t)
	for _, c := range []struct {
		channel, draft string
		cv             []string
	}{{"email", goodEmail, []string{"CV_Quant"}}, {"dm", goodDM, nil}} {
		if out, code := checkDraft(t, w, c.channel, "Acme", c.draft, c.cv...); out != "ok\n" || code != 0 {
			t.Errorf("%s: got %q (exit %d), want \"ok\" (exit 0)", c.channel, out, code)
		}
	}
}

// wantViolation runs the check and wants exit 1 with want among its lines.
func wantViolation(t *testing.T, w world, channel, firm, draft, want string, cv ...string) {
	t.Helper()
	out, code := checkDraft(t, w, channel, firm, draft, cv...)
	if code != 1 || !strings.Contains("\n"+out, "\n"+want+"\n") {
		t.Errorf("got %q (exit %d), want a line %q (exit 1)", out, code, want)
	}
}

func TestLongMessagesAreFlagged(t *testing.T) {
	w := cvWorld(t)
	words40 := strings.Repeat(" word", 40)
	if out, code := checkDraft(t, w, "email", "-", goodEmail+strings.Repeat(" word", 62), "CV_Quant"); out != "ok\n" || code != 0 {
		t.Errorf("100 words under a Subject: line: got %q (exit %d), want ok", out, code) // the subject is not counted
	}
	wantViolation(t, w, "email", "-", goodEmail+strings.Repeat(" word", 63), "101 words > 100 for email", "CV_Quant")
	wantViolation(t, w, "dm", "-", goodDM+words40, "60 words > 50 for dm")
	wantViolation(t, w, "inmail", "-", goodDM+words40, "60 words > 50 for inmail")
	wantViolation(t, w, "invite", "-", strings.Repeat("x", 210), "210 chars > 200 for invite")
	if out, code := checkDraft(t, w, "invite", "-", strings.Repeat("é", 200)); out != "ok\n" || code != 0 {
		t.Errorf("a 200-char invite: got %q (exit %d), want ok", out, code)
	}
}

func TestLabelLinesAreFlaggedExceptInForms(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "Hi Ann,", "Hook: Hi Ann,", 1), "label: Hook:", "CV_Quant")
	wantViolation(t, w, "dm", "-", "**Body:** "+goodDM, "label: **Body:")
	wantViolation(t, w, "dm", "-", "subject: hiring\n"+goodDM, "label: subject:")
	form := "{\n \"Subject\": \"Finance\",\n \"Note to the recruiter\": \"None\"\n}"
	if out, code := checkDraft(t, w, "form", "-", form); out != "ok\n" || code != 0 {
		t.Errorf("form answers: got %q (exit %d), want ok", out, code)
	}
}

func TestFlatteryAndFillerAreFlagged(t *testing.T) {
	w := cvWorld(t)
	for _, c := range []struct{ add, want string }{
		{"I admire your work.", `flattery: "admire"`},
		{"I Hope You are well.", `flattery: "hope you"`},
		{"I’d love to chat.", `flattery: "i'd love"`},
		{"Just checking in on this.", `flattery: "just checking in"`},
		{"I'm a huge fan of the desk.", `flattery: "huge fan"`},
		{"Your fund — a rare fit.", `flattery: "—"`},
	} {
		wantViolation(t, w, "dm", "-", goodDM+" "+c.add, c.want)
	}
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "(can start now)", "(excited to start)", 1), `flattery: "excited"`, "CV_Quant")
}

func TestPlaceholdersAreFlagged(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "Hi Ann,", "Hi <First name>,", 1), "placeholder: <First name>", "CV_Quant")
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "Asian venues", "[their product]", 1), "placeholder: [their product]", "CV_Quant")
	for _, p := range []string{"{team}", "{}", "TODO", "TBD", "XXX", "Lorem"} {
		wantViolation(t, w, "dm", "-", goodDM+" "+p+" ipsum.", "placeholder: "+p)
	}
	long := "<" + strings.Repeat("x", 41) + ">"
	if out, code := checkDraft(t, w, "dm", "-", goodDM+" "+long); out != "ok\n" || code != 0 {
		t.Errorf("brackets around 41 chars: got %q (exit %d), want ok", out, code)
	}
}

func TestAMessageWithAClaimNotOnTheCVIsBlocked(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "12.4%", "15.2%", 1), "claim not in CV_Quant: 15.2%", "CV_Quant")
	// a fact on another variant is not on the one attached
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "3.4 Sharpe.", "3.4 Sharpe, and 99.58% accuracy.", 1), "claim not in CV_Quant: 99.58%", "CV_Quant")
	wantViolation(t, w, "dm", "-", goodDM+" I manage 2,000 users.", "claim not in any CV: 2,000")
	for _, ok := range []string{
		goodDM + " My classifier hit 99.58% accuracy.", // without a CV, any variant's facts count
		goodDM + " I ranked 24 of 300.",                // plain integers are not checked
	} {
		if out, code := checkDraft(t, w, "dm", "-", ok); out != "ok\n" || code != 0 {
			t.Errorf("%q: got %q (exit %d), want ok", ok, out, code)
		}
	}
}

func TestAnEmailNeedsACVThatExists(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "-", goodEmail, "email without a CV")
	wantViolation(t, w, "email", "-", goodEmail, "no CV file profile/cv/CV_Foo.pdf", "CV_Foo")
	wantViolation(t, w, "dm", "-", goodDM, "no CV file profile/cv/CV_Foo.pdf", "CV_Foo")
}

func TestFirmGateRefusesClosedCampusAndProtectedFirms(t *testing.T) {
	w := cvWorld(t)
	campusApp(t, w, "Gridline", "SDE", "submitted", "")
	closed := "firm closed: rejected twice off-campus"
	wantViolation(t, w, "email", "Example Capital", goodEmail, closed, "CV_Quant")
	if out, code := checkDraft(t, w, "reply", "Example Capital", goodDM); out != closed+"\n" || code != 1 {
		t.Errorf("a reply to a closed firm: got %q (exit %d), want %q (exit 1)", out, code, closed)
	}
	wantViolation(t, w, "invite", "Example Capital", "Hi Ann, I work on trading research tools.", closed)
	wantViolation(t, w, "email", "Gridline", goodEmail, "firm campus: campus application: SDE", "CV_Quant")
	protected := "firm protected: came last year; connect only until 2026-12-01"
	wantViolation(t, w, "dm", "Northgate Futures", goodDM, protected)
	if out, code := checkDraft(t, w, "form", "Northgate Futures", `{"Why us": "Your desk."}`); out != protected+"\n" || code != 1 {
		t.Errorf("a form to a protected firm: got %q (exit %d), want %q (exit 1)", out, code, protected)
	}
	for _, c := range []struct{ channel, firm, draft string }{
		{"campus", "Gridline", "Apply with CV_Quant"}, // a college-channel message to a campus firm
		{"form", "Gridline", "{\n \"Why us\": \"Your desk trades Asian venues.\"\n}"},
		{"invite", "Northgate Futures", "Hi Ann, I work on trading research tools."},
		{"reply", "-", goodDM}, // - skips the gate
	} {
		if out, code := checkDraft(t, w, c.channel, c.firm, c.draft); out != "ok\n" || code != 0 {
			t.Errorf("%s to %s: got %q (exit %d), want ok", c.channel, c.firm, out, code)
		}
	}
}

func TestAnUnknownChannelIsAnError(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "emial", "-", goodEmail, "CV_Quant")
	if want := "error: no channel emial; want email, dm, inmail, invite, reply, form or campus\n"; out != want || code != 1 {
		t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}

func TestAClaimInTheSubjectIsChecked(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "(can start now)", "(15.2% returns)", 1), "claim not in CV_Quant: 15.2%", "CV_Quant")
}

func TestACVWithoutTextSaysToRunSetup(t *testing.T) {
	w := cvWorld(t)
	if err := os.Remove(filepath.Join(w.Profile, "cv", "CV_Quant.txt")); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, w, "email", "-", goodEmail, "no text for CV_Quant; run bpe setup", "CV_Quant")
}

func TestOneLineFormAnswersAreNotPlaceholders(t *testing.T) {
	w := cvWorld(t)
	if out, code := checkDraft(t, w, "form", "-", `{"Why us": "Your desk."}`); out != "ok\n" || code != 0 {
		t.Errorf("got %q (exit %d), want ok", out, code)
	}
	wantViolation(t, w, "form", "-", `{"Why us": "I like {company}."}`, "placeholder: {company}")
}

func TestAClaimMustBeAWholeNumberOnTheCV(t *testing.T) {
	w := cvWorld(t) // CV_Quant has 12.4% and 3.4
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "12.4%", "2.4%", 1), "claim not in CV_Quant: 2.4%", "CV_Quant")
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "12.4%", "12.4", 1), "claim not in CV_Quant: 12.4", "CV_Quant")
	wantViolation(t, w, "email", "-", strings.Replace(goodEmail, "3.4 Sharpe", "3.45 Sharpe", 1), "claim not in CV_Quant: 3.45", "CV_Quant")
}

func TestFlatteryMatchesWholeWordsOnly(t *testing.T) {
	w := cvWorld(t)
	draft := goodDM + " I need it urgently for my fellowship."
	if out, code := checkDraft(t, w, "dm", "-", draft); out != "ok\n" || code != 0 {
		t.Errorf("got %q (exit %d), want ok", out, code)
	}
	wantViolation(t, w, "dm", "-", goodDM+" Fellow alumni said hi.", `flattery: "fellow"`)
}

func TestAFormAnswerListIsNotAPlaceholder(t *testing.T) {
	w := cvWorld(t)
	if out, code := checkDraft(t, w, "form", "-", `{"Skills": ["Python", "Go"]}`); out != "ok\n" || code != 0 {
		t.Errorf("got %q (exit %d), want ok", out, code)
	}
}

func TestAFirmWithNoNameIsAnError(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "email", "", goodEmail, "CV_Quant")
	if want := "error: name a firm, or - for a reply in a thread\n"; out != want || code != 1 {
		t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}

func TestTheSubjectLineIsFoundDespiteCaseOrABOM(t *testing.T) {
	w := cvWorld(t)
	for _, d := range []string{"\ufeff" + goodEmail, strings.Replace(goodEmail, "Subject:", "subject:", 1)} {
		if out, code := checkDraft(t, w, "email", "-", d, "CV_Quant"); out != "ok\n" || code != 0 {
			t.Errorf("%q...: got %q (exit %d), want ok", d[:12], out, code)
		}
	}
}

func TestClaimsWithNoCVsAtAllSayToAddThem(t *testing.T) {
	w := firmsWorld(t)
	out, code := checkDraft(t, w, "dm", "-", goodDM+" My backtest hit a 3.4 Sharpe.")
	if want := "no CV PDFs in profile/cv/\n"; out != want || code != 1 {
		t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}
