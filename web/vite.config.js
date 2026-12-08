import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  define: {
    __BUILD_TIME__: JSON.stringify(new Date().toISOString()),
  },
  server: {
    proxy: {
      "/api": "http://localhost:5000",
      "/health": "http://localhost:5000",
      // Ticketing service (spec 006): /ticketing/api/... -> http://localhost:5001/api/...
      "/ticketing": {
        target: process.env.TICKETING_PROXY_TARGET || "http://localhost:5001",
        rewrite: (path) => path.replace(/^\/ticketing/, ""),
      },
      // Notification service (spec 015): /notification/api/... -> http://localhost:8082/api/...
      "/notification": {
        target: process.env.NOTIFICATION_PROXY_TARGET || "http://localhost:8082",
        rewrite: (path) => path.replace(/^\/notification/, ""),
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
