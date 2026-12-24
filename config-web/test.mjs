import test from "node:test";
import assert from "node:assert/strict";
import { initial, issue, output, read } from "./model.ts";
for (const fmt of ["YAML", "JSON"])
  test(fmt, () => {
    const d = initial();
    assert.ok(issue(d));
    d.tailscale.auth_key = "dummy-secret";
    d.tailscale.exit_node = "test-exit";
    d.protocols.tuic.enabled = false;
    assert.equal(issue(d), "");
    assert.ok(!output(d, fmt, true).includes("dummy-secret"));
    assert.deepEqual(read(output(d, fmt)), d);
    d.protocols.anytls.listen_port = 2082;
    assert.ok(issue(d));
    assert.throws(() => read('{"inbounds":[]}'));
  });
