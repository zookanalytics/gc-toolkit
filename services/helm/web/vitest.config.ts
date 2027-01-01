import { defineConfig } from 'vitest/config';

// Kept separate from vite.config.ts so the app build never carries test config,
// and so `vitest` does not inherit the dev proxy (which would reach a live
// supervisor — these tests stub fetch instead, and must pass with no city
// running).
export default defineConfig({
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts', 'src/**/*.test.tsx'],
    restoreMocks: true,
    // The limit on a case's time is there to end a case that hangs. The cases
    // wait for the page on the wall clock, so a loaded host stretches a sound
    // case many times past its time at rest. On a host that gives the tests a
    // thirtieth of a core, the slowest case takes 12 to 18 s. Set too low, the
    // limit fails sound work on a loaded host. Set too high, it holds a hung
    // case's file that much longer before the case fails.
    testTimeout: 60_000,
  },
  // Vitest loads each test file through Vite's transform, which enforces
  // server.fs.deny. Vite's default deny list includes '**/.git/**', so a
  // worktree whose path contains a .git segment, such as one staged inside a
  // repository's git directory, makes every source file match the deny glob
  // and fail to load. fs.strict guards a served dev server; vitest serves
  // nothing, so disabling it lets the suite run from any path.
  server: { fs: { strict: false } },
  define: {
    // vite.config.ts injects this from HELM_DEV_MOUNT. Under vitest the page
    // takes the dev branch of src/supervisor/origin.ts, so its supervisor read
    // addresses this city.
    __HELM_DEV_CITY__: JSON.stringify('test-city'),
  },
});
