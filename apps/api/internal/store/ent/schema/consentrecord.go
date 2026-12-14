package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ConsentRecord is one grant or withdrawal of a consent (SAD §6.1, F01.5).
// The table is append-only: every field is immutable, and no code outside
// account deletion updates or deletes a row (TestConsentRecordsAreAppendOnly).
// The latest row of a kind, by (at, id), is the kind's state.
type ConsentRecord struct{ ent.Schema }

func (ConsentRecord) Mixin() []ent.Mixin {
	return []ent.Mixin{idMixin{}}
}

func (ConsentRecord) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("account_id", uuid.UUID{}).Immutable(),
		// No foreign key, so a withdraw record outlives its profile (Q280).
		field.UUID("profile_id", uuid.UUID{}).Optional().Nillable().Immutable(),
		// ent stores an enum as varchar with no check constraint, so a new
		// kind needs no migration (Q226).
		field.Enum("kind").Values("storeHealthData", "emailReminders", "adultProfile").Immutable(),
		field.String("text_version").NotEmpty().Immutable(),
		field.Enum("action").Values("grant", "withdraw").Immutable(),
		field.Time("at").Immutable(),
	}
}

func (ConsentRecord) Edges() []ent.Edge {
	return []ent.Edge{
		// ent's default ON DELETE NO ACTION, not CASCADE: account deletion
		// deletes the consent records itself (SAD §6.1, Q280). The edge has
		// no inverse on Account, so ent generates no Account builder that
		// could move or detach a record (Q297).
		edge.To("account", Account.Type).
			Field("account_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConsentRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id", "kind", "at"),
	}
}
