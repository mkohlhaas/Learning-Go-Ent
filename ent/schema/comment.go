package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "ent-learn/ent/mixin"
)

// Comment holds the schema definition for the Comment entity.
type Comment struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Comment) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Comment.
func (Comment) Fields() []ent.Field {
	return []ent.Field{
		field.String("text").NotEmpty(),
	}
}

// Edges of the Comment.
// Many-to-one: Comment -> User (author). Inverse "comments" defined on User.
// Many-to-one: Comment -> Post. Inverse "comments" defined on Post.
func (Comment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("author", User.Type).Required().Unique(),
		edge.To("post", Post.Type).Required().Unique(),
	}
}
