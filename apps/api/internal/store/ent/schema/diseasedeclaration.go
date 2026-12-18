package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DiseaseDeclaration is the current declaration for a profile and disease
// (SAD §6.1 "Entities").
type DiseaseDeclaration struct{ ent.Schema }

func (DiseaseDeclaration) Mixin() []ent.Mixin {
	return []ent.Mixin{idMixin{}}
}

func (DiseaseDeclaration) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("profile_id", uuid.UUID{}).Immutable(),
		// Rule set IDs survive a rollback (SAD §6.1 "Entities").
		field.Text("disease_id").NotEmpty().Immutable(),
		field.Enum("kind").Values("unknown", "confirmedNotVaccinated", "immune", "doctorAdvisedAgainst", "postponedUntil", "declined"),
		field.Time("created_at"),
		field.Time("until_date").SchemaType(map[string]string{dialect.Postgres: "date"}).Optional().Nillable(),
	}
}

func (DiseaseDeclaration) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profile", Profile.Type).
			Ref("declarations").
			Field("profile_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (DiseaseDeclaration) Indexes() []ent.Index {
	return []ent.Index{index.Fields("profile_id", "disease_id").Unique()}
}
