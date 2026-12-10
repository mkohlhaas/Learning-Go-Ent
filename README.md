# Ent Learning Project

A comprehensive, runnable learning project for **Ent** — the open-source entity framework for Go (entgo.io / ent.io).

This project demonstrates every major Ent concept through a blog/social platform schema: Users, Posts, Comments, Categories, and Tags.

## Project Structure

```
ent-learn/
├── go.mod                  # Go module definition
├── main.go                 # Learning demo — 11 sections
├── README.md               # This file
├── docs/
│   └── er-diagram.mmd      # Entity Relationship Diagram (Mermaid)
└── ent/                    # Generated Ent code
    ├── client.go           # Ent database client
    ├── ent.go              # Ent configuration
    ├── tx.go               # Transaction support
    ├── mutation.go         # Generated mutation types
    ├── runtime.go          # Hook/runtime registration
    ├── schema/             # Schema definitions (source of truth)
    │   ├── user.go         # User entity (hooks, privacy policy, mixin)
    │   ├── post.go         # Post entity
    │   ├── comment.go      # Comment entity
    │   ├── category.go     # Category entity
    │   └── tag.go          # Tag entity
    ├── mixin/
    │   └── base.go         # Reusable timestamp mixin
    ├── user/               # Generated User CRUD + queries
    ├── post/               # Generated Post CRUD + queries
    ├── comment/            # Generated Comment CRUD + queries
    ├── category/           # Generated Category CRUD + queries
    ├── tag/                # Generated Tag CRUD + queries
    ├── privacy/            # Generated privacy rules
    ├── hook/               # Generated hooks
    └── migrate/            # Migration files
```

## Entity Relationship Diagram

### Ent Diagram

```mermaid
erDiagram
    User ||--o{ Post : "posts / author"
    User ||--o{ Comment : "comments / author"
    User }o--o{ User : "following / followers"
    Post }o--|| Category : "category / posts"
    Post }o--o{ Tag : "tags / posts"
    Comment }o--|| Post : "post"

    User {
        int id PK
        string name
        string email UK
        int age
        bool admin
        datetime deleted_at "soft delete"
        datetime created_at
        datetime updated_at
    }
    Post {
        int id PK
        string title
        text content
        bool published
        int view_count
        datetime created_at
        datetime updated_at
    }
    Comment {
        int id PK
        string text
        datetime created_at
        datetime updated_at
    }
    Category {
        int id PK
        string name UK
        text description
        datetime created_at
        datetime updated_at
    }
    Tag {
        int id PK
        string name UK
        datetime created_at
        datetime updated_at
    }
```

### Database Diagram (ERD)

`sqlite_sql.ddl` generated with:

```bash
ent schema ./ent/schema --dialect sqlite3
```

Then asked Gemini to generate this ERD.

```mermaid
erDiagram
    users ||--o{ posts : "writes (post_author)"
    users ||--o{ comments : "writes (comment_author)"
    users ||--o{ user_following : "followed_by (user_id)"
    users ||--o{ user_following : "follows (follower_id)"
    
    categories |o--o{ posts : "categorizes (post_category)"
    
    posts ||--o{ comments : "has (comment_post)"
    posts ||--o{ post_tags : "tagged_with (post_id)"
    
    tags ||--o{ post_tags : "applied_to (tag_id)"

    users {
        integer id PK
        datetime created_at
        datetime updated_at
        text name
        text email UK
        integer age
        bool admin
        datetime deleted_at
    }

    categories {
        integer id PK
        datetime created_at
        datetime updated_at
        text name UK
        text description
    }

    posts {
        integer id PK
        datetime created_at
        datetime updated_at
        text title
        text content
        bool published
        integer view_count
        integer post_author FK
        integer post_category FK
    }

    comments {
        integer id PK
        datetime created_at
        datetime updated_at
        text text
        integer comment_author FK
        integer comment_post FK
    }

    tags {
        integer id PK
        datetime created_at
        datetime updated_at
        text name UK
    }

    post_tags {
        integer post_id PK, FK
        integer tag_id PK, FK
    }

    user_following {
        integer user_id PK, FK
        integer follower_id PK, FK
    }
```

### How to read this diagram

Mermaid lays out `erDiagram` boxes automatically, so visual position (top/bottom) doesn't indicate direction. Read each line **left → right** in the source:

```
User ||--o{ Post : "posts / author"
  ↑ left       ↑ right
  owns edge    references back
```

- **`LeftEntity -- RightEntity`** = relationship direction from the entity named first to the entity named second.
- **`"X / Y"`** = edge name `X` defined on the left entity, edge/inverse name `Y` defined on the right entity. A single label means only one side defines an edge name.

**Cardinality markers** (multiplicity):

| Marker | Meaning |
|---|---|
| \|\| | exactly one |
| `o{` | zero or many |
| `}o` | zero or one (optional) |


| # | Concept | Section in `main.go` |
|---|---------|---------------------|
| 1 | Schema & Auto-Migration | `client.Schema.Create(ctx)` |
| 2 | Fields & Validators | `SetName`, `SetEmail`, `SetAge`, etc. |
| 3 | Create | `Client.Entity.Create().SetX().Save(ctx)` |
| 4 | Query | `Where`, `And/Or`, `AgeGT`, `NameContains`, `Order`, `Limit`, `Offset` |
| 5 | Eager Loading | `WithAuthor()`, `WithCategory()`, `WithTags()` |
| 6 | Update | `UpdateOne()` (single) + `Update()` (bulk) |
| 7 | Delete & Soft Delete | `DeleteOne()` (hard) vs `SetDeletedAt()` (soft) |
| 8 | Transactions | `client.Tx()`, `Commit()`, `Rollback()` |
| 9 | Aggregations | `Count()`, `Mean()`, `Sum()` |
| 10 | Many-to-Many | `Post` ↔ `Tag` via `edge.To()` / `edge.From().Ref()` |
| 11 | Reflexive Many-to-Many | `User` follows `User` via `edge.To("following").From("followers")` |
| 12 | Hooks | Email lowercased automatically on User create |
| 13 | Privacy Policies | `MutationPolicy` denies `admin` field changes |
| 14 | Mixins | `BaseMixin` provides `created_at`/`updated_at` on all entities |
| 15 | Indexes | Unique, non-unique indexes on various fields |

## Prerequisites

- **Go 1.27.4+** — the system Go 1.27.5 works out of the box. A `replace golang.org/x/tools v0.30.0 => golang.org/x/tools v0.53.0` directive in `go.mod` keeps the Ent code generator happy on newer toolchains.
- **ent CLI** — Ent code generator (`entgo.io/ent/cmd/ent`).

## Setup & Run

### 1. Install the Ent CLI

```bash
go install entgo.io/ent/cmd/ent@latest
```

### 2. Generate Ent Code

Regenerate whenever you change schemas in `ent/schema/`:

```bash
ent generate ./ent/schema
```

### 3. Run the Demo

```bash
rm -f ent-learn.db
go run .
```

### Sample Output

Timestamps below are illustrative; they differ on every run.

```
=== Ent Learning Demo ===

--- 1. SCHEMA & AUTO-MIGRATION ---
created database

--- 2. CREATE ---
created user: id=1 name=Alice email=alice@example.com admin=false
  timestamps: created_at=<timestamp> updated_at=<timestamp>
created post: id=1 title=Learning Ent published=true

--- 3. QUERY ---
get user by id: Alice (age 30)
found 1 user(s)
  - Alice (age 30, email alice@example.com)
found 1 published post(s)
  - Learning Ent (views: 42)

--- 4. EAGER LOADING ---
post 'Learning Ent' by Alice in category 'Go'
comment 'Great introduction!' by Alice on post 'Learning Ent'

--- 5. UPDATE ---
updated user: Alice Smith is now 31 years old
incremented view_count on all published posts

--- 6. DELETE & SOFT DELETE ---
hard deleted temp user (row removed)
soft deleted user Bob (deleted_at set)
visible users (deleted_at IS NULL): 1

--- 7. TRANSACTIONS ---
committed transaction: user TxUser with a draft post

--- 8. AGGREGATIONS ---
total users: 3
average user age: 33.00
total post views: 43

--- 9. MANY-TO-MANY (Post <-> Tag) ---
post 'Learning Ent' now has 2 tag(s): tutorial golang 
posts tagged 'tutorial': 1
tags on post id=1: 2

--- 10. REFLEXIVE M:M (User follows User) ---
Alice Smith follows 2 user(s): Charlie Diana 
Charlie is followed by 1 user(s): Alice Smith 

--- 11. PRIVACY POLICIES ---
privacy policy enforced: admin field cannot be changed: ent/privacy: deny rule
visible users (soft-deleted excluded): 5
privacy policy concepts demonstrated:
  - Hooks: email normalization on user creation (lowercasing)
  - MutationPolicy: denies changes to the 'admin' field
  - QueryPolicy: can filter soft-deleted users (see DeletedAtIsNil above)
  - Mixins: BaseMixin provides created_at/updated_at on all entities


=== All Ent concepts demonstrated ===
```

## Why ~19,000 Lines of Code?

This project has ~19,700 lines of Go, but **only ~600 are hand-written**. The rest is auto-generated by Ent's `ent` code generator:

| Category | Approx. Lines | Files |
|----------|--------------|-------|
| Hand-written | ~600 | `main.go`, `ent/schema/*.go`, `ent/mixin/base.go` |
| Auto-generated | ~19,100 | Everything under `ent/` except `schema/` |

### What `ent` generates per entity

For each of the 5 entities (User, Post, Comment, Category, Tag), `ent generate` produces:

- **CRUD builders** — `Create`, `Update`, `UpdateOne`, `Delete`, `DeleteOne` with setters for every field
- **Query builders** — `Query`, `Where`, `Order`, `Limit`, `Offset`, `WithX` (eager loading), `Aggregate`
- **Mutation types** — typed mutation structs for create/update/delete
- **Predicate types** — `AgeGT`, `NameContains`, `PublishedEQ`, `DeletedAtIsNil`, etc.
- **Where clauses** — SQL fragment builders for every field
- **Edge/relationship methods** — `SetAuthor`, `AddTags`, `QueryFollowing`, `QueryFollowers`, etc.
- **Client** — `ent.Client` with per-entity clients (`client.User`, `client.Post`, etc.)
- **Transactions** — `client.Tx()`, `tx.Commit()`, `tx.Rollback()`
- **Privacy rules** — generated query/mutation rule types
- **Runtime** — hook registration, validators, default values

This is Ent's core tradeoff: you write minimal schema definitions (~600 lines), and get ~19,000 lines of type-safe, compile-time-checked ORM code in return. You never write raw SQL or ORM boilerplate by hand.

## Key Patterns

### Schema Definition (with Mixin)

```go
type User struct {
    ent.Schema
}

func (User) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixin.BaseMixin{}, // created_at + updated_at
    }
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("name").NotEmpty(),
        field.String("email").Unique().NotEmpty(),
        field.Int("age").Positive(),
        field.Bool("admin").Default(false),
        field.Time("deleted_at").Optional().Nillable(), // soft delete
    }
}

func (User) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("posts", Post.Type).Ref("author"),
        edge.To("following", User.Type).From("followers"), // reflexive M:M
    }
}
```

### Privacy Policy

```go
type denyAdminChange struct{}

func (denyAdminChange) EvalMutation(ctx context.Context, m ent.Mutation) error {
    if m.Op() == ent.OpUpdateOne || m.Op() == ent.OpUpdate {
        if _, exists := m.Field("admin"); exists {
            return privacy.Denyf("admin field cannot be changed")
        }
    }
    return nil
}

func (User) Policy() ent.Policy {
    return privacy.Policy{
        Mutation: privacy.MutationPolicy{ denyAdminChange{} },
    }
}
```

### Hooks

```go
func (User) Hooks() []ent.Hook {
    return []ent.Hook{
        func(next ent.Mutator) ent.Mutator {
            return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
                if m.Op() == ent.OpCreate {
                    if val, exists := m.Field("email"); exists {
                        if email, ok := val.(string); ok {
                            m.SetField("email", strings.ToLower(email))
                        }
                    }
                }
                return next.Mutate(ctx, m)
            })
        },
    }
}
```

### M:M Relationship

**Owner side (Post):**
```go
edge.To("tags", Tag.Type),
```

**Inverse side (Tag):**
```go
edge.From("posts", Post.Type).Ref("tags"),
```

### Reflexive M:M (User follows User)

```go
edge.To("following", User.Type).From("followers"),
```

This single builder defines both directions: `QueryFollowing()` and `QueryFollowers()`.

## Extending the Project

1. **Add a new entity** — Run `ent new YourEntity` to scaffold `ent/schema/your_entity.go`, then run `ent generate ./ent/schema`
2. **Add a new field** — Add to `Fields()`, regenerate, run migrations
3. **Change a relationship** — Edit `Edges()`, regenerate
4. **Add a privacy rule** — Implement `privacy.QueryRule` or `privacy.MutationRule`, add to `Policy()`
5. **Add a hook** — Add to `Hooks()`, register via `ent/runtime`

## Resources

- **Ent Documentation:** https://entgo.io
- **Ent GitHub:** https://github.com/ent/ent
- **Ent Examples:** https://github.com/ent/ent/tree/main/examples
- **Schema Reference:** https://entgo.io/docs/schema/

## Recommended Learning Path

**Start with the website → Getting Started (Quick Introduction).**  
It is a single-page, ~30-minute end-to-end tour that covers the big picture: define a schema → generate code → create and query entities → add edges (relations and inverse edges) → graph traversals → schema migration. This is the fastest way to understand *how* Ent works.

**Then work through this directory.**  
Read `README.md`, then go through `main.go` section by section. Run it, change a schema in `ent/schema/`, regenerate with `ent`, and re-run. This is where you go from "I saw the overview" to "I can build with Ent." This project covers more advanced topics than Getting Started, including soft deletes, privacy policies, hooks, and reflexive many-to-many.

**Then (optional) the website → Tutorials → First Steps (Todo app).**  
Good if you want a longer, step-by-step project after this directory.

**Then use the website deep-dive docs** (Schema, Code Generation, Privacy, Hooks, Transactions, etc.)  
as reference when you hit a specific topic while working through `main.go`.

**Suggested order:**
1. Getting Started (Quick Introduction) — core concepts, fast overview
2. This directory — run `main.go`, tweak schemas, regenerate, re-run
3. Tutorials → First Steps (Todo app) — longer hands-on project
4. Deep-dive docs — reference as needed
