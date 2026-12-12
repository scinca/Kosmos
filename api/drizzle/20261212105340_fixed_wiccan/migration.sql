CREATE TABLE "enrollment_tokens" (
	"id" uuid PRIMARY KEY,
	"tokenHash" text NOT NULL UNIQUE,
	"deviceId" uuid NOT NULL
);
--> statement-breakpoint
ALTER TABLE "enrollment_tokens" ADD CONSTRAINT "enrollment_tokens_deviceId_devices_id_fkey" FOREIGN KEY ("deviceId") REFERENCES "devices"("id") ON DELETE CASCADE;