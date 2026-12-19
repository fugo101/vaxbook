package profiles

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/apps/api/internal/store/ent/diseasedeclaration"
	"github.com/fugo101/vaxbook/engine"
)

// PutDeclaration creates or replaces the declaration of one disease and
// reports whether it created the resource (spec F04.6).
func (s *Service) PutDeclaration(ctx context.Context, eng *engine.Engine, accountID, profileID uuid.UUID, disease string, kind engine.DeclarationKind, until *engine.Date) (engine.Declaration, bool, error) {
	var out engine.Declaration
	var created bool
	err := s.write(ctx, accountID, func(tx *ent.Tx) error {
		p, err := lockProfileStatus(ctx, tx, accountID, profileID)
		if err != nil {
			return err
		}
		if !eng.Applies(engine.Declaration{Disease: disease, Kind: engine.DeclaredUnknown}) {
			return ErrNotFound
		}
		// Lock an existing row against a concurrent DELETE.
		old, err := tx.DiseaseDeclaration.Query().
			Where(diseasedeclaration.ProfileID(profileID), diseasedeclaration.DiseaseID(disease)).
			ForUpdate().Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		created = old == nil
		now := s.now()
		today := s.day(now)
		if until != nil {
			if kind != engine.DeclaredPostponedUntil {
				return &ProblemError{Code: engine.UnexpectedValue, Pointer: "/until"}
			}
			if !until.After(today) {
				return &ProblemError{Code: engine.OutOfRange, Pointer: "/until"}
			}
		}
		createdAt := now
		if old != nil && engine.DeclarationKind(old.Kind) == kind {
			createdAt = old.CreatedAt
		}
		out = engine.Declaration{Disease: disease, Kind: kind, CreatedAt: s.day(createdAt), Until: dateFromPointer(until)}
		if !eng.Applies(out) {
			return &ProblemError{Code: engine.InvalidValue, Pointer: "/kind"}
		}
		pregnancy, err := s.readPregnancy(ctx, tx.Client(), profileID)
		if err != nil {
			return err
		}
		b, err := s.bundleFrom(ctx, tx.Client(), p, pregnancy)
		if err != nil {
			return err
		}
		i, found := slices.BinarySearchFunc(b.Declarations, disease, func(d engine.Declaration, id string) int {
			return cmp.Compare(d.Disease, id)
		})
		if found {
			b.Declarations[i] = out
		} else {
			b.Declarations = slices.Insert(b.Declarations, i, out)
		}
		if err := check(eng, b.Input(today, nil), "/declarations/"+strconv.Itoa(i)); err != nil {
			return err
		}

		if created {
			return tx.DiseaseDeclaration.Create().SetProfileID(profileID).SetDiseaseID(disease).
				SetKind(diseasedeclaration.Kind(kind)).SetCreatedAt(createdAt).
				SetNillableUntilDate(dateForSQL(until)).Exec(ctx)
		}
		u := tx.DiseaseDeclaration.UpdateOne(old).SetKind(diseasedeclaration.Kind(kind)).SetCreatedAt(createdAt)
		setOrClear(dateForSQL(until), u.SetUntilDate, u.ClearUntilDate)
		return u.Exec(ctx)
	})
	return out, created, err
}

// DeleteDeclaration removes the declaration of one disease, including a
// disease absent from the current rule set (SAD §8 "Profiles").
func (s *Service) DeleteDeclaration(ctx context.Context, accountID, profileID uuid.UUID, disease string) error {
	return s.write(ctx, accountID, func(tx *ent.Tx) error {
		if _, err := membership(ctx, tx.Client(), accountID, profileID); err != nil {
			return err
		}
		n, err := tx.DiseaseDeclaration.Delete().
			Where(diseasedeclaration.ProfileID(profileID), diseasedeclaration.DiseaseID(disease)).Exec(ctx)
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}

func (s *Service) declarations(ctx context.Context, c *ent.Client, profileID uuid.UUID) ([]engine.Declaration, error) {
	rows, err := c.DiseaseDeclaration.Query().Where(diseasedeclaration.ProfileID(profileID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]engine.Declaration, 0, len(rows))
	for _, row := range rows {
		out = append(out, engine.Declaration{
			Disease:   row.DiseaseID,
			Kind:      engine.DeclarationKind(row.Kind),
			CreatedAt: s.day(row.CreatedAt),
			Until:     dateFromSQL(row.UntilDate),
		})
	}
	slices.SortFunc(out, func(a, b engine.Declaration) int { return cmp.Compare(a.Disease, b.Disease) })
	return out, nil
}
