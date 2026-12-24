// What the files in build/ add to the page. They are not in git, so their types
// are written here: the class of Go's wasm_exec.js and the two functions of
// engine/wasm.
declare module "*/wasm_exec.js";

declare class Go {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

declare function vaxbookLoadRuleSet(snapshot: string): string;
declare function vaxbookEvaluate(input: string): string;
