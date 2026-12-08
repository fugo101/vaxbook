package ruleset

// Snapshot is an immutable rule set version: the S7 subset of SAD §5.2.
// Fields are added additively by later slices.
type Snapshot struct {
	Version string `json:"version"`
	// Illustrative marks a fixture or demo rule set, not medically verified;
	// the publish path never sets it.
	Illustrative bool      `json:"illustrative,omitzero"`
	Diseases     []Disease `json:"diseases"`
	// Products is the vaccine product catalog, in display order. Added in
	// S3a.
	Products []Product `json:"products,omitzero"`
	Series   []Series  `json:"series"`
	// Rules are the disease-level rules (SAD §5.2 Rule, §5.6 table C): one
	// list of every kind, so that rule IDs share one space for the rule
	// suspension (issue #17 In scope 1). Added in S6.
	Rules []Rule `json:"rules,omitzero"`
}

// Disease is a disease the engine assesses, in display order.
type Disease struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Scheduling is how the engine treats the disease; absent means
	// Scheduled (R5). It is a pointer so that a present empty string, which
	// Validate rejects, is told apart from an absent member. Added in S5
	// (issue #16).
	Scheduling *Scheduling `json:"scheduling,omitzero"`
	// PregnancyConsider marks a disease "considered during pregnancy" (SAD
	// §5.3 step 10 layer 4, F05.7): while the profile is pregnant, it is in
	// the block inPregnancy. Absent means false. Added in S7 (issue #18).
	PregnancyConsider bool `json:"pregnancyConsider,omitzero"`
}

// Scheduling is how the engine treats a disease (SAD §5.2).
type Scheduling string

// Scheduling values.
const (
	// Scheduled: the disease is assessed against its series.
	Scheduled Scheduling = "scheduled"
	// InfoOnly: an information-only disease, block infoOnly "Chỉ lưu trữ"
	// ("Record only"), layer 1; its dose records are kept in the history.
	InfoOnly Scheduling = "infoOnly"
	// PregnancyInfoOnly: information-only during pregnancy (F05.7), never
	// scheduled. While the profile is not pregnant it is InfoOnly (layer 1);
	// while it is pregnant the disease is considered during pregnancy, block
	// inPregnancy (layer 4). Added in S7 (issue #18).
	PregnancyInfoOnly Scheduling = "pregnancyInfoOnly"
)

// Product is a vaccine product of the catalog (SAD §5.2, F11.3). Added in
// S3a.
type Product struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Diseases are the diseases the product protects against: at least one,
	// each a disease of the snapshot, none repeated.
	Diseases []string `json:"diseases"`
	// Live is the live-vaccine flag. It is required because an absent flag
	// would read as non-live, which is unsafe (issue #14, Q46). Since S7
	// the engine reads it while the profile is pregnant: live products are
	// not offered, and a possibly live dose before the pregnant flag gives
	// LIVE_VACCINE_BEFORE_PREGNANCY (issue #18).
	Live bool `json:"live"`
	// Retired marks a product that is no longer given (F11.3, SAD §5.6
	// table C). It stays in the snapshot with its series: a dose of it has
	// an unknown product, and it is never offered for a dose not yet given.
	Retired bool `json:"retired,omitzero"`
}

// Stage is the life stage a series belongs to.
type Stage string

// Stages.
const (
	Childhood Stage = "childhood"
	Adult     Stage = "adult"
)

// Series is a primary series for one disease. More than one plan means
// alternative plans, which all have the same number of doses (EQ5).
type Series struct {
	ID      string `json:"id"`
	Disease string `json:"disease"`
	// Product names the catalog product the series belongs to, which must
	// list Disease. Absent, the series is generic: it applies to every
	// product of the disease that has no series of its own. It is a pointer
	// so that a present empty string is a Validate problem instead of a
	// generic series. The series of one disease with the same Product, or
	// its generic series, form a product group (issue #14). A group of more
	// than one series tells them apart by StartAge (EQ26). Added in S3a.
	Product *string `json:"product,omitzero"`
	Stage   Stage   `json:"stage"`
	// StartAge is the start-age bracket of the series: the ages at dose 1
	// it applies to. Required in a product group of more than one series,
	// whose brackets may not overlap (EQ26). Added in S3b.
	StartAge *StartAge `json:"startAge,omitzero"`
	// MaxAgeStart is the exclusive maximum age at dose 1: dose 1 must be
	// given before birth + MaxAgeStart, so its last allowed day is birth +
	// MaxAgeStart − 1 day ("14 weeks 6 days" is written as its exclusive
	// bound P15W, see Span). It belongs to the series, not to a plan. The
	// engine also limits dose 1 by the last start-age bracket max of the
	// series' product group, whichever is earlier (issue #15, Q55). Added
	// in S4a.
	MaxAgeStart *Span `json:"maxAgeStart,omitzero"`
	// MaxAgeComplete is the exclusive maximum age for every dose of the
	// series: each dose must be given before birth + MaxAgeComplete. Added
	// in S4a.
	MaxAgeComplete *Span `json:"maxAgeComplete,omitzero"`
	// CatchUpAfterAge is the catch-up age: when the next dose's first
	// possible day F (the earliest date the result would show) is at or
	// after birth + CatchUpAfterAge, the engine asks for a doctor instead of
	// scheduling it (SAD §5.2, EQ26). Added in S4c.
	CatchUpAfterAge *Span `json:"catchUpAfterAge,omitzero"`
	// ValidFrom and ValidTo are the series' validity window: it is in effect
	// on day d iff (ValidFrom absent or d ≥ ValidFrom) and (ValidTo absent or
	// d < ValidTo), a half-open window like StartAge (EQ26). Validate rejects
	// an empty window. Added in S4c.
	ValidFrom *Date  `json:"validFrom,omitzero"`
	ValidTo   *Date  `json:"validTo,omitzero"`
	Plans     []Plan `json:"plans"`
}

// StartAge is a start-age bracket: the half-open range [Min, Max) of the age
// at dose 1 (SAD §5.2, F05.2, EQ26). Max absent: the bracket is open-ended
// (issue #23, Q25). Validate rejects a bracket that may be empty. Added in
// S3b.
type StartAge struct {
	Min Span  `json:"min"`
	Max *Span `json:"max,omitzero"`
}

// Plan is one alternative schedule of a series.
type Plan struct {
	ID    string     `json:"id"`
	Doses []DoseRule `json:"doses"`
}

// DoseRule holds the rules for one dose position of a plan. Every rule has a
// minimum age or a minimum interval (A7; MinIntervalFromFirst counts as one);
// dose 1 always has a minimum age and no interval.
type DoseRule struct {
	// MinAge is the minimum age at which the dose may be given.
	MinAge *Span `json:"minAge,omitzero"`
	// MinInterval is the minimum time since the previous dose in time.
	MinInterval *Span `json:"minInterval,omitzero"`
	// MinIntervalFromFirst is the minimum time since dose 1 (SAD §5.2), such
	// as HPV dose 3 at least 5 months after dose 1. Added in S2.
	MinIntervalFromFirst *Span     `json:"minIntervalFromFirst,omitzero"`
	Recommended          Milestone `json:"recommended"`
	// Buffer only moves the overdue date: overdue = due + max(buffer, 7 days).
	Buffer *Span `json:"buffer,omitzero"`
	// Tolerance is a sourced grace period, in days or weeks only: a given
	// dose meets this rule's minimums when it is at most Tolerance early
	// ((anchor + span) − tolerance). It applies only when given doses are
	// validated, never to a next-dose date or limit (F05.10, EQ27). P0D means
	// no tolerance. Added in S4c.
	Tolerance *Span `json:"tolerance,omitzero"`
}

// Anchor is the date a recommended milestone counts from.
type Anchor string

// Anchors.
const (
	FromBirth        Anchor = "birth"
	FromFirstDose    Anchor = "firstDose"
	FromPreviousDose Anchor = "previousDose"
)

// Milestone is the recommended date of a dose: anchor + offset.
type Milestone struct {
	From   Anchor `json:"from"`
	Offset Span   `json:"offset"`
}

// RuleKind is the kind of a disease-level rule (issue #17 In scope 1).
type RuleKind string

// Rule kinds.
const (
	// RuleBooster: periodic boosters after a complete series, every N
	// months or by season (SAD §5.3 step 8).
	RuleBooster RuleKind = "booster"
	// RuleExtraDose: an allowed additional dose, which does not count
	// toward the series (SAD §5.3 step 2).
	RuleExtraDose RuleKind = "extraDose"
	// RuleSameProduct: the series should use one product, so a switch
	// gives SWITCHED_PRODUCT (SAD §5.3 step 5).
	RuleSameProduct RuleKind = "sameProduct"
	// RulePrePregnancy: the disease should be completed some time before a
	// pregnancy, so a profile planning one gets PRE_PREGNANCY with its next
	// dose (SAD §5.3 step 10). Added in S7 (issue #18).
	RulePrePregnancy RuleKind = "prePregnancy"
)

// OnLastDoseUnknown is what a booster rule does when the last dose date is
// unknown (SAD §5.3 step 8).
type OnLastDoseUnknown string

// OnLastDoseUnknown values; absent means LastDoseUnknown.
const (
	// TreatAsDue: the booster is due today.
	TreatAsDue OnLastDoseUnknown = "treatAsDue"
	// LastDoseUnknown: the result is ⚪.
	LastDoseUnknown OnLastDoseUnknown = "unknown"
)

// Rule is one disease-level rule (SAD §5.2, §5.6 table C). ID, Kind and
// Disease are common to every kind; the other members belong to one kind
// each and are optional in shape: Validate requires them per kind. Added in
// S6 (issue #17).
type Rule struct {
	// ID is unique among rules; a rule suspension names it.
	ID      string   `json:"id"`
	Kind    RuleKind `json:"kind"`
	Disease string   `json:"disease"`
	// ValidFrom and ValidTo are the rule's validity window, half-open like
	// a series' window: the rule is in effect on day d iff (ValidFrom
	// absent or d ≥ ValidFrom) and (ValidTo absent or d < ValidTo).
	ValidFrom *Date `json:"validFrom,omitzero"`
	ValidTo   *Date `json:"validTo,omitzero"`

	// AfterSeries (booster) is the series after whose completion the
	// boosters follow; a series of the rule's disease.
	AfterSeries string `json:"afterSeries,omitzero"`
	// Every (booster) is the time from the last dose to the booster's due
	// date. Exactly one of Every and SeasonWindow is present.
	Every *Span `json:"every,omitzero"`
	// SeasonWindow (booster) is the yearly window the booster is due in.
	SeasonWindow *SeasonWindow `json:"seasonWindow,omitzero"`
	// MinInterval (booster) is the minimum time since the last dose.
	MinInterval *Span `json:"minInterval,omitzero"`
	// Buffer (booster) moves only overdue dates: an every-N booster's,
	// overdue = due + max(buffer, 7 days), and the treatAsDue booster's when
	// the last dose date is unknown, today + max(buffer, 7 days), seasonal
	// rules included; absent means 0. A seasonal booster from a dated last
	// dose is overdue at its window's end and ignores it.
	Buffer *Span `json:"buffer,omitzero"`
	// OnLastDoseUnknown (booster): absent means LastDoseUnknown. It is a
	// pointer so that a present empty string, which Validate rejects, is
	// told apart from an absent member.
	OnLastDoseUnknown *OnLastDoseUnknown `json:"onLastDoseUnknown,omitzero"`

	// Products (extraDose) are the catalog products whose doses are extra
	// doses: at least one.
	Products []string `json:"products,omitzero"`
	// MaxAgeAtDose (extraDose) is the exclusive maximum age at the dose: a
	// dose is extra only when given before birth + MaxAgeAtDose.
	MaxAgeAtDose *Span `json:"maxAgeAtDose,omitzero"`

	// LeadTime (prePregnancy) is the time before a pregnancy by which the
	// disease should be completed. Validate requires it; the engine does
	// not read it (a client words PRE_PREGNANCY from the rule). Added in S7
	// (issue #18).
	LeadTime *Span `json:"leadTime,omitzero"`
}

// SeasonWindow is the yearly window of a seasonal booster: the half-open
// range [From, To) of every year; From after To wraps the year end
// (issue #17 In scope 1). Added in S6.
type SeasonWindow struct {
	From MonthDay `json:"from"`
	To   MonthDay `json:"to"`
}
