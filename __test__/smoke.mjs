import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import rebec from "@leolee9086/rebec";
import { addon, sessionFromParts, sessionToSy, syToSession, version } from "../index.mjs";

test("获自同一 rebec 入口并往返一个会话", () => {
  assert.strictEqual(addon(), rebec);
  assert.equal(version(), rebec.version());
  const header = { id: "session-1", createdAt: 1, isSeeded: false };
  const event = { type: "user/message", seq: 0, data: { content: [{ type: "text", text: "你好" }] } };
  const parsed = sessionFromParts(header, [event]);
  assert.deepEqual(JSON.parse(syToSession(sessionToSy(parsed, true))), JSON.parse(parsed));
});

test("旧 rebec 命令入口转交给依赖包", () => {
  const cli = fileURLToPath(new URL("../bin/rebec.mjs", import.meta.url));
  const out = execFileSync(process.execPath, [cli, "parse", "# CLI", "--config", "siyuan"], { encoding: "utf8" });
  assert.equal(JSON.parse(out).Children[0].Type, "NodeHeading");
});
