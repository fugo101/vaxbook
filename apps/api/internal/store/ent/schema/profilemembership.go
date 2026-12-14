package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ProfileMembership is an account's access to a profile (SAD §6.1, §9): every
// profile route checks it. Its primary key is (account_id, profile_id).
type ProfileMembership struct{ ent.Schema }

func (ProfileMembership) Annotations() []schema.Annotation {
	return []schema.Annotation{
		field.ID("account_id", "profile_id"),
	}
}

func (ProfileMembership) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("account_id", uuid.UUID{}).Immutable(),
		field.UUID("profile_id", uuid.UUID{}).Immutable(),
		// MVP: the account is the sole owner of each of its profiles (F01.4).
		field.Enum("role").Values("owner").Default("owner").Immutable(),
		// The "Me" profile (F03.2). Set on create; only guest import will
		// change it (F01.3).
		field.Bool("is_self").Default(false).Immutable(),
		// Reminders for this profile (F08), on by default (Q285).
		field.Bool("notify_enabled").Default(true),
	}
}

func (ProfileMembership) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("account", Account.Type).
			Field("account_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("profile", Profile.Type).
			Field("profile_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (ProfileMembership) Indexes() []ent.Index {
	return []ent.Index{
		// At most one "Me" profile per account (F03.2).
		index.Fields("account_id").
			Unique().
			Annotations(entsql.IndexWhere("is_self")),
		// Profile deletion cascades here; the primary key leads with
		// account_id, so without this index each cascade scans the table.
		index.Fields("profile_id"),
	}
}
