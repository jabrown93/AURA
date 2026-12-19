import assert from "node:assert/strict";
import test from "node:test";

import { getDependencyWarning } from "./app-status-warning.ts";

const status = {
  media_server_reachable: true,
  mediux_reachable: true,
  mediux_valid: true,
};

test("reports unreachable and rejected MediUX states distinctly", () => {
  assert.deepEqual(getDependencyWarning({ ...status, mediux_reachable: false, mediux_valid: false }), {
    label: "MediUX is unreachable",
    detail: "MediUX is unreachable. aura is running with reduced functionality and will reconnect automatically.",
  });
  assert.deepEqual(getDependencyWarning({ ...status, mediux_valid: false }), {
    label: "MediUX API rejected the request",
    detail: "Check the public MediUX API connection in settings.",
  });
});

test("returns no warning after recovery or when validity is unknown", () => {
  assert.equal(getDependencyWarning(status), null);
  assert.equal(getDependencyWarning({ media_server_reachable: true, mediux_reachable: true }), null);
});
