import engineUrl from "./build/engine.wasm?url";
// Sets globalThis.Go. Both files come from task build:wasm.
import "./build/wasm_exec.js";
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

/** Downloads the engine and starts its Go program. */
export async function startRuntime(): Promise<Runtime> {
  // Lockdown Mode on an iPhone takes it away, and trying again would not help.
  if (!("WebAssembly" in globalThis)) throw new EngineError("bug", "no WebAssembly");
  const module = await download(engineUrl, engineTimeout, compile).catch(downloadFailed);
  // The server has the files of its own release only.
  if (!module) throw new EngineError("reload", `GET ${engineUrl} answered 404`);
  if (module instanceof WebAssembly.CompileError) {
    throw new EngineError("bug", "the browser cannot compile the engine", { cause: module });
  }
  const go = new Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);
  // run settles when the Go program ends, which it does not. Racing it reports a
  // program that fails to start. By then it has set its two functions.
  await Promise.race([go.run(instance), Promise.resolve()]);
  return { loadRuleSet: vaxbookLoadRuleSet, evaluate: vaxbookEvaluate };
}
