# Decision index

Decision numbers were used through 2026-12-17 and are now frozen. This index maps each old number to its rule's home and is never extended. Write new decisions directly in their home sections, following [Owner decisions](../CLAUDE.md#owner-decisions).

Look up a number by the context of the citation. Appendix A rows are **Spec**, EQ labels are **Engine semantics**, and the S1 contract review note is **S1 review**. Citations to the SAD grilling session are **SAD session**. The backend skeleton grilling session in #5 has its own numbering. Engine and API issues, PRs and code comments use **Engine and API**, except where they refer to one of those earlier contexts.

Sub-labels such as EQ20a–EQ20d and EQ25a–EQ25d belong to the EQ20 and EQ25 rows respectively.

- **active** means the rule is in force.
- **amended** means the rule is in force with the listed refinements.
- **superseded** means the listed decision replaces the original rule.
- **open** means the linked issue tracks an unresolved question.
- **decided, not applied** means the linked issue tracks implementation of the chosen rule.
- **history only** records a past choice or citation without a lasting rule to document.

Never used in the frozen numbering are Q0, Q136 and Q236–Q238. Q5 is unused in S1 review and used in Spec. Q41 is unused in Spec and used in Engine and API.

## Spec

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| Q1 | An account can track multiple profiles, with an optional self profile and a UI adapted to the number of profiles. | active | Spec F03.1–F03.4 | Spec Appendix A |
| Q2 | Recommendations are for reference, carry citations and display a disclaimer. | active | Spec §2, F10.1 | Spec Appendix A |
| Q3 | Users enter vaccination history manually in the MVP. | active | Spec §3.2, F04.1 | Spec Appendix A |
| Q4 | The MVP omits prices and keeps the data model extensible for provider-specific prices. | active | Spec §3.2, F07, §6 | Spec Appendix A |
| Q5 | The service is nonprofit. | active | Spec §1.2, F10.2 | Spec Appendix A |
| Q6 | Recommendations use age, history, intervals, catch-up and the pregnancy flag. The app uses recorded sex for pregnancy controls and notes. The engine ignores sex. | active | Spec §3.1 F05, F05.2, F05.6–F05.7 | Spec Appendix A, spec Appendix D D11 |
| Q7 | Support guest use and email OTP as the only MVP sign-in method. | active | Spec F01.1–F01.2 | Spec Appendix A |
| Q8 | Use in-app notifications and account-batched reminder emails, with per-profile controls and reminders seven days and one day ahead. Web push is deferred. | active | Spec F08–F08.1 | Spec Appendix A |
| Q9 | Ship a mobile-first, Vietnamese-only web app with basic PWA support. | active | Spec §3.1 “Platform” | Spec Appendix A |
| Q10 | Accept five levels of dose-date precision and compute conservatively from uncertainty. | active | Spec F04.2 | Spec Appendix A |
| Q11 | Enter doses by disease, optionally select a product, and support one combination dose covering multiple diseases. | active | Spec F04.1 | Spec Appendix A |
| Q12 | Compute by disease with product-specific series and warn about switching when a same-product rule applies. | active | Spec F04.3, F05.3 | Spec Appendix A |
| Q13 | Use five assessment buckets and show TCMR and paid-service labels without prices. | active | Spec F05.4, F07 | Spec Appendix A |
| Q14 | Require sourced, versioned medical data and admin approval before publishing. | active | Spec F11.1–F11.5 | Spec Appendix A |
| Q15 | Defer profile sharing and represent the account–profile relationship as many-to-many. | active | Spec §3.2, §6 “Profile sharing” | Spec Appendix A |
| Q16 | Provide a printable vaccination history for each profile. | active | Spec F09 | Spec Appendix A |
| Q17 | Use VaxBook as the working name. | active | Spec title | Spec Appendix A |
| Q18 | Defer displaying prices and design for provider-specific price snapshots. | active | Spec §3.2, §6 “Pricing & price sync” | Spec Appendix A |
| Q19 | Design price sources so automated price feeds can replace manual entry later. | active | Spec §6 “Pricing & price sync” | Spec Appendix A |
| Q20 | Do not collect province. Explain that TCMR rollout can vary locally. | active | Spec F03.1, F05.4a | Spec Appendix A |
| Q21 | Schedule the MVP TCMR and common paid-service vaccines. RSV is information-only and appears in the pregnancy block during pregnancy. | amended (by EQ25) | Spec F05.8, F05.7, §7 | Spec Appendix A, spec Appendix D D11 |
| Q22 | Guest mode works without an account. Account sign-in uses email OTP only. | active | Spec F01.1–F01.2 | Spec Appendix A |
| Q23 | Pregnancy status includes an estimated delivery date and expires after that date. | active | Spec F05.7 | Spec Appendix A |
| Q24 | Let guests transfer local data into an account and let users delete individual profiles. | active | Spec F01.3, F01.4 | Spec Appendix A |
| Q25 | One individual operates the service and launches it first as a closed beta. | active | Spec §1.2, §9 | Spec Appendix A |
| Q26 | The admin MCP server edits data through changesets. Five AI roles review each submission before an admin can approve and publish it. | active | Spec F11.2–F11.5, F12–F13 | Spec Appendix A |
| Q27 | One account can manage multiple profiles. | active | Spec F03.1–F03.3 | Spec Appendix A |
| Q28 | Childhood-history uncertainty prompts an ask-a-doctor or test message only for applicable childhood milestones due before the choice, unless more specific history exists. | amended (by EQ13, EQ23) | Spec F04.5, F05.11 | Spec Appendix A, spec Appendix C |
| Q29 | Group reminder emails by account and let users control reminders per profile. | active | Spec F08 | Spec Appendix A |
| Q30 | Show a catalog without prices and link to provider listings. | active | Spec F07 | Spec Appendix A |
| Q31 | Seed from the vaccination booklet and give Ministry of Health documents priority in a conflict. | active | Spec F10.2, §7 “Seed data” | Spec Appendix A |
| Q32 | Offer public and personalized age schedule tables, with a list layout on mobile. | active | Spec F06 | Spec Appendix A |
| Q33 | Make catalog and rule edits through MCP changesets. | active | Spec F11.2, F12 | Spec Appendix A |
| Q34 | Review submitted revisions with five AI roles. | active | Spec F13 | Spec Appendix A |
| Q35 | Recommend a one-time doctor or pharmacist review of the rule set before public launch. | active | Spec §8 “Risks & mitigations”, §9 | Spec Appendix A |
| Q36 | Use VaxBook as the working name. | active | Spec title | Spec Appendix A |
| Q37 | Collect email for accounts and keep profile data minimal, with nickname, four birth-date precision levels, optional sex and no photos. | active | Spec §2 P4, §3.2, F01.1, F03.1 | Spec Appendix A |
| Q38 | Provide a four-tier disclaimer, a data-transparency page and a way to report data errors. | active | Spec F10.1–F10.3 | Spec Appendix A |
| Q39 | Admins approve and publish changesets after AI review. | active | Spec F11.2–F11.5, F13 | Spec Appendix A |
| Q40 | Seed from the vaccination booklet, record discrepancies and prefer Ministry of Health documents where they differ. | active | Spec F10.2, §7 “Seed data” | Spec Appendix A |
| Q42 | Support incomplete birth dates and unspecified sex, with conservative recommendations when those facts matter. | active | Spec F03.1, F05.5–F05.7 | Spec Appendix A |
| Q43 | Support both individual and family use with one account and multiple profiles. | active | Spec F03.1, F03.4 | Spec Appendix A |
| Q44 | The self profile is optional, and the UI follows the profile count. | active | Spec F03.2, F03.4 | Spec Appendix A |
| Q45 | Send grouped email reminders and in-app notifications, with per-profile settings. | active | Spec F08–F08.1 | Spec Appendix A |
| Q46 | Ask for history status on profile creation, show applicable unfinished milestones as unclear, and use a quick-button variant for certain adults. | amended (by EQ12, EQ22) | Spec F03.6, F04.5 | Spec Appendix A, spec Appendix C, spec Appendix D D9 |
| Q47 | Keep out-of-age, record-only and acknowledged items outside the buckets. With no dose given, distant starts are not yet scheduled. Distant continuing doses stay on series. | amended (by EQ2, EQ21, EQ25) | Spec F05.4–F05.4a, F05.7, F05.11 | Spec Appendix A, spec Appendix C |
| Q48 | Send one follow-up seven days after a due date when the dose is still unrecorded. | active | Spec F08.1 | Spec Appendix A |
| Q49 | Record immune, doctor-advised-against, postponed and declined declarations per disease. Active declarations take precedence over dose records. | amended (by EQ23) | Spec F04.6, F05.11 | Spec Appendix A, spec Appendix C |
| Q50 | Without storage consent, use guest mode. Withdrawal deletes server vaccination data while keeping the account. Explain these controls in the privacy section. | active | Spec F01.2, F01.5, F02.3 | Spec Appendix A |
| Q51 | Give admins an emergency control that suspends scheduling for a disease, series or rule. | active | Spec F11.8 | Spec Appendix A |
| Q52 | Allow email change and data export. The operator does not manually recover accounts. | active | Spec F01.6–F01.7, F10.2 | Spec Appendix A |
| Q53 | Require separate consent confirmation for another adult's profile and allow one shared confirmation for children. | active | Spec F03.5 | Spec Appendix A |
| Q54 | Use the adult quick-button wording for unfinished and forgotten-childhood milestones. Both choices require a timestamp, and confirmed unvaccinated history is computed normally. | active | Spec F03.6, F04.5 | Spec Appendix A, spec Appendix D D9 |

## SAD session

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| Q7 | Use Disease declaration for per-disease input and Assessment, Bucket, Block and Next dose for recommendation results. | active | GLOSSARY.md “Disease declaration” and “Recommendation results” | Spec Appendix B B1 |
| Q8 | A suspension targets a series, rule or disease. | active | Spec F11.8, SAD §5.1 “Input” | Spec Appendix B B3 |
| Q9 | The server owns account data. The browser keeps an in-memory cache only and clears it on logout. | active | SAD §6.3 “Account holders” | SAD §6.3 “Account holders” |
| Q15 | Use Disease declaration for per-disease input and Assessment, Bucket, Block and Next dose for recommendation results. | active | GLOSSARY.md “Disease declaration” and “Recommendation results” | Spec Appendix B B1 |
| Q22 | Tell beta users that data is not backed up and recommend periodic exports. | active | Spec F10.2, F01.4 | Spec Appendix B B2, ADR-0007 |
| Q26 | Keep the repository private during the beta. | history only | — | SAD §10 before #115; CONTRIBUTING.md “Ways to contribute” (repository is public) |
| Q30 | Plan a post-MVP git backup of editorial rule-set data that excludes personal data. | active | Spec §6 “Rule set backup via git”, SAD §14 | Spec Appendix B B4 |
| Q31 | Run the beta without backups. | active | Spec F01.4, F10.2 | Spec Appendix B B2, ADR-0007 |

## S1 review

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| Q1 | An invalid dose keeps the disease unclear, including after a valid repeat. Retain masked reasons and apply higher precedence where applicable. Pending clinical review. | active | Spec F05.10–F05.11, SAD §5.3 step 10, SAD §15 “Risks and open questions” | S1 review note (PR #21) |
| Q2 | Omit `nextDose` on every unknown assessment. | active | SAD §5.1 “Contract”, contracts/ruleset.schema.json `Assessment` | S1 review note (PR #21) |
| Q3 | Unparseable, out-of-range, future or before-birth dose dates make the record’s diseases unclear. A level-4 date value gives record-scoped `UNEXPECTED_VALUE`. Higher-precedence outcomes may mask the reason. | amended (by Engine and API Q35) | Spec F05.1, SAD §5.1 “Input errors” and §5.3 step 1 | S1 review note (PR #21), #13, #14 |
| Q4 | A first dose repeated after an uncounted first dose uses the minimum age alone to determine its earliest date. Pending clinical review. | active | SAD §5.3 step 7 “Repeated dose 1”, SAD §15 “Risks and open questions” | S1 review note (PR #21) |
| Q6 | For plans tied on due date, use the latest earliest date among the tied plans. | active | SAD §5.3 step 7 “Merge”, item 1 | S1 review note (PR #21) |

## Engine semantics

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| EQ1 | Add the greater of the buffer and seven days to the due date to compute overdue. A capped dose never shows as overdue. | active | Spec F05.2, F05.4, SAD §5.6 B1 | Spec Appendix C, SAD §5.6 B1 |
| EQ2 | With no dose given, a first dose due more than six months away is collapsed as not yet scheduled, with no reminder or attention-level contribution. | active | Spec F05.4–F05.4a, F08, SAD §5.6 B2 | Spec Appendix C, SAD §5.6 B2 |
| EQ3 | A due date after the maximum age is moved back to the last allowed day, with DUE_CAPPED_BY_MAX_AGE. | superseded (by EQ15) | — | Spec Appendix C, SAD §5.6 B3 |
| EQ4 | A series that can no longer be completed gets SERIES_MAY_NOT_COMPLETE, informational only. | superseded (by EQ15) | — | Spec Appendix C, SAD §5.6 B3 |
| EQ5 | All plans within a series must have the same dose count. | active | Spec F05.2 “Rule set validation”, SAD §5.2 `plans` | Spec Appendix C, SAD §5.6 B4 |
| EQ6 | Merge alternative plans within each series, then candidate series across the disease, then apply the maximum-age cap. | active | Spec F05.3, SAD §5.3 step 7 | Spec Appendix C, SAD §5.6 B5 |
| EQ7 | Cap imprecise dose dates at today. Check each candidate separately and count one-end maximum-age failures as possible. A definite failure leaves the dose uncounted. | amended (by Q56, Q62) | Spec F04.2, F05.10, SAD §5.3 steps 1 and 5 | Spec Appendix C, SAD §5.6 B7 |
| EQ8 | Waive the interval to an undated predecessor and count the dose as estimated when the undated chain can fit and the other applicable limits hold. | amended (by EQ20, Q98, Q99) | Spec F04.2, F05.10, SAD §5.3 step 5 “Undated predecessor” | Spec Appendix C, SAD §5.6 B7 |
| EQ9 | Use the missing-birth-date rules for milestones, intervals and birth-dependent limits. | superseded (by EQ19) | — | Spec Appendix C, SAD §5.6 B8 |
| EQ10 | With no doses, compare the brackets of each applicable birth sub-range. With doses, prefer the matching brackets with the most doses. | amended (by Q40, Q246, Q253) | Spec F05.3, F05.5, SAD §5.3 steps 3–4 | Spec Appendix C, SAD §5.6 B9 |
| EQ11 | A certain out-of-age outcome masks a level-4 history result according to the precedence layers. | amended (by EQ21) | Spec F04.2, F05.11, SAD §5.3 step 10 layer 5 | Spec Appendix C, SAD §5.6 B10 |
| EQ12 | Leave unfinished history by button or when no milestone is pending after a save. Without a birth date, exit is by button only. | amended (by EQ22, Q164, Q179) | Spec F03.6, SAD §5.3 step 11 “Compute historyIncompletePending” | Spec Appendix C, SAD §5.6 B11 |
| EQ13 | Forgotten childhood history applies only to childhood milestones due before the choice, including milestones evaluated against a later childhood-stage series. Specific known history takes precedence. | amended (by Q167, Q189) | Spec F04.5, SAD §5.3 step 10 layer 6 | Spec Appendix C, SAD §5.6 B12 |
| EQ14 | Consider catalog series including retired products for an unknown product. A complete off-catalog history can be estimated complete with `PRODUCT_NOT_IN_CATALOG`. | active | Spec F05.3, SAD §5.3 steps 3 and 6 | Spec Appendix C, SAD §5.6 B13 |
| EQ15 | After merging dates, cap them at the smallest applicable last allowed day. A dose held to that day is never overdue. | amended (by Q55, Q65, Q66, Q69, Q70, Q73, Q86, Q88, Q146) | Spec F05.4b, SAD §5.3 step 7 “Cap” and “Brackets above” | Spec Appendix C, SAD §5.6 B3 and B6 |
| EQ16 | When candidates disagree on maximum age, use `MIXED_PRODUCTS` if all doses have named products, or `CHECK_PRODUCT_NAME` if any product is unknown. | amended (by Q52, Q53, Q54, Q69, Q86) | Spec F05.3, F05.10, SAD §5.3 step 5 | Spec Appendix C, SAD §5.6 B6 |
| EQ17 | Compare substantive results across possible birth dates. Distance alone can agree. Cap the latest birth date at today and apply the applicable conservative age limits. | amended (by Q40, Q65, Q246) | Spec F05.5, SAD §5.3 step 4 | Spec Appendix C, SAD §5.3 step 4 |
| EQ18 | Label distant starts as not yet scheduled. Compare live-vaccine due dates with the delivery date by calendar month for the after-delivery note. | active | Spec F05.4a, F05.7, SAD §5.3 step 10 “Pregnancy” | Spec Appendix C, SAD §5.6 B2 |
| EQ19 | Without a birth date, retain milestone gaps and interval checks, skip dose-age validation, and return `NO_BIRTH_DATE` when the next dose depends on a birth-based limit. | active | Spec F05.5, SAD §5.3 steps 5 and 7 | Spec Appendix C, SAD §5.6 B8 |
| EQ20 | Place numbered undated and implied doses by position, check feasible placements, estimate the result, and use the earliest dated record as the first-dose anchor when needed. | active | Spec F04.1–F04.2, F05.10, SAD §5.3 steps 2, 5 and 7 | Spec Appendix C, SAD §5.6 B7 |
| EQ21 | Apply the eight precedence layers. Certain out of age masks history defaults and data uncertainty except when counting the questioned doses would complete the series. | amended (by Q64) | Spec F05.11, SAD §5.3 step 10 | Spec Appendix C, SAD §5.6 B10 |
| EQ22 | Determine pending history before suspension and pregnancy, test automatic exit after saves, and require the choice timestamp. Without birth data, exit by button only. | amended (by Q133, Q164, Q179) | Spec F03.6, F05.1, SAD §5.1 “Contract”, SAD §5.3 step 11 “Compute historyIncompletePending” | Spec Appendix C, SAD §5.6 B11 |
| EQ23 | Dose records override history declarations. Active acknowledged declarations override dose records. An expired postponement resumes scheduling and raises a notification. | active | Spec F04.2, F04.6, F08.1, SAD §5.3 step 10 layers 2 and 7, “History declarations” and “Acknowledged declarations over time” | Spec Appendix C, SAD §5.6 C |
| EQ24 | Boosters continue numbering after the primary series, use fixed or seasonal windows, follow the configured unknown-dose policy, and check dates across later rule segments. | amended (by Q153, Q155, Q156) | Spec F05.12, SAD §5.3 step 8 | Spec Appendix C |
| EQ25 | During pregnancy omit live products, recompute when non-live candidates remain, and flag possibly live doses in the look-back. The postpartum note lasts up to three months. | amended (by Q134, Q138) | Spec F05.6–F05.8, SAD §5.3 step 10 “Pregnancy” | Spec Appendix C |
| EQ26 | Validate dose dates against applicable series versions. Schedule from today's series, check later segments, and use the configured catch-up threshold or report no active series. | amended (by Q77, Q78, Q82, Q91, Q97, Q112, Q152, Q153) | Spec F05.1–F05.2, F05.10, SAD §5.2 and §5.3 steps 5 and 7 | Spec Appendix C |
| EQ27 | Display constants need no citation. Tolerance is validation-only, any plan can validate a dose, and switching requires two known products. Validate input separately. | active | Spec F04.3, F05.1–F05.3, F05.10, SAD §5.1–§5.3 | Spec Appendix C |

## Engine and API

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| Q23 | Defer CHECK_PRODUCT_NAME and MIXED_PRODUCTS from the product slice to the maximum-age slice. | history only | — | #14 |
| Q24 | Without doses, report out of age only if no bracket can still take a first dose across the birth-date range. | active | SAD §5.3 step 3 “Select the candidate series”, SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 10 layer 5 | #23 |
| Q25 | A start-age bracket has a required inclusive minimum and an optional exclusive maximum. | active | SAD §5.2 “Rule model” | #23 |
| Q26 | When candidate selection yields a list, seriesUsed records its candidates in rule-set order, including complete series. | active | SAD §5.1 “Contract”, SAD §5.3 step 3 “Select the candidate series” | #14 |
| Q27 | With several candidates and no dose, emit SAFEST_SERIES and merge first-dose dates using the latest of each date. | active | SAD §5.3 step 3 “Select the candidate series”, SAD §5.3 step 7 “Otherwise compute next dose” | #14 |
| Q28 | Emit ALTERNATIVE_PLANS once per candidate with alternative plans at the next dose number, in rule-set order. | active | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.4 “Reason code catalog” | #14 |
| Q29 | A retired catalog product does not trigger PRODUCT_NOT_IN_CATALOG. | active | SAD §5.3 step 6 “If the series is complete” | #14 |
| Q30 | An implied dose has unknown product and contributes every series. Identify implied positions from records alone. | active | SAD §5.3 step 2 “Assign positions”, SAD §5.3 step 3 “Select the candidate series” | #14 |
| Q31 | Count doses per candidate and keep minimum-constraint failures from any candidate. | active | SAD §5.3 step 5 “Validate the doses already given” | #14 |
| Q32 | Match each bracket against the possible dates of its counted first dose, with position-one and earliest-record fallbacks. | active | SAD §5.3 step 3 “Select the candidate series” | #23 |
| Q33 | A bracket covers the gap below it, starting at the previous bracket's maximum or at birth for the first bracket. | active | SAD §5.3 step 3 “Select the candidate series”, GLOSSARY.md “Start-age bracket” | #23 |
| Q34 | Keep all matching brackets tied for most doses and merge their dates conservatively. | active | SAD §5.3 step 3 “Select the candidate series” | #23 |
| Q35 | An unknown catalog product ID makes that record's diseases unclear. Free-text names are never matched to catalog products. | active | SAD §5.3 step 1, SAD §5.1 “Contract” | #14 |
| Q36 | Accept a dose product that does not list the disease, treating it as unknown for that disease. Reject that same mismatch on a series. | active | SAD §5.3 step 3 “Select the candidate series”, SAD §5.2 “Rule model” | #14 |
| Q37 | Without a birth date, every bracket may match a recorded first dose. Prefer the longest and report uncertainty when multiple brackets match. | active | SAD §5.3 step 3 “Select the candidate series” | #23 |
| Q38 | With no dose given, exclude retired products’ series. If none survives, including after bracket or age filtering, use every series and omit `products`. | amended (by Q50, Q72) | SAD §5.3 step 3 “Select the candidate series” | #14 |
| Q39 | Select a product tier before evaluating age brackets. A bracket miss never moves a dose to a lower tier. | active | SAD §5.3 step 3 “Select the candidate series” | #14, #23 |
| Q40 | Without doses, split the birth range at bracket changes and compare both ends of every sub-range. When readings agree, use the later end's output. | amended (by Q196, Q246, Q253) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | #23, PR #27 |
| Q41 | Add separate product and start-age fixtures while preserving the existing illustrative fixtures. | history only | — | #14, #23 |
| Q42 | The mixed-product maximum-age example requires a second dose after the first product's completion limit. | active | Spec F13.2 | #14 |
| Q43 | Warn when first-dose minimum ages differ within a group. Report start-age uncertainty without adding an estimated flag for that mismatch alone. | active | SAD §5.2 “Rule model”, SAD §5.3 step 3 “Select the candidate series”, SAD §5.4 “Reason code catalog” | #23 |
| Q44 | Apply the birth and dose narrowing checks for affected clauses only when the candidate series list is unchanged. | active | SAD §5.7 “Engine testing” | #23 |
| Q45 | Limit dose 1 by the product group’s last bracket maximum, read at the oldest birth date of the evaluated sub-range. | amended (by Q55, Q73, Q146) | SAD §5.2 “Rule model” (startAge), SAD §5.3 step 4 “Maximum ages”, SAD §5.3 step 7 “Maximum-age limits”, Spec F05.4b | #23 |
| Q46 | Require an explicit live-vaccine boolean on every catalog product. | active | SAD §5.2 “Rule model”, contracts/ruleset.schema.json Product | #14 |
| Q47 | A beyond-series dated dose that fails the undated chain through its first-dose interval reports minInterval in its checks. | active | SAD §5.3 step 5 “Undated predecessor” | #14 |
| Q48 | Cap implied dose numbers at the length of the longest candidate remaining after bracket selection. | active | SAD §5.3 step 3 “Select the candidate series”, SAD §5.4 “Reason code catalog” | #23 |
| Q49 | A floating undated record can be the first dose for matching a start-age bracket. | active | SAD §5.3 step 3 “Select the candidate series” | #23 |
| Q50 | When age filtering leaves only retired candidates, retry across all groups and leave products empty. | amended (by Q72) | SAD §5.3 step 3 “Select the candidate series” | #23 |
| Q51 | Deliver maximum ages, caps, effective dating and later-segment checks in separate engine slices. | history only | — | #15 |
| Q52 | A definite maximum-age failure disagrees with a candidate that counts the dose or completes without checking it. Retain possible failures. | active | SAD §5.3 step 5 “Validate the doses already given” | #15 |
| Q53 | A catalog product that does not list the disease counts as unknown when choosing the product-disagreement reason. | active | SAD §5.3 step 5 “Validate the doses already given”, GLOSSARY.md “Named product” | #15 |
| Q54 | A single named retired or free-text product can trigger MIXED_PRODUCTS when candidates disagree. | active | SAD §5.3 step 5 “Validate the doses already given”, Spec F05.3 | #15 |
| Q55 | For a given first dose, apply the lesser of the series start maximum and the product group's last bracket maximum. | active | SAD §5.3 step 5 “Validate the doses already given”, SAD §5.2 “Rule model” | #15 |
| Q56 | Check undated slots against maximum ages using their earliest feasible dates. A best-case failure is definite and a worst-case-only failure is possible. | amended (by Q84, Q87) | SAD §5.3 step 5 “Validate the doses already given”, SAD §5.3 step 5 “Undated predecessor” | #15 |
| Q57 | DOSE_AFTER_MAX_AGE carries checks, dose and number. CHECK_PRODUCT_NAME and MIXED_PRODUCTS take no parameters. | active | SAD §5.4 “Reason code catalog” | #15 |
| Q58 | When birth-date readings disagree and any carries an age-limit or later-rule reason, prompt for the full birth date at any precision. | amended (by Q108) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.4 “Reason code catalog” | #15 |
| Q59 | Without birth data, return NO_BIRTH_DATE for a next dose subject to a maximum completion age. | active | SAD §5.3 step 7 “Otherwise compute next dose”, Spec F05.5 | #15 |
| Q60 | Reject invalid spans and age limits certainly at or below the minimum. Warn on a possible conflict and on the documented series feasibility conditions. | active | SAD §5.2 “Rule model” | #15 |
| Q61 | Add maximum-age fixtures without changing the existing product fixture. | history only | — | #15 |
| Q62 | Keep both definite minimum and maximum failures. Otherwise combine possible failures in one reason, and omit possible checks for uncounted doses. | active | SAD §5.3 step 5 “Validate the doses already given” | #15 |
| Q63 | Deliver precedence of certain out of age over data uncertainty in the maximum-age slice. | history only | — | #28 |
| Q64 | Use the counted view for certainty. Out of age masks uncertainty only when every candidate is certainly out and none would be complete. | amended (by Q85) | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.3 step 10 layer 5 | #28 |
| Q65 | Use the oldest possible birth date for maximum-age filtering and caps. Use each evaluated birth date's own limits for certainty. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 7 “Otherwise compute next dose” | #28 |
| Q66 | When a next dose still fits but the series cannot finish, cap the dates at the dose's limit and report SERIES_MAY_NOT_COMPLETE without overdue. | active | SAD §5.3 step 7 “Otherwise compute next dose”, Spec F05.4b | #28 |
| Q67 | Expose lastDay on both maximum-age cap reasons so clients can display the limiting date. | active | SAD §5.4 “Reason code catalog” | #28 |
| Q68 | Capped and uncapped results disagree. Capped results also disagree when their last allowed days differ. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | #28, PR #31 |
| Q69 | Judge each incomplete candidate against its own earliest date. All certainly out and none complete gives out of age. Mixed feasibility can give product uncertainty. | amended (by Q75, Q86, Q88) | SAD §5.3 step 7 “Otherwise compute next dose” | #28 |
| Q70 | Find the latest day from which the remaining doses, each placed at its earliest allowed date under a feasible plan, can finish within the age limit. | active | SAD §5.3 step 7 “Otherwise compute next dose”, Spec F05.4b | #28 |
| Q71 | The engine returns the next dose only. Consumers may display the remaining chain. | active | SAD §5.3 step 7 “Maximum-age cap”, Spec F05.4b | #28 |
| Q72 | With no dose given, retry age filtering across retired series when no non-retired series survives, and omit products in the fallback. | active | SAD §5.3 step 3 “Select the candidate series” | #28 |
| Q73 | Compute the first-dose bracket limit at the oldest birth date of the evaluated sub-range, using the applicable last bracket maximum. | amended (by Q146) | SAD §5.2 “Rule model” (startAge), SAD §5.3 step 4 “Maximum ages”, SAD §5.3 step 7 “Maximum-age limits”, Spec F05.4b | #28 |
| Q74 | Out of age keeps the candidate series and masked reasons when selection ran with recorded doses. No-dose out of age omits seriesUsed. | active | SAD §5.1 “Contract”, SAD §5.3 step 10 layer 5 | #28 |
| Q75 | An undated history stays unclear if any counted-view candidate can still take another dose or is complete. | active | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.3 step 10 layer 5 | #28 |
| Q76 | Defer adding a series kind until a consumer needs it. | history only | — | #29 |
| Q77 | Use half-open validity windows. For every part of a dose's date range, judge a whole applicable version that meets tier, reach and dose-count requirements. | amended (by Q93, Q94, Q95, Q96, Q106, Q107, Q109, Q116) | SAD §5.2 “Rule model”, SAD §5.3 step 5 “Rule versions” | #29 |
| Q78 | Apply catch-up to any schedulable next dose after capping and later-segment checks. Use the shown earliest date and retain masked reasons. | amended (by Q91, Q92, Q108, Q110, Q125, Q128) | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.3 step 7 “Later segments”, Spec F05.2 | #29 |
| Q79 | Apply tolerance throughout given-dose validation, including undated chains and gap searches. Compute next-dose dates and limits without tolerance. | amended (by Q90) | SAD §5.3 step 5 “Validate the doses already given”, SAD §5.3 step 5 “Undated predecessor”, Spec F05.10 | #29 |
| Q80 | Reject tolerance expressed in units other than days or weeks. | active | SAD §5.2 “Rule model” | #29 |
| Q81 | Remove the obsolete unsupported-shape engine error and bridge error kind. | history only | — | #29 |
| Q82 | A scheduled disease with no current series is unclear even if its history completed an ended series. | active | SAD §5.3 step 3 “Effective dating”, Spec F05.1 | #29 |
| Q83 | A floating undated dose can rescue an otherwise invalid dated dose by shifting its position. Count the rescued dose with a possible invalidity reason. | active | SAD §5.3 step 5 “Undated predecessor” | #28 |
| Q84 | Bound an undated slot's maximum-age range by its closing dose or today. If its earliest feasible date overshoots, use the closing bound's earliest day. | active | SAD §5.3 step 5 “Maximum ages on undated doses” | #28 |
| Q85 | In the counted view, count all records at the positions reached when their validity is ignored, including floating doses. | active | SAD §5.3 step 5 “Two views of the walks” | #28 |
| Q86 | Use each candidate's own earliest date for out-of-age conclusions. Use the merged earliest date to distinguish a cap from product uncertainty. | active | SAD §5.3 step 7 “Otherwise compute next dose” | #28 |
| Q87 | For a definite maximum-age verdict, check the undated slot on a chain that skips uncounted dated records. | active | SAD §5.3 step 5 “Maximum ages on undated doses” | #28 |
| Q88 | Drop plans whose own earliest feasible date exceeds their limit before selecting a plan. A candidate is out when every plan is dropped. | active | SAD §5.3 step 7 “Otherwise compute next dose” | #28 |
| Q89 | An uninitialized Go span gives REQUIRED for catchUpAfterAge and INVALID_VALUE for tolerance. An explicit P0D tolerance is valid. | active | SAD §5.2 “Rule model” | #29 |
| Q90 | Tolerance applies in every step-5 comparison, including the undated feasibility chain, slot placement ranges and gap search. Maximum ages, limits, F and next-dose dates stay unchanged. | active | SAD §5.2 “`tolerance` semantics”, SAD §5.3 step 5 “Undated predecessor” | #29 |
| Q91 | The catch-up comparison uses the date the merged result would show, bounded below by today. | active | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.3 step 7 “Later segments” | #29 |
| Q92 | A catch-up block retains step-seven reasons as masked, including the cap's last day. Place CATCH_UP_ASK_DOCTOR before a trailing ON_TRACK. | active | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.4 “Reason code catalog” | #29 |
| Q93 | A version that only possibly covers the first-dose age can soften a definite failure to a possible one. A certain match can validate it. | amended (by Q106, Q107) | SAD §5.3 step 5 “Rule versions” | #29 |
| Q94 | Use a version from the dose product's tier in that segment and the applicable product group. Exclude fallback-only matches and unchanged current twins. | amended (by Q109, Q116) | SAD §5.3 step 5 “Rule versions” | #29 |
| Q95 | Use a version's bracket reach in its own segment. A lone series in its group covers every age for matching. | active | SAD §5.3 step 5 “Rule versions” | #29 |
| Q96 | A version can validate today's series' final dose only when that position is also final in the version. | active | SAD §5.3 step 5 “Rule versions” | #29 |
| Q97 | Check all later segments starting by overdue. Merge a valid suffix across them, with incompatible dates, outcomes or products giving RULE_CHANGE_PENDING. | amended (by Q104, Q110, Q112, Q122, Q123, Q124, Q125, Q126, Q128) | SAD §5.3 step 7 “Later segments”, Spec F05.1 | #29, #36 |
| Q98 | A trailing undated slot is definitely too early only when every feasible placement allowed by the dose positions fails its minimum interval. | active | SAD §5.3 step 5 “Undated predecessor” | #35 |
| Q99 | Test the undated slot through intervening implied positions and use the next dated record's latest possible day to bound each placement. | active | SAD §5.3 step 5 “Undated predecessor” | #35 |
| Q100 | The undated-dose property excludes step-two failures, product disagreement and days that move a dated record counted by a candidate to a different position. | active | SAD §5.7 “Engine testing” | #35 |
| Q101 | Land the undated-chain fix before adding tolerance and effective dating. | history only | — | #35 |
| Q102 | Keep the existing maximum-age bound for undated slots while refining the minimum-interval gap search. | active | SAD §5.3 step 5 “Maximum ages on undated doses” | #35 |
| Q103 | A slot already demoted by the gap search adds a possible failure during floating-dose placement and rescue. | active | SAD §5.3 step 5 “Undated predecessor” | #35 |
| Q104 | At later boundaries, move rules and evaluation-date checks to the boundary while keeping observed input ranges and undated feasibility bounded by real today. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q105 | Use applicable version plans in a demote-only minimum check for the last trailing fixed undated slot. It can soften a definite failure. | active | SAD §5.3 step 5 “Undated predecessor” (“Trailing slot envelope”) | #29 |
| Q106 | When no first dose counts, bound the version test from the oldest birth date to the judged dose's latest day or the floating placement's bound. | active | SAD §5.3 step 5 “Rule versions” | #29 |
| Q107 | A version valid at only some possible birth dates is a possible match. Also test the lenient combination of oldest minimums and youngest maximums. | active | SAD §5.3 step 5 “Rule versions” | #29 |
| Q108 | If catch-up applies at the oldest birth date only, prompt for full birth date. Include candidates removed only by the oldest birth date's age limits. | active | SAD §5.3 step 7 “Otherwise compute next dose”, SAD §5.3 step 7 “Later segments” | #29 |
| Q109 | An unchanged current twin prevents a series from acting as a historical version for doses whose current tier holds the twin or whose product is unknown. | active | SAD §5.3 step 5 “Rule versions”, GLOSSARY.md “Validity segment” | #29 |
| Q110 | A later run blocked solely by its catch-up check still contributes dates and candidates. Reapply catch-up when choosing the merged result. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q111 | Split the windowed-bracket property failures into a follow-up test issue. | history only | — | #36, #40 |
| Q112 | Across later segments, use the first day of the continuous valid suffix through overdue. Due and overdue take their latest values. | active | SAD §5.3 step 7 “Later segments”, Spec F05.1 | #36 |
| Q113 | Skip a backdated first-dose day in the property only when its reached bracket is outside today's choice and every plan rejects that day's minimum age. | active | SAD §5.7 “Engine testing” | #40 |
| Q114 | Split test hardening into two PRs, with determinism and concurrency first. | history only | — | #40 |
| Q115 | File the unknown-product safety defect separately from later-segment work. | history only | — | #40, #39 |
| Q116 | A version for an unknown or different product must be in the candidate's group and every catalog product's tier on that day. | active | SAD §5.3 step 5 “Rule versions” | #39 |
| Q117 | A version valid for only some product tiers cannot soften a definite failure of a dose with unknown product. | active | SAD §5.3 step 5 “Rule versions” | #39 |
| Q118 | Land unknown-product version safety before later-segment scheduling. | history only | — | #39, #36 |
| Q119 | For bracket selection with unknown products, use strict and lenient rule versions and take the hull of their first-dose possibilities. | amended (by Q120) | SAD §5.3 step 5 “Rule versions” | #39 |
| Q120 | When strict and lenient walks differ, include the strict fallback and unknown or other-product records tried at position one from the lenient first dose onward. | active | SAD §5.3 step 5 “Rule versions” | #39 |
| Q121 | Defer the S4d no-dose bracket gap to P1 issue #46 and record it as a known gap with one property exemption. | superseded (by Q146) | — | #36, #46 (PR #78 closes the gap) |
| Q122 | If today's product list is empty and a later run can offer a product, return RULE_CHANGE_PENDING. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q123 | Compare boundaries and candidate series of later runs only when results show dates. A later-run difference alone keeps the ordinary birth-date hint. | amended (by Q127, Q130) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 7 “Later segments” | #36 |
| Q124 | For a no-dose merge, cap using candidates of listed products and candidates offering none. Once any dose exists, include all candidates at that position. | amended (by Q126) | SAD §5.3 step 7 “Later segments” | #36 |
| Q125 | When today's only block is catch-up, merge later runs against the pre-catch-up dates. The segment containing the merged earliest date decides catch-up. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q126 | A product-list reduction narrows cap candidates only before any recorded, implied or floating dose. Candidates that offer no product still constrain that cap. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q127 | A later-run difference alone does not require the full birth date. Apply the usual precision and age-reason hint conditions. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 7 “Later segments” | #36 |
| Q128 | If the merge fails, retain today's catch-up only when today's own earliest date precedes the first later boundary. Otherwise report RULE_CHANGE_PENDING. | active | SAD §5.3 step 7 “Later segments” | #36 |
| Q129 | Renumbered as Q146 with the same answer: limit a first-dose result by the later brackets its dates can reach. | amended (by Q148, Q197) | SAD §5.3 step 7 “Brackets above”, Spec F05.4b | #46, PR #78 |
| Q130 | Compare the later-run key only for dated results. Matching blocking reasons agree for undated results regardless of later runs examined. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 7 “Later segments” | #47 |
| Q131 | Suspension and history cut-offs see every contributing later run, birth-date sub-range and applicable extra-dose reading. Preserve the displayed series list. | amended (by Q164, Q165, Q166, Q167, Q168, Q183, Q184, Q190, Q254) | SAD §5.3 step 10 layers 3, 6 and 7, Spec F03.6 and F11.8 | #53 |
| Q132 | Evaluate possibly additional doses both counted and set aside. Any substantive difference gives DOSE_POSSIBLY_EXTRA. Otherwise retain the counted reading. | amended (by Q152, Q164, Q179) | SAD §5.3 step 2 “Readings agree”, SAD §5.2 “Rule model”, Spec F05.2 | #56 |
| Q133 | Ignore obsolete declarations, clamp future choice dates to today, and reject malformed bridge strings. Pregnancy dates are validated only for pregnant status. | amended (by Q172, Q178) | SAD §5.1 “Contract”, Spec F05.7 and F11.5 | #62 |
| Q134 | During pregnancy recompute dates and caps from non-live candidates when available. Otherwise keep the original dates and remove live products. | active | SAD §5.3 step 10 “Pregnancy” (“Recompute without live candidates”), Spec F05.7 | #64 |
| Q135 | Keep finite rule validity and dates beyond a start-age bracket as authoring warnings after later-rule and bracket safety checks ship. | amended (by Q147, Q154) | SAD §5.2 “Rule model”, Spec F05.2 | #63, #46 |
| Q137 | Reject a booster whose validity includes any day its named primary series is out of effect. An omitted bound is unbounded. | active | SAD §5.2 “Rule model”, Spec F05.2 | #63 |
| Q138 | While pregnant, report possibly live doses from three months before setAt through today. | amended (by Q178) | SAD §5.3 step 10 “Pregnancy”, Spec F05.7 | #64 |
| Q139 | Reject series and rules on infoOnly and pregnancyInfoOnly diseases. Reject pregnancyConsider on pregnancyInfoOnly and allow it on infoOnly. | amended (by Q141) | SAD §5.2 “Rule model” | #63 |
| Q140 | The #50 triage summary cites this ID only as the endpoint of “Q137–Q140”. No work issue records a decision. | history only | — | #50 |
| Q141 | Allow pregnancyConsider on infoOnly diseases so they can carry IN_PREGNANCY. Reject it on pregnancyInfoOnly diseases. | active | SAD §5.2 “Rule model”, Spec F05.7 | PR #73, #66 |
| Q142 | For an imprecise birth date, check that listed products count on shown dates. A stricter exact cap from an unlisted product alone does not fail. | active | SAD §5.7 “Engine testing” | PR #75 |
| Q143 | Tell users the recommendation is about to change or to seek advice after delivery. Use the four approved admin messages for the new validation findings. | active | Spec F05.1, F05.7 and F11.4 | PR #76 |
| Q144 | Use one DOSE_POSSIBLY_EXTRA message asking for the dose date, vaccine name or birth date in every case. | active | Spec F05.2, SAD §5.4 “DOSE_POSSIBLY_EXTRA” | PR #76 |
| Q145 | Accept the proposed spec clarifications that match the merged history, suspension, precedence and booster behavior. | history only | — | PR #76 |
| Q146 | Cap a shown first dose by the limits of later brackets it can reach, including when records exist but none counts as dose one. | amended (by Q148, Q197) | SAD §5.3 step 7 “Brackets above”, Spec F05.4b | PR #78 |
| Q147 | Keep DUE_PAST_BRACKET_MAX as an authoring hint after capping first-dose dates at limits of the brackets they can reach. | active | SAD §5.2 “Rule model”, Spec F05.2 and F11.4 | PR #78 |
| Q148 | Apply the later-bracket cap to any next first dose, even when recorded doses failed to count. | active | SAD §5.3 step 7 “Brackets above” | PR #78 |
| Q149 | Share backing storage for compiled later-bracket slices within a product group. | history only | — | PR #78 |
| Q150 | Re-derive the changed capped sub-range test and independently pin disagreement between different last days. | history only | — | PR #78 |
| Q151 | Give brackets within a generated product group identical first-dose minimum ages when exercising the maximum-age property. | active | SAD §5.7 “Engine testing” | PR #78 |
| Q152 | An extra-dose or same-product rule applies when in effect today or on a possible day of the dose. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #79; follow-up #68 (doses given before `validFrom`) |
| Q153 | A booster's afterSeries names one series ID and does not follow reissues. Author a successor booster alongside a successor primary series. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #79 |
| Q154 | Keep RULE_VALIDITY_BOUNDED as an authoring hint to compare the successor's dates. | active | SAD §5.2 “Rule model”, Spec F11.4 | PR #79 |
| Q155 | Check a booster's dates against every boundary through overdue using real today in booster formulas. Disagreement gives RULE_CHANGE_PENDING. | active | SAD §5.3 step 8 “Periodic boosters”, Spec F05.12 | PR #79 |
| Q156 | An estimated history booster is due only when every later segment through overdue agrees on treatAsDue, dose number and overdue date. | active | SAD §5.3 step 8 “Periodic boosters”, Spec F05.12 | PR #79 |
| Q157 | Use in-test whole assessments for bounded rule windows to keep warning-producing data out of global fixtures. | history only | — | PR #79 |
| Q158 | Record each spec version in the header and summarize its changes in a new appendix. | active | CODING_STANDARDS.md “Documentation” | PR #80 |
| Q159 | Correct earlier appendix entries in place while preserving their historical context. | active | CODING_STANDARDS.md “Documentation” | PR #80 |
| Q160 | Apply merged behavior in the normative spec section, update its `.vi.md` copy and record the change in both version tables in the same PR. | active | CODING_STANDARDS.md “Documentation” | PR #80 |
| Q161 | Two SAD lines were updated in place with no line added, because the SAD was then cited by line number. | superseded (by Q214, Q218) | — | PR #80 |
| Q162 | Reuse applicable UI and admin messages when a change adds cases to an existing reason. | active | CODING_STANDARDS.md “Documentation” | PR #80 |
| Q163 | Label nonblocking rule-set validation warnings “Warnings (authoring hints)”. | active | CODING_STANDARDS.md “Documentation” | PR #80 |
| Q164 | Keep NOT_ENTERED from either reading. The set-aside reading also contributes series for suspension when both readings agree. | amended (by Q179, Q181, Q257) | SAD §5.3 step 2 “Readings agree”, SAD §5.3 step 11 “Compute historyIncompletePending”, Spec F03.6 and F11.8 | #81, PR #88 |
| Q165 | A suspension covers an unchanged later reissue when a contributing series' shown dates reach its boundary. | amended (by Q183) | SAD §5.3 step 7 “Later segments”, SAD §5.3 step 10 layer 3, Spec F11.8 | #82, PR #89 |
| Q166 | A booster result can be suspended by the rules or series used by an agreeing later check, including checks of history-derived boosters. | amended (by Q184, Q254) | SAD §5.3 step 8 “Periodic boosters”, SAD §5.3 step 10 layer 3, Spec F11.8 | #82, PR #89 |
| Q167 | Forgotten childhood history also recognizes a childhood-stage series from a joined later run. | active | SAD §5.3 step 10 layer 6, Spec F04.5 | #82, PR #89 |
| Q168 | Suspension sees series removed only by oldest-birth-date limits in agreeing birth sub-ranges and in joined later runs. | amended (by Q190) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 10 layer 3, Spec F11.8 | #81, PR #88 |
| Q169 | Run the engine property suite in scheduled CI at ten times the default sample count. | active | SAD §5.7 “Engine testing” | #83, PR #90 |
| Q170 | Enforce first-dose bracket safety across the entire birth range in the engine. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.4a–F05.4b and F05.5 | #84, PR #91 |
| Q171 | For the no-dose out-of-age shape, exclude records set aside as certainly additional. Any other recorded dose can preserve seriesUsed. | active | SAD §5.1 “Contract”, SAD §5.3 step 10 layer 3, Spec F05.4a | #84, #86, PR #91, PR #93 |
| Q172 | Validate dueDate and setAt only for pregnant status. For an invalid status, report INVALID_VALUE without checking its dates. | active | SAD §5.1 “Contract”, Spec F05.7 | #85, PR #92 |
| Q173 | When birth-date readings disagree and no date is shown, suspension reads the latest end's series. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.3 step 10 layer 3 | #81, PR #88 |
| Q174 | A distance-only birth-end difference can leave a pregnancy item not yet scheduled with the after-delivery note when both readings omit live products. | active | SAD §5.3 steps 4 and 10 “Pregnancy”, Spec F05.5 and F05.7 | #68 |
| Q175 | The non-live pregnancy pass adds only retired series in its fallback. When that pass cannot supply a result, keep the ordinary retry across all groups. | active | SAD §5.3 step 3 “Select the candidate series”, SAD §5.3 step 10 “Pregnancy” | #68 |
| Q176 | A completed series with no booster in effect today has no booster date. Evaluate the booster once its validity begins. | active | SAD §5.3 step 8 “Periodic boosters” | #68 |
| Q177 | Reject an extra-dose rule if a concurrent series can offer its product at an age where that rule may set the dose aside. | active | SAD §5.2 “Rule model”, Spec F05.2 and F11.4 | #85, PR #92 |
| Q178 | For a future pregnancy setAt, use the due date minus ten months, clamped to today. | amended (#117: for every setAt, use the earliest of setAt, that day and today) | SAD §5.3 step 10 “Pregnancy”, Spec F05.7 | #68, #117 |
| Q179 | Carry NOT_ENTERED from the set-aside reading whether the readings agree or disagree, without changing the displayed bucket solely for that reason. | active | SAD §5.3 step 2 “Two readings” (“Readings disagree” and the closing bullet), SAD §5.3 step 11 “Compute historyIncompletePending”, Spec F03.6 | PR #88 |
| Q180 | Agreeing readings need no union of applied rules or earliest due date because layers 6 and 7 run inside each reading. | amended (by Q257) | SAD §5.3 step 2 “Readings agree”, SAD §5.3 step 10 layer 3 | PR #88 |
| Q181 | For agreeing extra-dose readings, suspension also sees series used in the set-aside reading. With disagreement use the counted reading's series, which stay displayed. | active | SAD §5.3 step 2 “Readings agree”, SAD §5.3 step 10 layer 3, Spec F11.8 | PR #88 |
| Q182 | Record the extra-dose precedence clarifications for the next spec sync. | history only | — | PR #88 |
| Q183 | At a skipped boundary, suspension sees unchanged reissues of result-producing series only. | active | SAD §5.3 step 7 “Later segments”, Spec F11.8 | PR #89 |
| Q184 | For a history-derived booster, suspension sees each agreeing later check's booster rule and contributing series. | active | SAD §5.3 step 8 “Periodic boosters”, Spec F11.8 | PR #89 |
| Q185 | A failed later booster check preserves suspension targets from the earlier checks that agreed. | active | SAD §5.3 step 8 “Periodic boosters”, Spec F11.8 | PR #89 |
| Q186 | Use the latest agreeing birth end's later-booster rule IDs. | history only | — | PR #89 |
| Q187 | A later history-booster check uses the no-dose series selected for that same birth date in the later segment. | active | SAD §5.3 step 8 “Periodic boosters”, Spec F11.8 | PR #89 |
| Q188 | Record the later-segment suspension and history clarifications for the next spec sync. | history only | — | PR #89 |
| Q189 | Treat a milestone checked against a childhood-stage later version as a childhood milestone. | active | SAD §5.3 step 10 layer 6, Spec F04.5 | PR #89 |
| Q190 | Suspension sees series that a joined later run removed solely because of the oldest possible birth date's age limits. | active | SAD §5.3 step 7 “Later segments”, SAD §5.3 step 10 layer 3, Spec F11.8 | PR #89 |
| Q191 | Scale the default property run count with the Go test flag -property-scale. | active | SAD §5.7 “Engine testing” | PR #90 |
| Q192 | When both possibly-extra readings are unclear and agree, display the counted reading's reasons, with the separately carried history reason where applicable. | active | SAD §5.3 step 2 “Readings agree”, SAD §5.7 “Engine testing” | PR #90 |
| Q193 | When checking dose-date narrowing, compare a certainly set-aside dose as removed and exercise that branch with a non-vacuity counter. | active | SAD §5.7 “Engine testing” | PR #90 |
| Q194 | Run the native high-sample property job weekly and on demand, with read-only permissions and a 25-minute test budget. | active | SAD §5.7 “Engine testing” | PR #90 |
| Q195 | Run the first manual property workflow after merge and link the run in the PR. | history only | — | PR #90 |
| Q196 | For no-dose dates, compare each shown product group's last allowed day against limits of older possible births and later validity segments. | amended (by Q234, Q246, Q247, Q248, Q253) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | PR #91 |
| Q197 | A first dose is certainly out of age only if no later bracket can still take it at its earliest entry date. | active | SAD §5.3 step 7 “Brackets above”, Spec F05.4a–F05.4b | PR #91 |
| Q198 | When out-of-age certainty fails at first dose, use BIRTH_DATE_IMPRECISE with the full-date hint even for an exact birth date. Wording follow-up is in #68. | active | SAD §5.3 step 3 “Maximum ages, no dose yet”, Spec F05.4b | PR #91 |
| Q199 | Apply the bracket and birth-range spec clarifications in the next bilingual spec sync. | history only | — | PR #91 |
| Q200 | Include the over-limit row and the birth-end difference list in the planned spec sync. | history only | — | PR #91 |
| Q201 | Scale the no-dose birth-range oracle. Keep the windowed bracket seed regression at its fixed sample count while its oracle gap is tracked in #68. | active | SAD §5.7 “Engine testing” | PR #91 |
| Q202 | A gap before a later usable bracket gives BIRTH_DATE_IMPRECISE with the full-date hint at every precision. Wording follow-up is in #68. | active | SAD §5.3 step 3 “Maximum ages, no dose yet”, SAD §5.3 step 7 “Brackets above”, Spec F05.4b | PR #91 |
| Q203 | Report EXTRA_DOSE_PRODUCT_OFFERED_BEFORE_MAX_AGE on the rule's product, once per conflicting series, with series ID and product in the parameters. | active | SAD §5.2 “Rule model”, Spec F05.2 and F11.4 | PR #92 |
| Q204 | For extra-dose authoring validation, the written start-age minimum does not bound the earliest offered date because bracket reach includes the gap below. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #92 |
| Q205 | Compare the shown dose's minimum age directly. For chain bounds use conservative month lengths and subtract tolerance only from already counted doses. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #92 |
| Q206 | For chain bounds, consider all series of a named product across windows, or all disease series for a generic product group. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #92 |
| Q207 | A generic series can offer a product on a shared validity day when no product-specific series covers that day. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #92 |
| Q208 | The extra-dose offer check needs no booster or imprecise-birth term. Boosters offer no products, and possibly additional dose uncertainty suppresses dates. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #92 |
| Q209 | For DUE_PAST_BRACKET_MAX, compare first-dose due and overdue terms including grace and buffer. Skip empty brackets. | active | SAD §5.2 “Rule model” | PR #92 |
| Q210 | Pass snapshots explicitly to the oracle helper. With no snapshot it counts every record. | history only | — | PR #93 |
| Q211 | Require the dose-date oracle to exercise a case where the selected product tier stays the same across the evaluated dates. | active | SAD §5.7 “Engine testing” | PR #93 |
| Q212 | After removing live candidates, retain only the first copy of each identical reason. | active | SAD §5.3 step 10 “Pregnancy” | PR #93 |
| Q213 | The possibly-additional-dose property compares the entire next dose and exercises the case where one reading would complete over an unknown result. | active | SAD §5.7 “Engine testing” | PR #93 |
| Q214 | Cite numbered sections, step and layer names, or the opening words of an example row. Cite code by function. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q215 | Coverage-manifest rows retain `spec:<line>` keys and verbatim F13.2 opening words as labels. TestCoverageManifest checks block position so moved or reworded rows fail. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q216 | Keep the engine package comment aligned with the SAD precedence and reason catalog. Apply no new rule through a comment. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q217 | Use the English gloss from the source spec or SAD when quoting a Vietnamese UI string in a code comment. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q218 | Use stable document headings and code function names for citations. Preserve dated research snapshots as written. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q219 | Use the same section-based citations in engine fixture and golden READMEs. | active | CODING_STANDARDS.md “Documentation” | PR #94 |
| Q220 | Fold the identified stale engine comments into the citation rewrite. | history only | — | PR #94 |
| Q221 | Embed the engine snapshot until the editorial store exists. Load it through engine validation and accept illustrative data only in dev. | amended (by Q289) | SAD §5.8 “Delivery to the browser” | #104, PR #107 |
| Q222 | Serve the engine snapshot contract directly. Add display members as optional when first used, and keep them in the published snapshot. | active | SAD §5.8 “Delivery to the browser”, SAD §5.2 “Rule model” | #104, PR #107 |
| Q223 | Reject unknown snapshot members. When the editorial store is live, roll back the snapshot before rolling back a binary that cannot decode it. | active | SAD §5.1 “The contract grows additively”, SAD §10 “Infrastructure and deployment”, “CI/CD” item “Rollback” | #104, PR #107 |
| Q224 | Return suspensions as an array from the current rule-set endpoint. Omit them from profile bundles. | active | SAD §5.8 “Delivery to the browser”, SAD §4 “Components in the vaxbook binary” profiles row | #104, PR #107 |
| Q225 | Give the lowercase SHA-256 of exact served bytes. Validate the URL-safe version at startup and serve published bytes verbatim. | active | SAD §5.8 “Delivery to the browser”, contracts/openapi.yaml RuleSetCurrent | #104, PR #107 |
| Q226 | Ship only account-level consent kinds in #105. Defer adultProfile, which needs a profile, to #106. | history only | — | #105, PR #108 |
| Q227 | Define current consent and disclaimer text versions as server constants. Reject stale versions on grants and disclaimer acceptances. | active | SAD §6.1 “User data”, “Consent and disclaimer versions” | #105, PR #108 |
| Q228 | Append a consent record only when state or text version changes. Repeating the same request succeeds without an additional row. | active | SAD §6.1 “User data”, SAD §8 “API” | #105, PR #108 |
| Q229 | Return account consent and disclaimer state from /me and adult profile consent on the profile resource. | active | SAD §8 “API”, contracts/openapi.yaml Me and Profile | #105, PR #108, #106 |
| Q230 | Validate the prospective engine bundle on writes. Reject problems on the profile or dose being written, allow unrelated stored-data problems, and skip validation on deletes. | active | SAD §8 “API” | #106, PR #111 |
| Q231 | Creates may carry client UUIDv7 IDs. A wrong UUID version returns 400, and an occupied ID returns 409 regardless of ownership. | active | SAD §8 “API”, contracts/openapi.yaml ProfileCreate and DoseCreate | #106, PR #111 |
| Q232 | The server records the history-status instant when the status changes. The bundle supplies its Vietnam calendar day and request bodies omit the timestamp. | active | SAD §8 “API”, SAD §6.1 “User data” | #106, PR #111 |
| Q233 | Use one ent graph for user data. A separate editorial graph remains a design question for the editorial-store slice in #6. | active | SAD §6.1 “User data” | #106, PR #111 |
| Q234 | With no dose given, fail closed when an older possible birth date lacks a relevant product group or has a tighter limit in a later segment. | amended (by Q246, Q247, Q253) | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | #96, PR #99 |
| Q235 | Reject a higher start-age bracket whose first dose may still be too young when it takes over from a lower bracket. | amended (by Q239, Q240, Q241) | SAD §5.2 “Rule model”, Spec F05.2 and F11.4 | #95, PR #98 |
| Q239 | Check the upper series' written minimum and overlapping lower-bracket maxima. A lower bracket whose bound covers the minimum throughout their overlap can satisfy the reach check. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #98 |
| Q240 | For the reach check, reject a first-dose minimum that may exceed the applicable bound under conservative calendar-month comparisons. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #98 |
| Q241 | Check first-dose minimum age in every plan without subtracting tolerance. The possible relaxation is tracked in #68. | active | SAD §5.2 “Rule model”, Spec F05.2 | PR #98 |
| Q242 | Emit FIRST_DOSE_MIN_AGE_ABOVE_REACH once per affected series at its series path. Its ID identifies the first lower series. | active | SAD §5.2 “Rule model”, Spec F11.4 | PR #98 |
| Q243 | Keep the unchecked constructor seam in tests to exercise intentionally invalid snapshots. | history only | — | PR #98 |
| Q244 | Record the accepted reach case as a warning fixture because its first-dose minimum differs within the product group. | history only | — | PR #98 |
| Q245 | Test each listed product on shown due and overdue dates for exact births. Apply the reached-bracket skip to qualifying backdated days. | active | SAD §5.7 “Engine testing” | PR #98 |
| Q246 | For a missing-group comparison, consider groups that supply shown products. If no product is shown, compare all candidate groups. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | PR #99 |
| Q247 | The birth-range last-day comparison covers today's run and every later run that contributed to the merged cap. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | PR #99 |
| Q248 | Use the full birth date hint when a shown product or date fails the older-birth-range bracket comparison. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, SAD §5.4 “Reason code catalog”, Spec F05.5 | PR #99 |
| Q249 | Put the older-birth-range comparison in the next spec sync's birth-date section. | history only | — | PR #99 |
| Q250 | Keep the today term in acceptsAbove pending proof that it is unreachable or a case that needs it. | open (#68) | SAD §5.3 step 7 “Brackets above”, Tracking issue #68 | PR #99 |
| Q251 | Exercise exact births and the birth-range oracle, and cover later-segment first-dose safety in a separate property with later runs enabled. | active | SAD §5.7 “Engine testing” | PR #99 |
| Q252 | Pass each run's disease model to the comparison so it uses that run's own product grouping. | history only | — | PR #99 |
| Q253 | Compare product groups from joined later runs when those groups offer a shown product. | active | SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare”, Spec F05.5 | PR #99 |
| Q254 | An extra-dose rule suspension covers agreeing later checks where that rule set a record aside or made it possibly additional. | active | SAD §5.3 step 7 “Later segments”, SAD §5.3 step 8 “Periodic boosters”, SAD §5.3 step 10 layer 3, Spec F11.8 | PR #100 |
| Q255 | For agreeing birth-date results, suspension uses the latest result’s later-run rules. Agreeing results with dates performed the same later runs. | active | SAD §5.3 step 10 layer 3, SAD §5.3 step 4 “Evaluate at both ends of the birth-date range and compare” | PR #100 |
| Q256 | Read later-rule suspension targets from the runs that joined, including a previously joined run whose boundary a subsequent merged cap cuts off. | active | SAD §5.3 step 7 “Later segments”, SAD §5.3 step 10 layer 3 | PR #100 |
| Q257 | For two possibly-extra readings, the counted reading supplies the later-rule suspension targets. | active | SAD §5.3 step 2 “Readings agree”, SAD §5.3 step 10 layer 3, Spec F11.8 | PR #100 |
| Q258 | Record the later extra-dose rule suspension clarification for the next spec sync. | history only | — | PR #100 |
| Q259 | A path with only other registered methods gets 405 and an Allow header derived from those routes. | active | SAD §8 “API” | PR #102 |
| Q260 | Return a 404 problem directly for a non-canonical path, before host routing and CSRF. | active | SAD §8 “API” | PR #102 |
| Q261 | Return validation details in English with a JSON pointer to the affected field and without echoing user data. | active | SAD §8 “API” | PR #102 |
| Q262 | Store 64-character session hashes as varchar to preserve exact string comparisons. | active | SAD §6.1 “User data” | PR #102 |
| Q263 | At startup in prod, require at least 128 estimated bits for the OTP pepper, calculated from its byte length and Shannon entropy. | active | SAD §9 “Secrets” | PR #102 |
| Q264 | Rotating the OTP pepper invalidates pending codes and old resend waits. Sessions and accounts remain valid. | active | SAD §9 “Secrets” and §11 “Operations” | PR #102 |
| Q265 | Log request_id, panic_type and stack on recovery. Omit the panic value. | active | SAD §9 “Logging” | PR #102 |
| Q266 | One middleware gives canonical app-host /api/v1 responses, including problems, Cache-Control: no-store. Other paths retain their own caching policies. Versioned rule files are public and immutable. | active | SAD §8 “API”, SAD §9 “Headers” | PR #102 |
| Q267 | Declare shared 500, authenticated 401, write 403, request-validation 400 and body-limit 413 responses as applicable. Logout also declares 400. | amended (by Q277) | SAD §8 “API” | PR #102 |
| Q268 | Track residual logging risk from errors passed through handlers, health checks and authentication. | active | SAD §15 “Risks and open questions” | PR #102 |
| Q269 | Generated parameter-binding errors use privacy-safe details without echoing values. | active | SAD §8 “API” | PR #102 |
| Q270 | Describe an unknown field by the object holding it and omit its caller-supplied key. | active | SAD §8 “API” | PR #102 |
| Q271 | Use one image startup smoke script for local and CI runs, with a disposable Postgres instance. | active | SAD §10 “CI/CD” | PR #103 |
| Q272 | The image smoke test requires an explicitly non-root container user. | active | SAD §10 “CI/CD” | PR #103 |
| Q273 | Use the fake clock to check expiry boundaries one second before expiration alongside the existing after-expiry cases. | history only | — | PR #103 |
| Q274 | Read stored rows in the secret-storage test and search for both raw text and hex encodings. | history only | — | PR #103 |
| Q275 | Synchronize the signup race test with a table lock and a lock wait check. | history only | — | PR #103 |
| Q276 | Test real shutdown by sending SIGTERM to the server running in a child process. | history only | — | PR #103 |
| Q277 | A nonempty body with an absent or unsupported media type gets 415. An empty required body gets 400. | active | SAD §8 “API”, contracts/openapi.yaml components/responses/UnsupportedMediaType | PR #103 |
| Q278 | A JSON body must hold exactly one value. Trailing data gives 400 with the malformed request body detail. | active | SAD §8 “API” | PR #103 |
| Q279 | All app-host API responses that reach API header middleware carry X-RuleSet-Version, including route misses, method errors and CSRF failures. | active | SAD §5.8 “Delivery to the browser”, SAD §8 “API”, contracts/openapi.yaml “Conventions” | #104, PR #107 |
| Q280 | Consent records use a NO ACTION account foreign key and no profile foreign key. Account deletion must explicitly remove the records. | active | SAD §6.1 “User data” | #105, PR #108 |
| Q281 | Withdrawals ignore any supplied version and record the withdrawn grant's version. Shared malformed-body checks still apply. | amended (by Q306, Q333) | SAD §6.1 “User data”, SAD §8 “API”, contracts/openapi.yaml ConsentRequest.text_version | #105, PR #108 |
| Q282 | Consent and disclaimer writes lock the account exclusively. Profile and dose writes share-lock it before checking consent, then lock the relevant resource rows. | amended (by Q320) | SAD §6.1 “User data” | #105, PR #108 |
| Q283 | A grant remains effective when its text version changes. Account state exposes both the granted and current versions. | active | SAD §6.1 “User data”, contracts/openapi.yaml ConsentState | #105 |
| Q284 | Profile bundles contain only engine Input fields excluding today and suspensions. Read complete dose records from the doses endpoint. | active | SAD §4 “profiles”, contracts/openapi.yaml Bundle | #106 |
| Q285 | Membership reminders default to enabled and send email only when the account grants reminder consent. | active | SAD §8 “API”, contracts/openapi.yaml Profile, SAD §7.2, Spec F08 | #106 |
| Q286 | Require consent on another profile’s creation or qualifying birth-date change if birth is unknown or age today reaches 18 from the earliest possible birth date. | active | Spec F03.5–F03.6 | #106 |
| Q287 | Use engine contract names for engine fields and snake_case for other API members. | active | SAD §8 “API” | #106 |
| Q288 | Take one rule-set snapshot per request and use it for both the response header and current-rule-set payload. | amended (by Q324) | SAD §5.8 “Delivery to the browser”, SAD §8 “API” | PR #107 |
| Q289 | Only VAXBOOK_ENV=dev accepts an illustrative snapshot. | active | SAD §5.8 “Delivery to the browser” | PR #107 |
| Q290 | Copy the illustrative fixture into the binary and test its loadability and environment guard. | history only | — | PR #107 |
| Q291 | Require version, checksum, relative URL and suspensions in the current-rule-set response. Apply the version and SHA-256 patterns and engine suspension shape. | active | contracts/openapi.yaml RuleSetCurrent and Suspension | PR #107 |
| Q292 | An unknown snapshot path returns the standard no-store 404 without detail. Snapshot files are immutable and do not implement Range or ETag handling. | active | SAD §5.8 “Delivery to the browser” | PR #107 |
| Q293 | Decode and validate the embedded snapshot before opening the database. Startup fails if snapshot loading fails. | active | SAD §5.8 “Delivery to the browser” | PR #107 |
| Q294 | One API header middleware sets both no-store and X-RuleSet-Version. | active | SAD §8 “API” | PR #107 |
| Q295 | Check the published snapshot in the image smoke test after health succeeds. | history only | — | PR #107 |
| Q296 | Add delivery tests for the observable cases missed by the original acceptance tests. | history only | — | PR #107 |
| Q297 | Consent records cannot be detached through the account edge. Disclaimer acceptances cascade on account deletion. | active | SAD §6.1 “User data” | PR #108 |
| Q298 | Consent and disclaimer response versions and the disclaimer request version use the same one-to-64-character URL-safe pattern as the rule-set version. | active | contracts/openapi.yaml ConsentState, DisclaimerState and DisclaimerAcceptanceRequest | PR #108 |
| Q299 | The initial version of each consent and disclaimer text is 1. | active | SAD §6.1 “User data” | PR #108 |
| Q300 | Read account consent state from the latest rows for each kind. A single consistent account-consent read across kinds remains tracked in #6. | active | SAD §6.1 “User data” | PR #108 |
| Q301 | Inline the consent-kind enum in request schemas and test that it matches the canonical enum. | amended (by Q309) | SAD §8 “API”, contracts/openapi.yaml ConsentRequest | PR #108 |
| Q302 | Read consent state after identity verification. If the read fails, return 500 and let the unreturned new session expire. | active | SAD §8 “API” | PR #108 |
| Q303 | Add consent tests for behavioral cases missed by the original acceptance tests. | history only | — | PR #108 |
| Q304 | Use the consent tag with recordConsent and acceptDisclaimer operation IDs. | active | contracts/openapi.yaml /consents (recordConsent) and /disclaimer-acceptances (acceptDisclaimer), tag consent | PR #108 |
| Q305 | Keep the append-only consent test on an allowlist, including the explicit account-deletion exception. | history only | — | PR #108 |
| Q306 | Allow an omitted, null or unpatterned string version on withdrawals. Still require the current text version on grants. | active | contracts/openapi.yaml ConsentRequest.text_version | PR #108 |
| Q307 | Profile and dose updates use full replacement through PUT. Omit optional engine members to clear them. | active | SAD §8 “API” | PR #111 |
| Q308 | Return bare lists in ID order, 201 on create, 200 on update and 204 on delete. | active | SAD §8 “API”, contracts/openapi.yaml /profiles and /profiles/{profileId}/doses | PR #111 |
| Q309 | Inline nested request schemas to keep errors on the same validation path with safe field-level details. | active | SAD §8 “API” | PR #111 |
| Q310 | Map engine members directly to engine types. Leave doseNumbers values untyped in request schemas so errors cannot quote a caller-controlled key. | active | SAD §8 “API”, contracts/openapi.yaml Bundle and DoseCreate | PR #111 |
| Q311 | A non-v7 create ID gets invalid field /id. A non-UUID string gets malformed request body, and an occupied ID gets 409. | active | SAD §8 “API” | PR #111 |
| Q312 | Check storage consent, membership, engine validity and missing required adult-consent versions before insertion. Check stale versions afterward. An occupied ID returns 409 first, with nothing stored. | active | SAD §8 “API” | PR #111 |
| Q313 | Use stable problem details for engine validation, consent version and profile fields, missing resources, storage consent and create conflicts. | active | SAD §8 “API” | PR #111 |
| Q314 | Adult-profile consent is a per-profile grant or withdrawal, initialized at version 1 and exposed on the profile. Account consent methods exclude it. | active | SAD §6.1 “User data”, SAD §8 “API”, contracts/openapi.yaml Profile and ConsentRequest | PR #111 |
| Q315 | Read a profile request's text_version only when the write requires adult-profile consent. | active | SAD §8 “API”, contracts/openapi.yaml ProfileCreate and ProfileUpdate | PR #111 |
| Q316 | Delete account profiles inside the same transaction only when a storage-consent withdrawal records a state change. | active | SAD §7.4 “Withdrawing consent and deletion” | PR #111 |
| Q317 | Consent and disclaimer timestamps advance by one microsecond past the previous timestamp when the clock does not move forward. | active | SAD §6.1 “User data” | PR #111 |
| Q318 | Give each dose–disease join its own ID and enforce uniqueness on the dose and disease pair. | active | SAD §6.1 “User data” | PR #111 |
| Q319 | Use the illustrative product fixture to exercise profile and dose validation. | history only | — | PR #111 |
| Q320 | Dose creates and updates share-lock profiles. Dose updates, profile updates/deletes and explicit adult-consent changes lock their respective dose, profile or account for update. Dose deletes skip profile locking. | active | SAD §6.1 “User data” | PR #111 |
| Q321 | Load Vietnam time-zone data from the runtime image at startup. Abort startup if it is missing. | active | SAD §10 “Infrastructure and deployment” | PR #111 |
| Q322 | Apply the shared 64 KiB request limit to profile and dose free text, without a separate per-field maximum. | active | SAD §8 “API” | PR #111 |
| Q323 | Expose notify_enabled as read-only in the current routes. Set is_self only when creating a profile. | active | SAD §8 “API”, contracts/openapi.yaml Profile, ProfileCreate and ProfileUpdate | PR #111 |
| Q324 | Validate writes with the snapshot selected for the request and pass no suspensions. | active | SAD §8 “API” | PR #111 |
| Q325 | Add profile and dose tests for behavioral cases missed by the original acceptance tests. | history only | — | PR #111 |
| Q326 | Sort each dose's disease IDs by byte order in responses and engine input, independently of database collation. | active | SAD §8 “API”, contracts/openapi.yaml Dose | PR #111 |
| Q327 | Reject U+0000 in any JSON request string or object key before schema validation, including fields the handler would ignore. | amended (by Q329, Q333) | SAD §8 “API” | #112, PR #113 |
| Q328 | Read profiles, bundles, dose lists and profile lists in a single read-only REPEATABLE READ transaction per request. | amended (by Q331, Q332) | SAD §4 “profiles” | #112, PR #113 |
| Q329 | For a null character, report invalid field with a schema-known pointer, or invalid request body. Choose the first occurrence in sorted object-key order. | active | SAD §8 “API” | PR #113 |
| Q330 | Decode only bodies containing the null escape and preserve number lexemes during the scan. | history only | — | PR #113 |
| Q331 | List profiles and doses from one read-only REPEATABLE READ transaction, including membership and dose–disease rows. | active | SAD §4 “profiles” | PR #113 |
| Q332 | An overlapping delete leaves the read's prior snapshot visible. A resource read whose snapshot begins after deletion commits returns 404. | active | SAD §4 “profiles” | PR #113 |
| Q333 | Reject a null character even in an ignored withdrawal text_version. | active | SAD §8 “API”, contracts/openapi.yaml ConsentRequest.text_version | PR #113 |
| Q334 | Refer to the repository file for pinned dependency versions. Keep concrete versions for unpinned choices and recorded measurements. | active | SAD §12 “Technology and versions”, CODING_STANDARDS.md “Documentation” | PR #113 |

## BE skeleton session

The 2026-11-21 backend skeleton grilling session used Q1–Q13. Issue #5 records the decisions as a group, and SAD v1.2 records them in §3, §8, §12 and §18. The issue identifies the range by its endpoints.

| ID | Decision | Status | Home | Source |
|---|---|---|---|---|
| Q1 | First label in the backend skeleton session recorded as a group. | history only | — | #5 |
| Q13 | Last label in the backend skeleton session recorded as a group. | history only | — | #5 |
