# Adversarial review of the whole engine (engine S8) — 2026-12-06

Source: a workflow of 6 reviewers (one area each) + verifiers (each finding re-run on its own scratch copy of `feat/engine-s8` at ec53cb4, issue #19 In scope 5). S8 changes no engine, rule set or contract source, so the engine code reviewed is that of main at 96af38f (S1–S7). The rule data is **illustrative**; the findings are about **logic**, the **model** and the **docs**, not medical figures. **No finding is fixed in S8.** Each one ends in a drafted #50 entry or, for a P1, a drafted separate issue, for the owner to file at the triage after S8.

Classification: ENGINE_BUG (code contradicts the spec) · SPEC_GAP (the spec does not say) · SPEC_CONFLICT (two rules contradict each other) · MODEL_LIMIT (the data model cannot yet express it) · DOC_DRIFT (a doc no longer matches the code, or the reverse) · TEST_GAP (behaviour no test pins). The verifier's verdict is the one in effect.

Severity: **P1** (advice in the less safe direction: a definite verdict where ⚪ is due, a date the rules reject, or a live product while pregnant; issue #19 In scope 5) · high (P1, the four below) · medium (wrong or missing advice, or a blanked profile, that is not P1) · low (certainty or explanation only, docs, tests, build).

Line references: `sad` is `docs/sad.md` and `spec` is `docs/feature-spec-mvp.md`; `sad:N` lines are those of main at 96af38f, which the S8 docs commit shifts after §5.5. Code lines are those of ec53cb4 (engine code identical to 96af38f). Repros are given as fixture name plus input; "a throwaway test" means a test in package `engine_test` that loads the fixture, runs `DecodeInput`, `Evaluate` and `EncodeOutput`, and logs the output. Scratch harnesses are not committed.

**Total: CONFIRMED 25 (4 P1), duplicates 2, not reproduced 1.** Known gaps from S8's own goldens and properties: none (no `knownGapGoldens` map and no `knownGap<Ref>` predicate was needed; every new golden and property passes on main).

## Method

- **Reviewers:** one per area, one pass. Each finding needs a reproducing input.
- **Verifiers:** a finding counts as CONFIRMED only when a verifier re-ran its repro on a scratch copy and saw the claimed output, and checked the claim against the SAD and the spec.
- **Dedupe:** before filing, each finding was checked against #50, the separately filed #40, #46 and #47, the 2026-11-25 comment on #19 and SAD §17. A duplicate is listed once under Duplicates and not filed again.
- **Stop rules:** a finding no verifier reproduces is listed once in the appendix and not chased; there is no second reviewer round; anything found after this note is committed goes straight to #50, not into the S8 PR.

## Areas

1. Layers 1–7 × two birth ends × later runs × pregnancy (#50 "From PR #48" item 1 is known).
2. Product lists: live removal against the merge, the cap and `SAFEST_SERIES`.
3. Schema, decoder and `Validate` agreement for every member S5–S7 added.
4. Dose counting with undated, floating and windowed doses, excluding the 27 residuals of the 2026-11-25 comment.
5. SAD §5.1–§5.4 and GLOSSARY against the code.
6. Native = WASM and determinism.

## Summary

| # | Finding | Class | Severity | Outcome |
|---|---|---|---|---|
| 1-1 | A series suspension is skipped when a later segment's series sets the shown next dose | SPEC_GAP | high (P1) | P1 draft A |
| 1-2 | A series suspension is skipped when birth-date ends agree but the older sub-range used the suspended series | SPEC_GAP | high (P1) | P1 draft B |
| 1-3 | Layers 6 and 7 compare the merged due date of the later runs with `historyStatusAt` | SPEC_GAP | high (P1) | P1 draft C |
| 1-4 | The pregnancy month note is judged on the later end only | SPEC_GAP | low | #50 entry E1 |
| 2-1 | While pregnant, A3's merged-F removal drops a non-live product that can be given today | ENGINE_BUG | medium | #50 entry E2 |
| 2-2 | While pregnant, `AGE_AT_START_UNCERTAIN` and `ALTERNATIVE_PLANS` still name a live product or series | DOC_DRIFT | low | #50 entry E3 (with 5-1) |
| 3-1 | A declaration naming a disease the snapshot lacks blanks the profile after a rollback | SPEC_GAP | medium | #50 entry E4 |
| 3-2 | `ruleset.Validate` accepts an `extraDose` product that does not list the rule's disease | SPEC_GAP | low | #50 entry E5 |
| 3-3 | A booster rule on an information-only disease makes `immune` an input error | SPEC_GAP | low | #50 entry E6 |
| 3-4 | `engine/problem.go` catalog docs miss the S7 input checks | DOC_DRIFT | low | #50 entry E7 |
| 3-5 | GLOSSARY "Suspension" omits the `prePregnancy` rule | DOC_DRIFT | low | #50 entry E8 (with 5-3) |
| 3-6 | `TestSchemaAndGoAgree` never mutates a rule `buffer` or a dated `planning` flag | TEST_GAP | low | #50 entry E9 |
| 3-7 | `historyStatusAt` and `createdAt` after today are accepted | SPEC_GAP | low | #50 entry E10 |
| 4-1 | An undated `extraDose` record (or any record with no birth date) counts as a series dose: definite ✅ | SPEC_CONFLICT | high (P1) | P1 draft D |
| 4-2 | An uncounted early dated dose narrows an undated dose 1's bracket range | MODEL_LIMIT | low | #50 entry E11 |
| 4-3 | No property checks the clean direction for undated or floating doses | TEST_GAP | low | #50 entry E12 |
| 5-1 | While pregnant, `AGE_AT_START_UNCERTAIN` still names a live product | ENGINE_BUG | low | #50 entry E3 (with 2-2) |
| 5-2 | The engine has no citations, and the decoder rejects a §5.2-shaped snapshot | SPEC_GAP | medium | #50 entry E13 |
| 5-3 | GLOSSARY is stale for S6/S7 (suspension, validity window and segment, retired product) | DOC_DRIFT | low | #50 entry E8 (with 3-5) |
| 5-4 | SAD §5.1 block and input-error lists do not match the code | DOC_DRIFT | low | #50 entry E14 |
| 6-1 | The WASM bridge replaces unpaired surrogates where native rejects them | ENGINE_BUG | low | #50 entry E15 |
| 6-2 | `engine.wasm` bytes change on every commit (VCS stamping) | SPEC_GAP | low | #50 entry E16 |
| 6-3 | `TestPropertyDeterministic` does not cover the S5–S7 input lists | TEST_GAP | low | #50 entry E17 |
| 6-4 | "Safe for concurrent use" is never exercised under `-race` | TEST_GAP | low | #50 entry E18 |
| 6-5 | SAD §15 risk row still says "WASM ~0.9 MB" | DOC_DRIFT | low | #50 entry E19 (WASM budget) |

Two pairs were found independently in two areas and share one #50 entry: 2-2 with 5-1 (the same `noLiveCandidates` scope), and 3-5 with 5-3 (5-3 contains 3-5's point).

## Area 1: layers × birth ends × later runs × pregnancy

### 1-1. A series suspension is skipped when a later validity segment's series sets the shown next dose

- **Classification (after verification):** SPEC_GAP / high (P1) — CONFIRMED
- **Spec:** F11.8 (spec:525, "only the items produced by that rule", "Immediately cancel related reminder emails"); GLOSSARY "Suspension"; SAD §7.3 (cancel reminders at once); SAD §5.3 step 7 "Later segments › Merge" (sad:355, the result keeps today's `seriesUsed`) and step 10 layer 3 (sad:384, a series suspension applies when its ID is in `seriesUsed`).
- **Repro:** fixture `minimal-effective-dating` (`ed-2025` until 2026-01-01 with dose 2 `minInterval` P4W; `ed-2026` from 2026-01-01 with P8W). Input A: `{"today":"2025-12-31","profile":{"birth":{"value":"2025-08-28","precision":"day"}},"doses":[{"id":"d1","date":{"value":"2025-11-30","precision":"day"},"diseases":["ed"]}],"suspensions":[{"kind":"series","id":"ed-2026"}]}`. Actual (ed): upcoming, nextDose {2, 2026-01-25, 2026-01-25, 2026-02-01}, `seriesUsed` [ed-2025], no `SUSPENDED`; byte-identical to the same input with no suspension. The 2026-01-25 dates come only from `ed-2026` (11-30 + 8w); under `ed-2025` alone dose 2 is due 2025-12-28. Input B, the same with today 2026-01-02: ⚪ `[SUSPENDED]`, `seriesUsed` [ed-2026]. Expected: ⚪ `SUSPENDED` in A too, because the shown dose is produced by, and falls under, the suspended series.
- **Verification:** reproduced exactly. Cause: `topLayers` (`engine/precedence.go:139`) tests a series suspension only against `a.SeriesUsed`, and the later-runs merge (`engine/laterruns.go:168`) keeps today's `seriesUsed`, so the later run's series never reaches layer 3. The engine follows the SAD's merge and layer-3 wording literally; no doc covers how a series suspension meets the later runs. The result flips from an actionable 🟡 (with reminders) to ⚪ over two days with nothing else changing. Not a duplicate: #50's "a later segment's rules in the later runs" is about `Rule` kinds; #40, #46, #47, the 2026-11-25 comment and §17 do not cover suspensions.
- **Outcome:** P1, drafted issue A below.

### 1-2. A series suspension is skipped when birth-date ends agree but the older sub-range used the suspended series

- **Classification (after verification):** SPEC_GAP / high (P1) — CONFIRMED
- **Spec:** SAD §5.3 step 4 (sad:303, Q40: when every sub-range agrees, the result takes the latest result's `seriesUsed` and products) and step 10 layer 3 (sad:384); spec P1 (spec:50, "put it in the 'Chưa rõ' ('Unclear') bucket instead of guessing"); F11.8.
- **Repro:** fixture `minimal-start-age-groups-catch-up`. Input: `{"today":"2026-06-30","profile":{"birth":{"value":"2023","precision":"year"}},"doses":[],"suspensions":[{"kind":"series","id":"grp-x-b"}]}`. Actual (grp): overdue, nextDose {1, 2024-06-30, 2025-12-31, 2026-01-07}, `seriesUsed` [grp-gen-b, grp-x-a], products [grp-x], `[SAFEST_SERIES]`, no `SUSPENDED`; byte-identical to the input with no suspension. Exact births 2023-01-01 and 2023-06-30: ⚪ `[SAFEST_SERIES, SUSPENDED]`, `seriesUsed` [grp-gen-b, grp-x-b]. Births 2023-07-01 and 2023-12-31: overdue under [grp-gen-b, grp-x-a]. Expected: the year-precision result is at least ⚪ (`SUSPENDED` or `BIRTH_DATE_IMPRECISE`), because a birth in January–June 2023 puts dose 1 under the suspended `grp-x-b`.
- **Verification:** reproduced. Less birth information gives a less cautious verdict than an exact date, which breaks P1. The engine follows the SAD wording literally (Q40 plus "in this result's `seriesUsed`"), so this is a gap in the SAD. A brute-force check over every fixture found it only on this fixture (the `minimal-max-age-complete` hits were false positives: the suspended series was dropped as possibly out of age, so the shown product never falls under it). Not a duplicate of #40 (maximum ages, Q73), #46, #47, the #50 items or §17 (Q40 and F11.8 are each stated alone).
- **Outcome:** P1, drafted issue B below.

### 1-3. Layer 6 compares the date after the later-run merge, so a milestone due before `historyStatusAt` shows as 🟡 and leaves the pending list

- **Classification (after verification):** SPEC_GAP / high (P1) — CONFIRMED
- **Spec:** F03.6 (spec:193, milestones "with a due date before the moment the user picks this option" show ⚪ "Chưa nhập — kiểm tra sổ tiêm" ("Not entered — check the vaccination record")); EQ26 (a dose is valid under the rule in effect on its date); SAD §5.3 step 10 layer order (sad:387, layers 5–7 wrap after the later-runs wrapper) and layer 6 (sad:389, Du is the clean result's capped due date); sad:651 (later runs only narrow).
- **Repro:** fixture `minimal-effective-dating`. Input: `{"today":"2025-12-31","profile":{"birth":{"value":"2025-08-28","precision":"day"},"historyStatus":"notFinished","historyStatusAt":"2025-12-31"},"doses":[{"id":"d1","date":{"value":"2025-11-30","precision":"day"},"diseases":["ed"]}]}`. Actual (ed): upcoming {2, 2026-01-25, 2026-01-25, 2026-02-01}, `seriesUsed` [ed-2025], no `NOT_ENTERED`; `historyIncompletePending` ["gone"], so ed is missing. Under `ed-2025` alone dose 2 is due 2025-12-28 < `historyStatusAt`, with O = 2026-01-04, so the boundary 2026-01-01 is in (today, O] and the `ed-2026` run pushes the merged due date to 2026-01-25. Control: a copy of the fixture with `ed-2026` removed and `ed-2025`'s `validTo` dropped gives ed ⚪ `[NOT_ENTERED]` and pending ["ed","gone"]. Expected: ⚪ `NOT_ENTERED` and ed pending, because the milestone was due before `historyStatusAt` under the rules in effect when the option was chosen.
- **Verification:** reproduced. `assessBase` (`engine/engine.go`, around :772) wraps in `laterRuns` first and applies `historyLayers` (`engine/precedence.go:225`) on top, which compares the merged `r.next.Due`, the latest over the runs, so the mask applies less often. The engine follows the SAD as written, but the result breaks F03.6 and the "later runs only narrow" principle once profile context is added. ed leaving `historyIncompletePending` can trigger the automatic exit from "Chưa nhập xong" ("Not finished entering"), and the reminder risks a duplicate dose. `DECLARED_UNKNOWN` (layer 7, against `createdAt`) uses the same variable; not run separately. Not a duplicate: #50's only layer 6/7 item is about reason order after step 4.
- **Outcome:** P1, drafted issue C below.

### 1-4. The pregnancy month note is decided on the later end's date after step 4, so an older-end person due before delivery gets neither deferral nor note

- **Classification (after verification):** SPEC_GAP / low — CONFIRMED
- **Spec:** F05.7 (the expected month on or before the estimated delivery date); F05.5 (distance-only differences show the later end); SAD §5.3 step 10 "Pregnancy" (sad:399–407, the post-layer-8 step runs once on the assessment).
- **Repro:** fixture `illustrative-pregnancy`. Input: `{"today":"2026-09-10","profile":{"birth":{"value":"2009","precision":"year"},"pregnancy":{"status":"pregnant","dueDate":"2027-03-01","setAt":"2026-09-10"}},"doses":[]}`. Actual (measles): `notYetScheduled` {1, 2027-12-31, 2027-12-31, 2028-01-07}, no products, no reasons. Birth 2009-01-01 (day): `pregnancyDeferred` `[PREGNANCY_DEFERRED]`. Birth 2009-12-31: as the year result. Expected (F05.7): when some birth date in the range puts the live item's expected month on or before `dueDate`, show the note or ⚪ rather than a plain expected month.
- **Verification:** reproduced. `afterLayerEight` (`engine/pregnancy.go`) runs once, from `assess` (`engine/engine.go:616`), on step 4's merged result. Not P1: the shown date is after delivery, the live product is removed, and once the older end reaches 🟠 or 🔴, step 4 gives ⚪. What is lost is an advisory note on a less precise input. Related to, not a duplicate of, #50's "Redo the merge and the cap after live products are removed while pregnant".
- **Outcome:** #50 entry E1.

## Area 2: product lists while pregnant

### 2-1. While pregnant, step 3's A3 merged-F removal drops a non-live product that can be given today; the item is then deferred

- **Classification (after verification):** ENGINE_BUG / medium — CONFIRMED
- **Spec:** F05.3 (no dose yet: list the age-appropriate products, without live vaccines for a pregnant profile); F05.7 (if non-live products remain, the item stays in its bucket listing only those); SAD §5.3 step 3 "Maximum ages, no dose yet" (sad:296) and step 10 "Pregnancy" (sad:402).
- **Repro:** an in-test snapshot: disease `je`; products `je-inactivated` (`live: false`) and `je-live` (`live: true`); series `je-inact` {product `je-inactivated`, adult, `maxAgeStart` P28Y, one dose `minAge` P18Y, recommended birth + P18Y} and `je-live-s` {product `je-live`, adult, one dose `minAge` P28Y, recommended birth + P28Y}. Input: today 2026-06-01, birth 1998-08-01 (day), pregnancy {pregnant, `dueDate` 2027-01-20, `setAt` 2026-05-15}, no doses. Actual: je `pregnancyDeferred` `[PREGNANCY_DEFERRED]`, `seriesUsed` [je-live-s]. Not pregnant: upcoming, due 2026-08-01, products [je-live] (`je-inact` already gone). With `je-inact` as the only series, the same pregnant input gives overdue, due 2016-08-01, products [je-inactivated]. Expected: the pregnant result stays in a bucket listing `je-inactivated`, which can be given until 2026-07-31.
- **Verification:** reproduced. `filterOutOfAge` (`engine/brackets.go`) computes the merged F over the remaining candidates, including the live one's earliest date 2026-08-01, which is past `je-inact`'s Limit 2026-07-31, so `je-inact` is removed before any pregnancy logic; `afterLayerEight` then removes `je-live` and defers. The engine does what the SAD says, but the result goes against F05.3 and F05.7: A3's "it could be given only before the date the others need" does not hold while the only other is a live product the profile cannot receive. Not a strict duplicate: #50's merge and cap redo item (and the PR #51 `seriesUsed` item) call S7's behaviour P1-safe because dates are only stricter; here a whole non-live candidate is removed and the result is a deferral. Not P1 by the SAD's definition, but a missed vaccination: the inactivated product ages out before delivery (the disease itself can still be covered by `je-live` after delivery).
- **Outcome:** #50 entry E2 (extends the merge and cap redo item).

### 2-2. While pregnant, `AGE_AT_START_UNCERTAIN` and `ALTERNATIVE_PLANS` still name a live product or series, though SAD §5.3 says no reason names a live product

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** SAD §5.3 step 10 "Pregnancy" (sad:402: `SAFEST_SERIES` loses its live candidates "so no reason names a live product either", owner decision 2026-12-06, PR #51); SAD §5.4 (`AGE_AT_START_UNCERTAIN` has the same `candidates` shape); F05.3/F05.4 ("có thể theo lịch …" ("may follow the … schedule")).
- **Repro:** (1) `illustrative-start-age` with `gardasil9` set to `live: true`; the input of the golden `f13-hpv-start-age-uncertain` (today 2026-07-20, birth 2011 year, r1 gardasil9 2026-06-15) plus pregnancy {pregnant, `dueDate` 2027-01-10, `setAt` 2026-07-01}. Actual: hpv `pregnancyDeferred`, reasons `[AGE_AT_START_UNCERTAIN{candidates: [{product: gardasil9, series: hpv-g9-9to14}, {product: gardasil9, series: hpv-g9-15to45}]}, LIVE_VACCINE_BEFORE_PREGNANCY, PREGNANCY_DEFERRED]`. (2) An in-test snapshot: `je-inact` (`je-inactivated`, non-live, one plan) and `je-live-s` (`je-live`, live, plans `a` recommended birth + P18Y and `b` birth + P19Y), both `minAge` P18Y; birth 1998-08-01, today 2026-06-01, pregnant, no doses. Actual: overdue {1, 2016-08-01, 2016-08-01, 2017-08-08}, products [je-inactivated], reasons `[ALTERNATIVE_PLANS{series: je-live-s}]`. Expected per sad:402: no reason names the live product.
- **Verification:** both reproduced. `noLiveCandidates` (`engine/pregnancy.go`, doc comment at :165) filters only `SAFEST_SERIES`; `TestPropertyNoLiveProductWhilePregnant` checks only `products`. Case (1) breaks the SAD sentence as written; case (2) names a live series, a looser reading. PR #51 recorded the owner decision for `SAFEST_SERIES` only, so either the SAD sentence is too broad or the filter should cover these codes: an owner call. Not P1: nothing is offered for administration, and (2)'s stricter date from the live series' later plan is the known #50 item.
- **Outcome:** #50 entry E3 (with 5-1).

## Area 3: schema, decoder and `Validate` for the S5–S7 members

### 3-1. A declaration naming a disease the snapshot lacks is an input error, so a rollback blanks the whole profile

- **Classification (after verification):** SPEC_GAP / medium — CONFIRMED
- **Spec:** SAD §5.1 (sad:181: an unknown declaration disease is `UNKNOWN_DISEASE`, an input error; an unknown suspension ID is ignored because "a rollback can bring back a snapshot without that series or disease, and it must not blank the profile (F11.5)"); F11.3 (spec:511, protects only entities a dose record references).
- **Repro:** fixture `illustrative-boosters` (tetanus and flu only). Input: `{"today":"2026-12-06","profile":{"birth":{"precision":"day","value":"1990-01-01"}},"doses":[{"id":"a","diseases":["tetanus"],"date":{"precision":"day","value":"2020-01-01"}}],"declarations":[{"disease":"measles","kind":"declined","createdAt":"2026-01-01"}],"suspensions":[{"kind":"disease","id":"measles"}]}`. Actual: `Validate` gives `[UNKNOWN_DISEASE at /declarations/0/disease {disease="measles"}]`, and `Evaluate` returns an input error, so tetanus and flu get no assessment. Without the declaration: 2 assessments, the unknown suspension ignored. Expected (by F11.5's rationale): the stale declaration is ignored or contained, and tetanus and flu are still assessed.
- **Verification:** reproduced. `engine/validate.go` `declarations()` reports with input scope, as sad:181 says, so the SAD contradicts its own rollback rationale. Adding disease X in version N, letting a user declare X, then rolling back to N−1 makes every later evaluation of that profile fail, guest import included. Not P1: no advice at all, an availability loss. Not a duplicate: #50's `immune` version-skew item concerns a disease that later gains a booster rule.
- **Outcome:** #50 entry E4.

### 3-2. `ruleset.Validate` accepts an `extraDose` product that does not list the rule's disease

- **Classification (after verification):** SPEC_GAP / low — CONFIRMED
- **Spec:** SAD §5.2 rule table (sad:262: `extraDose.products` needs only REQUIRED, EMPTY and UNKNOWN_REFERENCE); sad:248 (`PRODUCT_DISEASE_MISMATCH` for a series' product, Q36); sad:184 and §17 item 8 (a product that does not list one of the record's diseases counts as an unknown product for it).
- **Repro:** snapshot `{"version":"v","diseases":[{"id":"hepb","name":"H"},{"id":"rota","name":"R"}],"products":[{"id":"hepb-mono","name":"M","diseases":["hepb"],"live":false},{"id":"rotarix","name":"X","diseases":["rota"],"live":true}],"series":[{"id":"hepb-1","disease":"hepb","stage":"childhood","plans":[{"id":"a","doses":[{"minAge":"P0D","recommended":{"from":"birth","offset":"P0D"}},{"minInterval":"P4W","recommended":{"from":"previousDose","offset":"P1M"}}]}]},{"id":"rota-1","disease":"rota","stage":"childhood","plans":[{"id":"a","doses":[{"minAge":"P6W","recommended":{"from":"birth","offset":"P2M"}}]}]}],"rules":[{"id":"x","kind":"extraDose","disease":"hepb","products":["rotarix"],"maxAgeAtDose":"P1M"}]}`. `Validate` gives no problem and `engine.New` succeeds. Input `{"today":"2026-12-06","profile":{"birth":{"precision":"day","value":"2026-10-01"}},"doses":[{"id":"a","diseases":["hepb","rota"],"product":"rotarix","date":{"precision":"day","value":"2026-10-10"}}]}`: hepb's next dose goes from number 2 (without the rule) to 1 (with it). Expected: a Reject such as `PRODUCT_DISEASE_MISMATCH{disease: hepb, product: rotarix}` at `/rules/0/products/0`.
- **Verification:** reproduced. `ruleset/validate.go` `extraDose()` checks only that each product exists; `engine/rules.go` `withoutExtra` matches the record's raw product. A mistyped rule publishes silently and changes advice. Not P1: the record stops counting, so the disease asks for more doses. Not a duplicate of any #50 validator item.
- **Outcome:** #50 entry E5.

### 3-3. A booster rule on an infoOnly disease is accepted but makes every immune declaration for that disease an input error

- **Classification (after verification):** SPEC_GAP / low — CONFIRMED
- **Spec:** F04.6/F13.2 (`immune` is forbidden only "for a disease with a periodic booster"); SAD §5.1 (sad:181) and §17 item 14 (sad:977: not selectable "when the rule set has any booster rule for it, whatever its window").
- **Repro:** snapshot `{"version":"v","diseases":[{"id":"zz","name":"Z","scheduling":"infoOnly"}],"series":[{"id":"zz-1","disease":"zz","stage":"adult","plans":[{"id":"a","doses":[{"minAge":"P18Y","recommended":{"from":"birth","offset":"P18Y"}}]}]}],"rules":[{"id":"b","kind":"booster","disease":"zz","afterSeries":"zz-1","every":"P10Y","minInterval":"P5Y"}]}`; `engine.New` succeeds. Input `{"today":"2026-12-06","profile":{"birth":{"precision":"day","value":"1990-01-01"}},"doses":[],"declarations":[{"disease":"zz","kind":"immune","createdAt":"2026-01-01"}]}`: `Evaluate` fails with `INVALID_VALUE at /declarations/0/kind {value="immune"}`. Without the declaration, or with a 2010 dose: zz `infoOnly` `[INFO_ONLY]`, so the booster never applies. The same with `pregnancyInfoOnly`. Expected: the snapshot is rejected or warned, or the declaration is accepted.
- **Verification:** reproduced for both scheduling values. `engine.New` (`engine/engine.go:305–312`) adds every booster rule's disease to the booster set whatever its scheduling; `engine/validate.go:191–194` rejects `immune` for it; `ruleset/validate.go` has no check of rules against an information-only disease. Partly overlaps #50: "a `pregnancyInfoOnly` disease with series" would reject the `pregnancyInfoOnly` half; the `infoOnly` half is new. Not P1.
- **Outcome:** #50 entry E6.

### 3-4. `engine/problem.go` problem catalog docs miss the S7 input checks (sex, pregnancy) and the S5/S7 calendar days for `OUT_OF_RANGE`

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** SAD §5.1 (sad:181) lists every S7 check; the Go catalog does not.
- **Repro:** `grep -n 'Since S5\|Since S6\|OutOfRange ProblemCode' engine/problem.go` shows no S7 mention. `Validate` on `{"today":"2026-12-06","profile":{"birth":{"precision":"none"},"sex":"x","pregnancy":{"status":"pregnant","setAt":"1800-01-01"}},"doses":[]}` (any fixture) returns `INVALID_VALUE /profile/sex`, `REQUIRED /profile/pregnancy/dueDate` and `OUT_OF_RANGE /profile/pregnancy/setAt`, none of which the `Required` (problem.go:14–17), `InvalidValue` (:19–24) or `OutOfRange` (:38–40) docs describe.
- **Verification:** reproduced. Not a duplicate: #50's `contract.go` item covers `SeriesUsed`, `NO_SERIES_IN_EFFECT` and `Products` only.
- **Outcome:** #50 entry E7.

### 3-5. GLOSSARY "Suspension" omits that a rule suspension also covers a `prePregnancy` rule's `PRE_PREGNANCY` (S7)

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** GLOSSARY.md:148 ("A `rule` suspension covers only … a booster's next dose, an allowed additional dose it removed, or a `SWITCHED_PRODUCT` warning"); SAD §5.3 layer 3 (sad:384, "since engine S7, a `prePregnancy` rule when `PRE_PREGNANCY` is emitted") and sad:406.
- **Repro:** fixture `illustrative-pregnancy`. Input: `{"today":"2026-12-06","profile":{"birth":{"precision":"day","value":"1995-03-04"},"pregnancy":{"status":"planning"}},"doses":[{"id":"a","diseases":["measles"],"product":"mmr","date":{"precision":"day","value":"2026-09-01"}}],"suspensions":[{"kind":"rule","id":"measles-pre-pregnancy"}]}`. Actual measles: ⚪ `[ON_TRACK, PRE_PREGNANCY, SUSPENDED]`, `seriesUsed` [measles-adult].
- **Verification:** reproduced; `engine/pregnancy.go:109–111` appends the `prePregnancy` rule to the applied set. The engine and SAD agree; the GLOSSARY's closed list is stale. 5-3 below contains this point.
- **Outcome:** #50 entry E8 (with 5-3).

### 3-6. `TestSchemaAndGoAgree` never mutates a booster rule's `buffer` or a planning pregnancy's `dueDate`/`setAt` (no seed carries them)

- **Classification (after verification):** TEST_GAP / low — CONFIRMED
- **Spec:** SAD §5.7 schema-check bullet (invariants I1–I4).
- **Repro:** `contracts/agreement_test.go` `forEachMutation` only mutates nodes present in a seed. A sweep of `rules[]` keys over `engine/testdata/rulesets/*.json` and `ruleset/testdata/validate/*.json` finds no rule-level `buffer` (the `buffer` hits are `DoseRule` buffers); over `engine/testdata/golden/*.json` the `profile.pregnancy` key sets are only {status: planning} and {dueDate, setAt, status: pregnant}, yet `engine/validate.go:168–169` range-checks a planning flag's dates. A scratch test reusing `forEachMutation` with seeds that carry these members (plus `sex`, rule suspensions, `historyStatus: finished` and every declaration kind) passes, so agreement holds today but nothing pins it.
- **Verification:** confirmed. Not a duplicate: #50 lists only `profile.sex`, `confirmedNotVaccinated`, the `rule` suspension kind and `historyStatus: finished`.
- **Outcome:** #50 entry E9.

### 3-7. `engine.Validate` accepts `historyStatusAt` and declaration `createdAt` after today (extends #50's pregnancy "setAt after today" item)

- **Classification (after verification):** SPEC_GAP / low — CONFIRMED
- **Spec:** SAD §5.1 (sad:181, only zero values and the input range are checked); `engine/contract.go:55–57` (`HistoryStatusAt` is the day the status was chosen) and :122 (`CreatedAt` is the day the declaration was made); EQ12, EQ22.
- **Repro:** fixture `illustrative-boosters`, birth 2026-11-01 (day), today 2026-12-06, `historyStatus` notFinished, `historyStatusAt` 2199-12-31, declarations [{flu, unknown, `createdAt` 2199-12-31}], no doses. Actual: `Validate` gives []; tetanus ⚪ `[NOT_ENTERED]`, flu ⚪ `[DECLARED_UNKNOWN]`, `historyIncompletePending` ["tetanus"]. With both days set to today: tetanus upcoming {1, 2026-12-13, 2027-01-01, 2027-01-08}, flu upcoming, no pending list. With `forgotChildhood` and the 2199 day: both ⚪ `FORGOT_CHILDHOOD`. (The reviewer's adult input, birth 1990-01-01, shows the missing check but not the masking, because every milestone is due in 1990.)
- **Verification:** reproduced. `engine/validate.go` `day()` (:204–214) checks only zero values and the range. A future day masks milestones not yet due and keeps the disease pending, which drives the automatic exit. The direction is cautious, not P1. `until` stays unchecked, since a future `postponedUntil` is legitimate.
- **Outcome:** #50 entry E10 (extends the "More input checks" item).

## Area 4: dose counting with undated, floating and windowed doses

### 4-1. An undated record of an `extraDose` product (`hepb-mono`) counts as a series dose, giving a definite ✅ COMPLETE and SWITCHED_PRODUCT; if it was the newborn dose, dose 3 is overdue

- **Classification (after verification):** SPEC_CONFLICT / high (P1) — CONFIRMED
- **Spec:** F05.2 (spec:288, "A monovalent newborn hepatitis B dose does not change the 6in1 series"); F04.3 (spec:241, that combination does not trigger the switch warning); EQ8 (spec:408, sad:318: an undated record is trusted); SAD §5.3 step 2 (sad:281: extra iff birth known, record dated and certainly before birth + `maxAgeAtDose`) and §17 item 15 (sad:971: "a dose that may or may not be extra is checked as any other dose (P1)").
- **Repro:** fixture `illustrative-switch`, disease hepb, today 2026-07-01. (1) Birth 2026-01-01 (day); doses h1 hexa 2026-03-01, h2 hexa 2026-04-01, m `hepb-mono` with date precision `unknown`. Actual: ✅ complete, `seriesUsed` [hepb-hexa], estimated, `[SWITCHED_PRODUCT, COMPLETE]`. (2) The same with m dated 2026-01-01: m is certainly extra and removed, giving overdue {3, 2026-04-29, 2026-05-01, 2026-05-08}, products [hexa], no `SWITCHED_PRODUCT`, the same output as h1 and h2 alone. (3) Birth precision `none`, m dated 2026-01-01 plus h1 and h2: ✅ `[SWITCHED_PRODUCT, COMPLETE]`; h1 and h2 alone: overdue dose 3. Expected for (1) and (3): not a definite ✅ (⚪, or dose 3 kept open), because m may be the newborn dose; at minimum no `SWITCHED_PRODUCT` for the mono + 6in1 pair.
- **Verification:** reproduced (1) and (3) exactly; a month-dated mono (2026-01) is removed as certainly extra. `engine/rules.go` `withoutExtra` returns early when the birth date is unknown and removes a record only when it is dated and R.Hi < birth.Lo + `maxAgeAtDose`. The engine does what the SAD says. §17 item 15's P1 argument holds only when a minimum-age check can run; for an undated record, or any record with no birth date, the walk trusts it (EQ8), so one reading leaves dose 3 overdue while the engine shows a definite ✅. `TestExtraDoseOnlyWhenCertain` (`engine/booster_test.go:238`) pins the "m1 undated" and "no birth date" rows as counted, but there the three hexa doses complete the series anyway, so the verdict-changing case is untested. Not a duplicate: #50, #40, #46, #47 and the 2026-11-25 comment do not cover it; #17's "certainly" Default argued only the dated case.
- **Outcome:** P1, drafted issue D below.

### 4-2. With doses given, an invalid early dated dose narrows an undated dose 1's bracket range, so the bracket choice flips and the masked result becomes COMPLETE

- **Classification (after verification):** MODEL_LIMIT / low — CONFIRMED
- **Spec:** SAD §5.3 step 3 "Which dose is dose 1" (a level-4 or implied dose 1 at a fixed position uses [birthLo, R.Hi of the earliest dated dose, or today]), resting on step 2's time-order assumption (sad:276); SAD §5.3 Matching and F05.5 (the series with more doses when the age at a dose spans brackets); Q98/Q99.
- **Repro:** fixture `illustrative-start-age`, disease hpv, birth 2006-03-10 (day), today 2021-12-01. (A) u gardasil9 undated with `doseNumbers` {hpv: 1}, d1 gardasil9 2021-06-01. Actual: 🟠 due {3, 2021-11-01, 2021-12-01, 2021-12-08}, `seriesUsed` [hpv-g9-15to45], `[AGE_AT_START_UNCERTAIN{9to14, 15to45}, INTERVAL_UNVERIFIABLE{d1, 2}, FIRST_DOSE_DATE_ASSUMED{d1}]`. (B) (A) plus d0 gardasil9 2014-06-01 (age 8, before `minAge` 9Y). Actual: ⚪ `seriesUsed` [hpv-g9-9to14], `[DOSE_INVALID{d0, 2, [minInterval]}, COMPLETE]`; no `AGE_AT_START_UNCERTAIN`, and the 15–45 bracket is gone though u may lie after the failed d0 at age 15 or older. The floating variant (u unnumbered, d1 numbered 2) flips the same way. Expected: (B) keeps (A)'s bracket candidates, with d0's `DOSE_INVALID` added.
- **Verification:** reproduced. `engine/brackets.go` `doseOneWalk` (upTo = `pl.dated[0].date.Hi`, around :457) and `engine/doses.go` `walkWith` (`firstBr`, around :275–278) use the earliest dated dose whether or not it is counted, against `walkWith`'s own comment that the range "is never narrower than where dose 1 can lie (P1)". Step 5 places u after d0 in the same evaluation, so steps 3 and 5 contradict each other. Not P1: d0's `DOSE_INVALID` keeps the bucket ⚪; what changes is `seriesUsed` and the masked state. Not a duplicate of #40, #46, #47 or the 2026-11-25 comment.
- **Outcome:** #50 entry E11.

### 4-3. No property checks the clean direction for undated or floating doses (a clean result implies some joint dating clears it)

- **Classification (after verification):** TEST_GAP / low — CONFIRMED
- **Spec:** SAD §5.7 undated-definite bullet (sad:621; only the definite direction, one record dated at a time).
- **Repro:** no committed test dates level-4 records together and checks that a clean result (✅ or a clean bucket with no `DOSE_INVALID`, `DOSE_POSSIBLY_INVALID`, `DOSE_AFTER_MAX_AGE`, step-2 reason, `CHECK_PRODUCT_NAME`, `MIXED_PRODUCTS` or `IMPLIED_EARLIER_DOSES`) has at least one joint dating with the same completeness and next number; `testPeriod` (`engine/property_test.go:298`) never narrows an undated record. A scratch brute-force oracle over 9 fixture/disease pairs (`minimal-single`, `minimal-tolerance`, `illustrative-vn` pertussis and hpv, `illustrative-max-age` rota, `illustrative-start-age` hpv, `minimal-effective-dating`, and two in-test series), with 1–2 undated records, exact, month-birth and month-dose modes, and a next-dose-earliest comparison, found no counterexample (4,666 clean results checked in the exact mode).
- **Verification:** confirmed, no engine defect. Not a duplicate: the 2026-11-25 comment's joint-dating item is the other direction (a definite `DOSE_INVALID` that some joint dating clears); this one would share its harness.
- **Outcome:** #50 entry E12.

## Area 5: SAD §5.1–§5.4 and GLOSSARY against the code

### 5-1. While pregnant, `AGE_AT_START_UNCERTAIN` still names a live product, although SAD §5.3 step 10 says no reason does

- **Classification (after verification):** ENGINE_BUG / low — CONFIRMED (found independently of 2-2; the class is ENGINE_BUG or DOC_DRIFT by the owner's call)
- **Spec:** as 2-2.
- **Repro:** an in-test snapshot: disease measles; product `mmr` {diseases [measles], `live: true`}; series `mmr-young` {product mmr, adult, `startAge` {min P18Y, max P30Y}, doses [`minAge` P18Y recommended birth + P18Y; `minInterval` P4W recommended previousDose + P10M]} and `mmr-old` {product mmr, adult, `startAge` {min P30Y}, one dose `minAge` P18Y}. Input: today 2026-12-01, birth 1996-06-15 (day), pregnancy {pregnant, `dueDate` 2027-03-01, `setAt` 2026-10-01}, doses [{r1, [measles], product mmr, date {value "2026", precision year}}]. Actual: measles ✅ complete, nextDose {2, 2026-12-29, 2027-10-01, 2027-10-08}, `seriesUsed` [mmr-young], estimated, `[AGE_AT_START_UNCERTAIN{candidates: [{product: mmr, series: mmr-young}, {product: mmr, series: mmr-old}]}, ON_TRACK, LIVE_VACCINE_BEFORE_PREGNANCY]`, no `products`.
- **Verification:** reproduced. The `products` claim of §5.1 holds; only §5.3's "no reason" claim breaks. Not P1: the reason describes a dose already given and offers nothing.
- **Outcome:** #50 entry E3 (with 2-2).

### 5-2. The engine has no citations: SAD §5.1 `Assessment.citations[]`, §5.2 `Series.citations[]` and the snapshot's `citations`, `tcmrLabels`, `sourceDocuments`, `providerOfferings` and `changeNotes` do not exist, and the decoder rejects them

- **Classification (after verification):** SPEC_GAP / medium — CONFIRMED
- **Spec:** SAD §5.1 (sad:170, `citations[]` in Assessment); §5.2 (sad:202, the public snapshot's members; sad:215, `Series.citations[]`); spec P2 (spec:51, "Every recommendation / rule has a citation"); fail-closed decoding (sad:182). The SAD marks only rule `citations` (sad:234, :591–592) and disease `citations` as deferred.
- **Repro:** `grep -rn -i citation engine ruleset contracts | grep -v testdata` prints nothing. `illustrative-pregnancy` with a top-level `"citations": []` fails `ruleset.Decode` with `unknown object member name "citations"`; with `"citations": []` on `series[0]`, `… within "/series/0"`; with a top-level `"tcmrLabels": []`, `unknown object member name "tcmrLabels"`. No golden output has `citations`.
- **Verification:** reproduced. `ruleset/snapshot.go:3` and `engine/contract.go:9` call themselves the "S7 subset", but the SAD has no matching deferral for `Series.citations`, `Assessment.citations` or the five snapshot members, and does not say whether the publish path strips them before the engine reads the snapshot. Partly overlaps #50's rule and disease `citations` items. Not P1: a §5.2-shaped snapshot fails to decode; it is never misread.
- **Outcome:** #50 entry E13.

### 5-3. GLOSSARY is stale for S6/S7: a rule suspension also covers `prePregnancy`, rule windows also cut segments, and retired products count as known for `SWITCHED_PRODUCT` and `live`

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** (a) GLOSSARY.md:148 against SAD §5.3 layer 3 (sad:384); (b) GLOSSARY.md:102 "Validity window" ("The days a series is in effect") and :106 "Validity segment" against sad:228 (rules have `validFrom`/`validTo`) and sad:283 (since S6 the rules' bounds join the segment cuts), and GLOSSARY's own "Rule" entry (:133); (c) GLOSSARY.md:70 "Retired product" ("treats a dose with it as a dose with an unknown product") against sad:322 (for `SWITCHED_PRODUCT` a known product includes retired ones, Q36), sad:317 and `engine/pregnancy.go:91` (the `live` flag of a retired product is read).
- **Repro:** (a) as 3-5 (planning, mmr 2026-03-01, today 2026-06-15, rule suspension `measles-pre-pregnancy` → ⚪ `[ON_TRACK, PRE_PREGNANCY, SUSPENDED]`); (b) and (c) by comparing the GLOSSARY lines with the SAD lines above and `engine/rules.go:111–118`.
- **Verification:** reproduced. #19 leaves GLOSSARY unchanged, so this becomes a #50 entry. Not P1: the code is the more cautious side.
- **Outcome:** #50 entry E8 (with 3-5).

### 5-4. SAD §5.1 block and input-error descriptions do not match the code: infoOnly/inPregnancy reason lists, and the missing dose-record disease checks

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** sad:192 (`infoOnly` reasons; §5.3 layer 1 at sad:382 repeats the list); sad:194 (`inPregnancy` reasons "…, then `SUSPENDED` and an acknowledged `DECLARED_*` when they apply, then `IN_PREGNANCY` last"); sad:181 (input-scope list); sad:407 (`LIVE_VACCINE_BEFORE_PREGNANCY` is appended before layers 1–4 on every path).
- **Repro:** `illustrative-pregnancy` with measles set to `scheduling: infoOnly`; input today 2026-12-01, birth 1996-06-15, pregnancy {pregnant, `dueDate` 2027-03-01, `setAt` 2026-10-01}, r1 measles mmr 2026-09-01, suspensions [{disease, pertussis}]. Actual: measles `infoOnly` `[LIVE_VACCINE_BEFORE_PREGNANCY, INFO_ONLY]`; pertussis ⚪ `[IN_PREGNANCY, SUSPENDED]`. With pertussis `infoOnly` + `pregnancyConsider`, pregnant, no doses: `infoOnly` `[IN_PREGNANCY, INFO_ONLY]`. A dose with `diseases` [measles, measles] gives `DUPLICATE_VALUE at /doses/0/diseases/1`, and one with `diseases` [] gives `REQUIRED at /doses/1/diseases`, both input errors that sad:181 does not list.
- **Verification:** reproduced. The code follows §5.3; the §5.1 block descriptions are stale, and the `inPregnancy` clause describes a case that cannot happen (layers 1–3 win). The dose-record checks are a small omission (sad:182 says `minItems`/`uniqueItems` are enforced in `Validate`). Not a duplicate of #50's "layers 1–3" or `pregnancyConsider` items.
- **Outcome:** #50 entry E14.

## Area 6: native = WASM and determinism

### 6-1. WASM bridge silently replaces unpaired surrogates in the JS input string, where native rejects the same text (contradicts sad:182)

- **Classification (after verification):** ENGINE_BUG / low — CONFIRMED
- **Spec:** SAD §5.1 (sad:182: contract documents are I-JSON; the decoders reject "an unpaired surrogate escape or invalid UTF-8 as a decode error rather than guess or replace characters").
- **Repro:** build `GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o <scratch>/engine.wasm ./engine/wasm`, copy `$(go env GOROOT)/lib/wasm/wasm_exec.js`, and run a Node script that loads `illustrative-vn` with `vaxbookLoadRuleSet` (`{"ok":true}`) and calls `vaxbookEvaluate` with an input built by string concatenation so that dose ID `"p\uD800"` holds a raw lone surrogate (`input.isWellFormed() === false`): today 2025-11-01, birth 2025-01-15, one pertussis dose on 2025-01-20. Actual: an `output` whose pertussis reason is `DOSE_INVALID {"checks":["minAge"],"dose":"p�","number":1}`, naming an ID the client never sent. Two records `p\uD800` and `p\uDBFF`: `{"error":{"kind":"input","problems":[{"code":"DUPLICATE_ID","path":"/doses/1/id","params":{"id":"p�"}}]}}`. Native control: `bridge.Evaluate` on the same JSON with the WTF-8 bytes `p\xed\xa0\x80` returns `{"error":{"kind":"decode",…"invalid UTF-8 within \"/doses/0/id\""…}}`. Expected (and native): kind `decode`.
- **Verification:** reproduced. `engine/wasm/main.go` `firstString()` returns `args[0].String()`, whose UTF-16 → UTF-8 conversion replaces each unpaired surrogate with U+FFFD before the bridge sees the bytes; `vaxbookLoadRuleSet` takes the same path; `TestJSBoundary` covers only a non-string argument. The SAD asks a client to call `toWellFormed()` on user-typed text, which does not cover record IDs or the bridge contract. Not P1: a data-integrity and native ≠ WASM divergence.
- **Outcome:** #50 entry E15.

### 6-2. `engine.wasm` bytes are not reproducible from engine source: VCS stamping changes the binary on every commit, so the planned `engine.{hash}.wasm` cache is busted on each deploy

- **Classification (after verification):** SPEC_GAP / low — CONFIRMED
- **Spec:** sad:662 (§5.8, `/assets/engine.{hash}.wasm`); sad:541 and ADR-0002 (cached long-term by the service worker); sad:877 (risk row, mitigated by caching); sad:114 (`build:wasm` does not say how the build is stamped).
- **Repro:** in a scratch clone, build `./engine/wasm` with `GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w'` at 84d3e2f and at ec53cb4 (`git diff --stat 84d3e2f ec53cb4 -- engine ruleset go.mod go.sum` is empty). Go 1.27.4: both 5,491,823 bytes with different SHA-256; with `-buildvcs=false` both are byte-identical at 5,491,640 bytes.
- **Verification:** reproduced. Lower impact than claimed: `build:wasm` does not exist yet (slice (d)), and a build inside the current Docker context (which excludes `.git`) would be unstamped. Whether the cache busts depends on a build location the SAD never states. The size records move by about 183 bytes raw between stamped and unstamped builds, negligible against §5.5. Not a duplicate: #50's budget item does not cover reproducibility.
- **Outcome:** #50 entry E16.

### 6-3. `TestPropertyDeterministic` covers only dose and disease order; the S5–S7 input lists are not exercised, and the property has no SAD §5.7 line

- **Classification (after verification):** TEST_GAP / low — CONFIRMED
- **Spec:** SAD §5.7 (no determinism bullet; the only native = WASM statement is the golden one, sad:604).
- **Repro:** `randomInputOf` (`engine/property_test.go:124–214`) never sets declarations, suspensions, history status or pregnancy; `TestPropertyDeterministic` (`:1713–1741`) shuffles only doses and each record's diseases; `randomProfileInput` draws no `rule` suspension. A scratch test shuffled `randomProfileInput`'s declarations and suspensions and appended a duplicate suspension over every fixture: 46,115 checked draws, 0 differences (the reviewer's own run: 24,183, and a native-vs-WASM SHA-256 over 136,000 generated outputs matched).
- **Verification:** confirmed, no engine defect.
- **Outcome:** #50 entry E17.

### 6-4. Engine's documented "safe for concurrent use" is never exercised under `-race`

- **Classification (after verification):** TEST_GAP / low — CONFIRMED
- **Spec:** `engine/engine.go:13–15` ("an Engine is immutable and safe for concurrent use").
- **Repro:** `grep -rn 'go func\|WaitGroup\|errgroup\|wg\.Go\|sync\.'` over every `*_test.go` under `engine/` finds nothing; each subtest builds its own `Engine` with `loadEngine`. A scratch test ran each of the 216 goldens through 8 concurrent `Evaluate` calls on one `Engine` under `go test -race`, and a second overwrote every exported field of each output and re-evaluated: no race, identical bytes, no aliasing.
- **Verification:** confirmed, no engine defect. (ADR-0002 does not say one `Engine` is shared server-side; the doc comment's promise stands on its own.)
- **Outcome:** #50 entry E18.

### 6-5. SAD §15 risk row still states "WASM ~0.9 MB" after the measured brotli size reached about 1.10 MB, and S8's docs list does not update it

- **Classification (after verification):** DOC_DRIFT / low — CONFIRMED
- **Spec:** sad:877 (§15 risk table: "WASM ~0.9 MB on weak mobile networks | Low"), a current risk statement, not history.
- **Repro:** `sed -n 877p docs/sad.md` on main; the S8 build measures 1,102,562 bytes brotli -q 11 (SAD §5.5 "Engine results"), about 19% over the prototype. #19's "Docs to update" does not list §15.
- **Verification:** reproduced (the reviewer cited §16; the table is in §15). Partly overlaps #50's budget item, which asks for a threshold, not the stale figure.
- **Outcome:** folded into #50 entry E19 (WASM size and time budget).

## Drafted P1 issues

Drafts only; the owner files them after approval, and a fix is its own PR, never S8. Drafts A and B share the layer-3 theme (a series suspension tested only against the shown `seriesUsed`) and can be filed as one issue if the owner prefers. Suggested labels: `bug`, `needs-triage`.

### P1 draft A

**Title:** Engine: a series suspension is skipped when a later validity segment's series sets the shown next dose (P1)

**Body:**

Part of #11. Found by the S8 whole-engine review (#19; `docs/research/2026-12-06-engine-whole-review.md`, finding 1-1). Code lines are those of main after S8; the engine code is unchanged since 96af38f.

## Why (P1 impact)

F11.8 (spec:525) makes a `series` suspension cover "only the items produced by that rule" and "Immediately cancel related reminder emails"; SAD §7.3 says the same for reminders. When the shown next dose takes its dates from a later segment's series (SAD §5.3 step 7, later runs) and an admin suspends that series, the item stays an actionable 🟡/🟠 with dates set by the suspended series, and reminders for it keep going. On the day the later segment starts, the same item turns ⚪ `SUSPENDED`. So the safety valve fails exactly while the suspended series still shapes the advice.

## Reproduction

Fixture `minimal-effective-dating` (`ed-2025` until 2026-01-01, dose 2 `minInterval` P4W; `ed-2026` from 2026-01-01, P8W).

- Input A: `{"today":"2025-12-31","profile":{"birth":{"value":"2025-08-28","precision":"day"}},"doses":[{"id":"d1","date":{"value":"2025-11-30","precision":"day"},"diseases":["ed"]}],"suspensions":[{"kind":"series","id":"ed-2026"}]}` → ed upcoming, nextDose {2, 2026-01-25, 2026-01-25, 2026-02-01}, `seriesUsed` [ed-2025], no `SUSPENDED`; byte-identical without the suspension. 2026-01-25 = 11-30 + 8w comes only from `ed-2026`; under `ed-2025` alone dose 2 is due 2025-12-28.
- Input B: A with today 2026-01-02 → ⚪ `[SUSPENDED]`, `seriesUsed` [ed-2026].
- Expected for A: ⚪ `[SUSPENDED]`.

## Root cause

- `topLayers` (`engine/precedence.go:139`) applies a series suspension only when its ID is in `a.SeriesUsed`.
- The later-runs merge (`engine/laterruns.go:168`) keeps today's `seriesUsed`, while it takes due, overdue and E\* from the run at boundary B, which uses segment B's series.
- Both follow SAD §5.3 step 7 "Later segments › Merge" (sad:355) and step 10 layer 3 (sad:384) literally. No doc covers how a series suspension interacts with the later runs.

## Options (owner decision)

1. Apply layer 3 against the union of today's `seriesUsed` and every later run's series whose dates reach the merged result.
2. Apply the series suspension inside each run, so a suspended later run makes the merge ⚪ (for example `SUSPENDED`, or `RULE_CHANGE_PENDING`).
3. Expose the later runs' series in the output (a contract change) and test layer 3 against it.

## Tests

- A golden for input A (expected ⚪ `[SUSPENDED]`, hand-derived) and one for B.
- Extend `TestPropertyLayersOnlyAppend` (or the later-runs property) so a series suspension of any run's series applies; today it reads only A's `seriesUsed`.
- SAD §5.3 step 7 Merge and step 10 layer 3, and F11.8's note in §17 if a decision is recorded.

### P1 draft B

**Title:** Engine: a series suspension is skipped when birth-date ends agree but an older sub-range used the suspended series (P1)

**Body:**

Part of #11. Found by the S8 whole-engine review (#19; `docs/research/2026-12-06-engine-whole-review.md`, finding 1-2).

## Why (P1 impact)

With no dose given and an imprecise birth date, step 4 splits the range by start-age choice; when every sub-range agrees under step 4's key, the result takes the latest sub-range's `seriesUsed` and products (Q40). Layer 3 tests a series suspension only against that `seriesUsed`. So when an older sub-range chooses the suspended series (the person may really be in that bracket), the merged result stays an actionable 🔴 that lists the product, while an exact birth date inside that sub-range gives ⚪ `SUSPENDED`. Less birth information gives a less cautious verdict, against spec P1 (spec:50) and F11.8.

## Reproduction

Fixture `minimal-start-age-groups-catch-up`, today 2026-06-30, no doses, suspensions [{series, grp-x-b}].

| birth | result (grp) |
|---|---|
| "2023" (year) | 🔴 overdue {1, 2024-06-30, 2025-12-31, 2026-01-07}, `seriesUsed` [grp-gen-b, grp-x-a], products [grp-x], `[SAFEST_SERIES]`; byte-identical without the suspension |
| 2023-01-01, 2023-06-30 (day) | ⚪ `[SAFEST_SERIES, SUSPENDED]`, `seriesUsed` [grp-gen-b, grp-x-b] |
| 2023-07-01, 2023-12-31 (day) | 🔴 overdue under [grp-gen-b, grp-x-a], products [grp-x] |

Expected for the year: at least ⚪ (`SUSPENDED` or `BIRTH_DATE_IMPRECISE`).

## Root cause

- SAD §5.3 step 4 (sad:303, Q40) keeps the latest sub-range's `seriesUsed` when the sub-ranges agree; step 10 layer 3 (sad:384) applies a series suspension only when its ID is "in this result's `seriesUsed`". `compareResults` (`engine/ends.go`) and `topLayers` (`engine/precedence.go`) follow this literally.
- A brute-force check over every fixture found the shape only here; the `minimal-max-age-complete` hits were false positives (the suspended series was dropped as possibly out of age).

## Options (owner decision)

1. Test layer 3 against the union of every evaluated sub-range's `seriesUsed`.
2. Apply layer 3 per sub-range before step 4's comparison, so the sub-ranges disagree and give ⚪ `BIRTH_DATE_IMPRECISE`.

## Tests

- A golden for the year input (hand-derived ⚪).
- A property: with no dose given and an imprecise birth date, a series suspension that applies at some exact day of the range never leaves the range result actionable.
- SAD §5.3 step 4 and step 10 layer 3.

### P1 draft C

**Title:** Engine: layers 6 and 7 compare the later-runs merged due date, so a milestone due before historyStatusAt or createdAt shows as actionable (P1)

**Body:**

Part of #11. Found by the S8 whole-engine review (#19; `docs/research/2026-12-06-engine-whole-review.md`, finding 1-3).

## Why (P1 impact)

F03.6 (spec:193): milestones "with a due date before the moment the user picks this option" show ⚪ "Chưa nhập — kiểm tra sổ tiêm" ("Not entered — check the vaccination record"). Layers 6 and 7 wrap after the later-runs wrapper (SAD §5.3 step 10 layer order, sad:387), so they compare the merged due date, the latest over the runs, which can only move later. When today's rules put the milestone before `historyStatusAt` but a later segment pushes the merged due date past it, the milestone is computed normally (🟡, or 🟠), and the disease leaves `historyIncompletePending`, which can trigger the automatic exit from "Chưa nhập xong" ("Not finished entering"). The dose may already have been given under today's rules and not entered yet, so the reminder risks a duplicate dose. Switching the later runs off gives ⚪, against "later runs only narrow" (sad:651). `DECLARED_UNKNOWN` (layer 7, against `createdAt`) uses the same variable.

## Reproduction

Fixture `minimal-effective-dating`. Input: `{"today":"2025-12-31","profile":{"birth":{"value":"2025-08-28","precision":"day"},"historyStatus":"notFinished","historyStatusAt":"2025-12-31"},"doses":[{"id":"d1","date":{"value":"2025-11-30","precision":"day"},"diseases":["ed"]}]}`.

- Actual (ed): upcoming {2, 2026-01-25, 2026-01-25, 2026-02-01}, `seriesUsed` [ed-2025], no `NOT_ENTERED`; `historyIncompletePending` ["gone"].
- Today's run alone: dose 2 due max(birth + 4M, 11-30 + 4W) = 2025-12-28 < `historyStatusAt`, O = 2026-01-04, so the boundary 2026-01-01 is in (today, O] and the `ed-2026` run (8W) moves the merged due date to 2026-01-25.
- Control: the fixture with `ed-2026` removed and `ed-2025`'s `validTo` dropped gives ed ⚪ `[NOT_ENTERED]` and pending ["ed","gone"].
- Expected: ⚪ `[NOT_ENTERED]` and ed pending.

## Root cause

`assessBase` (`engine/engine.go`, around :772) applies `laterRuns` first and `historyLayers` (`engine/precedence.go:225`) on top; `historyLayers` compares `r.next.Due`, the merged date (SAD §5.3 step 7 Merge, sad:355; layer 6's Du, sad:389). The SAD and #19 do not discuss how the later runs meet the `historyStatusAt` cut-off.

## Options (owner decision)

1. Compare today's run's due date (before the later runs) with `historyStatusAt` and `createdAt`.
2. Apply the mask when any run's due date is before the cut-off.

## Tests

- A golden for the input above (hand-derived ⚪ `NOT_ENTERED`, ed pending) and a layer-7 twin with an `unknown` declaration.
- Extend the later-runs-only-narrow property to profile context (history status and declarations).
- SAD §5.3 step 10 layer order and layers 6–7.

### P1 draft D

**Title:** Engine: an undated extraDose record, or any record with no birth date, counts as a series dose and gives a definite ✅ COMPLETE (P1)

**Body:**

Part of #11. Found by the S8 whole-engine review (#19; `docs/research/2026-12-06-engine-whole-review.md`, finding 4-1). Follows S6 (#17, `extraDose`).

## Why (P1 impact)

SAD §5.3 step 2 (sad:281) removes an `extraDose` record only when the birth date is known, the record is dated and it is certainly before birth + `maxAgeAtDose`; otherwise the record "is checked as any other dose (P1)" (§17 item 15, sad:971). That is safe only when a minimum-age check can run. An undated record, or any record when the birth date is unknown, is trusted (EQ8, spec:408, sad:318), so a monovalent hep B record fills a 6in1 series slot and completes it. One possible reading, and the most common one for that product, is the newborn dose, which F05.2 (spec:288) says "does not change the 6in1 series"; under it dose 3 is overdue. The engine shows a definite ✅ and also emits `SWITCHED_PRODUCT`, which F04.3 (spec:241) says the mono + 6in1 pair does not trigger.

## Reproduction

Fixture `illustrative-switch`, disease hepb, today 2026-07-01.

1. Birth 2026-01-01 (day); h1 hexa 2026-03-01, h2 hexa 2026-04-01, m `hepb-mono` with date precision `unknown` → ✅ complete, `seriesUsed` [hepb-hexa], estimated, `[SWITCHED_PRODUCT, COMPLETE]`.
2. m dated 2026-01-01 → removed as certainly extra: 🔴 overdue {3, 2026-04-29, 2026-05-01, 2026-05-08}, products [hexa], the same as h1 and h2 alone.
3. Birth precision `none`, m dated 2026-01-01, h1 and h2 → ✅ `[SWITCHED_PRODUCT, COMPLETE]`; h1 and h2 alone → overdue dose 3.

Expected for 1 and 3: not a definite ✅ (⚪, or dose 3 kept open), and no `SWITCHED_PRODUCT` for the mono + 6in1 pair.

## Root cause

`withoutExtra` (`engine/rules.go`) returns early when the birth date is unknown and removes a record only when `g.dated && R.Hi < birth.Lo + maxAgeAtDose`; every other record goes through the walk, where an undated record is trusted. `TestExtraDoseOnlyWhenCertain` (`engine/booster_test.go:238`) pins "m1 undated" and "no birth date" as counted, but there three hexa doses complete the series anyway, so the case where counting the mono changes the verdict is untested.

## Options (owner decision)

1. A record that may be extra and cannot be minimum-age-checked (undated, or no birth date) makes the disease ⚪ when counting it changes completeness or the next dose number (a "possibly extra" reading, like `DOSE_POSSIBLY_INVALID`).
2. Evaluate both readings (counted and removed) and take the more cautious one, ⚪ when they disagree on completeness.
3. Never let an `extraDose` product's record fill a series slot unless it is certainly not extra.

Independently, `SWITCHED_PRODUCT` should not fire for a record that may be the allowed extra dose.

## Tests

- Goldens for cases 1 and 3 (hand-derived).
- Extend `TestExtraDoseOnlyWhenCertain` with two hexa doses plus an undated or no-birth mono.
- SAD §5.3 step 2 and §17 item 15.

## Drafted #50 entries

In #50's checklist format, for a new section of #50 that the owner adds at the post-S8 triage. Each entry names its finding in this note. Entries E2 and E10 amend existing #50 items; E19 replaces the existing "Owner decision on a WASM size or time budget" item.

### From the S8 whole-engine review (#19, `docs/research/2026-12-06-engine-whole-review.md`)

- [ ] E1. Imprecise birth date while pregnant: the F05.7 month test runs once on step 4's merged result, so on the later end's due date only. An older end due before delivery gets neither `pregnancyDeferred` nor the "sau sinh — hỏi bác sĩ" ("after delivery — ask a doctor") note (finding 1-4). Not P1: no live dose is ever shown as due while pregnant. Goes with the merge and cap redo.
- [ ] E2. Extend "Redo the merge and the cap after live products are removed while pregnant": with no dose given, step 3's A3 removal uses a merged F that includes a live candidate's later earliest date, so it can drop a non-live product that can be given today; the live filter then empties `products` and the item becomes `pregnancyDeferred` (F05.3, F05.7; finding 2-1). The item's "P1-safe because dates are only stricter" does not cover this path, so the redo must also re-run A3 without live candidates. Not P1 by the SAD's definition, but a missed vaccination.
- [ ] E3. While pregnant, `AGE_AT_START_UNCERTAIN` (the same `candidates` shape as `SAFEST_SERIES`) still names a live product, and `ALTERNATIVE_PLANS{series}` can name a live series on an item whose products were reduced to the non-live one. SAD §5.3 step 10 "Pregnancy" says "no reason names a live product either", but PR #51's decision covers `SAFEST_SERIES` only, and `TestPropertyNoLiveProductWhilePregnant` checks only `products` (findings 2-2, 5-1). Owner call: extend `noLiveCandidates` to these codes, or narrow the SAD sentence.
- [ ] E4. A declaration naming a disease the snapshot lacks is `UNKNOWN_DISEASE` with input scope (SAD §5.1), so after a rollback that removes the disease every evaluation of that profile fails, while an unknown suspension ID is ignored for exactly that reason (F11.5) (finding 3-1). Options:
  - ignore it, like a suspension;
  - contain it to the one disease;
  - extend F11.3's rollback protection to diseases a declaration references.
- [ ] E5. `ruleset.Validate` accepts an `extraDose` product that does not list the rule's disease, and `withoutExtra` then removes that product's records from the disease (finding 3-2). Add `PRODUCT_DISEASE_MISMATCH{disease, product}` at `/rules/i/products/j` to the SAD §5.2 rule row and to `Validate`.
- [ ] E6. A rule (a booster among them) on an `infoOnly` or `pregnancyInfoOnly` disease is accepted though it can never apply, and a booster rule still makes `immune` an input error for that disease (finding 3-3). Options: reject or warn on rules for information-only diseases (next to "`pregnancyConsider` on an `infoOnly` disease"), or build the booster set only from diseases that are scheduled.
- [ ] E7. `engine/problem.go`: the `Required`, `InvalidValue` and `OutOfRange` docs miss the S7 checks (`/profile/sex`, `/profile/pregnancy/status`, `dueDate` and `setAt` with `pregnant`) and the calendar-day members of `OUT_OF_RANGE` (finding 3-4). SAD §5.1 is complete; only the Go catalog drifted.
- [ ] E8. GLOSSARY is stale for S6/S7 (findings 3-5, 5-3):
  - "Suspension" omits that a `rule` suspension also covers a `prePregnancy` rule's `PRE_PREGNANCY` (SAD §5.3 layer 3);
  - "Validity window" and "Validity segment" leave out rule windows, whose bounds also cut segments since S6;
  - "Retired product" says the engine treats it as an unknown product, but it counts as known for `SWITCHED_PRODUCT`, and its `live` flag is read for `LIVE_VACCINE_BEFORE_PREGNANCY`.
- [ ] E9. `TestSchemaAndGoAgree` has no seed with a booster `Rule.buffer` or a `planning` flag with `dueDate`/`setAt`, so I1–I4 never run at those paths (finding 3-6; a scratch run with such seeds passed). Add one validate accept fixture with a rule buffer and one golden input with a dated planning flag, with the `profile.sex` item.
- [ ] E10. Extend "More input checks: `dueDate` before `setAt`; `setAt` after today" to `historyStatusAt` and declaration `createdAt` after today. Both are accepted, and a future day masks milestones not yet due (⚪ `NOT_ENTERED`, `FORGOT_CHILDHOOD`, `DECLARED_UNKNOWN`) and keeps the disease in `historyIncompletePending` (finding 3-7). Cautious direction. `until` stays unchecked, since a future `postponedUntil` is legitimate.
- [ ] E11. With doses given, step 3's bracket range for a level-4 or implied dose 1 ends at the earliest dated dose's R.Hi even when the walk does not count that dose, so the range can be narrower than where dose 1 can lie. A bracket drops out and the masked result changes (e.g. `COMPLETE` under the 2-dose HPV series instead of dose 3 of the 3-dose one) (finding 4-2). The bucket stays ⚪ through the early dose's `DOSE_INVALID`, so this is certainty and explanation only. SAD §5.3 step 3 "Which dose is dose 1" needs a rule like Q98/Q99 for the range.
- [ ] E12. No property checks the clean direction for undated and floating doses: a clean result with level-4 records should have some joint dating of all of them that is clean with the same completeness and next number (finding 4-3; a scratch oracle over 9 fixture/disease pairs found no counterexample). Fold into the joint-dating CI property of the 2026-11-25 comment item, which needs the same harness.
- [ ] E13. The engine contract has no citations: SAD §5.1 `Assessment.citations[]`, §5.2 `Series.citations[]` and the snapshot's `tcmrLabels`, `citations`, `sourceDocuments`, `providerOfferings` and `changeNotes` do not exist, and the fail-closed decoder rejects a snapshot that carries them (finding 5-2). Decide whether they belong to the engine contract (then add them) or are stripped server-side before the engine reads the snapshot (then say so in §5.1 and §5.2). Overlaps the rule and disease `citations` items.
- [ ] E14. SAD §5.1 block and input-error lists drift from the code (finding 5-4):
  - `infoOnly` (and §5.3 layer 1) can also carry `LIVE_VACCINE_BEFORE_PREGNANCY` and `IN_PREGNANCY`;
  - `inPregnancy` can never carry `SUSPENDED` or an acknowledged `DECLARED_*`, because layers 1–3 win (⚪ `[IN_PREGNANCY, SUSPENDED]`);
  - the input-error list omits an empty dose `diseases` (`REQUIRED`) and a disease listed twice in one record (`DUPLICATE_VALUE`).
- [ ] E15. The WASM bridge (`engine/wasm/main.go` `firstString`) converts the JS string with `js.Value.String()`, which replaces unpaired surrogates with U+FFFD. Input that native rejects as a decode error (SAD §5.1, I-JSON) is accepted under WASM, can name a record ID the client never sent, and can collapse two IDs into `DUPLICATE_ID`; `vaxbookLoadRuleSet` goes the same way (finding 6-1). Reject a string that is not well-formed with kind `decode`, and add a `TestJSBoundary` case.
- [ ] E16. `engine.wasm` built in a git checkout is VCS-stamped, so its bytes change on every commit even when no engine source changes, and a content-hashed `engine.{hash}.wasm` (SAD §5.8) would bust the service-worker cache on each deploy (finding 6-2). Specify `-buildvcs=false` (or hash the engine sources) for `build:wasm` (slice (d)), and consider the same for `task bench`'s size figures.
- [ ] E17. `TestPropertyDeterministic` shuffles only doses and each record's diseases; declarations, suspensions (order, duplicates, `rule` kind) and pregnancy are never drawn, and SAD §5.7 has no determinism line (finding 6-3; a scratch shuffle over every fixture found no difference). Draw from `randomProfileInput`, shuffle declarations and suspensions, and add a §5.7 line.
- [ ] E18. `Engine` is documented as safe for concurrent use (`engine/engine.go`), but no test calls `Evaluate` on one `Engine` from several goroutines under `-race` (finding 6-4; a scratch run over every golden passed). Add one concurrent golden test next to `TestGoldenThroughBridge`.
- [ ] E19. **WASM size and time budget** (owner decision; replaces "Owner decision on a WASM size or time budget"). Measured in S8 (SAD §5.5 "Engine results", `task bench`; Go 1.27.4, `-trimpath -ldflags="-s -w"`, built in the git checkout so VCS-stamped; Apple M4):
  - size: 5,491,828 bytes raw, 1,495,127 gzip -9, 1,102,562 brotli -q 11, about 19% over the prototype's 927,654 (906 KiB);
  - one evaluation including JSON, mean over the 216 golden inputs: about 12.3 µs native, about 63.4 µs as WASM under Node 26;
  - not measured: browser startup and 4× CPU slowdown (slice (d)).

  Options:
  - (a) log only (the S8 Default): `task bench` prints the figures and nothing fails;
  - (b) soft CI warning: a CI step builds the WASM and writes a warning to the job summary when the brotli size, or the WASM evaluation mean, exceeds a set budget;
  - (c) hard CI failure: the same check fails the build.

  For (b) and (c): timings on shared CI runners are noisy, so a size-only budget is the simpler start, and it needs a reproducible build (E16) and `brotli` on the runner. Also update the SAD §15 risk row "WASM ~0.9 MB on weak mobile networks" to the §5.5 S8 figure, or point it to §5.5 (finding 6-5).

The S8 "Out of scope" item for the stale "layers 1–3" wording in SAD §5.4 (the `NO_SERIES_IN_EFFECT` row and the ordering paragraph) is already in #50 ("From issue #19 (S8) Out of scope", first item), next to the `contract.go` item, so it is not drafted again here.

## Duplicates

Listed once; not filed again.

- **Area 2: while pregnant, S4d's later-run product narrowing drops a non-live product that can be given today; the item is then deferred.** Duplicates #50 "Redo the merge and the cap after live products are removed while pregnant" (From issue #18 (S7) Out of scope), with the PR #51 item "`seriesUsed` and the shown dates can still come from a live series … deferred with the merge and cap redo". The no-recompute reading is also recorded in SAD §17's pregnancy items and sad:401–402.
- **Area 3: two schema descriptions repeat #50 DOC_DRIFT items that #50 records only for the Go doc comments** (`Rule.buffer` and `Assessment.products`). A partial duplicate of #50's "Doc comment of `ruleset.Rule.Buffer`" (From PR #49) and the PR #51 item on the `Assessment.Products` doc. At triage, extend those two items to the matching descriptions in `contracts/ruleset.schema.json`.

## Known gaps from S8's goldens and properties

None. The three new goldens (`declared-acknowledged-kinds`, `declared-unknown-masks-earlier-milestone`, `record-dose-out-of-range`), `TestGoldenCoversReasonCatalog`, `TestCoverageManifest` and the four new properties (`TestPropertyLayersOnlyAppend`, `TestPropertyPending`, `TestPropertyRuleSuspensionScope`, `TestPropertyNoLiveProductWhilePregnant`) pass on main natively and under WASM, so no `knownGapGoldens` map and no `knownGap<Ref>` predicate was added. Findings 1-1 to 1-3 lie outside the new properties' oracles: `TestPropertyLayersOnlyAppend` reads a series suspension against the base result's `seriesUsed`, the same rule the engine applies (1-1, 1-2), and no property compares a history status or declaration against the later runs (1-3).

## Appendix: Not reproduced

- **An out-of-range `dueDate` or `setAt` on a `planning` flag rejects the whole Input, against SAD §5.1 and the #18 Default that planning dates are ignored and not rejected** (area 5). The output was as claimed (`OUT_OF_RANGE at /profile/pregnancy/dueDate` for a planning `dueDate` of 2300-01-01; `engine/validate.go:168–169` range-checks any present date), but it contradicts neither the SAD nor the issue, so the claimed conflict was not reproduced: SAD §5.1 says a present `dueDate` or `setAt` out of range is `OUT_OF_RANGE` whatever the status; #18 In scope 3 lists the range check with no status condition, and its Default ("ignored") means not read and not required; the S7 plan recorded the same reading. Only dates outside [1900-01-01, 2199-12-31] are rejected, and the direction is fail-closed. At most a wording nit (the doc comment at `engine/validate.go:154–158` and SAD §5.1 could say "not read and not required, but still range-checked"), left for #50's triage.
