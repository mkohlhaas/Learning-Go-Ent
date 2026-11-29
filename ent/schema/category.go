package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "ent-learn/ent/mixin"
)

// Category holds the schema definition for the Category entity.
type Category struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Category) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Category.
func (Category) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Unique().NotEmpty(),
		field.Text("description").Optional(),
	}
}

// Edges of the Category.
// One-to-many: Category -> Posts. Inverse "category" defined on Post.
func (Category) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("posts", Post.Type).Ref("category"),
	}
}

// Indexes of the Category.
func (Category) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").Unique(),
	}
}
