package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DoseRecordDisease is a disease a dose record protects against, with the
// dose number the user entered for it (SAD §6.1, F04.1). ent gives a
// composite primary key only to an edge schema, and a disease is a rule set
// ID, not an entity, so the key is a UUID and (dose_record_id, disease_id)
// is a unique index.
type DoseRecordDisease struct{ ent.Schema }

func (DoseRecordDisease) Mixin() []ent.Mixin {
	return []ent.Mixin{idMixin{}}
}

func (DoseRecordDisease) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("dose_record_id", uuid.UUID{}).Immutable(),
		field.String("disease_id").NotEmpty().Immutable(),
		field.Int("dose_number").Optional().Nillable().Immutable(),
	}
}

func (DoseRecordDisease) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("dose_record", DoseRecord.Type).
			Ref("diseases").
			Field("dose_record_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (DoseRecordDisease) Indexes() []ent.Index {
	return []ent.Index{
		// Also the index dose record deletion cascades through.
		index.Fields("dose_record_id", "disease_id").Unique(),
	}
}
