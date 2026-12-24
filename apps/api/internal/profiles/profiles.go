// Package profiles holds an account's profiles, dose records, declarations
// and pregnancy statuses (SAD §4, §6.1; F03, F04, F05.7), and maps them to the
// engine input: the bundle.
//
// Every write runs in one transaction that first holds the account row in share
// mode and then checks the storeHealthData consent (consent.Has), so a
// withdrawal in progress, which holds the row for update and deletes every
// profile, is waited for. So is a deletion of the account, after which the write
// returns identity.ErrAccountGone. Every create or replacement is checked with
// engine.Validate on the profile as it would be stored, and refused for a
// problem under the part it writes. Every read runs in one read-only REPEATABLE
// READ transaction, so it sees one snapshot and takes no row lock.
package profiles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/identity"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/doserecord"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/doserecorddisease"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/profile"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/profilemembership"
	"github.com/fugo101/vaxbook/engine"
	"github.com/fugo101/vaxbook/ruleset"
)

// Zone is the time zone of every calendar day the engine reads (SAD §5.1).
const Zone = "Asia/Ho_Chi_Minh"

// LoadZone loads Zone. main loads it once at startup and refuses to start
// without it, so an image without zone data fails its smoke run.
func LoadZone() (*time.Location, error) {
	loc, err := time.LoadLocation(Zone)
	if err != nil {
		return nil, fmt.Errorf("profiles: load time zone %s: %w", Zone, err)
	}
	return loc, nil
}

// adultAgeYears is the age F03.5 asks the adultProfile consent from.
const adultAgeYears = 18

var (
	// ErrNotFound: the profile or dose record does not exist, or is not the
	// account's (SAD §9: one answer for both).
	ErrNotFound = errors.New("profiles: not found")
	// ErrNoConsent: the account has not granted storeHealthData (F02.3).
	ErrNoConsent = errors.New("profiles: the storeHealthData consent is not granted")
	// ErrInvalidID: a client-generated ID that is not a UUIDv7.
	ErrInvalidID = errors.New("profiles: the id is not a UUIDv7")
	// ErrIDExists: a create whose ID already exists, whoever has it.
	ErrIDExists = errors.New("profiles: the id already exists")
	// ErrSelfExists: the account already has a "Me" profile (F03.2).
	ErrSelfExists = errors.New("profiles: the account already has a self profile")
	// ErrAdultConsentMissing: the profile needs the adultProfile consent and
	// the request carries no text version (F03.5).
	ErrAdultConsentMissing = errors.New("profiles: the adultProfile consent is missing")
)

// ProblemError is a write that engine.Validate refuses: Code is the first
// problem under the part of the profile the write sets, and Pointer its JSON
// pointer into the request body. A pointer into doseNumbers stops at
// /doseNumbers, since a key there is the caller's own text (SAD §8).
type ProblemError struct {
	Code    engine.ProblemCode
	Pointer string
}

func (e *ProblemError) Error() string {
	if e.Pointer == "" {
		return string(e.Code)
	}
	return string(e.Code) + " at " + e.Pointer
}

// Profile is a profile as its account sees it.
type Profile struct {
	ID            uuid.UUID
	Nickname      string
	IsSelf        bool
	NotifyEnabled bool
	Birth         engine.RecalledDate
	Sex           *engine.Sex
	HistoryStatus engine.HistoryStatus
	// HistoryStatusAt is the calendar day in Zone of the instant the server
	// recorded the history status.
	HistoryStatusAt engine.Date
	AdultConsent    consent.KindState
}

// ProfileInput is what a profile create or update writes.
type ProfileInput struct {
	Nickname      string
	Birth         engine.RecalledDate
	Sex           *engine.Sex
	HistoryStatus engine.HistoryStatus
	// AdultConsentVersion is the text version of the adultProfile consent the
	// user ticked, or "". It is read only when the write needs that consent.
	AdultConsentVersion string
}

// DoseInput is what a dose create or update writes: the members of an
// engine dose record and the details the engine does not read.
type DoseInput struct {
	Diseases    []string
	Product     *string
	FreeProduct *string
	Date        engine.RecalledDate
	DoseNumbers map[string]engine.DoseNumber
	Place       *string
	Lot         *string
	Note        *string
}

// Dose is a dose record as its account sees it.
type Dose struct {
	ID uuid.UUID
	DoseInput
}

// Bundle is a profile as engine input, without today and the suspensions (SAD
// §4, §7.1): it has exactly the other members of engine.Input, so
// engine.DecodeInput reads it once a caller adds them.
type Bundle struct {
	Profile      engine.Profile       `json:"profile"`
	Doses        []engine.DoseRecord  `json:"doses"`
	Declarations []engine.Declaration `json:"declarations"`
}

// Input is the engine input of the bundle at today with the suspensions in
// force. Each caller adds its own: the client, the reminder job and the rule
// change job.
func (b Bundle) Input(today engine.Date, suspensions []engine.Suspension) engine.Input {
	return engine.Input{Today: today, Profile: b.Profile, Doses: b.Doses, Declarations: b.Declarations, Suspensions: suspensions}
}

// Service is the profiles module.
type Service struct {
	db      *ent.Client
	clock   clock.Clock
	consent *consent.Service
	zone    *time.Location
}

// New returns a Service. zone is LoadZone's.
func New(db *ent.Client, clk clock.Clock, cs *consent.Service, zone *time.Location) *Service {
	return &Service{db: db, clock: clk, consent: cs, zone: zone}
}

// Today is the calendar date in Zone: the engine's today (SAD §5.1).
func (s *Service) Today() engine.Date { return s.day(s.clock.Now()) }

// day is the calendar date of t in Zone.
func (s *Service) day(t time.Time) engine.Date {
	y, m, d := t.In(s.zone).Date()
	date, err := engine.NewDate(y, int(m), d)
	if err != nil {
		panic(fmt.Sprintf("profiles: no engine date for %v: %v", t, err)) // a clock in years 1..9999 always has one
	}
	return date
}

// now is the current time at Postgres precision (microseconds), so a value
// returned right after a write equals the value read back later.
func (s *Service) now() time.Time {
	return s.clock.Now().UTC().Truncate(time.Microsecond)
}

// List returns the account's profiles, in the order of their IDs.
func (s *Service) List(ctx context.Context, accountID uuid.UUID) ([]Profile, error) {
	var out []Profile
	err := s.read(ctx, func(c *ent.Client) error {
		ms, err := memberships(ctx, c, accountID)
		if err != nil {
			return err
		}
		out = make([]Profile, 0, len(ms))
		for _, m := range ms {
			p, err := s.toProfile(ctx, c, accountID, m, m.Edges.Profile)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// Get returns one of the account's profiles.
func (s *Service) Get(ctx context.Context, accountID, profileID uuid.UUID) (Profile, error) {
	var out Profile
	err := s.read(ctx, func(c *ent.Client) error {
		m, p, err := profileOf(ctx, c, accountID, profileID)
		if err != nil {
			return err
		}
		out, err = s.toProfile(ctx, c, accountID, m, p)
		return err
	})
	return out, err
}

// Create creates a profile of the account. id is the client's, or nil for one
// made here. It is checked with eng; a profile that is not "Me" and may be an
// adult needs the adultProfile consent, recorded in the same transaction
// (F03.5).
func (s *Service) Create(ctx context.Context, eng *engine.Engine, accountID uuid.UUID, id *uuid.UUID, isSelf bool, in ProfileInput) (Profile, error) {
	profileID, err := newID(id)
	if err != nil {
		return Profile{}, err
	}
	today, now := s.Today(), s.now()
	var out Profile
	err = s.write(ctx, accountID, func(tx *ent.Tx) error {
		ep := in.engineProfile(s.day(now))
		if err := check(eng, engine.Input{Today: today, Profile: ep, Doses: []engine.DoseRecord{}}, "/profile"); err != nil {
			return err
		}
		needsConsent := !isSelf && mayBeAdult(in.Birth, today)
		if needsConsent && in.AdultConsentVersion == "" {
			return ErrAdultConsentMissing
		}
		p, err := tx.Profile.Create().
			SetID(profileID).
			SetNickname(in.Nickname).
			SetNillableBirthValue(nonEmpty(in.Birth.Value)).
			SetBirthPrecision(profile.BirthPrecision(in.Birth.Precision)).
			SetNillableSex((*profile.Sex)(in.Sex)).
			SetHistoryStatus(profile.HistoryStatus(in.HistoryStatus)).
			SetHistoryStatusAt(now).
			Save(ctx)
		if isUniqueViolation(err, "profiles_pkey") {
			return ErrIDExists
		}
		if err != nil {
			return err
		}
		m, err := tx.ProfileMembership.Create().
			SetAccountID(accountID).
			SetProfileID(profileID).
			SetIsSelf(isSelf).
			Save(ctx)
		if isUniqueViolation(err, "profilemembership_account_id") {
			return ErrSelfExists
		}
		if err != nil {
			return err
		}
		if needsConsent {
			if _, err := s.consent.GrantProfile(ctx, tx, accountID, profileID, in.AdultConsentVersion); err != nil {
				return err
			}
		}
		out, err = s.toProfile(ctx, tx.Client(), accountID, m, p)
		return err
	})
	return out, err
}

// Update replaces a profile's nickname and engine members. Only a problem under
// the profile is refused: a new birth date may put a stored dose before it,
// which F05.1 allows. A changed history status takes the time of the write; the
// same status keeps its time. A birth date that changes into the possibly-adult
// range of a profile that is not "Me" and has no adultProfile grant needs that
// consent.
func (s *Service) Update(ctx context.Context, eng *engine.Engine, accountID, profileID uuid.UUID, in ProfileInput) (Profile, error) {
	today, now := s.Today(), s.now()
	var out Profile
	err := s.write(ctx, accountID, func(tx *ent.Tx) error {
		m, err := membership(ctx, tx.Client(), accountID, profileID)
		if err != nil {
			return err
		}
		p, err := tx.Profile.Query().Where(profile.ID(profileID)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		statusAt := p.HistoryStatusAt
		if string(in.HistoryStatus) != string(p.HistoryStatus) {
			statusAt = now
		}
		doses, err := s.doses(ctx, tx.Client(), profileID)
		if err != nil {
			return err
		}
		if err := check(eng, engine.Input{Today: today, Profile: in.engineProfile(s.day(statusAt)), Doses: records(doses)}, "/profile"); err != nil {
			return err
		}
		adult, err := s.consent.ProfileState(ctx, tx.Client(), accountID, profileID)
		if err != nil {
			return err
		}
		needsConsent := !m.IsSelf && in.Birth != birthOf(p) && mayBeAdult(in.Birth, today) && !adult.Granted
		if needsConsent && in.AdultConsentVersion == "" {
			return ErrAdultConsentMissing
		}
		u := tx.Profile.UpdateOne(p).
			SetNickname(in.Nickname).
			SetBirthPrecision(profile.BirthPrecision(in.Birth.Precision)).
			SetHistoryStatus(profile.HistoryStatus(in.HistoryStatus)).
			SetHistoryStatusAt(statusAt)
		setOrClear(nonEmpty(in.Birth.Value), u.SetBirthValue, u.ClearBirthValue)
		setOrClear((*profile.Sex)(in.Sex), u.SetSex, u.ClearSex)
		p, err = u.Save(ctx)
		if err != nil {
			return err
		}
		if needsConsent {
			if _, err := s.consent.GrantProfile(ctx, tx, accountID, profileID, in.AdultConsentVersion); err != nil {
				return err
			}
		}
		out, err = s.toProfile(ctx, tx.Client(), accountID, m, p)
		return err
	})
	return out, err
}

// Delete hard-deletes a profile with its memberships and dose records
// (F01.4). A granted adultProfile consent of the profile is withdrawn in the
// same transaction, so a profile created later with the same ID needs it
// again (SAD §7.4).
func (s *Service) Delete(ctx context.Context, accountID, profileID uuid.UUID) error {
	return s.write(ctx, accountID, func(tx *ent.Tx) error {
		return s.deleteProfile(ctx, tx, accountID, profileID, true)
	})
}

// deleteProfile deletes one of the account's profiles in tx. With withdraw, it
// first withdraws the profile's adultProfile grant. It holds the profile for
// update before it reads that grant: a profile update holds it too, and may
// grant the consent, so the grant it commits is withdrawn here rather than left
// in force for a profile created later with the same ID.
func (s *Service) deleteProfile(ctx context.Context, tx *ent.Tx, accountID, profileID uuid.UUID, withdraw bool) error {
	if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
		return err
	}
	if _, err := tx.Profile.Query().Where(profile.ID(profileID)).ForUpdate().OnlyID(ctx); err != nil {
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		return err
	}
	if withdraw {
		if _, _, err := s.consent.WithdrawProfile(ctx, tx, accountID, profileID); err != nil {
			return err
		}
	}
	return tx.Profile.DeleteOneID(profileID).Exec(ctx)
}

// DeleteAll hard-deletes every profile of the account, in tx: the deletion of
// a storeHealthData withdrawal (F01.5) and of the account (F01.4), which main
// gives consent.New and identity.New. In the MVP the account is the sole owner
// of each of its profiles (F01.4). The caller holds the account row for update,
// and withdraws or deletes the adultProfile grants itself.
func DeleteAll(ctx context.Context, tx *ent.Tx, accountID uuid.UUID) error {
	_, err := tx.Profile.Delete().
		Where(profile.HasMembershipsWith(profilemembership.AccountID(accountID))).
		Exec(ctx)
	return err
}

// RecordAdultConsent grants or withdraws a profile's adultProfile consent (POST
// /consents). Like every consent write it holds the account row for update. A
// withdrawal that changes the state deletes the profile in the same transaction
// (F01.5).
func (s *Service) RecordAdultConsent(ctx context.Context, accountID, profileID uuid.UUID, grant bool, textVersion string) (consent.KindState, error) {
	var out consent.KindState
	err := s.inTx(ctx, func(tx *ent.Tx) error {
		if err := identity.LockAccount(ctx, tx, accountID); err != nil {
			return err
		}
		if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
			return err
		}
		if grant {
			st, err := s.consent.GrantProfile(ctx, tx, accountID, profileID, textVersion)
			out = st
			return err
		}
		st, withdrawn, err := s.consent.WithdrawProfile(ctx, tx, accountID, profileID)
		out = st
		if err != nil || !withdrawn {
			return err
		}
		return s.deleteProfile(ctx, tx, accountID, profileID, false)
	})
	return out, err
}

// Bundle returns one of the account's profiles as engine input.
func (s *Service) Bundle(ctx context.Context, accountID, profileID uuid.UUID) (Bundle, error) {
	var out Bundle
	err := s.read(ctx, func(c *ent.Client) error {
		_, p, err := profileOf(ctx, c, accountID, profileID)
		if err != nil {
			return err
		}
		pregnancy, err := s.readPregnancy(ctx, c, profileID)
		if err != nil {
			return err
		}
		out, err = s.bundleFrom(ctx, c, p, pregnancy)
		return err
	})
	return out, err
}

// bundleFrom assembles the bundle with the stored or prospective pregnancy.
func (s *Service) bundleFrom(ctx context.Context, c *ent.Client, p *ent.Profile, pregnancy *engine.Pregnancy) (Bundle, error) {
	doses, err := s.doses(ctx, c, p.ID)
	if err != nil {
		return Bundle{}, err
	}
	declarations, err := s.declarations(ctx, c, p.ID)
	if err != nil {
		return Bundle{}, err
	}
	return Bundle{Profile: s.engineProfile(p, pregnancy), Doses: records(doses), Declarations: declarations}, nil
}

// lockProfileStatus checks membership and serializes pregnancy and
// declaration PUTs for the profile (SAD §6.1 "Consent and disclaimer versions").
func lockProfileStatus(ctx context.Context, tx *ent.Tx, accountID, profileID uuid.UUID) (*ent.Profile, error) {
	if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
		return nil, err
	}
	p, err := tx.Profile.Query().Where(profile.ID(profileID)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return p, err
}

// Doses returns a profile's dose records, in the order of their IDs.
func (s *Service) Doses(ctx context.Context, accountID, profileID uuid.UUID) ([]Dose, error) {
	var out []Dose
	err := s.read(ctx, func(c *ent.Client) error {
		if _, err := membership(ctx, c, accountID, profileID); err != nil {
			return err
		}
		ds, err := s.doses(ctx, c, profileID)
		out = ds
		return err
	})
	return out, err
}

// CreateDose adds a dose record to one of the account's profiles. id is the
// client's, or nil for one made here. It is checked with eng as the last record
// of the profile.
func (s *Service) CreateDose(ctx context.Context, eng *engine.Engine, accountID, profileID uuid.UUID, id *uuid.UUID, in DoseInput) (Dose, error) {
	doseID, err := newID(id)
	if err != nil {
		return Dose{}, err
	}
	today := s.Today()
	out := Dose{ID: doseID, DoseInput: in}
	err = s.write(ctx, accountID, func(tx *ent.Tx) error {
		p, doses, err := s.lockForDose(ctx, tx, accountID, profileID)
		if err != nil {
			return err
		}
		// An ID of one of the profile's records is a 409, as any existing ID
		// is, not Validate's DUPLICATE_ID.
		if slices.ContainsFunc(doses, func(d Dose) bool { return d.ID == doseID }) {
			return ErrIDExists
		}
		all := append(records(doses), out.record())
		if err := check(eng, engine.Input{Today: today, Profile: s.engineProfile(p, nil), Doses: all}, "/doses/"+strconv.Itoa(len(all)-1)); err != nil {
			return err
		}
		err = tx.DoseRecord.Create().
			SetID(doseID).
			SetProfileID(profileID).
			SetNillableProductID(in.Product).
			SetNillableFreeProductName(in.FreeProduct).
			SetNillableDateValue(nonEmpty(in.Date.Value)).
			SetDatePrecision(doserecord.DatePrecision(in.Date.Precision)).
			SetNillablePlace(in.Place).
			SetNillableLot(in.Lot).
			SetNillableNote(in.Note).
			Exec(ctx)
		if isUniqueViolation(err, "dose_records_pkey") {
			return ErrIDExists
		}
		if err != nil {
			return err
		}
		return addDiseases(ctx, tx, doseID, in)
	})
	if err != nil {
		return Dose{}, err
	}
	return out.sorted(), nil
}

// UpdateDose replaces a dose record of one of the account's profiles. It is
// checked with eng in its place among the profile's records.
func (s *Service) UpdateDose(ctx context.Context, eng *engine.Engine, accountID, profileID, doseID uuid.UUID, in DoseInput) (Dose, error) {
	today := s.Today()
	out := Dose{ID: doseID, DoseInput: in}
	err := s.write(ctx, accountID, func(tx *ent.Tx) error {
		p, doses, err := s.lockForDose(ctx, tx, accountID, profileID)
		if err != nil {
			return err
		}
		// Two updates of one record would race on its diseases.
		d, err := tx.DoseRecord.Query().Where(doserecord.ID(doseID), doserecord.ProfileID(profileID)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		all := records(doses)
		i := 0
		for i < len(doses) && doses[i].ID != doseID {
			i++
		}
		if i == len(doses) {
			return ErrNotFound
		}
		all[i] = out.record()
		if err := check(eng, engine.Input{Today: today, Profile: s.engineProfile(p, nil), Doses: all}, "/doses/"+strconv.Itoa(i)); err != nil {
			return err
		}
		u := tx.DoseRecord.UpdateOne(d).SetDatePrecision(doserecord.DatePrecision(in.Date.Precision))
		setOrClear(in.Product, u.SetProductID, u.ClearProductID)
		setOrClear(in.FreeProduct, u.SetFreeProductName, u.ClearFreeProductName)
		setOrClear(nonEmpty(in.Date.Value), u.SetDateValue, u.ClearDateValue)
		setOrClear(in.Place, u.SetPlace, u.ClearPlace)
		setOrClear(in.Lot, u.SetLot, u.ClearLot)
		setOrClear(in.Note, u.SetNote, u.ClearNote)
		if err := u.Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.DoseRecordDisease.Delete().Where(doserecorddisease.DoseRecordID(doseID)).Exec(ctx); err != nil {
			return err
		}
		return addDiseases(ctx, tx, doseID, in)
	})
	if err != nil {
		return Dose{}, err
	}
	return out.sorted(), nil
}

// DeleteDose deletes a dose record of one of the account's profiles.
func (s *Service) DeleteDose(ctx context.Context, accountID, profileID, doseID uuid.UUID) error {
	return s.write(ctx, accountID, func(tx *ent.Tx) error {
		if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
			return err
		}
		n, err := tx.DoseRecord.Delete().Where(doserecord.ID(doseID), doserecord.ProfileID(profileID)).Exec(ctx)
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}

// lockForDose checks the membership and holds the profile in share mode for
// a dose write, so that the profile the write is checked against is the one
// stored (a profile update holds it for update). It returns the profile and
// its dose records.
func (s *Service) lockForDose(ctx context.Context, tx *ent.Tx, accountID, profileID uuid.UUID) (*ent.Profile, []Dose, error) {
	if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
		return nil, nil, err
	}
	p, err := tx.Profile.Query().Where(profile.ID(profileID)).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	doses, err := s.doses(ctx, tx.Client(), profileID)
	return p, doses, err
}

// write runs fn in a transaction that holds the account row in share mode, then
// checks the storeHealthData consent in it: a withdrawal holds the row for
// update, so a write waits for one in progress and then sees it.
func (s *Service) write(ctx context.Context, accountID uuid.UUID, fn func(*ent.Tx) error) error {
	return s.inTx(ctx, func(tx *ent.Tx) error {
		if err := identity.ShareAccount(ctx, tx, accountID); err != nil {
			return err
		}
		ok, err := s.consent.Has(ctx, tx, accountID, consent.StoreHealthData)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNoConsent
		}
		return fn(tx)
	})
}

func (s *Service) inTx(ctx context.Context, fn func(*ent.Tx) error) error {
	tx, err := s.db.Tx(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// read runs fn in a read-only REPEATABLE READ transaction: every
// statement sees the snapshot of the first, so the membership, the profile,
// its consent state, its dose records and their diseases, its declarations
// and its pregnancy status are one state of
// the database, and a delete or a write that commits while fn runs is not
// seen in part. It takes no row lock, so it never waits for a row a write
// holds and no write waits for it, and a read-only transaction gets no
// serialization failure. A row lock (the profile FOR SHARE, as a dose write
// holds it) would not keep a dose record and its diseases together: a dose
// delete does not lock the profile.
func (s *Service) read(ctx context.Context, fn func(*ent.Client) error) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return err
	}
	if err := fn(tx.Client()); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// memberships are the account's memberships with their profiles, in the order
// of the profile IDs.
func memberships(ctx context.Context, c *ent.Client, accountID uuid.UUID) ([]*ent.ProfileMembership, error) {
	return c.ProfileMembership.Query().
		Where(profilemembership.AccountID(accountID)).
		WithProfile().
		Order(ent.Asc(profilemembership.FieldProfileID)).
		All(ctx)
}

// membership is the account's membership of the profile, or ErrNotFound.
func membership(ctx context.Context, c *ent.Client, accountID, profileID uuid.UUID) (*ent.ProfileMembership, error) {
	m, err := c.ProfileMembership.Query().
		Where(profilemembership.AccountID(accountID), profilemembership.ProfileID(profileID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return m, err
}

// profileOf is the account's membership of the profile and the profile, or
// ErrNotFound.
func profileOf(ctx context.Context, c *ent.Client, accountID, profileID uuid.UUID) (*ent.ProfileMembership, *ent.Profile, error) {
	m, err := membership(ctx, c, accountID, profileID)
	if err != nil {
		return nil, nil, err
	}
	p, err := c.Profile.Get(ctx, profileID)
	if ent.IsNotFound(err) {
		return nil, nil, ErrNotFound
	}
	return m, p, err
}

// check runs engine.Validate on the input as it would be stored and returns a
// *ProblemError for the first problem at or under prefix, the part of the input
// the write sets. A problem elsewhere comes from stored data the snapshot no
// longer fits, and does not block the write.
func check(eng *engine.Engine, in engine.Input, prefix string) error {
	for _, p := range eng.Validate(in) {
		rest, ok := strings.CutPrefix(p.Path, prefix)
		if !ok || (rest != "" && rest[0] != '/') {
			continue
		}
		if strings.HasPrefix(rest, "/doseNumbers/") {
			rest = "/doseNumbers"
		}
		return &ProblemError{Code: p.Code, Pointer: rest}
	}
	return nil
}

// mayBeAdult reports whether the person is aged 18 or older today from the
// earliest possible birth date, or has no birth date (spec F03.5, "Confirmation
// when creating a profile or updating the birth date for another adult"). The
// engine's adult test reads the latest possible birth date (spec F03.6, "Adult
// profiles past the childhood series age").
func mayBeAdult(birth engine.RecalledDate, today engine.Date) bool {
	period, dated, err := birth.Period()
	if err != nil || !dated {
		return true
	}
	return !period.Lo.AddSpan(ruleset.Span{N: adultAgeYears, Unit: ruleset.Years}).After(today)
}

// newID returns the client's ID, which must be a UUIDv7, or a new one.
func newID(id *uuid.UUID) (uuid.UUID, error) {
	if id == nil {
		return uuid.NewV7()
	}
	if id.Version() != 7 || id.Variant() != uuid.RFC4122 {
		return uuid.UUID{}, ErrInvalidID
	}
	return *id, nil
}

// isUniqueViolation reports whether err is a unique violation of constraint.
func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

// doses returns a profile's dose records, in the order of their IDs.
func (s *Service) doses(ctx context.Context, c *ent.Client, profileID uuid.UUID) ([]Dose, error) {
	ds, err := c.DoseRecord.Query().
		Where(doserecord.ProfileID(profileID)).
		WithDiseases().
		Order(ent.Asc(doserecord.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Dose, 0, len(ds))
	for _, d := range ds {
		out = append(out, toDose(d))
	}
	return out, nil
}

func addDiseases(ctx context.Context, tx *ent.Tx, doseID uuid.UUID, in DoseInput) error {
	creates := make([]*ent.DoseRecordDiseaseCreate, 0, len(in.Diseases))
	for _, dz := range in.Diseases {
		c := tx.DoseRecordDisease.Create().SetDoseRecordID(doseID).SetDiseaseID(dz)
		if n, ok := in.DoseNumbers[dz]; ok {
			c.SetDoseNumber(int(n))
		}
		creates = append(creates, c)
	}
	return tx.DoseRecordDisease.CreateBulk(creates...).Exec(ctx)
}

func (s *Service) toProfile(ctx context.Context, c *ent.Client, accountID uuid.UUID, m *ent.ProfileMembership, p *ent.Profile) (Profile, error) {
	adult, err := s.consent.ProfileState(ctx, c, accountID, p.ID)
	if err != nil {
		return Profile{}, err
	}
	ep := s.engineProfile(p, nil)
	return Profile{
		ID:              p.ID,
		Nickname:        p.Nickname,
		IsSelf:          m.IsSelf,
		NotifyEnabled:   m.NotifyEnabled,
		Birth:           ep.Birth,
		Sex:             ep.Sex,
		HistoryStatus:   *ep.HistoryStatus,
		HistoryStatusAt: ep.HistoryStatusAt,
		AdultConsent:    adult,
	}, nil
}

// engineProfile maps a stored profile to the profile of the engine input:
// this mapping and records are the bundle, which the reminder job ((f)) and
// the rule change job ((e)) reuse.
func (s *Service) engineProfile(p *ent.Profile, pregnancy *engine.Pregnancy) engine.Profile {
	hs := engine.HistoryStatus(p.HistoryStatus)
	return engine.Profile{
		Birth:           birthOf(p),
		Sex:             (*engine.Sex)(p.Sex),
		HistoryStatus:   &hs,
		HistoryStatusAt: s.day(p.HistoryStatusAt),
		Pregnancy:       pregnancy,
	}
}

func birthOf(p *ent.Profile) engine.RecalledDate {
	return engine.RecalledDate{Value: deref(p.BirthValue), Precision: engine.Precision(p.BirthPrecision)}
}

func (in ProfileInput) engineProfile(statusDay engine.Date) engine.Profile {
	hs := in.HistoryStatus
	return engine.Profile{Birth: in.Birth, Sex: in.Sex, HistoryStatus: &hs, HistoryStatusAt: statusDay}
}

func toDose(d *ent.DoseRecord) Dose {
	out := Dose{ID: d.ID, DoseInput: DoseInput{
		Diseases:    make([]string, 0, len(d.Edges.Diseases)),
		Product:     d.ProductID,
		FreeProduct: d.FreeProductName,
		Date:        engine.RecalledDate{Value: deref(d.DateValue), Precision: engine.Precision(d.DatePrecision)},
		Place:       d.Place,
		Lot:         d.Lot,
		Note:        d.Note,
	}}
	for _, dz := range d.Edges.Diseases {
		out.Diseases = append(out.Diseases, dz.DiseaseID)
		if dz.DoseNumber != nil {
			if out.DoseNumbers == nil {
				out.DoseNumbers = map[string]engine.DoseNumber{}
			}
			out.DoseNumbers[dz.DiseaseID] = engine.DoseNumber(*dz.DoseNumber)
		}
	}
	return out.sorted()
}

// record is the dose as a record of the engine input.
func (d Dose) record() engine.DoseRecord {
	return engine.DoseRecord{
		ID:          d.ID.String(),
		Diseases:    d.Diseases,
		Product:     d.Product,
		FreeProduct: d.FreeProduct,
		Date:        d.Date,
		DoseNumbers: d.DoseNumbers,
	}
}

// sorted returns the dose with disease IDs in byte order and no empty doseNumbers.
func (d Dose) sorted() Dose {
	d.Diseases = slices.Clone(d.Diseases)
	slices.Sort(d.Diseases)
	if len(d.DoseNumbers) == 0 {
		d.DoseNumbers = nil
	}
	return d
}

func records(doses []Dose) []engine.DoseRecord {
	out := make([]engine.DoseRecord, 0, len(doses))
	for _, d := range doses {
		out = append(out, d.record())
	}
	return out
}

// setOrClear sets an optional column to *v, or clears it when v is nil.
func setOrClear[T, B any](v *T, set func(T) B, clear func() B) {
	if v == nil {
		clear()
		return
	}
	set(*v)
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
