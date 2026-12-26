import engineUrl from "./build/engine.wasm?url";
// Sets globalThis.Go. Both files come from task build:wasm.
import "./build/wasm_exec.js";
import { runtimeStarter } from "./program";

// A file of its own: the unit tests run without the files of build/.
export const startRuntime = runtimeStarter(engineUrl);
