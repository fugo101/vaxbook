package profiles

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/fugo101/vaxbook/apps/api/internal/store/ent"
	"github.com/fugo101/vaxbook/engine"
)

// DataFileVersion is the schemaVersion of the data file (SAD §6.3).
const DataFileVersion = 1

// DataFile is what an account's data file holds (SAD §6.3; F01.7).
type DataFile struct {
	ExportedAt time.Time
	// Day is the calendar day of ExportedAt in Zone.
	Day      engine.Date
	Profiles []DataFileProfile
}

// DataFileProfile is a profile with everything stored under it. It is not a
// Profile, whose reminder setting and consent state the file leaves out.
type DataFileProfile struct {
	ID       uuid.UUID
	Nickname string
	IsSelf   bool
	// The members of the engine profile, its pregnancy status included.
	engine.Profile
	Doses        []Dose
	Declarations []engine.Declaration
}

// Export returns every profile of the account, in the order of their IDs, all
// from one snapshot. It checks no consent: without it there are no profiles.
func (s *Service) Export(ctx context.Context, accountID uuid.UUID) (DataFile, error) {
	at := s.now()
	out := DataFile{ExportedAt: at, Day: s.day(at)}
	err := s.read(ctx, func(c *ent.Client) error {
		ms, err := memberships(ctx, c, accountID)
		if err != nil {
			return err
		}
		out.Profiles = make([]DataFileProfile, 0, len(ms))
		for _, m := range ms {
			p := m.Edges.Profile
			doses, err := s.doses(ctx, c, p.ID)
			if err != nil {
				return err
			}
			declarations, err := s.declarations(ctx, c, p.ID)
			if err != nil {
				return err
			}
			pregnancy, err := s.readPregnancy(ctx, c, p.ID)
			if err != nil {
				return err
			}
			out.Profiles = append(out.Profiles, DataFileProfile{
				ID:           p.ID,
				Nickname:     p.Nickname,
				IsSelf:       m.IsSelf,
				Profile:      s.engineProfile(p, pregnancy),
				Doses:        doses,
				Declarations: declarations,
			})
		}
		return nil
	})
	return out, err
}
