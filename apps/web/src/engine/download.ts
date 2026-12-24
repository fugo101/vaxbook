import { EngineError } from "./errors";

/**
 * Gets url and reads its body, within timeout milliseconds. A 404 is undefined,
 * since what it means depends on the file. Any other failure is worth another
 * try, unless read throws an `EngineError` that says otherwise.
 */
export async function download<T>(
  url: string,
  timeout: number,
  read: (response: Response) => Promise<T>,
): Promise<T | undefined> {
  let status: number;
  try {
    const response = await fetch(url, { signal: AbortSignal.timeout(timeout) });
    if (response.ok) return await read(response);
    ({ status } = response);
  } catch (cause) {
    if (cause instanceof EngineError) throw cause;
    throw new EngineError("retry", `GET ${url} failed`, { cause });
  }
  if (status === 404) return undefined;
  throw new EngineError("retry", `GET ${url} answered ${status}`);
}
