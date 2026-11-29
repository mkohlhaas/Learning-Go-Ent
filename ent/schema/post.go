package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "ent-learn/ent/mixin"
)

// Post holds the schema definition for the Post entity.
type Post struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Post) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Post.
func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").NotEmpty(),
		field.Text("content").Optional(),
		field.Bool("published").Default(false),
		field.Int("view_count").Default(0).NonNegative(),
	}
}

// Edges of the Post.
// Many-to-one: Post -> User (author). Inverse "posts" defined on User.
// Many-to-one: Post -> Category. Inverse "posts" defined on Category.
// Many-to-many: Post -> Tags. Post is the owner side (edge.To).
func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("author", User.Type).Required().Unique(),
		edge.To("category", Category.Type).Unique(),
		edge.To("tags", Tag.Type),
	}
}

// Indexes of the Post.
func (Post) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("published"),
		index.Fields("view_count"),
	}
}
