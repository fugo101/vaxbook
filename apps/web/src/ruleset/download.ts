/**
 * Gets url and reads its body, within timeout milliseconds. A 404 is undefined,
 * since what it means depends on the file. Any other failure, also one that read
 * throws, is an `Error`, and another try can succeed.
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
    throw new Error(`GET ${url} failed`, { cause });
  }
  if (status === 404) return undefined;
  throw new Error(`GET ${url} answered ${status}`);
}
