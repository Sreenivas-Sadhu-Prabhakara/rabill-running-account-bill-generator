package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/rabill-running-account-bill-generator/internal/rabill"
)

// openSaved opens a copy of a file written by the version published before 22
// December 2026.
func openSaved(t *testing.T, name string) (*store, string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "contract.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := openStore(path)
	if err != nil {
		t.Fatalf("a contract saved by the published version does not open: %v", err)
	}
	return s, path
}

func mustOpenBill(t *testing.T, s *store) rabill.Bill {
	t.Helper()
	bill, err := s.snapshot().openBill()
	if err != nil {
		t.Fatal(err)
	}
	return bill
}

// billsOnDisk reads the certified bills as plain JSON, keeping only the fields
// the published version wrote.
func billsOnDisk(t *testing.T, path string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Bills []map[string]any `json:"bills"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	for _, bill := range file.Bills {
		delete(bill, "retentionPastHalf")
		delete(bill, "retentionPastHalfPct")
		terms := bill["terms"].(map[string]any)
		for _, added := range []string{"advertisedOn", "clientKind", "retentionRule"} {
			delete(terms, added)
		}
	}
	return file.Bills
}

func TestASavedPhilippineContractKeepsItsRetentionUntilTheNoticeIsAnswered(t *testing.T) {
	const name = "philippines-before-law-update.json"
	s, path := openSaved(t, name)

	if held := mustOpenBill(t, s).RetentionHeld; held != rupees(80000, 0) {
		t.Errorf("before the notice is answered %s is held, want the saved 80,000", held)
	}
	notices := s.snapshot().termNotices()
	if len(notices) != 1 || notices[0].Code != noticeRetentionPH {
		t.Fatalf("notices = %+v, want the retention one", notices)
	}

	if err := s.answerNotice(noticeRetentionPH, true); err != nil {
		t.Fatal(err)
	}
	if data := s.snapshot(); data.Terms.RetentionRule != rabill.RetentionUntilHalf || len(data.termNotices()) != 0 {
		t.Errorf("after taking the rule: %q, %d notices", data.Terms.RetentionRule, len(data.termNotices()))
	}
	if !reflect.DeepEqual(billsOnDisk(t, path), billsOnDisk(t, filepath.Join("testdata", name))) {
		t.Error("the certified bills changed")
	}

	kept, _ := openSaved(t, name)
	if err := kept.answerNotice(noticeRetentionPH, false); err != nil {
		t.Fatal(err)
	}
	if data := kept.snapshot(); len(data.termNotices()) != 0 || data.Terms.RetentionCapPct != rabill.OldRetentionCapPctPH {
		t.Error("keeping the contract's own ceiling should end the notice and change no figure")
	}
}

func TestASavedTwelvePercentContractMovesToEighteenWithoutRetaxingOldWork(t *testing.T) {
	const name = "india-before-law-update.json"
	s, path := openSaved(t, name)

	if got := mustOpenBill(t, s).Cumulative.SupplyTax; got != rupees(96000, 0) {
		t.Errorf("before the notice is answered the tax is %s, want the saved 96,000", got)
	}
	if notices := s.snapshot().termNotices(); len(notices) != 1 || notices[0].Code != noticeGSTRate {
		t.Fatalf("notices = %+v, want the GST one", notices)
	}
	if err := s.answerNotice(noticeGSTRate, true); err != nil {
		t.Fatal(err)
	}
	// 400,000 billed on 15 September 2025 stays at 12%; the 400,000 billed at
	// 12% in May 2026 should have been 18%.
	if got := mustOpenBill(t, s); got.Cumulative.SupplyTax != rupees(48000+72000, 0) || got.ThisBill.SupplyTax != rupees(24000, 0) {
		t.Errorf("tax to date %s, this bill %s, want 120,000 and 24,000", got.Cumulative.SupplyTax, got.ThisBill.SupplyTax)
	}
	if !reflect.DeepEqual(billsOnDisk(t, path), billsOnDisk(t, filepath.Join("testdata", name))) {
		t.Error("the certified bills changed")
	}
	if err := s.answerNotice(noticeGSTRate, true); err == nil {
		t.Error("answering a notice that is gone should be refused")
	}
}

func TestReopeningKeepsTheRetentionAnswer(t *testing.T) {
	s, _ := openSaved(t, "philippines-before-law-update.json")
	if err := s.answerNotice(noticeRetentionPH, true); err != nil {
		t.Fatal(err)
	}
	measure(t, s, "1", 100, 0, 0, 0, false)
	d := s.snapshot().Draft
	d.RetentionPastHalfPct = rabill.DefaultRetentionPctPH
	if _, err := s.putDraft(d); err != nil {
		t.Fatal(err)
	}
	bill, err := s.certify()
	if err != nil {
		t.Fatal(err)
	}
	if bill.ThisBill.RetentionWithheld != rupees(10000, 0) {
		t.Errorf("late work of 100,000 holds %s, want 10,000", bill.ThisBill.RetentionWithheld)
	}
	// Work marked late stays marked late on the next bill, not quietly back on schedule.
	if got := s.snapshot().Draft.RetentionPastHalfPct; got != rabill.DefaultRetentionPctPH {
		t.Errorf("after a late bill the next one starts at %s%%, want the 10%% it was certified with", got)
	}
	if _, err := s.reopen(); err != nil {
		t.Fatal(err)
	}
	if got := s.snapshot().Draft.RetentionPastHalfPct; got != rabill.DefaultRetentionPctPH {
		t.Errorf("reopened at %s%%, want the 10%% it was certified with", got)
	}
}

func TestTheIndianTaxYearRunsFromApril(t *testing.T) {
	s, _ := openSaved(t, "india-before-law-update.json")
	data := s.snapshot() // bills of 400,000 on 15 September 2025 and 10 May 2026
	for _, c := range []struct {
		on   rabill.Date
		want rabill.Money
	}{
		{rabill.NewDate(2026, time.March, 31), rupees(400000, 0)},
		{rabill.NewDate(2026, time.April, 1), rupees(400000, 0)},
		{rabill.NewDate(2027, time.April, 1), 0},
	} {
		if got := data.certifiedInTaxYear(c.on); got != c.want {
			t.Errorf("%s: %s certified in the tax year, want %s", c.on, got, c.want)
		}
	}
}

func TestReopeningABillFromBeforeTheGSTChangeGivesItsRateBack(t *testing.T) {
	s, _ := openSaved(t, "india-before-law-update.json")
	if err := s.answerNotice(noticeGSTRate, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.reopen(); err != nil { // 10 May 2026: 18% is right
		t.Fatal(err)
	}
	if got := s.snapshot().Terms.SupplyTaxPct; got != rabill.DefaultGSTWorksContractPct {
		t.Errorf("a bill of May 2026 reopened at %s%% GST, want 18%%", got)
	}
	if _, err := s.reopen(); err != nil { // 15 September 2025
		t.Fatal(err)
	}
	if got := s.snapshot().Terms.SupplyTaxPct; got != rabill.OldGSTGovtWorksPct {
		t.Errorf("a bill of September 2025 reopened at %s%% GST, want the 12%% it was certified with", got)
	}
}

// A field that is saved but never filled is sent back blank: "Save the terms"
// used to set the deviation limit to 0% that way.
func TestEveryTermTheFormSavesIsFilledFirst(t *testing.T) {
	raw, err := os.ReadFile("web/assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	body := func(name string) string {
		_, rest, found := strings.Cut(string(raw), "function "+name+"(")
		if !found {
			t.Fatalf("app.js has no %s", name)
		}
		body, _, _ := strings.Cut(rest, "\n  }\n")
		return body
	}
	fill, fields := body("fillTerms"), regexp.MustCompile(`\$\("c-[a-z-]+"\)`).FindAllString(body("saveTerms"), -1)
	if len(fields) < 15 {
		t.Fatalf("found only %d fields in saveTerms", len(fields))
	}
	for _, field := range fields {
		if field != `$("c-terms-problem")` && !strings.Contains(fill, field) {
			t.Errorf("saveTerms sends %s, but fillTerms never fills it", field)
		}
	}
}
