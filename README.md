# RA bill — running-account bill generator

A free, offline, single-binary tool for civil contractors in **India** and the **Philippines**.
It keeps a contract's bill of quantities and measurement book, prepares each running-account
bill as the work done to date less everything certified in the bill before it, applies
retention, mobilisation-advance recovery and tax deducted at source, and produces a printable
bill for the contractor to submit themselves. It is part of
[Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/).

Explainer site: <https://sreenivas-sadhu-prabhakara.github.io/rabill-running-account-bill-generator/>

## What it does

A running-account bill is not an invoice. It is one account, re-stated every month. Each RA
bill carries, for every item, the quantity and value **up to date**; beside them, what the
**previous bill** was certified at; and in the third column the difference, which is what the
bill claims. The deductions work the same way — retention is a share of all the work done so
far, less the retention already held; advance recovery is the running total recouped, less what
was recouped before.

That subtraction is where spreadsheets go wrong, so this tool is built around not getting it
wrong:

- **The claim is a difference, never a product.** What a bill claims for an item is its value
  up to date less the value the previous bill was certified at — not the quantity measured this
  month at the rate. The two differ by the rounding on every earlier bill and by any rate
  corrected since.
- **An item that has ever been billed appears in every later bill.** With no measurement this
  time it stands at the previous figures and claims nothing. It cannot drop out unnoticed.
- **A quantity revised downwards is a minus quantity, not a deletion.** The correction gives
  back the value, the retention held on it and the tax deducted on it.
- **Nothing is paid twice.** Draw a bill up again before anything further is measured and it
  claims zero.
- **Retention and advance recovery cannot overshoot** their ceilings or the advance paid.

It then checks itself: the **reconciliation** adds every bill's claim up and sets it against
the account, line by line and item by item. They must agree exactly, to the last paise. A bill
that would break that is refused rather than certified.

Everything else it offers is in service of that: measurement-book entry (`nos × L × B × D`,
with a blank column meaning "does not apply"), deviation and extra-item flags, the amount in
words grouped the way the market groups digits, CSV in and out, and a printable bill with the
account of work done, the memorandum of payments, the measurements behind the quantities and
three signature blocks.

## Who it's for

The contractor or sub-contractor who bills a client progressively, and the project-management
consultant checking what arrives: small civil contractors, interior and finishing contractors,
road and drainage contractors, electrical and plumbing sub-contractors. It assumes a contract
with a bill of quantities, rates per unit and measurements taken on site. It needs no
accounting system and no internet connection.

## The named regulations

The *arithmetic* of a running account is a contract convention and is the same in both
markets. What the law sets is the **deductions**.

These rules were checked on 22 December 2026. Where a rule changed, the tool keeps both and picks
by the date in the second column.

| Rule | Which date decides | What the tool does | Source |
| --- | --- | --- | --- |
| **India, contractor TDS**: Income-tax Act 2025, s.393(1) Table Sl. No. 6(i), payment codes 1023 and 1024 | Credit or payment, whichever is earlier, from **1 April 2026**. The tool uses the bill date. | **1%** if the contractor is an individual or HUF, **2%** otherwise, **20%** with no valid PAN (s.397(2)). Only above **₹30,000** in one payment or **₹1,00,000** in a tax year. Return: Form 140. Certificate: Form 131. | [s.393](https://www.aubsp.com/income-tax-act-2025-section-393), [s.397](https://www.aubsp.com/income-tax-act-2025-section-397), [Income Tax Department](https://www.incometax.gov.in/iec/foportal/help/all-topics/e-filing-services/tds-compliance) |
| **India, contractor TDS**: Income-tax Act 1961, s.194C and s.206AA | Up to **31 March 2026** | The same rates and limits. Return: Form 26Q. Certificate: Form 16A. | as above |
| **India, who deducts** | The client's turnover in the year before | Companies, firms and government bodies always deduct. An individual or HUF deducts only above **₹1 crore** (business) or **₹50 lakh** (profession), and not on personal work. | [s.393](https://www.aubsp.com/income-tax-act-2025-section-393), [taxgst.in](https://taxgst.in/tds-on-contractors-section-194c-rate-threshold/) |
| **India, any other individual or HUF client**: s.393(1) Table Sl. No. 6(ii); s.194M before April 2026 | As for contractor TDS | Deducts **2%** (s.194M: **5%** up to 30 September 2024), personal work included, once it pays you more than **₹50 lakh** in a tax year. The tool warns and shows the amount; you enter it as another recovery. | as above; [s.194M](https://www.incometaxindia.gov.in/w/section-194m-6) for the 5% to 2% change |
| **India, GST on works contracts**: Notification 11/2017-CT(Rate) serial 3, amended by 15/2025 | Bill date, from **22 September 2025** | **18%** for government and private clients, main contractor and sub-contractor. The 12% rate for some government work ended on 21 September 2025. 1% and 5% are for promoters selling homes, not their contractor. | [Notification 15/2025](https://accounts.iith.ac.in/pdf/GST/15-2025-CTR-eng1758171762.pdf) |
| **Philippines, retention**: RA 12009 IRR s.71.2.8 | Project advertised from **25 February 2025** | **10%** of each payment until **half** the works are done. Then nothing more while the work is satisfactory and on schedule. Otherwise 10%, which the agency may lower to **5%**. Released on final acceptance. | [IRR of RA 12009](https://dbm.gov.ph/wp-content/uploads/Issuances/2025/GPPB-Resolution/IRR-RA-12009-Annex-A.pdf), [GPPB Circular 01-2025](https://www.gppb.gov.ph/wp-content/uploads/2025/10/GPPB-Resolution-No.-05-2025.pdf) for the date |
| **Philippines, retention**: RA 9184 2016 Revised IRR, Annex E s.6 | Project advertised up to **24 February 2025** | The same, without the 5% option. | [IRR of RA 9184, July 2023](https://www.gppb.gov.ph/wp-content/uploads/2023/07/Updated-2016-Revised-IRR-of-RA-No.-9184-as-of-03-July-2023.pdf) |
| **Philippines, advance payment**: RA 12009 IRR s.71.2.5, or RA 9184 Annex E s.4 | Advertisement date, as above | Up to **15%** of the contract price, in one sum or two instalments. | as above |
| **Philippines, variation orders**: RA 12009 IRR s.71.2.1, or RA 9184 Annex E s.1 | Advertisement date, as above | Additive orders up to **10%** of the original price in total, or up to **20%** in exceptional urgent cases the head of the agency allows. | as above |

These were not part of the December 2026 check:

- **CGST Act, 2017, s.51** — a specified deductor (a government department, a local authority
  and the other notified persons) deducts **2%** (1% CGST + 1% SGST, or 2% IGST) on a contract
  whose total value exceeds **₹2,50,000**, on the value of the supply excluding the GST on it.
- **India, retention and defect liability** are contract terms. A CPWD-style agreement commonly
  withholds **5%** of the value of work done to a ceiling of **5%** of the contract value,
  released after a **12-month** defect-liability period. A **mobilisation advance** of about
  **10%** of the contract value is recovered out of the bills.
- **BIR Revenue Regulations 2-98 as amended** — **2% expanded withholding tax** on income
  payments to contractors.
- **NIRC s.108** — **12% VAT** on the sale of services; **s.114(C)** — a government payor
  withholds a further **5%** as creditable withholding VAT.

Every one of those figures is a **named constant in one place** — a single block in
`internal/rabill/terms.go` — and every one is editable under **Contract terms** in the
interface. They are **indicative defaults**: the rates most often written into a small civil
contract, not rates this tool knows apply to yours. **The contract agreement governs**, then
the work order, then the tax law in force. The interface says so beside each field, the printed
bill carries it as a footnote, and the bill tells you while the rates are still the ones the
tool shipped with. Confirm each against the current Act, Rules and notifications, or with your
own tax adviser, before you rely on it.

### If you used this tool before 22 December 2026

Certified bills are not changed. A contract saved with one of these figures keeps it, and the tool
shows a notice with a button that takes the new one:

- **Philippines, retention of 10% up to 10% of the contract price.** This was the tool's own
  default and was never the rule for government work, under either law.
- **India, 12% GST** on a bill dated from 22 September 2025. After the change, bills dated before
  that day keep the 12% they were certified with, also if you reopen one.

Two more things to check in an older contract:

- **18% GST charged on work billed at 12%.** If you changed the rate yourself, the next bill then
  charged 18% on the old work too. That bill stands, later bills carry on from it, and the tool
  names the extra amount.
- **Deviation limit.** "Save the terms" used to set it to 0% without showing it, which switched off
  the excess-quantity warning. Look at the field under **Contract terms** and enter your limit.

For an Indian contract, answer **Who is the client?** under **Contract terms**. Until you do, tax is
still deducted and the bill carries a warning. A reprinted bill that names a section which did not
apply on its date gets a note on screen, not on paper.

## Install and run

One binary, the Go standard library and nothing else. No database, no packages to fetch, no
build step for the interface.

```sh
# build it
git clone https://github.com/sreenivas-sadhu-prabhakara/rabill-running-account-bill-generator.git
cd rabill-running-account-bill-generator
go build -o rabill .

# run it, then open http://127.0.0.1:8080 in a browser
./rabill

# or run it straight from the source
go run .

# another port, and one file per contract
./rabill -addr 127.0.0.1:9000 -data ~/contracts/office-block-plot-14.json
```

| Flag    | Default                | What it is                                      |
| ------- | ---------------------- | ----------------------------------------------- |
| `-addr` | `127.0.0.1:8080`       | the address the interface is served on          |
| `-data` | `./rabill-data.json`   | the file one contract is kept in                |

It binds to `127.0.0.1` — the machine it is running on, not the network. One file holds one
contract, so run a second copy on another port for another job. Stop it with Ctrl-C.

## Where your data is stored

One JSON file on your own machine, holding the contract, the bill of quantities, the
measurement book and every certified bill.

- **No outbound network calls.** Not for fonts, not for analytics, not for updates. The
  interface is built into the binary with `embed` and served from it. The process opens one
  listening socket on `127.0.0.1` and nothing else.
- **It submits nothing.** The tool prepares a bill for you to print and hand over. It has no
  connection to any client portal, any bank or any tax authority, and it emails nothing.
- **Written whole, atomically** — a temporary file beside the contract, renamed over the old
  one, so an interrupted save leaves the previous contract intact and never half of one. The
  file is written readable only by you.
- **Yours to read** — plain indented JSON with amounts as decimals. The bill of quantities
  exports to CSV that imports back unchanged, and every bill exports to CSV.
- **Checked on the way in.** If the bills in the file do not form a running account, the tool
  refuses to start and says which line does not add up.

## Scope and accuracy

This is a bill preparer and a calculator — not advice, not a certificate of payment, and not a
filing.

- It works figures out from the bill of quantities and the measurements you record. It cannot
  know what you did not measure, and it cannot know what your contract says.
- Every deduction rate is an **indicative default** until you change it. The contract agreement
  governs.
- It computes no price escalation, no secured advance on materials at site, no interest, no
  liquidated damages and no labour cess. It does not decide place of supply and issues no
  certificate of deduction. It warns when a bill looks below the contractor TDS limits, but it
  cannot see what else the client pays you, so it does not drop the tax by itself. It applies no
  s.51 threshold.
- Half the work is judged as the value of work against the contract value you enter. On a
  government contract the agency decides when half is done, and whether the work is on schedule.
- Amounts are held as whole paise or centavos, quantities as whole thousandths and rates as
  whole hundredths of a percent, with every multiplication on a 128-bit intermediate. There is
  no floating point in the arithmetic. That removes rounding drift; it does not remove the need
  to check the figures.
- Check every quantity against the measurement book, every rate against the agreement, and
  every deduction rate against the agreement and the current tax law or your own adviser,
  before the bill leaves your hands.

## Layout

```
main.go                 flags, the embedded interface, the local server
api.go                  the JSON interface the page talks to
store.go                the contract file: atomic writes, frozen bills, protected items
internal/rabill/        the rules, as pure functions with table-driven tests
  money.go              exact money, quantity and percentage arithmetic
  date.go               calendar months that clamp to month ends, and days
  terms.go              every named constant, in one block
  boq.go                the bill of quantities
  measure.go            measurement-book entry and its quantity arithmetic
  bill.go               the cumulative-minus-previous engine
  series.go             the reconciliation: do the bills add up to the account?
  words.go              the amount in words, grouped per market
  csv.go                CSV in and out
web/                    the interface, embedded in the binary
docs/                   the explainer site
```

Run the tests with `go test ./...`.

MIT licensed.
