import { readFileSync } from "node:fs";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const certificate = process.env.AUTH_DEV_TLS_CERT;
const privateKey = process.env.AUTH_DEV_TLS_KEY;
if (Boolean(certificate) !== Boolean(privateKey)) {
  throw new Error("Set both AUTH_DEV_TLS_CERT and AUTH_DEV_TLS_KEY for HTTPS.");
}
const https = certificate ? { cert: readFileSync(certificate), key: readFileSync(privateKey) } : undefined;

export default defineConfig({
  plugins: [react()],
  define: {
    __BUILD_TIME__: JSON.stringify(new Date().toISOString()),
  },
  server: {
    https,
    proxy: {
      "/api": "http://localhost:5000",
      "/health": "http://localhost:5000",
      "/ticketing": {
        target: process.env.TICKETING_PROXY_TARGET || "http://localhost:5001",
        rewrite: (path) => path.replace(/^\/ticketing/, ""),
      },
    },
  },
  // Vitest + Testing Library (spec 006, decision D17).
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test/setup.js"],
    globals: false,
  },
});
