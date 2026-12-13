package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DisclaimerAcceptance is an account's tick on a version of the disclaimer
// (SAD §6.1, F02.2). The latest row, by (at, id), is the accepted version.
type DisclaimerAcceptance struct{ ent.Schema }

func (DisclaimerAcceptance) Mixin() []ent.Mixin {
	return []ent.Mixin{idMixin{}}
}

func (DisclaimerAcceptance) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("account_id", uuid.UUID{}).Immutable(),
		field.String("version").NotEmpty().Immutable(),
		field.Time("at").Immutable(),
	}
}

func (DisclaimerAcceptance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("disclaimer_acceptances").
			Field("account_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (DisclaimerAcceptance) Indexes() []ent.Index {
	return []ent.Index{
		// Account deletion cascades here; without this index each cascade
		// scans the table.
		index.Fields("account_id"),
	}
}
