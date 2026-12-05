CREATE TABLE "devices" (
	"id" uuid PRIMARY KEY,
	"tenantId" uuid NOT NULL
);
--> statement-breakpoint
CREATE TABLE "enrollmentTokens" (
	"id" integer PRIMARY KEY GENERATED ALWAYS AS IDENTITY (sequence name "enrollmentTokens_id_seq" INCREMENT BY 1 MINVALUE 1 MAXVALUE 2147483647 START WITH 1 CACHE 1),
	"token" text NOT NULL,
	"expiryUtc" timestamp with time zone NOT NULL,
	"tenantId" uuid NOT NULL
);
--> statement-breakpoint
CREATE TABLE "tenants" (
	"id" uuid PRIMARY KEY,
	"name" text NOT NULL
);
--> statement-breakpoint
ALTER TABLE "devices" ADD CONSTRAINT "devices_tenantId_tenants_id_fkey" FOREIGN KEY ("tenantId") REFERENCES "tenants"("id");--> statement-breakpoint
ALTER TABLE "enrollmentTokens" ADD CONSTRAINT "enrollmentTokens_tenantId_tenants_id_fkey" FOREIGN KEY ("tenantId") REFERENCES "tenants"("id");