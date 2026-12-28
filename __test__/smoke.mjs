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

test("适配器保留工具结果中孤立的 UTF-16 代理项和同形字面量", () => {
  const header = { id: "session-2", createdAt: 2, isSeeded: false };
  const text = "结果😀\ud83d 和字面量 \\ud83d";
  const events = [{ type: "tool/result", seq: 0, data: { message: { content: [{ type: "text", text }] } } }];
  const session = sessionFromParts(header, events);
  assert.deepEqual(JSON.parse(session).events, events);
  assert.deepEqual(JSON.parse(syToSession(sessionToSy(session, true))).events, events);
});

test("旧 rebec 命令入口转交给依赖包", () => {
  const cli = fileURLToPath(new URL("../bin/rebec.mjs", import.meta.url));
  const out = execFileSync(process.execPath, [cli, "parse", "# CLI", "--config", "siyuan"], { encoding: "utf8" });
  assert.equal(JSON.parse(out).Children[0].Type, "NodeHeading");
});
