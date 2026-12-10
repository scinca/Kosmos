CREATE TABLE `auth_access_tokens` (
	`id` integer PRIMARY KEY AUTOINCREMENT,
	`tokenable_id` integer NOT NULL,
	`type` text NOT NULL,
	`name` text,
	`hash` text NOT NULL,
	`abilities` text NOT NULL,
	`created_at` text,
	`updated_at` text,
	`last_used_at` text,
	`expires_at` text,
	CONSTRAINT `fk_auth_access_tokens_tokenable_id_users_id_fk` FOREIGN KEY (`tokenable_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
);
--> statement-breakpoint
CREATE TABLE `devices` (
	`id` text PRIMARY KEY,
	`name` text NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text
);
--> statement-breakpoint
CREATE TABLE `enrollment_tokens` (
	`id` integer PRIMARY KEY AUTOINCREMENT,
	`token_hash` text NOT NULL UNIQUE,
	`device_id` text NOT NULL,
	`expires_at` text NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text,
	CONSTRAINT `fk_enrollment_tokens_device_id_devices_id_fk` FOREIGN KEY (`device_id`) REFERENCES `devices`(`id`) ON DELETE CASCADE
);
--> statement-breakpoint
CREATE TABLE `users` (
	`id` integer PRIMARY KEY AUTOINCREMENT,
	`full_name` text,
	`email` text(254) NOT NULL UNIQUE,
	`password` text NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text
);
