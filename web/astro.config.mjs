import { defineConfig } from 'astro/config';

// The build lands in ../internal/server/dist so Go can embed it into the binary.
export default defineConfig({
  outDir: '../internal/server/dist',
});
