import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { URL } from "node:url";
import ts from "typescript";

// Exercise the modal's closures without introducing a React rendering test dependency.
const source = readFileSync(new URL("./download-modal.tsx", import.meta.url), "utf8");
const completion = source.slice(
  source.indexOf("  const finishDownload ="),
  source.indexOf("  const renderFormItemAssetType =")
);

test("close and notify only after the entire set downloads successfully", () => {
  const run = new Function(
    "useEffectEvent",
    "useEffect",
    "progress",
    "queuingDone",
    "waitingJobs",
    "cancelRef",
    "handleClose",
    "toast",
    "baseSetInfo",
    "setQueuingDone",
    "setFollowingQueue",
    "setCurrentText",
    "setButtonTexts",
    "setIsMounted",
    completion
  );
  const done = { status: "completed", payload: { kind: "addToQueue" } };
  const noop = () => {};
  function events(tasks, ready = true, waiting = 0, cancelled = false) {
    const calls = [];
    run(
      (fn) => fn,
      (fn) => fn(),
      { items: { set: { tasks } } },
      ready,
      waiting,
      { current: cancelled },
      () => calls.push("close"),
      { success: (text) => calls.push(text), warning: () => calls.push("warning") },
      { title: "Test" },
      noop,
      noop,
      noop,
      noop,
      noop
    );
    return calls;
  }
  assert.deepEqual(events([done, done]), ["close", "Downloaded Test"]);
  assert.deepEqual(events([done, { ...done, warning: "warning" }]), ["close", "warning"]);
  assert.deepEqual(events([done], false), []);
  assert.deepEqual(events([done], true, 1), []);
  assert.deepEqual(events([done], true, 0, true), []);
  assert.deepEqual(events([done, { ...done, status: "failed" }]), []);
  assert.deepEqual(events([{ ...done, payload: { kind: "addToDB" } }]), []);
  assert.deepEqual(events([]), []);
});

const enqueueStart = source.indexOf("  const runAddToQueueTask =");
const finishStart = source.indexOf("  const finishQueueJob =");
assert.ok(enqueueStart >= 0 && finishStart >= 0);
const enqueue = source.slice(enqueueStart, source.indexOf("\n  };", enqueueStart) + 5);
const finish = source.slice(finishStart, source.indexOf("\n  };", finishStart) + 5);
const code = ts.transpileModule(`${enqueue}\n${finish}\nreturn { runAddToQueueTask, finishQueueJob };`, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
}).outputText;

for (const early of [true, false]) {
  for (const status of ["completed", "failed"]) {
    test(`${status} event ${early ? "before" : "after"} enqueue response`, async () => {
      const queueJobsRef = { current: {} };
      const terminalJobsRef = { current: {} };
      let waiting = 0;
      let task = { status: "pending", payload: {} };
      let api;
      const payload = { itemTitle: "Test", dbItem: {} };
      const create = new Function(
        "queueJobsRef",
        "terminalJobsRef",
        "setWaitingJobs",
        "updateTask",
        "setCurrentText",
        "AddItemToDownloadQueue",
        "markItemSaved",
        "STOPPED_ERROR",
        code
      );
      api = create(
        queueJobsRef,
        terminalJobsRef,
        (update) => {
          waiting = update(waiting);
        },
        (_, update) => {
          task = update(task);
        },
        () => {},
        async () => {
          if (early) api.finishQueueJob(42, status, status === "failed" ? "failed" : undefined);
          return { status: "success", data: { job_id: 42 } };
        },
        () => {},
        "stopped"
      );
      assert.equal(await api.runAddToQueueTask("task", payload), true);
      if (!early) api.finishQueueJob(42, status, status === "failed" ? "failed" : undefined);
      assert.equal(waiting, 0);
      assert.equal(task.status, status);
      assert.deepEqual(queueJobsRef.current, {});
      assert.deepEqual(terminalJobsRef.current, {});
    });
  }
}
