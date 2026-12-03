import { devtools } from "@tanstack/devtools-vite";
import { tanstackStart } from "@tanstack/react-start/plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { nitro } from "nitro/vite";
import { defineConfig } from "vite";

const config = defineConfig({
	server: { strictPort: true },
	resolve: { tsconfigPaths: true },
	plugins: [devtools(), nitro(), tanstackStart(), viteReact()],
});

export default config;
