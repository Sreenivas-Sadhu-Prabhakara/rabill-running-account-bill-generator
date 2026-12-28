package rabill

import (
	"fmt"
	"strings"
	"time"
)

// The figures below are the whole of this tool's opinion about money. Every one
// of them is INDICATIVE. They are the rates and limits most often written into
// a small civil contract, not rates this tool knows apply to yours. The
// contract agreement, the work order and the tax law in force govern — in that
// order — and every figure here can be overridden on the Contract terms page
// before a single bill is prepared.
//
// They are gathered in one block on purpose: a rate changes, a contract departs
// from the norm, and whoever maintains this should have exactly one place to
// look.
const (
	// --- Retention / security deduction -------------------------------------
	// Retention is a slice of every progress payment held back against defects
	// and released after the defect-liability period. It is a contract term,
	// not a statutory one.
	//
	// India: 5% of the value of work done, held to a ceiling of 5% of the
	// contract value, is the common CPWD-style term; 10% appears too.
	//
	// Philippines, government infrastructure: 10% of every progress payment
	// until half the value of the works is done. After that nothing more while
	// the work is satisfactory and on schedule; otherwise 10% goes on, which
	// the agency may lower to 5% under RA 12009 only.
	//   RA 12009 IRR s.71.2.8, projects advertised from 25 February 2025:
	//   https://dbm.gov.ph/wp-content/uploads/Issuances/2025/GPPB-Resolution/IRR-RA-12009-Annex-A.pdf
	//   RA 9184 2016 Revised IRR, Annex "E" s.6, projects advertised earlier:
	//   https://www.gppb.gov.ph/wp-content/uploads/2023/07/Updated-2016-Revised-IRR-of-RA-No.-9184-as-of-03-July-2023.pdf
	DefaultRetentionPctIN    = 500  // 5.00%
	DefaultRetentionCapPctIN = 500  // ceiling: 5.00% of the contract value
	DefaultRetentionPctPH    = 1000 // 10.00%
	RetentionHalfOfWorksPct  = 5000 // the point where retention stops: 50.00%
	RetentionLoweredPctPH    = 500  // 5.00%, the lower rate RA 12009 allows

	// OldRetentionCapPctPH is the ceiling this tool shipped with until 22
	// December 2026. No rule ever set it. It is kept only to recognise a
	// contract saved on that default.
	OldRetentionCapPctPH = 1000 // 10.00% of the contract value

	// DefaultDefectLiabilityMonths is how long after the final bill the balance
	// of retention is held. Twelve months from completion or from taking over
	// is the usual term in both markets.
	DefaultDefectLiabilityMonths = 12

	// DefaultFinalRetentionReleasePct is how much of the retention held is
	// commonly released against the completion certificate, the balance falling
	// due when the defect-liability period ends.
	DefaultFinalRetentionReleasePct = 5000 // 50.00% of the retention held

	// --- Mobilisation advance and its recovery ------------------------------
	// A mobilisation advance is paid at the start against a bank guarantee and
	// recovered out of the running-account bills.
	//
	// India: 10% of the contract value is a common term.
	// Philippines, government infrastructure: up to 15% of the total contract
	// price, in one sum or at most two instalments, recouped by deduction from
	// the progress payments. RA 12009 IRR s.71.2.5; before it, RA 9184 Annex
	// "E" s.4. The figure is the same in both.
	DefaultAdvancePctIN = 1000 // 10.00% of the contract value
	DefaultAdvancePctPH = 1500 // 15.00% of the contract price

	// DefaultAdvanceRecoveryPct is how much of each bill's value of work done
	// is applied against the advance until it is recovered in full.
	DefaultAdvanceRecoveryPct = 1500 // 15.00% of the value of work done

	// Pro-rata recovery instead takes the advance back in proportion to
	// progress, starting and finishing at these points of the contract value.
	DefaultAdvanceRecoveryStartPct = 1000 // begins at 10% progress
	DefaultAdvanceRecoveryEndPct   = 9000 // completes at 90% progress

	// --- Income-tax deduction at source -------------------------------------
	// India: tax is deducted from payments to a contractor at 1% where the
	// contractor is an individual or a Hindu undivided family and 2% otherwise,
	// or 20% where the contractor has given no valid PAN. It applies when a
	// single sum is above Rs 30,000 or the tax year's total above Rs 1,00,000.
	// Act and section change on 1 April 2026 (see IncomeTaxRuleOn); the figures
	// do not. Sources:
	//   https://www.aubsp.com/income-tax-act-2025-section-393
	//   https://www.aubsp.com/income-tax-act-2025-section-397
	//   https://www.incometax.gov.in/iec/foportal/help/all-topics/e-filing-services/tds-compliance
	TDS194CIndividualHUFPct = 100  // 1.00%
	TDS194COtherPct         = 200  // 2.00%
	TDS206AANoPANPct        = 2000 // 20.00%
	TDS194CSinglePaymentINR = 30000
	TDS194CAnnualINR        = 100000

	// Who deducts: a company, firm, government body and the like always. An
	// individual or HUF only where last year's turnover was above these figures,
	// and never on work that is purely personal.
	TDSPayerBusinessINR   = 10000000 // Rs 1 crore, business
	TDSPayerProfessionINR = 5000000  // Rs 50 lakh, profession

	// The individual or HUF that rule leaves out still deducts 2% once it pays a
	// contractor more than Rs 50 lakh in a tax year, personal work included:
	// s.393(1) Table Sl. No. 6(ii), s.194M of the 1961 Act before April 2026.
	TDSSmallPayerPct     = 200     // 2.00%
	TDSSmallPayerYearINR = 5000000 // Rs 50 lakh to one contractor
	// s.194M was 5% until Act No. 15 of 2024 made it 2% from 1 October 2024
	// (SmallPayerRateCutOn): https://www.incometaxindia.gov.in/w/section-194m-6
	TDSSmallPayerOldPct = 500 // 5.00%

	// Philippines: expanded withholding tax on income payments to contractors
	// is 2% under Revenue Regulations 2-98 as amended, withheld by the payor.
	EWTContractorPctPH = 200 // 2.00%

	// --- Tax on the supply itself -------------------------------------------
	// India: a works contract is a supply of service at 18% GST, for a
	// government or a private client, main contractor or sub-contractor. The 12%
	// rate that some government work had ended on 21 September 2025
	// (GSTWorksChangeOn). The 1% and 5% rates are for a promoter selling homes;
	// a contractor billing that promoter still charges 18%.
	//   Notification 15/2025-Central Tax (Rate), 17 September 2025:
	//   https://accounts.iith.ac.in/pdf/GST/15-2025-CTR-eng1758171762.pdf
	DefaultGSTWorksContractPct = 1800 // 18.00%
	OldGSTGovtWorksPct         = 1200 // 12.00%, some government work, to 21 September 2025

	// India: section 51 of the CGST Act, 2017 requires a specified deductor —
	// a government department, a local authority and the other persons
	// notified — to deduct 2% (1% CGST + 1% SGST, or 2% IGST) from payments
	// under a contract whose total value exceeds Rs 2,50,000. It is deducted on
	// the value of the supply, excluding the GST charged on it.
	GSTTDSPct                  = 200 // 2.00%
	GSTTDSContractThresholdINR = 250000

	// Philippines: value-added tax on the sale of services is 12% under section
	// 108 of the National Internal Revenue Code as amended. A government payor
	// also withholds 5% of the gross payment as creditable withholding VAT
	// under section 114(C).
	DefaultVATPctPH         = 1200 // 12.00%
	WithholdingVATGovtPctPH = 500  // 5.00%

	// --- Contract administration --------------------------------------------
	// DefaultVariationLimitPct is how far the measured quantity of an item may
	// run past its contract quantity before the excess needs a written
	// deviation or variation order. On Philippine government work additive
	// variation orders may come to 10% of the original contract price in total,
	// or up to 20% in exceptional urgent cases the head of the agency allows:
	// RA 12009 IRR s.71.2.1; before it, RA 9184 Annex "E" s.1. A similar figure
	// appears in CPWD-style deviation clauses.
	DefaultVariationLimitPct = 1000 // 10.00%

	// DefaultPaymentDays is how long after certification the contract allows
	// for payment of a running-account bill.
	DefaultPaymentDays = 30
)

// The first day of each new rule. The day before is the last day of the old one.
var (
	// IncomeTaxAct2025On: the Income-tax Act, 2025 applies where the earlier of
	// credit and payment falls on or after this day.
	IncomeTaxAct2025On = NewDate(2026, time.April, 1)
	// SmallPayerRateCutOn: s.194M at 2% instead of 5%.
	SmallPayerRateCutOn = NewDate(2024, time.October, 1)
	// GSTWorksChangeOn: 18% on every works contract.
	GSTWorksChangeOn = NewDate(2025, time.September, 22)
	// RA12009On: projects advertised from this day follow RA 12009 and its IRR.
	//   GPPB Circular 01-2025, items 3.1 and 5.1:
	//   https://www.gppb.gov.ph/wp-content/uploads/2025/10/GPPB-Resolution-No.-05-2025.pdf
	RA12009On = NewDate(2025, time.February, 25)
)

// IncomeTaxRule names the Indian rule on tax deducted from a contractor.
type IncomeTaxRule struct {
	Act            string `json:"act"`
	Section        string `json:"section"`
	NoPANSection   string `json:"noPanSection"`
	IndividualCode string `json:"individualCode"`
	OtherCode      string `json:"otherCode"`
	SmallPayer     string `json:"smallPayer"`
	SmallPayerPct  Pct    `json:"smallPayerPct"`
	Return         string `json:"return"`
	Certificate    string `json:"certificate"`
}

// IncomeTaxRuleOn is the rule for tax deducted on a day. No day given means the
// rule in force now.
func IncomeTaxRuleOn(d Date) IncomeTaxRule {
	if !d.IsZero() && d.Before(IncomeTaxAct2025On) {
		rule := IncomeTaxRule{
			Act: "Income-tax Act, 1961", Section: "s.194C", NoPANSection: "s.206AA", SmallPayer: "s.194M", SmallPayerPct: TDSSmallPayerPct,
			Return: "Form 26Q", Certificate: "Form 16A",
		}
		if d.Before(SmallPayerRateCutOn) {
			rule.SmallPayerPct = TDSSmallPayerOldPct
		}
		return rule
	}
	return IncomeTaxRule{
		Act: "Income-tax Act, 2025", Section: "s.393(1) Table Sl. No. 6(i)", NoPANSection: "s.397(2)",
		IndividualCode: "1023", OtherCode: "1024", SmallPayer: "s.393(1) Table Sl. No. 6(ii)", SmallPayerPct: TDSSmallPayerPct,
		Return: "Form 140", Certificate: "Form 131",
	}
}

// ProcurementRule names the Philippine procurement rules a government contract
// answers to, each as a full citation.
type ProcurementRule struct {
	Retention string `json:"retention"`
	Advance   string `json:"advance"`
	Variation string `json:"variation"`
}

// ProcurementRuleFor is the rule for a project advertised on a day. With no day
// given it names both, because the day decides which one applies.
func ProcurementRuleFor(advertised Date) ProcurementRule {
	cite := func(now, old string) string {
		now, old = "RA 12009 IRR s."+now, "RA 9184 2016 Revised IRR, Annex E s."+old
		switch {
		case advertised.IsZero():
			return now + ", or " + old + " if advertised before 25 February 2025"
		case advertised.Before(RA12009On):
			return old
		}
		return now
	}
	return ProcurementRule{Retention: cite("71.2.8", "6"), Advance: cite("71.2.5", "4"), Variation: cite("71.2.1", "1")}
}

// Market is the country whose defaults and named regulations a contract is read
// against.
type Market string

// The markets this tool ships defaults for.
const (
	MarketIN Market = "IN"
	MarketPH Market = "PH"
)

// Currency returns the currency a market's contracts are written in.
func (m Market) Currency() string {
	if m == MarketPH {
		return "PHP"
	}
	return "INR"
}

// Symbol returns the currency symbol a market's bills are printed with.
func (m Market) Symbol() string {
	if m == MarketPH {
		return "₱"
	}
	return "₹"
}

// RecoveryMethod is how a mobilisation advance is taken back out of the bills.
type RecoveryMethod string

// The two recovery methods contracts normally use.
const (
	// RecoveryPercentOfBill applies a fixed share of the value of work done to
	// the advance until it is recovered in full.
	RecoveryPercentOfBill RecoveryMethod = "percent-of-value"
	// RecoveryProRata takes the advance back in proportion to progress between
	// two points of the contract value.
	RecoveryProRata RecoveryMethod = "pro-rata"
)

// RetentionRule is when retention stops being held.
type RetentionRule string

// The two retention rules a contract may use. An empty rule is a contract saved
// before 22 December 2026: it is worked out as RetentionToCeiling.
const (
	// RetentionToCeiling holds a share of the work until it reaches a ceiling.
	RetentionToCeiling RetentionRule = "to-ceiling"
	// RetentionUntilHalf holds a share until half the work is done, then only
	// while the work is late or unsatisfactory: Philippine government work.
	RetentionUntilHalf RetentionRule = "until-half"
)

// ClientKind says whether the client has to deduct income tax in India.
type ClientKind string

// The kinds of client. An empty kind means nobody has said yet.
const (
	ClientEntity         ClientKind = "entity"
	ClientIndividualOver ClientKind = "individual-over-limit"
	ClientIndividualLow  ClientKind = "individual-below-limit"
	ClientPersonalWork   ClientKind = "personal-work"
)

// noTaxReason says why a client does not deduct income tax, or nothing where it
// does.
func (k ClientKind) noTaxReason() string {
	switch k {
	case ClientIndividualLow:
		return "the client is an individual or HUF whose turnover last year was not above ₹1 crore (business) or ₹50 lakh (profession)"
	case ClientPersonalWork:
		return "the client is an individual or HUF and the work is personal, such as their own house"
	}
	return ""
}

// TDSBase is the figure income-tax deduction at source is worked out on.
type TDSBase string

// The two bases a contract may use for income-tax deduction.
const (
	// TDSOnValueOfWork deducts on the whole value of work done in the bill,
	// excluding the tax charged on the supply. This is the usual treatment.
	TDSOnValueOfWork TDSBase = "value-of-work"
	// TDSOnValueLessAdvanceRecovery deducts on the value of work less the
	// advance recovered in the bill, for a contract where tax was already
	// deducted when the advance was paid. Which of the two applies is a
	// question for the deductor and the contract, not for this tool.
	TDSOnValueLessAdvanceRecovery TDSBase = "value-less-advance-recovery"
)

// Terms are the money terms of one contract: the rates and limits every bill in
// the running account is worked out against. Every field starts at the
// indicative default for the market and is the user's to change.
type Terms struct {
	Market Market `json:"market"`

	// ContractValue is the agreed price of the contract, which the retention
	// ceiling and the progress percentages are measured against. Left at zero,
	// the total of the bill of quantities stands in for it.
	ContractValue Money `json:"contractValue"`

	// AdvertisedOn is when a Philippine government project was advertised, which
	// decides whether RA 12009 or RA 9184 applies.
	AdvertisedOn Date `json:"advertisedOn"`
	// ClientKind decides whether an Indian client deducts income tax at all.
	ClientKind ClientKind `json:"clientKind"`

	RetentionRule         RetentionRule `json:"retentionRule"`
	RetentionPct          Pct           `json:"retentionPct"`
	RetentionCapPct       Pct           `json:"retentionCapPct"`
	DefectLiabilityMonths int           `json:"defectLiabilityMonths"`

	AdvancePaid             Money          `json:"advancePaid"`
	RecoveryMethod          RecoveryMethod `json:"recoveryMethod"`
	AdvanceRecoveryPct      Pct            `json:"advanceRecoveryPct"`
	AdvanceRecoveryStartPct Pct            `json:"advanceRecoveryStartPct"`
	AdvanceRecoveryEndPct   Pct            `json:"advanceRecoveryEndPct"`

	// SupplyTaxPct is the GST or VAT the contractor charges the client on the
	// value of work done. Zero where the client pays the tax directly, or where
	// the contractor is not registered.
	SupplyTaxPct Pct `json:"supplyTaxPct"`

	// IncomeTaxTDSPct is the income-tax deduction the client makes: contractor
	// TDS in India, expanded withholding tax in the Philippines.
	IncomeTaxTDSPct Pct     `json:"incomeTaxTdsPct"`
	IncomeTaxTDSOn  TDSBase `json:"incomeTaxTdsOn"`

	// SupplyTaxTDSPct is the deduction the client makes out of the tax on the
	// supply: GST TDS under section 51 in India, creditable withholding VAT in
	// the Philippines. It applies only to some clients and some contracts, so
	// it is off until switched on.
	SupplyTaxTDSPct     Pct  `json:"supplyTaxTdsPct"`
	SupplyTaxTDSApplies bool `json:"supplyTaxTdsApplies"`

	VariationLimitPct Pct `json:"variationLimitPct"`
	PaymentDays       int `json:"paymentDays"`
}

// DefaultTerms returns the indicative terms for a market. They are a starting
// point to be checked against the contract, never a statement of what it says.
func DefaultTerms(m Market) Terms {
	t := Terms{
		Market:                  m,
		DefectLiabilityMonths:   DefaultDefectLiabilityMonths,
		RecoveryMethod:          RecoveryPercentOfBill,
		AdvanceRecoveryPct:      DefaultAdvanceRecoveryPct,
		AdvanceRecoveryStartPct: DefaultAdvanceRecoveryStartPct,
		AdvanceRecoveryEndPct:   DefaultAdvanceRecoveryEndPct,
		IncomeTaxTDSOn:          TDSOnValueOfWork,
		VariationLimitPct:       DefaultVariationLimitPct,
		PaymentDays:             DefaultPaymentDays,
	}
	switch m {
	case MarketPH:
		t.RetentionPct = DefaultRetentionPctPH
		t.RetentionRule = RetentionUntilHalf
		t.SupplyTaxPct = DefaultVATPctPH
		t.IncomeTaxTDSPct = EWTContractorPctPH
		t.SupplyTaxTDSPct = WithholdingVATGovtPctPH
	default:
		t.Market = MarketIN
		t.RetentionPct = DefaultRetentionPctIN
		t.RetentionCapPct = DefaultRetentionCapPctIN
		t.SupplyTaxPct = DefaultGSTWorksContractPct
		t.IncomeTaxTDSPct = TDS194COtherPct
		t.SupplyTaxTDSPct = GSTTDSPct
	}
	return t
}

// IsIndicativeDefault reports whether every rate in the terms is still the one
// this tool shipped with, so the interface can say so plainly rather than let a
// user assume the figures were checked against their contract.
func (t Terms) IsIndicativeDefault() bool {
	d := DefaultTerms(t.Market)
	d.ContractValue = t.ContractValue
	d.AdvancePaid = t.AdvancePaid
	d.SupplyTaxTDSApplies = t.SupplyTaxTDSApplies
	d.AdvertisedOn = t.AdvertisedOn
	d.ClientKind = t.ClientKind
	if t.OnOldRetentionDefault() {
		// Saved on the old shipped figures: still figures nobody has checked.
		d.RetentionRule, d.RetentionCapPct = t.RetentionRule, t.RetentionCapPct
	}
	return t.Normalise() == d.Normalise()
}

// OnOldRetentionDefault reports whether these are Philippine terms still on the
// retention this tool shipped with until 22 December 2026, which nobody has
// confirmed: 10% of every payment up to 10% of the contract price.
func (t Terms) OnOldRetentionDefault() bool {
	return t.Market == MarketPH && t.RetentionRule == "" &&
		t.RetentionPct == DefaultRetentionPctPH && t.RetentionCapPct == OldRetentionCapPctPH
}

// GSTRateEnded reports whether the GST rate in these terms is the 12% that
// ended before a bill of this date. No day given means now.
func (t Terms) GSTRateEnded(d Date) bool {
	return t.Market == MarketIN && t.SupplyTaxPct == OldGSTGovtWorksPct && (d.IsZero() || !d.Before(GSTWorksChangeOn))
}

// Normalise fills in anything missing and squares away values that make no
// sense, so the rest of the package can take the terms as read.
func (t Terms) Normalise() Terms {
	if t.Market != MarketPH {
		t.Market = MarketIN
	}
	if t.RecoveryMethod != RecoveryProRata {
		t.RecoveryMethod = RecoveryPercentOfBill
	}
	if t.RetentionRule != RetentionUntilHalf && t.RetentionRule != RetentionToCeiling {
		t.RetentionRule = ""
	}
	switch t.ClientKind {
	case ClientEntity, ClientIndividualOver, ClientIndividualLow, ClientPersonalWork:
	default:
		t.ClientKind = ""
	}
	if t.Market == MarketPH {
		t.ClientKind = ""
	} else {
		t.RetentionRule, t.AdvertisedOn = "", Date{}
	}
	if t.IncomeTaxTDSOn != TDSOnValueLessAdvanceRecovery {
		t.IncomeTaxTDSOn = TDSOnValueOfWork
	}
	if t.DefectLiabilityMonths < 0 {
		t.DefectLiabilityMonths = 0
	}
	if t.PaymentDays < 0 {
		t.PaymentDays = 0
	}
	if t.ContractValue < 0 {
		t.ContractValue = 0
	}
	if t.AdvancePaid < 0 {
		t.AdvancePaid = 0
	}
	for _, p := range []*Pct{
		&t.RetentionPct, &t.RetentionCapPct, &t.AdvanceRecoveryPct,
		&t.AdvanceRecoveryStartPct, &t.AdvanceRecoveryEndPct,
		&t.SupplyTaxPct, &t.IncomeTaxTDSPct, &t.SupplyTaxTDSPct, &t.VariationLimitPct,
	} {
		if *p < 0 {
			*p = 0
		}
	}
	if t.AdvanceRecoveryEndPct < t.AdvanceRecoveryStartPct {
		t.AdvanceRecoveryStartPct, t.AdvanceRecoveryEndPct = t.AdvanceRecoveryEndPct, t.AdvanceRecoveryStartPct
	}
	return t
}

// Validate reports every term that cannot be used, as one error listing them
// all so a form can show them together.
func (t Terms) Validate() error {
	var problems []string

	if t.RetentionPct > pctScale {
		problems = append(problems, "retention cannot be more than 100% of the value of work done")
	}
	if t.RetentionCapPct > pctScale {
		problems = append(problems, "the retention ceiling cannot be more than 100% of the contract value")
	}
	if t.AdvanceRecoveryPct > pctScale {
		problems = append(problems, "advance recovery cannot be more than 100% of the value of work done")
	}
	if t.SupplyTaxPct > pctScale {
		problems = append(problems, "tax on the supply cannot be more than 100%")
	}
	if t.IncomeTaxTDSPct > pctScale {
		problems = append(problems, "income-tax deduction at source cannot be more than 100%")
	}
	if t.SupplyTaxTDSPct > pctScale {
		problems = append(problems, "deduction out of the tax on the supply cannot be more than 100%")
	}
	if t.RecoveryMethod == RecoveryProRata && t.AdvanceRecoveryEndPct == t.AdvanceRecoveryStartPct && t.AdvancePaid > 0 {
		problems = append(problems, "pro-rata recovery needs a start and a finish that are not the same point of progress")
	}
	if t.AdvancePaid > 0 && t.ContractValue > 0 && t.AdvancePaid > t.ContractValue {
		problems = append(problems, "the advance paid cannot be more than the whole contract value")
	}
	if t.DefectLiabilityMonths > 600 {
		problems = append(problems, "a defect-liability period of more than fifty years is not a contract term")
	}
	if t.PaymentDays > 3650 {
		problems = append(problems, "a payment period of more than ten years is not a contract term")
	}

	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(problems, "\n"))
}

// IncomeTaxLabel names the Indian rule and payment code for tax deducted on a
// day, the way the client's accounts office needs it. It is empty for the
// Philippines.
func (t Terms) IncomeTaxLabel(d Date) string {
	if t.Market == MarketPH {
		return ""
	}
	rule := IncomeTaxRuleOn(d)
	label := rule.Act + ", " + rule.Section
	if t.ClientKind.noTaxReason() != "" {
		return label
	}
	if rule.OtherCode != "" {
		switch t.IncomeTaxTDSPct {
		case TDS194CIndividualHUFPct:
			label += ", payment code " + rule.IndividualCode
		case TDS194COtherPct:
			label += ", payment code " + rule.OtherCode
		default:
			label += ", payment code " + rule.IndividualCode + " (contractor an individual or HUF) or " + rule.OtherCode + " (any other)"
		}
	}
	if t.IncomeTaxTDSPct == TDS206AANoPANPct {
		label += ", with " + rule.NoPANSection + " for no valid PAN"
	}
	return label
}

// Regulation names the rules the deductions in these terms answer to on a bill
// of a given date, for the footnote a printed bill carries.
func (t Terms) Regulation(d Date) string {
	if t.Market == MarketPH {
		rule := ProcurementRuleFor(t.AdvertisedOn)
		retention := "retention: the contract's own clause"
		if t.RetentionRule == RetentionUntilHalf {
			retention = "retention: " + rule.Retention
		}
		return retention + " · advance payment on a government contract: " + rule.Advance +
			" · BIR RR 2-98 as amended (2% EWT) · NIRC s.108 and s.114(C) (VAT)"
	}
	tds := t.IncomeTaxLabel(d) + " (TDS)"
	if !d.IsZero() && d.Before(IncomeTaxAct2025On) {
		tds += "; if both credit and payment come on or after 1 April 2026, " + IncomeTaxRuleOn(Date{}).Section + " of the Income-tax Act, 2025 instead"
	}
	return tds + " · CGST Act s.51 (GST TDS) · contract retention and defect-liability clauses"
}

// CitationNotes says where a certified bill names a rule that did not apply on
// its date. A certified bill is never rewritten; this is shown beside it on
// screen.
func (b Bill) CitationNotes() []string {
	var notes []string
	if b.Terms.Market == MarketPH {
		if strings.HasPrefix(b.Regulation, "RA 9184 Revised IRR (retention") {
			rule := ProcurementRuleFor(Date{})
			notes = append(notes, "This bill was certified with an old footnote. The rules for a government contract are "+
				rule.Retention+" for retention, and "+rule.Advance+" for the advance payment.")
		}
		return notes
	}
	if b.IncomeTaxRule == "" && b.Terms.IncomeTaxTDSPct > 0 && !b.Date.Before(IncomeTaxAct2025On) {
		notes = append(notes, "This bill was certified naming section 194C, which ended on 31 March 2026. For a bill of this date the client uses "+
			b.Terms.IncomeTaxLabel(b.Date)+". The amounts are not affected.")
	}
	return notes
}
