// Package consent records an account's consents and its disclaimer
// acceptances (SAD §4, §6.1; F01.5, F02.2, F02.3, F08).
//
// Consent records are append-only: a grant or a withdrawal adds a row, and the
// latest row of a kind, by (at, id), is the kind's state. A row is written only
// when the state or the text version changes (Q228). Every write locks the
// account row first, so writes for one account run one at a time (Q282).
package consent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/account"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/consentrecord"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/disclaimeracceptance"
)

// Kind is a kind of consent.
type Kind string

// The account-level kinds (Q226).
const (
	// StoreHealthData is "Lưu dữ liệu tiêm chủng" ("Save vaccination data"),
	// F02.3: health data is stored on the server only while it is granted.
	StoreHealthData Kind = "storeHealthData"
	// EmailReminders is "Nhận email nhắc lịch" ("Receive reminder emails"),
	// F08.
	EmailReminders Kind = "emailReminders"
)

// Kinds are the account-level kinds, in the order State lists them.
func Kinds() []Kind { return []Kind{StoreHealthData, EmailReminders} }

// The current text versions (Q227). The texts themselves ship in the web app,
// in the same binary; a text that changes gets a new version here. Each
// version matches ^[A-Za-z0-9._-]{1,64}$.
const (
	StoreHealthDataVersion = "1"
	EmailRemindersVersion  = "1"
	DisclaimerVersion      = "1"
)

// Versions are the current text version of each kind and of the disclaimer.
type Versions struct {
	StoreHealthData string
	EmailReminders  string
	Disclaimer      string
}

// Current returns the versions of the texts this binary ships.
func Current() Versions {
	return Versions{
		StoreHealthData: StoreHealthDataVersion,
		EmailReminders:  EmailRemindersVersion,
		Disclaimer:      DisclaimerVersion,
	}
}

func (v Versions) of(k Kind) (string, error) {
	switch k {
	case StoreHealthData:
		return v.StoreHealthData, nil
	case EmailReminders:
		return v.EmailReminders, nil
	}
	return "", fmt.Errorf("consent: unknown kind %q", k)
}

// ErrNotCurrentVersion means a grant or a disclaimer acceptance names a
// version other than the current one (Q227).
var ErrNotCurrentVersion = errors.New("consent: not the current version")

// KindState is the state of one kind for an account.
type KindState struct {
	Kind    Kind
	Granted bool
	// At and TextVersion are those of the kind's latest record: zero when the
	// kind has none. A withdrawal records the version of the grant it
	// withdraws (Q281).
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

// Service is the consent module.
type Service struct {
	db       *ent.Client
	clock    clock.Clock
	versions Versions
}

// New returns a Service whose current versions are versions; main passes
// Current().
func New(db *ent.Client, clk clock.Clock, versions Versions) *Service {
	return &Service{db: db, clock: clk, versions: versions}
}

// Grant records that the account consents to kind, in the text of
// textVersion, which must be the current version (ErrNotCurrentVersion
// otherwise). It writes nothing when the kind is already granted in that
// version.
func (s *Service) Grant(ctx context.Context, accountID uuid.UUID, kind Kind, textVersion string) (KindState, error) {
	current, err := s.versions.of(kind)
	if err != nil {
		return KindState{}, err
	}
	if textVersion != current {
		return KindState{}, ErrNotCurrentVersion
	}
	var out KindState
	err = s.withAccountLock(ctx, accountID, func(tx *ent.Tx) error {
		last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind)
		if err != nil {
			return err
		}
		if last != nil && last.Action == consentrecord.ActionGrant && last.TextVersion == current {
			out = toKindState(kind, last, current)
			return nil
		}
		rec, err := s.record(ctx, tx, accountID, kind, consentrecord.ActionGrant, current)
		out = toKindState(kind, rec, current)
		return err
	})
	return out, err
}

// Withdraw records that the account withdraws its consent to kind. The record
// names the version of the grant it withdraws (Q281). It writes nothing when
// the kind is not granted.
func (s *Service) Withdraw(ctx context.Context, accountID uuid.UUID, kind Kind) (KindState, error) {
	current, err := s.versions.of(kind)
	if err != nil {
		return KindState{}, err
	}
	var out KindState
	err = s.withAccountLock(ctx, accountID, func(tx *ent.Tx) error {
		last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind)
		if err != nil {
			return err
		}
		if last == nil || last.Action != consentrecord.ActionGrant {
			out = toKindState(kind, last, current)
			return nil
		}
		rec, err := s.record(ctx, tx, accountID, kind, consentrecord.ActionWithdraw, last.TextVersion)
		out = toKindState(kind, rec, current)
		return err
	})
	return out, err
}

// Has reports whether kind is granted for the account, whatever the version
// of the text (Q283). It reads in the caller's transaction, which should hold
// the account row in share mode at least, so that a withdrawal in progress
// is waited for (Q282).
func (s *Service) Has(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind) (bool, error) {
	last, err := latest(ctx, tx.ConsentRecord.Query(), accountID, kind)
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
		return tx.DisclaimerAcceptance.Create().
			SetAccountID(accountID).
			SetVersion(current).
			SetAt(s.now()).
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
		last, err := latest(ctx, s.db.ConsentRecord.Query(), accountID, kind)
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

func (s *Service) record(ctx context.Context, tx *ent.Tx, accountID uuid.UUID, kind Kind, action consentrecord.Action, textVersion string) (*ent.ConsentRecord, error) {
	return tx.ConsentRecord.Create().
		SetAccountID(accountID).
		SetKind(consentrecord.Kind(kind)).
		SetAction(action).
		SetTextVersion(textVersion).
		SetAt(s.now()).
		Save(ctx)
}

// latest is the kind's latest record, or nil. Two records with the same at
// are ordered by their UUIDv7 ids, so the later write is the latest.
func latest(ctx context.Context, q *ent.ConsentRecordQuery, accountID uuid.UUID, kind Kind) (*ent.ConsentRecord, error) {
	rec, err := q.
		Where(consentrecord.AccountID(accountID), consentrecord.KindEQ(consentrecord.Kind(kind))).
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
// (FOR UPDATE), so the consent writes of one account are serialised (Q282).
func (s *Service) withAccountLock(ctx context.Context, accountID uuid.UUID, fn func(*ent.Tx) error) error {
	tx, err := s.db.Tx(ctx)
	if err != nil {
		return err
	}
	if _, err := tx.Account.Query().Where(account.ID(accountID)).ForUpdate().OnlyID(ctx); err != nil {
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
