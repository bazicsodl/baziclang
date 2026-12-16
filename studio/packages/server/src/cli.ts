import path from "node:path";
import { fileURLToPath } from "node:url";
import { createStudioServer } from "./server.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
// studio/packages/server/dist -> repo root is 4 levels up
const defaultRepoRoot = path.resolve(__dirname, "..", "..", "..", "..");
const repoRoot = process.env.BAZIC_REPO_ROOT ? path.resolve(process.env.BAZIC_REPO_ROOT) : defaultRepoRoot;
const port = Number(process.env.STUDIO_PORT || "4170");

const studio = createStudioServer({ repoRoot, port });

const info = await studio.listen();
console.log(`Bazic Studio API & Preview Server running at ${info.url}`);
console.log(`Wired to local Bazic-Lang repository: ${repoRoot}`);

const shutdown = async () => {
  await studio.close();
  process.exit(0);
};
process.on("SIGINT", shutdown);
process.on("SIGTERM", shutdown);
