import { setupServer } from "msw/node";

// Shared MSW server instance. Individual tests add handlers with
// `server.use(...)`; vitest.setup.ts owns the listen/reset/close lifecycle.
export const server = setupServer();
