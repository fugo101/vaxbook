package profiles

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/pregnancystatus"
	"github.com/fugo101/vaxbook/engine"
)

// PutPregnancy creates or replaces the flag and reports whether it created
// the resource. The server stamps the day the flag starts (spec F05.7 "Pregnant").
func (s *Service) PutPregnancy(ctx context.Context, eng *engine.Engine, accountID, profileID uuid.UUID, status engine.PregnancyStatus, dueDate *engine.Date) (engine.Pregnancy, bool, error) {
	var out engine.Pregnancy
	var created bool
	err := s.write(ctx, accountID, func(tx *ent.Tx) error {
		p, err := lockProfileStatus(ctx, tx, accountID, profileID)
		if err != nil {
			return err
		}
		// Lock an existing row against a concurrent DELETE.
		old, err := tx.PregnancyStatus.Query().Where(pregnancystatus.ID(profileID)).ForUpdate().Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		created = old == nil
		now := s.now()
		today := s.day(now)
		if err := checkPregnancyDueDate(today, status, dueDate); err != nil {
			return err
		}
		setAt := now
		if old != nil && status == engine.PregnancyPregnant &&
			old.Status == pregnancystatus.StatusPregnant && !dateFromSQL(old.DueDate).Before(today) {
			setAt = old.SetAt
		}
		out = engine.Pregnancy{Status: status, DueDate: dateFromPointer(dueDate), SetAt: s.day(setAt)}
		b, err := s.bundleFrom(ctx, tx.Client(), p, &out)
		if err != nil {
			return err
		}
		if err := check(eng, b.Input(today, nil), "/profile/pregnancy"); err != nil {
			return err
		}

		if created {
			// The profile edge writes profile_id, which is also the primary key.
			return tx.PregnancyStatus.Create().SetProfileID(profileID).
				SetStatus(pregnancystatus.Status(status)).SetSetAt(setAt).
				SetNillableDueDate(dateForSQL(dueDate)).Exec(ctx)
		}
		u := tx.PregnancyStatus.UpdateOne(old).SetStatus(pregnancystatus.Status(status)).SetSetAt(setAt)
		setOrClear(dateForSQL(dueDate), u.SetDueDate, u.ClearDueDate)
		return u.Exec(ctx)
	})
	return out, created, err
}

// DeletePregnancy clears a profile's pregnancy flag (spec F05.7 "Pregnant").
func (s *Service) DeletePregnancy(ctx context.Context, accountID, profileID uuid.UUID) error {
	return s.write(ctx, accountID, func(tx *ent.Tx) error {
		if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
			return err
		}
		n, err := tx.PregnancyStatus.Delete().Where(pregnancystatus.ID(profileID)).Exec(ctx)
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}

// checkPregnancyDueDate enforces the entry window in spec F05.7
// "Pregnant". Engine validation checks required dates.
func checkPregnancyDueDate(today engine.Date, status engine.PregnancyStatus, dueDate *engine.Date) error {
	if dueDate == nil {
		return nil
	}
	switch status {
	case engine.PregnancyPregnant:
		if !dueDate.After(today) || dueDate.After(today.AddMonths(10)) {
			return &ProblemError{Code: engine.OutOfRange, Pointer: "/dueDate"}
		}
	case engine.PregnancyPlanning:
		return &ProblemError{Code: engine.UnexpectedValue, Pointer: "/dueDate"}
	}
	return nil
}

func (s *Service) readPregnancy(ctx context.Context, c *ent.Client, profileID uuid.UUID) (*engine.Pregnancy, error) {
	row, err := c.PregnancyStatus.Get(ctx, profileID)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &engine.Pregnancy{
		Status:  engine.PregnancyStatus(row.Status),
		DueDate: dateFromSQL(row.DueDate),
		SetAt:   s.day(row.SetAt),
	}, nil
}

func dateFromPointer(d *engine.Date) engine.Date {
	if d == nil {
		return engine.Date{}
	}
	return *d
}

// SQL date columns hold calendar days. Only timestamps use the Vietnam zone.
func dateForSQL(d *engine.Date) *time.Time {
	if d == nil {
		return nil
	}
	y, m, day := d.YMD()
	at := time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC)
	return &at
}

func dateFromSQL(t *time.Time) engine.Date {
	if t == nil {
		return engine.Date{}
	}
	y, m, d := t.Date()
	day, err := engine.NewDate(y, int(m), d)
	if err != nil {
		panic(err) // dates stored by this service have already been validated
	}
	return day
}
