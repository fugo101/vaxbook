import { execFileSync, spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { readFileSync } from "node:fs";
import { createServer } from "node:net";
import { setTimeout as sleep } from "node:timers/promises";
import { fileURLToPath } from "node:url";

// Starts the built binary against a throwaway Postgres on free ports, the way
// scripts/image-smoke.sh runs the image. It reads no .env file and no VAXBOOK_*
// variable, so it cannot reach a developer's database.

const repo = (path: string) => fileURLToPath(new URL(`../../../${path}`, import.meta.url));

const docker = (...args: string[]) => execFileSync("docker", args, { encoding: "utf8" }).trim();

/** Polls until ready() is true, for up to a minute. */
async function waitFor(what: string, ready: () => boolean | Promise<boolean>) {
  for (let second = 0; second < 60; second++) {
    // oxlint-disable-next-line no-await-in-loop -- one try at a time
    if (await ready()) return;
    // oxlint-disable-next-line no-await-in-loop
    await sleep(1000);
  }
  throw new Error(`${what} not ready after 60s`);
}

async function freePort() {
  const server = createServer();
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  const address = server.address();
  await new Promise((resolve) => server.close(resolve));
  if (typeof address !== "object" || !address) throw new Error("no free port");
  return address.port;
}

export default async function startServer() {
  // The image of compose.dev.yaml, which store.PostgresImage follows.
  const image = /image:\s*"?(postgres:[^"\s]+)/.exec(
    readFileSync(repo("compose.dev.yaml"), "utf8"),
  )?.[1];
  if (!image) throw new Error("compose.dev.yaml names no postgres image");

  const db = `vaxbook-e2e-${process.pid}`;
  const settings = ["POSTGRES_USER=vaxbook", "POSTGRES_PASSWORD=vaxbook", "POSTGRES_DB=vaxbook"];
  const env = settings.flatMap((setting) => ["-e", setting]);
  docker("run", "-d", "--name", db, "-p", "127.0.0.1::5432", ...env, image);
  // -v: the image declares a volume, which would otherwise stay behind.
  const removeDb = () => docker("rm", "-f", "-v", db);

  try {
    await waitFor(image, () => {
      try {
        // TCP, not the socket: the image's first-start init server listens on
        // the socket only.
        docker("exec", db, "pg_isready", "-q", "-h", "127.0.0.1", "-U", "vaxbook");
        return true;
      } catch {
        return false;
      }
    });
    const dbAddress = docker("port", db, "5432/tcp").split("\n")[0];
    const port = await freePort();
    const inherited = Object.fromEntries(
      Object.entries(process.env).filter(([name]) => !name.startsWith("VAXBOOK_")),
    );
    const server = spawn(repo("dist/vaxbook"), {
      stdio: ["ignore", "pipe", "pipe"],
      env: {
        ...inherited,
        // The embedded rule set is illustrative, which only dev loads.
        VAXBOOK_ENV: "dev",
        VAXBOOK_MAILER: "console",
        VAXBOOK_APP_HOST: "localhost",
        VAXBOOK_HTTP_ADDR: `127.0.0.1:${port}`,
        VAXBOOK_OTP_PEPPER: randomBytes(48).toString("base64"),
        VAXBOOK_DATABASE_URL: `postgres://vaxbook:vaxbook@${dbAddress}/vaxbook?sslmode=disable`,
      },
    });
    let log = "";
    for (const stream of [server.stdout, server.stderr]) {
      stream.on("data", (chunk: Buffer) => (log += chunk.toString()));
    }
    let failure: Error | undefined;
    server.on("error", (error) => (failure = error));
    server.on("exit", (code) => (failure ??= new Error(`server exited ${code}:\n${log}`)));
    const stop = () => {
      server.kill("SIGTERM");
      removeDb();
    };

    try {
      await waitFor("the server", async () => {
        if (failure) throw failure;
        return fetch(`http://127.0.0.1:${port}/healthz`).then(
          (response) => response.ok,
          () => false,
        );
      });
    } catch (error) {
      server.kill("SIGTERM");
      throw error;
    }
    // Read by playwright.config.ts: the port is not known before this.
    process.env.E2E_BASE_URL = `http://localhost:${port}`;
    return stop;
  } catch (error) {
    removeDb();
    throw error;
  }
}
