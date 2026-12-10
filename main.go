package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"ent-learn/ent"
	"ent-learn/ent/comment"
	"ent-learn/ent/post"
	_ "ent-learn/ent/runtime"
	"ent-learn/ent/tag"
	"ent-learn/ent/user"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	fmt.Println("=== Ent Learning Demo ===")
	fmt.Println()

	ctx := context.Background()

	// 1. Open the database and run auto-migration.
	client, err := ent.Open("sqlite3", "file:ent-learn.db?_foreign_keys=1")
	if err != nil {
		log.Fatalf("failed opening connection: %v", err)
	}
	defer func() {
		_ = client.Close()
	}()

	runSchemaDemo(ctx, client)
	runCreateDemo(ctx, client)
	runQueryDemo(ctx, client)
	runEagerLoadingDemo(ctx, client)
	runUpdateDemo(ctx, client)
	runDeleteAndSoftDeleteDemo(ctx, client)
	runTransactionDemo(ctx, client)
	runAggregationDemo(ctx, client)
	runManyToManyDemo(ctx, client)
	runReflexiveDemo(ctx, client)
	runPrivacyDemo(ctx, client)

	fmt.Println("\n=== All Ent concepts demonstrated ===")
}

// ------------------------------------------------------------
// 1. SCHEMA & AUTO-MIGRATION
// ------------------------------------------------------------
func runSchemaDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 1. SCHEMA & AUTO-MIGRATION ---")

	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	fmt.Println("created database")
	fmt.Println()
}

// ------------------------------------------------------------
// 2. CREATE
// ------------------------------------------------------------
func runCreateDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 2. CREATE ---")

	now := time.Now()

	// Simple create. The User hook lowercases the email automatically.
	// created_at/updated_at come from the BaseMixin.
	alice, err := client.User.Create().
		SetName("Alice").
		SetEmail("ALICE@Example.com"). // hook normalizes to alice@example.com
		SetAge(30).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating alice: %v", err)
	}
	fmt.Printf("created user: id=%d name=%s email=%s admin=%v\n",
		alice.ID, alice.Name, alice.Email, alice.Admin)
	fmt.Printf("  timestamps: created_at=%v updated_at=%v\n",
		alice.CreatedAt, alice.UpdatedAt)

	// Create a category.
	categoryGo, err := client.Category.Create().
		SetName("Go").
		SetDescription("Articles about the Go programming language").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating category: %v", err)
	}

	// Create a post with M:1 edges (author, category).
	post, err := client.Post.Create().
		SetTitle("Learning Ent").
		SetContent("Ent is an entity framework for Go.").
		SetPublished(true).
		SetViewCount(42).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetAuthor(alice).        // M:1 to User
		SetCategory(categoryGo). // M:1 to Category
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating post: %v", err)
	}
	fmt.Printf("created post: id=%d title=%s published=%v\n",
		post.ID, post.Title, post.Published)

	// Create a comment linked to the post and author.
	_, err = client.Comment.Create().
		SetText("Great introduction!").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetAuthor(alice). // M:1 to User
		SetPost(post).    // M:1 to Post
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating comment: %v", err)
	}

	fmt.Println()
}

// ------------------------------------------------------------
// 3. QUERY
// ------------------------------------------------------------
func runQueryDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 3. QUERY ---")

	// Get a single entity by ID.
	u, err := client.User.Get(ctx, 1)
	if err != nil {
		log.Fatalf("failed getting user: %v", err)
	}
	fmt.Printf("get user by id: %s (age %d)\n", u.Name, u.Age)

	// Query with filters, ordering, pagination.
	users, err := client.User.Query().
		Where(
			user.And(
				user.AgeGT(20),
				user.Or(
					user.NameContains("ali"),
					user.NameEQ("bob"),
				),
			),
		).
		Order(ent.Asc(user.FieldName)).
		Limit(10).
		Offset(0).
		All(ctx)
	if err != nil {
		log.Fatalf("failed querying users: %v", err)
	}
	fmt.Printf("found %d user(s)\n", len(users))
	for _, usr := range users {
		fmt.Printf("  - %s (age %d, email %s)\n", usr.Name, usr.Age, usr.Email)
	}

	// Query posts: only published, ordered by view count desc.
	posts, err := client.Post.Query().
		Where(post.PublishedEQ(true)).
		Order(ent.Desc(post.FieldViewCount)).
		All(ctx)
	if err != nil {
		log.Fatalf("failed querying posts: %v", err)
	}
	fmt.Printf("found %d published post(s)\n", len(posts))
	for _, p := range posts {
		fmt.Printf("  - %s (views: %d)\n", p.Title, p.ViewCount)
	}

	fmt.Println()
}

// ------------------------------------------------------------
// 4. EAGER LOADING (avoid N+1)
// ------------------------------------------------------------
func runEagerLoadingDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 4. EAGER LOADING ---")

	// Load a post with its author and category in ONE query.
	p, err := client.Post.Query().
		Where(post.ID(1)).
		WithAuthor().
		WithCategory().
		Only(ctx)
	if err != nil {
		log.Fatalf("failed eager loading post: %v", err)
	}
	fmt.Printf("post '%s' by %s in category '%s'\n",
		p.Title, p.Edges.Author.Name, p.Edges.Category.Name)

	// Load a comment with its author and post.
	c, err := client.Comment.Query().
		Where(comment.ID(1)).
		WithAuthor().
		WithPost().
		Only(ctx)
	if err != nil {
		log.Fatalf("failed eager loading comment: %v", err)
	}
	fmt.Printf("comment '%s' by %s on post '%s'\n",
		c.Text, c.Edges.Author.Name, c.Edges.Post.Title)

	fmt.Println()
}

// ------------------------------------------------------------
// 5. UPDATE
// ------------------------------------------------------------
func runUpdateDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 5. UPDATE ---")

	// Update one entity by loading it first.
	u, err := client.User.Get(ctx, 1)
	if err != nil {
		log.Fatal(err)
	}
	u, err = client.User.UpdateOne(u).
		SetAge(31).
		SetName("Alice Smith").
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed updating user: %v", err)
	}
	fmt.Printf("updated user: %s is now %d years old\n", u.Name, u.Age)

	// Bulk update: increment view count on all published posts.
	_, err = client.Post.Update().
		Where(post.PublishedEQ(true)).
		AddViewCount(1).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed bulk updating posts: %v", err)
	}
	fmt.Println("incremented view_count on all published posts")

	fmt.Println()
}

// ------------------------------------------------------------
// 6. DELETE & SOFT DELETE
// ------------------------------------------------------------
func runDeleteAndSoftDeleteDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 6. DELETE & SOFT DELETE ---")

	// Hard delete: removes the row entirely.
	now := time.Now()
	tmp, err := client.User.Create().
		SetName("Temporary").
		SetEmail("temporary@example.com").
		SetAge(99).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	err = client.User.DeleteOne(tmp).Exec(ctx)
	if err != nil {
		log.Fatalf("failed hard deleting user: %v", err)
	}
	fmt.Println("hard deleted temp user (row removed)")

	// Soft delete: set deleted_at instead of removing the row.
	bob, err := client.User.Create().
		SetName("Bob").
		SetEmail("bob@example.com").
		SetAge(40).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.User.UpdateOne(bob).
		SetDeletedAt(time.Now()).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed soft deleting bob: %v", err)
	}
	fmt.Printf("soft deleted user %s (deleted_at set)\n", bob.Name)

	// Query: filter out soft-deleted users explicitly.
	visible, err := client.User.Query().
		Where(user.DeletedAtIsNil()).
		Count(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("visible users (deleted_at IS NULL): %d\n", visible)

	fmt.Println()
}

// ------------------------------------------------------------
// 7. TRANSACTIONS
// ------------------------------------------------------------
func runTransactionDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 7. TRANSACTIONS ---")

	tx, err := client.Tx(ctx)
	if err != nil {
		log.Fatalf("failed starting transaction: %v", err)
	}
	defer func() {
		_ = tx.Rollback() // no-op if Commit already succeeded
	}()

	now := time.Now()

	// Create everything inside the transaction.
	u, err := tx.User.Create().
		SetName("TxUser").
		SetEmail("tx@example.com").
		SetAge(28).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating user in tx: %v", err)
	}

	_, err = tx.Post.Create().
		SetTitle("Transactional Post").
		SetContent("Created inside a transaction.").
		SetPublished(false).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetAuthor(u).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating post in tx: %v", err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("failed committing transaction: %v", err)
	}
	fmt.Printf("committed transaction: user %s with a draft post\n", u.Name)

	fmt.Println()
}

// ------------------------------------------------------------
// 8. AGGREGATIONS
// ------------------------------------------------------------
func runAggregationDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 8. AGGREGATIONS ---")

	count, err := client.User.Query().Count(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total users: %d\n", count)

	var avgAges []float64
	err = client.User.Query().
		Aggregate(ent.Mean(user.FieldAge)).
		Scan(ctx, &avgAges)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("average user age: %.2f\n", avgAges[0])
	// fmt.Println(avgAges) // [33.0]

	var totalViews []int64
	err = client.Post.Query().
		Aggregate(ent.Sum(post.FieldViewCount)).
		Scan(ctx, &totalViews)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("total post views: %d\n", totalViews[0])
	// fmt.Println(totalViews) // [43]

	fmt.Println()
}

// ------------------------------------------------------------
// 9. MANY-TO-MANY (Post <-> Tag)
// ------------------------------------------------------------
func runManyToManyDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 9. MANY-TO-MANY (Post <-> Tag) ---")

	now := time.Now()

	// Create tags.
	tagTutorial, err := client.Tag.Create().
		SetName("tutorial").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	tagGo, err := client.Tag.Create().
		SetName("golang").
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Add tags to the existing post using M:M edges.
	//
	// NOTE: ent's UpdateOne().Save() does NOT populate the returned entity's Edges.
	// The tags ARE persisted to the join table (proven by the later query below),
	// but p.Edges.Tags is empty on the value returned by Save(). Reloading the post
	// with WithTags() is required to see them in memory.
	//
	// OLD CODE (prints "0 tag(s): " with no names):
	// p, err := client.Post.UpdateOneID(1).
	//     AddTags(tagTutorial, tagGo).
	//     Save(ctx)
	// if err != nil {
	//     log.Fatalf("failed adding tags to post: %v", err)
	// }
	// fmt.Printf("post '%s' now has %d tag(s): ", p.Title, len(p.Edges.Tags))
	// for _, t := range p.Edges.Tags {
	//     fmt.Printf("%s ", t.Name)
	// }
	// fmt.Println()

	// FIX: persist the tags, then reload the post with WithTags() so Edges.Tags is populated.
	_, err = client.Post.UpdateOneID(1).
		AddTags(tagTutorial, tagGo).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed adding tags to post: %v", err)
	}

	p, err := client.Post.Query().
		Where(post.ID(1)).
		WithTags().
		Only(ctx)
	if err != nil {
		log.Fatalf("failed querying post with tags: %v", err)
	}
	fmt.Printf("post '%s' now has %d tag(s): ", p.Title, len(p.Edges.Tags))
	for _, t := range p.Edges.Tags {
		fmt.Printf("%s ", t.Name)
	}
	fmt.Println()

	// Query posts that have a specific tag.
	posts, err := client.Post.Query().
		Where(post.HasTagsWith(tag.NameEQ("tutorial"))).
		All(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("posts tagged 'tutorial': %d\n", len(posts))

	// Query tags on a specific post.
	postTags, err := client.Tag.Query().
		Where(tag.HasPostsWith(post.IDEQ(1))).
		All(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tags on post id=1: %d\n", len(postTags))

	fmt.Println()
}

// ------------------------------------------------------------
// 10. REFLEXIVE MANY-TO-MANY (User follows User)
// ------------------------------------------------------------
func runReflexiveDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 10. REFLEXIVE M:M (User follows User) ---")

	now := time.Now()

	// Create two more users.
	charlie, err := client.User.Create().
		SetName("Charlie").
		SetEmail("charlie@example.com").
		SetAge(22).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	diana, err := client.User.Create().
		SetName("Diana").
		SetEmail("diana@example.com").
		SetAge(27).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Alice follows Charlie and Diana.
	alice, err := client.User.Get(ctx, 1)
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.User.UpdateOneID(alice.ID).
		AddFollowing(charlie, diana).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed adding following: %v", err)
	}

	// Query who Alice follows (using the "following" edge).
	following, err := alice.QueryFollowing().All(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s follows %d user(s): ", alice.Name, len(following))
	for _, f := range following {
		fmt.Printf("%s ", f.Name)
	}
	fmt.Println()

	// Query who follows Charlie (using the "followers" inverse edge).
	followers, err := charlie.QueryFollowers().All(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s is followed by %d user(s): ", charlie.Name, len(followers))
	for _, f := range followers {
		fmt.Printf("%s ", f.Name)
	}
	fmt.Println()

	fmt.Println()
}

// ------------------------------------------------------------
// 11. PRIVACY POLICIES
// ------------------------------------------------------------
func runPrivacyDemo(ctx context.Context, client *ent.Client) {
	fmt.Println("--- 11. PRIVACY POLICIES ---")

	// Create an admin user.
	now := time.Now()
	admin, err := client.User.Create().
		SetName("Admin").
		SetEmail("admin@example.com").
		SetAge(35).
		SetAdmin(true).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	_ = admin

	// The MutationPolicy on User denies changes to the admin field.
	//
	// KEY POINT: the rule inspects what you are CHANGING, not what the record
	// currently is. Updating any other field (name, age, email, ...) on a user
	// with admin = true is fine — as long as you omit SetAdmin(...), the policy
	// lets it through regardless of whether admin is true or false.
	// Attempting to update the admin flag will fail:
	_, err = client.User.UpdateOneID(admin.ID).
		SetAdmin(false).
		Save(ctx)
	if err != nil {
		fmt.Printf("privacy policy enforced: %v\n", err)
	}

	// Count visible users.
	visible, err := client.User.Query().
		Where(user.DeletedAtIsNil()).
		Count(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("visible users (soft-deleted excluded): %d\n", visible)

	fmt.Println("privacy policy concepts demonstrated:")
	fmt.Println("  - Hooks: email normalization on user creation (lowercasing)")
	fmt.Println("  - MutationPolicy: denies changes to the 'admin' field")
	fmt.Println("  - QueryPolicy: can filter soft-deleted users (see DeletedAtIsNil above)")
	fmt.Println("  - Mixins: BaseMixin provides created_at/updated_at on all entities")

	fmt.Println()
}
