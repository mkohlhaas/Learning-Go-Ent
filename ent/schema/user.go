package schema

import (
	"context"
	"strings"

	"entgo.io/ent"
	"entgo.io/ent/privacy"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "ent-learn/ent/mixin"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("email").Unique().NotEmpty(),
		field.Int("age").Positive(),
		field.Bool("admin").Default(false),
		field.Time("deleted_at").Optional().Nillable(), // soft delete
	}
}

// Edges of the User.
// One-to-many: a User writes many Posts. Inverse: Post.author (defined on Post).
// One-to-many: a User writes many Comments. Inverse: Comment.author (defined on Comment).
// Reflexive many-to-many: Users can follow other Users.
// Both directions are defined in a single edge builder.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("posts", Post.Type).Ref("author"),
		edge.From("comments", Comment.Type).Ref("author"),
		edge.To("following", User.Type).From("followers"),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("age"),
		index.Fields("email").Unique(),
	}
}

// Hooks run lifecycle logic around mutations.
func (User) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				if m.Op() == ent.OpCreate {
					// Normalize email to lowercase on create.
					if val, exists := m.Field("email"); exists {
						if email, ok := val.(string); ok {
							if err := m.SetField("email", strings.ToLower(email)); err != nil {
								return nil, err
							}
						}
					}
				}
				return next.Mutate(ctx, m)
			})
		},
	}
}

// denyAdminChange is a MutationRule that denies changes to the admin field.
type denyAdminChange struct{}

func (denyAdminChange) EvalMutation(ctx context.Context, m ent.Mutation) error {
	if m.Op() == ent.OpUpdateOne || m.Op() == ent.OpUpdate {
		if _, exists := m.Field("admin"); exists {
			return privacy.Denyf("admin field cannot be changed")
		}
	}
	return nil
}

// Policy defines privacy / access rules for User.
func (User) Policy() ent.Policy {
	return privacy.Policy{
		Mutation: privacy.MutationPolicy{
			denyAdminChange{},
		},
	}
}


