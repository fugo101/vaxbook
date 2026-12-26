/**
 * The current rule set, for the engine and for the pages, which need no engine
 * (SAD §5.8). Nothing here imports src/engine, so that no page bundles Go's
 * support code. A failure is a plain `Error`, and another try can succeed.
 */
export { getRuleSet, loadSnapshot } from "./current";
