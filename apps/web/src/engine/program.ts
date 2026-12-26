import { download } from "../ruleset/download";
import type { Runtime } from "./engine";
import { downloadFailed, EngineError } from "./errors";

// Long enough for the whole file at about 50 kbit/s.
const engineTimeout = 180_000;

async function compile(response: Response) {
  try {
    return await WebAssembly.compileStreaming(response);
  } catch (cause) {
    if (!(cause instanceof WebAssembly.CompileError)) throw cause;
    // The whole file arrived, so another try would give the same. Returned, not
    // thrown: what this throws is a failed download.
    return cause;
  }
}

async function downloadEngine(engineUrl: string) {
  const module = await download(engineUrl, engineTimeout, compile).catch(downloadFailed);
  // The server has the files of its own release only.
  if (!module) throw new EngineError("reload", `GET ${engineUrl} answered 404`);
  if (module instanceof WebAssembly.CompileError) {
    throw new EngineError("bug", "the browser cannot compile the engine", { cause: module });
  }
  return module;
}

/**
 * Makes `startRuntime`, which starts a new Go program at each call. The engine is
 * downloaded and compiled once.
 */
export function runtimeStarter(engineUrl: string): () => Promise<Runtime> {
  let compiled: Promise<WebAssembly.Module> | undefined;
  return async function startRuntime() {
    // Lockdown Mode on an iPhone takes it away, and trying again would not help.
    if (!("WebAssembly" in globalThis)) throw new EngineError("bug", "no WebAssembly");
    compiled ??= downloadEngine(engineUrl).catch((cause: unknown) => {
      compiled = undefined;
      throw cause;
    });
    const module = await compiled;
    const go = new Go();
    const instance = await WebAssembly.instantiate(module, go.importObject);
    // Every program sets the same two globals. Without this, one that fails to start
    // would leave those of the program before, whose rule set the load would replace.
    Reflect.deleteProperty(globalThis, "vaxbookLoadRuleSet");
    Reflect.deleteProperty(globalThis, "vaxbookEvaluate");
    const ended = go.run(instance);
    // Taken at once, before another program can start.
    const { vaxbookLoadRuleSet: loadRuleSet, vaxbookEvaluate: evaluate } = globalThis;
    // run settles when the Go program ends, which it does not. Racing it reports a
    // program that fails to start.
    await Promise.race([ended, Promise.resolve()]);
    return { loadRuleSet, evaluate };
  };
}
