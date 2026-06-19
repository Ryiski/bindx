-- Create "users" table
CREATE TABLE `users` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `username` text NOT NULL,
  `email` text NOT NULL,
  `password_hash` text NOT NULL,
  `role` text NOT NULL DEFAULT 'viewer',
  `active` integer NOT NULL DEFAULT 1,
  `created_at` text NOT NULL,
  `updated_at` text NOT NULL
);
-- Create index "users_username" to table: "users"
CREATE UNIQUE INDEX `users_username` ON `users` (`username`);
-- Create index "users_email" to table: "users"
CREATE UNIQUE INDEX `users_email` ON `users` (`email`);
-- Create "audit_log" table
CREATE TABLE `audit_log` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `user_id` integer NULL,
  `username` text NOT NULL,
  `action` text NOT NULL,
  `resource` text NOT NULL,
  `resource_id` text NOT NULL DEFAULT '',
  `prev_value` text NULL,
  `new_value` text NULL,
  `ip_address` text NOT NULL DEFAULT '',
  `created_at` text NOT NULL
);
-- Create "zones" table
CREATE TABLE `zones` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `name` text NOT NULL,
  `type` text NOT NULL DEFAULT 'master',
  `view_id` integer NULL,
  `config` text NOT NULL DEFAULT '{}',
  `active` integer NOT NULL DEFAULT 1,
  `created_at` text NOT NULL,
  `updated_at` text NOT NULL
);
-- Create index "zones_name" to table: "zones"
CREATE UNIQUE INDEX `zones_name` ON `zones` (`name`);
-- Create "records" table
CREATE TABLE `records` (
  `id` integer NULL PRIMARY KEY AUTOINCREMENT,
  `zone_id` integer NOT NULL,
  `name` text NOT NULL,
  `type` text NOT NULL,
  `content` text NOT NULL,
  `ttl` integer NOT NULL DEFAULT 3600,
  `priority` integer NOT NULL DEFAULT 0,
  `active` integer NOT NULL DEFAULT 1,
  `created_at` text NOT NULL,
  `updated_at` text NOT NULL,
  CONSTRAINT `0` FOREIGN KEY (`zone_id`) REFERENCES `zones` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE
);
