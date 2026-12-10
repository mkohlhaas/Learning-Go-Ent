-- atlas:pos categories[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/category.go:12
-- atlas:pos comments[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/comment.go:11
-- atlas:pos posts[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/post.go:12
-- atlas:pos tags[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/tag.go:12
-- atlas:pos users[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/user.go:16
-- atlas:pos post_tags[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/post.go:12
-- atlas:pos user_following[type=table] /home/schmidh/Gitrepos/Learning-Go-Ent/ent/schema/user.go:16

-- Create "categories" table
CREATE TABLE `categories` (
  `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `name` text NOT NULL,
  `description` text NULL
);
-- Create index "categories_name_key" to table: "categories"
CREATE UNIQUE INDEX `categories_name_key` ON `categories` (`name`);
-- Create index "category_name" to table: "categories"
CREATE UNIQUE INDEX `category_name` ON `categories` (`name`);
-- Create "comments" table
CREATE TABLE `comments` (
  `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `text` text NOT NULL,
  `comment_author` integer NOT NULL,
  `comment_post` integer NOT NULL,
  CONSTRAINT `comments_users_author` FOREIGN KEY (`comment_author`) REFERENCES `users` (`id`) ON DELETE NO ACTION,
  CONSTRAINT `comments_posts_post` FOREIGN KEY (`comment_post`) REFERENCES `posts` (`id`) ON DELETE NO ACTION
);
-- Create "posts" table
CREATE TABLE `posts` (
  `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `title` text NOT NULL,
  `content` text NULL,
  `published` bool NOT NULL DEFAULT (false),
  `view_count` integer NOT NULL DEFAULT (0),
  `post_author` integer NOT NULL,
  `post_category` integer NULL,
  CONSTRAINT `posts_users_author` FOREIGN KEY (`post_author`) REFERENCES `users` (`id`) ON DELETE NO ACTION,
  CONSTRAINT `posts_categories_category` FOREIGN KEY (`post_category`) REFERENCES `categories` (`id`) ON DELETE SET NULL
);
-- Create index "post_published" to table: "posts"
CREATE INDEX `post_published` ON `posts` (`published`);
-- Create index "post_view_count" to table: "posts"
CREATE INDEX `post_view_count` ON `posts` (`view_count`);
-- Create "tags" table
CREATE TABLE `tags` (
  `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `name` text NOT NULL
);
-- Create index "tags_name_key" to table: "tags"
CREATE UNIQUE INDEX `tags_name_key` ON `tags` (`name`);
-- Create index "tag_name" to table: "tags"
CREATE UNIQUE INDEX `tag_name` ON `tags` (`name`);
-- Create "users" table
CREATE TABLE `users` (
  `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `name` text NOT NULL,
  `email` text NOT NULL,
  `age` integer NOT NULL,
  `admin` bool NOT NULL DEFAULT (false),
  `deleted_at` datetime NULL
);
-- Create index "users_email_key" to table: "users"
CREATE UNIQUE INDEX `users_email_key` ON `users` (`email`);
-- Create index "user_age" to table: "users"
CREATE INDEX `user_age` ON `users` (`age`);
-- Create index "user_email" to table: "users"
CREATE UNIQUE INDEX `user_email` ON `users` (`email`);
-- Create "post_tags" table
CREATE TABLE `post_tags` (
  `post_id` integer NOT NULL,
  `tag_id` integer NOT NULL,
  PRIMARY KEY (`post_id`, `tag_id`),
  CONSTRAINT `post_tags_post_id` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON DELETE CASCADE,
  CONSTRAINT `post_tags_tag_id` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE CASCADE
);
-- Create "user_following" table
CREATE TABLE `user_following` (
  `user_id` integer NOT NULL,
  `follower_id` integer NOT NULL,
  PRIMARY KEY (`user_id`, `follower_id`),
  CONSTRAINT `user_following_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `user_following_follower_id` FOREIGN KEY (`follower_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
);

