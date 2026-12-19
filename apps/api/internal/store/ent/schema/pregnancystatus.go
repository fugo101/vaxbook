package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// PregnancyStatus is the current pregnancy flag of a profile (SAD §6.1 "Entities").
type PregnancyStatus struct{ ent.Schema }

func (PregnancyStatus) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "pregnancy_statuses"}}
}

func (PregnancyStatus) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).StorageKey("profile_id").Immutable(),
		field.Enum("status").Values("pregnant", "planning"),
		field.Time("due_date").SchemaType(map[string]string{dialect.Postgres: "date"}).Optional().Nillable(),
		field.Time("set_at"),
	}
}

func (PregnancyStatus) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profile", Profile.Type).
			Ref("pregnancy").
			Unique().
			Required().
			Immutable(),
	}
}
