import test from "node:test";
import assert from "node:assert/strict";
import { initial, issue, output, read, validate } from "./model.ts";
test("字段定位、冲突端口和禁用协议", () => {
  const d = initial();
  assert.deepEqual(Object.keys(validate(d)), ["exit_node", "auth_key"]);
  d.tailscale.exit_node = "test-exit";
  d.tailscale.auth_key = "dummy";
  d.protocols.anytls.listen_port = 2082;
  assert.deepEqual(Object.keys(validate(d)), ["vmess_ws", "anytls"]);
  d.protocols.anytls.enabled = false;
  assert.deepEqual(validate(d), {});
  d.tailscale.system_interface_mtu = 100;
  assert.deepEqual(Object.keys(validate(d)), ["system_interface_mtu"]);
});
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
