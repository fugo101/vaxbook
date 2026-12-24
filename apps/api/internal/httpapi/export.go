package httpapi

import (
	"context"
	"fmt"

	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
)

// GetExport sends the data file as a download named after its day, with no
// nickname in the name.
func (s *server) GetExport(ctx context.Context, _ GetExportRequestObject) (GetExportResponseObject, error) {
	f, err := s.profiles.Export(ctx, authFrom(ctx).session.Account.ID)
	if err != nil {
		return nil, err
	}
	out := DataFile{SchemaVersion: profiles.DataFileVersion, ExportedAt: f.ExportedAt, Profiles: make([]DataFileProfile, 0, len(f.Profiles))}
	for _, p := range f.Profiles {
		out.Profiles = append(out.Profiles, toDataFileProfile(p))
	}
	return GetExport200JSONResponse{
		Body:    out,
		Headers: GetExport200ResponseHeaders{ContentDisposition: fmt.Sprintf(`attachment; filename="vaxbook-%s.json"`, f.Day)},
	}, nil
}

func toDataFileProfile(p profiles.DataFileProfile) DataFileProfile {
	out := DataFileProfile{
		Id:              p.ID,
		Nickname:        p.Nickname,
		IsSelf:          p.IsSelf,
		Birth:           p.Birth,
		Sex:             p.Sex,
		HistoryStatus:   *p.HistoryStatus,
		HistoryStatusAt: p.HistoryStatusAt,
		Doses:           make([]Dose, 0, len(p.Doses)),
		Declarations:    p.Declarations,
		Pregnancy:       p.Pregnancy,
	}
	for _, d := range p.Doses {
		out.Doses = append(out.Doses, toDose(d))
	}
	return out
}
