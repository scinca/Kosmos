import { db } from "./index.ts";
import { tenants } from "./schema.ts";

const TEST_TENANT_ID = "019a0000-0000-7000-8000-000000000001";

const [tenant] = await db
	.insert(tenants)
	.values({
		id: TEST_TENANT_ID,
		name: "Test Tenant",
	})
	.onConflictDoNothing()
	.returning();

console.log("Created tenant:", tenant);
process.exit(0);
