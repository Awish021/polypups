import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    setupFiles: "./src/test/setup.ts"
  },
  server: {
    host: true,
    port: 4173,
    proxy: {
      "/api": {
        target: "http://api:8080",
        changeOrigin: true,
        secure: false
      }
    }
  }
});
