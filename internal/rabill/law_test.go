package rabill

import (
	"strings"
	"testing"
	"time"
)

// One item worth 1,000 a unit, so a quantity of 500 is a value of 500,000.
var lawBOQ = BOQ{{Code: "1", Description: "Work", Unit: "nos", ContractQty: units(1000), Rate: rupees(1000, 0)}}

func lawBill(t *testing.T, terms Terms, on Date, done int64, prev *Bill, more ...func(*Input)) Bill {
	t.Helper()
	in := Input{No: 1, Date: on, BOQ: lawBOQ, Terms: terms, Previous: prev, UpToDate: map[string]Qty{"1": units(done)}}
	if prev != nil {
		in.No = prev.No + 1
	}
	for _, f := range more {
		f(&in)
	}
	return mustCompute(t, in)
}

func pastHalf(p Pct) func(*Input) { return func(in *Input) { in.RetentionPastHalfPct = p } }

func TestIncomeTaxSectionChangesOnTheFirstOfApril2026(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	last := lawBill(t, terms, NewDate(2026, time.March, 31), 100, nil)
	first := lawBill(t, terms, NewDate(2026, time.April, 1), 100, nil)

	if last.IncomeTaxRule != "Income-tax Act, 1961, s.194C" {
		t.Errorf("31 March 2026 is deducted under %q", last.IncomeTaxRule)
	}
	if first.IncomeTaxRule != "Income-tax Act, 2025, s.393(1) Table Sl. No. 6(i), payment code 1024" {
		t.Errorf("1 April 2026 is deducted under %q", first.IncomeTaxRule)
	}
	if strings.Contains(first.Regulation, "194C") {
		t.Errorf("a bill of 1 April 2026 still names the old section: %q", first.Regulation)
	}
	if last.Cumulative != first.Cumulative {
		t.Error("the change of Act changed an amount; only the section changed")
	}

	terms.IncomeTaxTDSPct = TDS194CIndividualHUFPct
	if got := terms.IncomeTaxLabel(IncomeTaxAct2025On); !strings.HasSuffix(got, "payment code 1023") {
		t.Errorf("a 1%% contractor is %q, want code 1023", got)
	}
	terms.IncomeTaxTDSPct = TDS206AANoPANPct
	if got := terms.IncomeTaxLabel(IncomeTaxAct2025On); !strings.Contains(got, "s.397(2)") {
		t.Errorf("no PAN is %q, want s.397(2)", got)
	}
	if got := terms.IncomeTaxLabel(IncomeTaxAct2025On.AddDays(-1)); !strings.Contains(got, "s.206AA") {
		t.Errorf("no PAN before April 2026 is %q, want s.206AA", got)
	}
}

func TestWhoTheClientIsDecidesIncomeTax(t *testing.T) {
	on := NewDate(2026, time.December, 1)
	for kind, want := range map[ClientKind]Money{
		"": rupees(2000, 0), ClientEntity: rupees(2000, 0), ClientIndividualOver: rupees(2000, 0),
		ClientIndividualLow: 0, ClientPersonalWork: 0,
	} {
		terms := DefaultTerms(MarketIN)
		terms.ClientKind = kind
		bill := lawBill(t, terms, on, 100, nil)
		if bill.Cumulative.IncomeTaxTDS != want {
			t.Errorf("client %q: %s deducted, want %s", kind, bill.Cumulative.IncomeTaxTDS, want)
		}
		if hasFlag(bill, "client-kind-unknown") != (kind == "") {
			t.Errorf("client %q: wrong answer on whether the client kind is missing", kind)
		}
	}

	// Tax that earlier bills deducted stays as certified until the user claims it.
	terms := DefaultTerms(MarketIN)
	first := lawBill(t, terms, on, 100, nil)
	terms.ClientKind = ClientPersonalWork
	second := lawBill(t, terms, on, 200, &first)
	if second.Cumulative.IncomeTaxTDS != rupees(2000, 0) || second.ThisBill.IncomeTaxTDS != 0 || !hasFlag(second, "income-tax-deducted-earlier") {
		t.Errorf("second bill: %s to date, %s in this bill", second.Cumulative.IncomeTaxTDS, second.ThisBill.IncomeTaxTDS)
	}
	terms.IncomeTaxTDSPct = 0
	if back := lawBill(t, terms, on, 200, &first); back.ThisBill.IncomeTaxTDS != rupees(-2000, 0) {
		t.Errorf("at 0%% the bill claims back %s, want 2,000", back.ThisBill.IncomeTaxTDS.Abs())
	}
}

func TestAPrivateHouseAboveFiftyLakhIsNotCalledTaxFree(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	terms.ClientKind = ClientPersonalWork
	on := NewDate(2026, time.December, 1)
	year := func(m Money) func(*Input) { return func(in *Input) { in.EarlierThisYear = m } }
	const flag = "income-tax-above-50-lakh"

	if hasFlag(lawBill(t, terms, on, 100, nil, year(rupees(4900000, 0))), flag) {
		t.Error("exactly ₹50 lakh is not above the limit")
	}
	if !hasFlag(lawBill(t, terms, on, 101, nil, year(rupees(4900000, 0))), flag) {
		t.Error("above ₹50 lakh in a year the client deducts 2%, and the bill must say so")
	}
}

func TestASmallBillSaysTheIncomeTaxLimitIsNotPassed(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	on := NewDate(2026, time.December, 1)
	year := func(m Money) func(*Input) { return func(in *Input) { in.EarlierThisYear = m } }
	const flag = "income-tax-below-threshold"

	if !hasFlag(lawBill(t, terms, on, 30, nil, year(rupees(70000, 0))), flag) {
		t.Error("30,000 in one bill and 1,00,000 in the year are not above the limits")
	}
	if hasFlag(lawBill(t, terms, on, 31, nil), flag) {
		t.Error("31,000 in one bill is above the single-payment limit")
	}
	if hasFlag(lawBill(t, terms, on, 30, nil, year(rupees(70001, 0))), flag) {
		t.Error("1,00,001 in the year is above the yearly limit")
	}
}

func TestTwelvePercentGSTEndedOnTheTwentySecondOfSeptember2025(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	terms.SupplyTaxPct = OldGSTGovtWorksPct
	last := lawBill(t, terms, NewDate(2025, time.September, 21), 100, nil)
	first := lawBill(t, terms, NewDate(2025, time.September, 22), 100, nil)
	if hasFlag(last, "gst-rate") || terms.GSTRateEnded(last.Date) {
		t.Error("12% was still a rate on 21 September 2025")
	}
	if !hasFlag(first, "gst-rate") || !terms.GSTRateEnded(first.Date) {
		t.Error("12% is out of date from 22 September 2025")
	}

	// Moving to 18% leaves the work billed before the change at 12%.
	terms.SupplyTaxPct = DefaultGSTWorksContractPct
	atOld := func(in *Input) { in.AtOldGST = &last }
	next := lawBill(t, terms, NewDate(2025, time.October, 31), 300, &last, atOld)
	if want := rupees(12000+36000, 0); next.Cumulative.SupplyTax != want || next.ThisBill.SupplyTax != rupees(36000, 0) {
		t.Errorf("tax to date %s, want %s (100,000 at 12%% and 200,000 at 18%%)", next.Cumulative.SupplyTax, want)
	}
	if back := lawBill(t, terms, NewDate(2025, time.October, 31), 50, &last, atOld); back.Cumulative.SupplyTax != rupees(6000, 0) {
		t.Errorf("old work measured down to 50,000 carries %s, want 6,000 at the 12%% it was billed at", back.Cumulative.SupplyTax)
	}
}

func TestProcurementLawFollowsTheAdvertisementDate(t *testing.T) {
	const old, now = "RA 9184 2016 Revised IRR, Annex E s.6", "RA 12009 IRR s.71.2.8"
	if got := ProcurementRuleFor(NewDate(2025, time.February, 24)).Retention; got != old {
		t.Errorf("24 February 2025 gives %q", got)
	}
	if got := ProcurementRuleFor(NewDate(2025, time.February, 25)).Retention; got != now {
		t.Errorf("25 February 2025 gives %q", got)
	}
	if got := ProcurementRuleFor(Date{}).Retention; !strings.Contains(got, old) || !strings.Contains(got, now) {
		t.Errorf("with no date both laws should be named, got %q", got)
	}

	private := DefaultTerms(MarketPH)
	private.RetentionRule = RetentionToCeiling
	if got := private.Regulation(Date{}); strings.Contains(got, "71.2.8") {
		t.Errorf("a contract with its own ceiling is not held to the government rule: %q", got)
	}
}

func TestGovernmentRetentionStopsAtHalfTheWork(t *testing.T) {
	terms := DefaultTerms(MarketPH) // contract value 1,000,000 from the BOQ
	on := NewDate(2026, time.June, 30)

	half := lawBill(t, terms, on, 500, nil)
	if half.Cumulative.RetentionWithheld != rupees(50000, 0) || hasFlag(half, "retention-past-half") {
		t.Errorf("at exactly half, %s held, want 50,000", half.Cumulative.RetentionWithheld)
	}
	onTime := lawBill(t, terms, on, 800, &half)
	if onTime.ThisBill.RetentionWithheld != 0 || !hasFlag(onTime, "retention-past-half") {
		t.Errorf("past half and on schedule, %s more held, want none", onTime.ThisBill.RetentionWithheld)
	}
	// A bill that crosses the half-way point is held only on the part before it.
	if cross := lawBill(t, terms, on, 600, nil); cross.Cumulative.RetentionWithheld != rupees(50000, 0) {
		t.Errorf("a first bill of 600,000 holds %s, want 50,000", cross.Cumulative.RetentionWithheld)
	}

	// Late: 10% goes on. Back on schedule: nothing more, and nothing given back.
	late := lawBill(t, terms, on, 700, &half, pastHalf(DefaultRetentionPctPH))
	if late.ThisBill.RetentionWithheld != rupees(20000, 0) {
		t.Errorf("late, %s held on 200,000, want 20,000", late.ThisBill.RetentionWithheld)
	}
	recovered := lawBill(t, terms, on, 900, &late)
	if recovered.Cumulative.RetentionWithheld != rupees(70000, 0) {
		t.Errorf("back on schedule the account holds %s, want the 70,000 it had", recovered.Cumulative.RetentionWithheld)
	}
	// Measured back down below half, only 10% of what is left can be held.
	if down := lawBill(t, terms, on, 400, &late); down.Cumulative.RetentionWithheld != rupees(40000, 0) {
		t.Errorf("measured down to 400,000 the account holds %s, want 40,000", down.Cumulative.RetentionWithheld)
	}

	// The lower 5% exists under RA 12009 only.
	terms.AdvertisedOn = NewDate(2025, time.February, 25)
	lowered := lawBill(t, terms, on, 700, &half, pastHalf(RetentionLoweredPctPH))
	if lowered.ThisBill.RetentionWithheld != rupees(10000, 0) || hasFlag(lowered, "retention-lower-rate") {
		t.Errorf("lowered to 5%%, %s held on 200,000, want 10,000 and no warning", lowered.ThisBill.RetentionWithheld)
	}
	terms.AdvertisedOn = NewDate(2025, time.February, 24)
	if !hasFlag(lawBill(t, terms, on, 700, &half, pastHalf(RetentionLoweredPctPH)), "retention-lower-rate") {
		t.Error("under RA 9184 there is no lower rate, and the bill should say so")
	}
}

func TestAContractOnTheOldRetentionDefaultKeepsItUntilTheUserChanges(t *testing.T) {
	old := DefaultTerms(MarketPH)
	old.RetentionRule, old.RetentionCapPct = "", OldRetentionCapPctPH
	if !old.OnOldRetentionDefault() || !old.IsIndicativeDefault() {
		t.Error("the old shipped retention must be recognised, and still read as a default nobody checked")
	}
	on := NewDate(2026, time.June, 30)
	first := lawBill(t, old, on, 800, nil)
	if first.Cumulative.RetentionWithheld != rupees(80000, 0) || !hasFlag(first, "retention-old-default") {
		t.Errorf("the saved rule holds %s, want its 80,000 with a warning", first.Cumulative.RetentionWithheld)
	}

	// Taking the government rule changes no certified figure. The excess stays
	// held and is named, and the user claims it through the release field.
	now := DefaultTerms(MarketPH)
	underOld := func(in *Input) { in.BeforeHalfRule = &first }
	second := lawBill(t, now, on, 900, &first, underOld)
	if second.Cumulative.RetentionWithheld != rupees(80000, 0) || !hasFlag(second, "retention-held-under-old-rule") {
		t.Errorf("after the change %s is held, want the 80,000 certified", second.Cumulative.RetentionWithheld)
	}
	claimed := lawBill(t, now, on, 900, &first, underOld, func(in *Input) { in.RetentionReleased = rupees(30000, 0) })
	if claimed.RetentionHeld != rupees(50000, 0) || hasFlag(claimed, "retention-held-under-old-rule") {
		t.Errorf("after claiming 30,000 back, %s is held, want 50,000", claimed.RetentionHeld)
	}

	// Certifying a bill without claiming it does not end the reminder.
	if third := lawBill(t, now, on, 950, &second, underOld); !hasFlag(third, "retention-held-under-old-rule") {
		t.Error("30,000 is still held past the half-way point and the next bill no longer says so")
	}

	// A contract that really says 10% to a ceiling is left alone.
	own := old
	own.RetentionRule = RetentionToCeiling
	if kept := lawBill(t, own, on, 800, nil); kept.Cumulative != first.Cumulative || hasFlag(kept, "retention-old-default") {
		t.Error("a confirmed contract term should work as before, with no warning")
	}
}

func TestACertifiedBillIsNotRewrittenButItsOldSectionIsNamed(t *testing.T) {
	bill := Bill{Date: NewDate(2026, time.April, 1), Terms: DefaultTerms(MarketIN),
		Regulation: "Income-tax Act s.194C (TDS) · CGST Act s.51 (GST TDS)"}
	if notes := bill.CitationNotes(); len(notes) != 1 || !strings.Contains(notes[0], "s.393(1)") {
		t.Errorf("a bill of April 2026 certified under 194C gives %q", notes)
	}
	bill.Date = NewDate(2026, time.March, 31)
	if notes := bill.CitationNotes(); len(notes) != 0 {
		t.Errorf("194C was right on 31 March 2026, but the note says %q", notes)
	}
	ph := Bill{Terms: DefaultTerms(MarketPH), Regulation: "RA 9184 Revised IRR (retention, advance payment) · BIR RR 2-98"}
	if notes := ph.CitationNotes(); len(notes) != 1 || !strings.Contains(notes[0], "s.71.2.8") {
		t.Errorf("an old Philippine footnote gives %q", notes)
	}
}

func flagText(b Bill, code string) string {
	for _, f := range b.Flags {
		if f.Code == code {
			return f.Message
		}
	}
	return ""
}

func TestASmallBillAfterTaxedBillsIsNotToldToSetTheRateToZero(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	terms.ClientKind = ClientEntity
	first := lawBill(t, terms, NewDate(2027, time.March, 1), 100, nil)

	// 20,000 in a new tax year: no tax is due on it, but the 2,000 deducted last
	// year was paid to the government and must not come back in this bill.
	small := lawBill(t, terms, NewDate(2027, time.April, 5), 120, &first)
	if got := flagText(small, "income-tax-below-threshold"); !strings.Contains(got, "Do not set the rate to 0%") || !strings.Contains(got, "400.00") {
		t.Errorf("the advice on a small bill after a taxed one reads %q", got)
	}

	terms.IncomeTaxTDSPct = 0
	zero := lawBill(t, terms, NewDate(2027, time.April, 5), 120, &first)
	if got := flagText(zero, "income-tax-claimed-back"); !strings.Contains(got, "2000.00") {
		t.Errorf("a bill that claims back 2,000 of income tax says %q", got)
	}
	terms.IncomeTaxTDSPct = TDS194CIndividualHUFPct
	if got := flagText(lawBill(t, terms, NewDate(2027, time.April, 5), 400, &first), "income-tax-claimed-back"); !strings.Contains(got, "1000.00") {
		t.Errorf("going from 2%% to 1%% claims back 1,000 inside a larger bill, but the bill says %q", got)
	}
}

func TestABillWithTwoGSTRatesSaysWhy(t *testing.T) {
	at12, at18 := DefaultTerms(MarketIN), DefaultTerms(MarketIN)
	at12.SupplyTaxPct = OldGSTGovtWorksPct
	first := lawBill(t, at12, NewDate(2025, time.September, 21), 300, nil)
	late := lawBill(t, at12, NewDate(2025, time.September, 22), 500, &first)
	old := func(in *Input) { in.AtOldGST = &first }

	third := lawBill(t, at18, NewDate(2026, time.April, 1), 550, &late, old)
	if third.ThisBill.SupplyTax != rupees(21000, 0) { // 9,000 on 50,000, and 6% on 200,000
		t.Errorf("GST in this bill is %s, want 21,000", third.ThisBill.SupplyTax)
	}
	if got := flagText(third, "gst-two-rates"); !strings.Contains(got, "300000.00") || !strings.Contains(got, "12000.00") {
		t.Errorf("21,000 of GST on 50,000 of work is explained as %q", got)
	}

	// The version published before charged 18% on the 12% work as well. That bill
	// stands: the next one charges 18% on its own work and gives nothing back.
	raised := lawBill(t, at18, NewDate(2025, time.November, 21), 400, &first)
	next := lawBill(t, at18, NewDate(2026, time.November, 21), 500, &raised, old)
	if next.ThisBill.SupplyTax != rupees(18000, 0) || !strings.Contains(flagText(next, "gst-raised-on-old-work"), "18000.00") {
		t.Errorf("GST on 1,00,000 of new work is %s, want 18,000 and a note on the old work", next.ThisBill.SupplyTax)
	}
}

func TestAnExcessWithNoDeviationLimitIsNotCalledWithinIt(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	terms.VariationLimitPct = 0
	bill := lawBill(t, terms, NewDate(2026, time.December, 1), 1200, nil)
	if !hasFlag(bill, "no-deviation-limit") || hasFlag(bill, "over-contract-quantity") {
		t.Error("20% over with a 0% limit has to ask for the limit")
	}
}

func TestTheFiftyLakhRateWasFivePercentBeforeOctober2024(t *testing.T) {
	terms := DefaultTerms(MarketIN)
	terms.ClientKind = ClientPersonalWork
	year := func(in *Input) { in.EarlierThisYear = rupees(5000000, 0) }
	for on, want := range map[Date]string{
		NewDate(2024, time.September, 30): "deduct 5% (s.194M), which comes to 255000.00",
		NewDate(2024, time.October, 1):    "deduct 2% (s.194M), which comes to 102000.00",
		NewDate(2026, time.April, 1):      "deduct 2% (s.393(1) Table Sl. No. 6(ii)), which comes to 102000.00",
	} {
		if got := flagText(lawBill(t, terms, on, 100, nil, year), "income-tax-above-50-lakh"); !strings.Contains(got, want) {
			t.Errorf("on %s the 50-lakh warning reads %q, want %q", on, got, want)
		}
	}
}

func TestALowerRateUnderRA9184SaysWhatTheBillHolds(t *testing.T) {
	terms := DefaultTerms(MarketPH)
	terms.AdvertisedOn = NewDate(2025, time.February, 24)
	half := lawBill(t, terms, NewDate(2026, time.March, 1), 500, nil)
	got := flagText(lawBill(t, terms, NewDate(2026, time.May, 1), 700, &half, pastHalf(RetentionLoweredPctPH)), "retention-lower-rate")
	if !strings.Contains(got, "This bill holds 5%") || !strings.Contains(got, "the rate is 10%") {
		t.Errorf("a bill holding 5%% under RA 9184 is explained as %q", got)
	}
}
