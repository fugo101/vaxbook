// Package consent records an account's consents and its disclaimer
// acceptances (SAD §4, §6.1; F01.5, F02.2, F02.3, F03.5, F08).
//
// Consent records are append-only until the account is deleted
// (DeleteRecords): a grant or a withdrawal adds a row, and the latest row of a
// kind, by (at, id), is the kind's state; for adultProfile, the latest row of
// the kind and the profile. A row is written only when the state or the text
// version changes. Every write locks the account row first, so writes for one
// account run one at a time; the adultProfile writes of a profile write run in
// its transaction, which holds the account row in share mode and the profile.
package consent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/identity"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/consentrecord"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/disclaimeracceptance"
)

// Kind is a kind of consent.
type Kind string

// The account-level kinds (#105).
const (
	// StoreHealthData is "Lưu dữ liệu tiêm chủng" ("Save vaccination data"),
	// F02.3: health data is stored on the server only while it is granted.
	StoreHealthData Kind = "storeHealthData"
	// EmailReminders is "Nhận email nhắc lịch" ("Receive reminder emails"),
	// F08.
	EmailReminders Kind = "emailReminders"
)

// AdultProfile is the confirmation for a profile of another adult (F03.5),
// granted per profile: "Tôi là người giám hộ, hoặc đã được người này đồng ý
// cho lưu thông tin tiêm chủng" ("I am the guardian, or this person has
// consented to storing their vaccination information").
const AdultProfile Kind = "adultProfile"

// Kinds are the account-level kinds, in the order State lists them.
func Kinds() []Kind { return []Kind{StoreHealthData, EmailReminders} }

// The current text versions (SAD §6.1 "User data", "Consent and disclaimer
// versions"). The texts themselves ship in the web app, in the same binary; a
// text that changes gets a new version here. Each version matches
// ^[A-Za-z0-9._-]{1,64}$.
const (
	StoreHealthDataVersion = "1"
	EmailRemindersVersion  = "1"
	AdultProfileVersion    = "1"
	DisclaimerVersion      = "1"
)

// Versions are the current text version of each kind and of the disclaimer.
type Versions struct {
	StoreHealthData string
	EmailReminders  string
	AdultProfile    string
	Disclaimer      string
}

// Current returns the versions of the texts this binary ships.
func Current() Versions {
	return Versions{
		StoreHealthData: StoreHealthDataVersion,
		EmailReminders:  EmailRemindersVersion,
		AdultProfile:    AdultProfileVersion,
		Disclaimer:      DisclaimerVersion,
	}
}

func (v Versions) of(k Kind) (string, error) {
	switch k {
	case StoreHealthData:
		return v.StoreHealthData, nil
	case EmailReminders:
		return v.EmailReminders, nil
	case AdultProfile:
		return v.AdultProfile, nil
	}
	return "", fmt.Errorf("consent: unknown kind %q", k)
}

// accountVersion is the current version of an account-level kind.
func (v Versions) accountVersion(k Kind) (string, error) {
	if k == AdultProfile {
		return "", errors.New("consent: adultProfile is granted per profile")
	}
	return v.of(k)
}

// ErrNotCurrentVersion means a grant or a disclaimer acceptance names a version
// other than the current one.
var ErrNotCurrentVersion = errors.New("consent: not the current version")

// KindState is the state of one kind for an account.
type KindState struct {
	Kind    Kind
	Granted bool
	// At and TextVersion are those of the kind's latest record: zero when the
	// kind has none. A withdrawal records the version of the grant it
	// withdraws.
	At                 time.Time
	TextVersion        string
	CurrentTextVersion string
}

// DisclaimerState is an account's disclaimer acceptance.
type DisclaimerState struct {
	CurrentVersion string
	// AcceptedVersion is the version of the latest acceptance; "" if none.
	AcceptedVersion string
}

// State is what an account has consented to, as GET /me shows it.
type State struct {
	Consents   []KindState // one per Kinds, in that order
	Disclaimer DisclaimerState
}

// DeleteProfiles hard-deletes every profile of the account, in tx (F01.5).
type DeleteProfiles func(ctx context.Context, tx *ent.Tx, accountID uuid.UUID) error

// Service is the consent module.
type Service struct {
	db             *ent.Client
	clock          clock.Clock
	versions       Versions
	deleteProfiles DeleteProfiles
}

// New returns a Service whose current versions are versions; main passes
// Current(). A withdrawal of storeHealthData calls deleteProfiles in its
// transaction; main passes profiles.DeleteAll (package profiles imports
// this one, for Has).
func New(db *ent.Client, clk clock.Clock, versions Versions, deleteProfiles DeleteProfiles) *Service {
	return &Service{db: db, clock: clk, versions: versions, deleteProfiles: deleteProfiles}
}

// Grant records that the account consents to kind, in the text of
// textVersion, which must be the current version (ErrNotCurrentVersion
// otherwise). It writes nothing when the kind is already granted in that
// version.
func (s *Service) Grant(ctx context.Context, accountID uuid.UUID, kind Kind, textVersion string) (KindState, error) {
	current, err := s.versions.accountVersion(kind)
	if err != nil {
		return KindState{}, err
	}
	if textVersion != current {
		return KindState{}, ErrNotCurrentVersion
	}
	var out KindState
	err = s.withAccountLock(ctx, accountID, func(tx *ent.Tx) error {
		st, err := s.grant(ctx, tx, accountID, kind, nil, current)
		out = st
		return err
	})
	return out, err
}

// grant writes a grant of kind in version current unless the latest record
// is already one.
func (s *Service) grant(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind, profileID *uuid.UUID, current string) (KindState, error) {
	last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind, profileID)
	if err != nil {
		return KindState{}, err
	}
	if last != nil && last.Action == consentrecord.ActionGrant && last.TextVersion == current {
		return toKindState(kind, last, current), nil
	}
	rec, err := s.record(ctx, tx, accountID, kind, profileID, consentrecord.ActionGrant, current, last)
	return toKindState(kind, rec, current), err
}

// Withdraw records that the account withdraws its consent to kind. The record
// names the version of the grant it withdraws. It writes nothing when the kind
// is not granted. A withdrawal of storeHealthData also withdraws every
// adultProfile grant of the account and deletes every profile of the account,
// in the same transaction (F01.5, SAD §7.4).
func (s *Service) Withdraw(ctx context.Context, accountID uuid.UUID, kind Kind) (KindState, error) {
	current, err := s.versions.accountVersion(kind)
	if err != nil {
		return KindState{}, err
	}
	var out KindState
	err = s.withAccountLock(ctx, accountID, func(tx *ent.Tx) error {
		st, withdrawn, err := s.withdraw(ctx, tx, accountID, kind, nil, current)
		out = st
		if err != nil || !withdrawn || kind != StoreHealthData {
			return err
		}
		if err := s.withdrawProfiles(ctx, tx, accountID); err != nil {
			return err
		}
		return s.deleteProfiles(ctx, tx, accountID)
	})
	return out, err
}

// withdraw writes a withdrawal of kind when its latest record is a grant, and
// reports whether it wrote one.
func (s *Service) withdraw(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind, profileID *uuid.UUID, current string) (KindState, bool, error) {
	last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind, profileID)
	if err != nil {
		return KindState{}, false, err
	}
	if last == nil || last.Action != consentrecord.ActionGrant {
		return toKindState(kind, last, current), false, nil
	}
	rec, err := s.record(ctx, tx, accountID, kind, profileID, consentrecord.ActionWithdraw, last.TextVersion, last)
	return toKindState(kind, rec, current), err == nil, err
}

// withdrawProfiles withdraws every adultProfile grant of the account, before
// its profiles are deleted: a profile created later with the same
// client-generated ID must not find the old grant in force.
func (s *Service) withdrawProfiles(ctx context.Context, tx *ent.Tx, accountID uuid.UUID) error {
	recs, err := tx.ConsentRecord.Query().
		Where(consentrecord.AccountID(accountID), consentrecord.KindEQ(consentrecord.Kind(AdultProfile))).
		Order(ent.Asc(consentrecord.FieldAt, consentrecord.FieldID)).
		All(ctx)
	if err != nil {
		return err
	}
	last := map[uuid.UUID]*ent.ConsentRecord{}
	for _, rec := range recs {
		if rec.ProfileID != nil {
			last[*rec.ProfileID] = rec
		}
	}
	for _, id := range slices.SortedFunc(maps.Keys(last), func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) }) {
		rec := last[id]
		if rec.Action != consentrecord.ActionGrant {
			continue
		}
		if _, err := s.record(ctx, tx, accountID, AdultProfile, &id, consentrecord.ActionWithdraw, rec.TextVersion, rec); err != nil {
			return err
		}
	}
	return nil
}

// Has reports whether kind is granted for the account, whatever the version of
// the text. It reads in the caller's transaction, which should hold the account
// row in share mode at least, so that a withdrawal in progress is waited for.
func (s *Service) Has(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind) (bool, error) {
	last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind, nil)
	if err != nil {
		return false, err
	}
	return last != nil && last.Action == consentrecord.ActionGrant, nil
}

// AcceptDisclaimer records that the account accepts the disclaimer in
// version, which must be the current version (ErrNotCurrentVersion
// otherwise). It writes nothing when the latest acceptance has that version.
func (s *Service) AcceptDisclaimer(ctx context.Context, accountID uuid.UUID, version string) (DisclaimerState, error) {
	current := s.versions.Disclaimer
	if version != current {
		return DisclaimerState{}, ErrNotCurrentVersion
	}
	err := s.withAccountLock(ctx, accountID, func(tx *ent.Tx) error {
		last, err := latestAcceptance(ctx, tx.DisclaimerAcceptance.Query(), accountID)
		if err != nil || (last != nil && last.Version == current) {
			return err
		}
		var lastAt time.Time
		if last != nil {
			lastAt = last.At
		}
		return tx.DisclaimerAcceptance.Create().
			SetAccountID(accountID).
			SetVersion(current).
			SetAt(s.stamp(lastAt)).
			Exec(ctx)
	})
	if err != nil {
		return DisclaimerState{}, err
	}
	return DisclaimerState{CurrentVersion: current, AcceptedVersion: current}, nil
}

// State returns the state of every account-level kind and of the disclaimer.
func (s *Service) State(ctx context.Context, accountID uuid.UUID) (State, error) {
	var out State
	for _, kind := range Kinds() {
		current, err := s.versions.of(kind)
		if err != nil {
			return State{}, err
		}
		last, err := latest(ctx, s.db.ConsentRecord.Query(), accountID, kind, nil)
		if err != nil {
			return State{}, err
		}
		out.Consents = append(out.Consents, toKindState(kind, last, current))
	}
	out.Disclaimer.CurrentVersion = s.versions.Disclaimer
	last, err := latestAcceptance(ctx, s.db.DisclaimerAcceptance.Query(), accountID)
	if err != nil {
		return State{}, err
	}
	if last != nil {
		out.Disclaimer.AcceptedVersion = last.Version
	}
	return out, nil
}

// ProfileState is the adultProfile state of a profile, read through c: the
// service's client, or tx.Client() in a transaction.
func (s *Service) ProfileState(ctx context.Context, c *ent.Client, accountID, profileID uuid.UUID) (KindState, error) {
	last, err := latest(ctx, c.ConsentRecord.Query(), accountID, AdultProfile, &profileID)
	if err != nil {
		return KindState{}, err
	}
	return toKindState(AdultProfile, last, s.versions.AdultProfile), nil
}

// GrantProfile records, in tx, the adultProfile consent for a profile in the
// text of textVersion, which must be the current version
// (ErrNotCurrentVersion otherwise). It writes nothing when the profile has
// the grant in that version. The caller holds the account row, in share mode
// at least, and the profile, so the profile's records are written one at a
// time.
func (s *Service) GrantProfile(ctx context.Context, tx *ent.Tx, accountID, profileID uuid.UUID, textVersion string) (KindState, error) {
	if textVersion != s.versions.AdultProfile {
		return KindState{}, ErrNotCurrentVersion
	}
	return s.grant(ctx, tx, accountID, AdultProfile, &profileID, textVersion)
}

// WithdrawProfile records, in tx, the withdrawal of a profile's adultProfile
// consent when it is granted, and reports whether it wrote one. The caller
// holds the account row and the profile, as for GrantProfile, and deletes
// the profile in the same transaction (F01.5).
func (s *Service) WithdrawProfile(ctx context.Context, tx *ent.Tx, accountID, profileID uuid.UUID) (KindState, bool, error) {
	return s.withdraw(ctx, tx, accountID, AdultProfile, &profileID, s.versions.AdultProfile)
}

// DeleteRecords deletes every consent record of the account, in tx: the
// account deletion's, which main gives identity.New (F01.4, SAD §6.1 "Hard
// delete"). Nothing else deletes a consent record
// (TestConsentRecordsAreAppendOnly).
func DeleteRecords(ctx context.Context, tx *ent.Tx, accountID uuid.UUID) error {
	_, err := tx.ConsentRecord.Delete().Where(consentrecord.AccountID(accountID)).Exec(ctx)
	return err
}

// record writes a record that follows last (nil for the first of its kind).
func (s *Service) record(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind, profileID *uuid.UUID, action consentrecord.Action, textVersion string, last *ent.ConsentRecord) (*ent.ConsentRecord, error) {
	var lastAt time.Time
	if last != nil {
		lastAt = last.At
	}
	return tx.ConsentRecord.Create().
		SetAccountID(accountID).
		SetNillableProfileID(profileID).
		SetKind(consentrecord.Kind(kind)).
		SetAction(action).
		SetTextVersion(textVersion).
		SetAt(s.stamp(lastAt)).
		Save(ctx)
}

// latest is the latest record of kind, for adultProfile of the profile, or
// nil. Two records with the same at are ordered by their UUIDv7 ids, so the
// later write is the latest.
func latest(ctx context.Context, q *ent.ConsentRecordQuery, accountID uuid.UUID, kind Kind, profileID *uuid.UUID) (*ent.ConsentRecord, error) {
	q = q.Where(consentrecord.AccountID(accountID), consentrecord.KindEQ(consentrecord.Kind(kind)))
	if profileID != nil {
		q = q.Where(consentrecord.ProfileID(*profileID))
	}
	rec, err := q.
		Order(ent.Desc(consentrecord.FieldAt, consentrecord.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return rec, err
}

// latestAcceptance is the account's latest disclaimer acceptance, or nil.
func latestAcceptance(ctx context.Context, q *ent.DisclaimerAcceptanceQuery, accountID uuid.UUID) (*ent.DisclaimerAcceptance, error) {
	acc, err := q.
		Where(disclaimeracceptance.AccountID(accountID)).
		Order(ent.Desc(disclaimeracceptance.FieldAt, disclaimeracceptance.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return acc, err
}

func toKindState(kind Kind, last *ent.ConsentRecord, current string) KindState {
	st := KindState{Kind: kind, CurrentTextVersion: current}
	if last != nil {
		st.Granted = last.Action == consentrecord.ActionGrant
		st.At = last.At
		st.TextVersion = last.TextVersion
	}
	return st
}

// withAccountLock runs fn in a transaction that first locks the account row
// (FOR UPDATE), so the consent writes of one account are serialised. It returns
// identity.ErrAccountGone when the account has been deleted.
func (s *Service) withAccountLock(ctx context.Context, accountID uuid.UUID, fn func(*ent.Tx) error) error {
	tx, err := s.db.Tx(ctx)
	if err != nil {
		return err
	}
	if err := identity.LockAccount(ctx, tx, accountID); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// now is the current time at Postgres precision (microseconds), so a value
// returned right after a write equals the value read back later.
func (s *Service) now() time.Time {
	return s.clock.Now().UTC().Truncate(time.Microsecond)
}

// stamp is the time of a record that follows one made at last (zero for
// none): now, or a microsecond after last when the clock does not read
// later. A wall clock can step back, and the ids order two records of one
// time only within one process (google/uuid keeps UUIDv7 monotonic in a
// package variable), so without this a withdrawal could sort below the grant
// it withdraws and leave it in force.
func (s *Service) stamp(last time.Time) time.Time {
	now := s.now()
	if !last.IsZero() && !now.After(last) {
		return last.Add(time.Microsecond)
	}
	return now
}
