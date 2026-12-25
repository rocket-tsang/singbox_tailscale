// Run from config-web after building the CLI. Only synthetic data leaves the model.
import { initial, output } from "./model.ts";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { createServer } from "node:net";
import { mkdtempSync, writeFileSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import assert from "node:assert/strict";
const dir = mkdtempSync(join(tmpdir(), "sbts-test-"));
try {
  const d = initial();
  d.tailscale.auth_key = "tskey-auth-test-only";
  d.tailscale.exit_node = "100.64.0.1";
  d.subscription.enabled = true;
  d.subscription.server = "entry.example.org";
  const target = join(dir, "sing-box.json");
  let first;
  for (const fmt of ["YAML", "JSON"]) {
    const file = join(dir, "config." + fmt.toLowerCase());
    writeFileSync(file, output(d, fmt));
    const cli = process.argv[2];
    execFileSync(cli, ["validate", "-c", file]);
    execFileSync(cli, ["subscription", "token-reset", "-c", file]);
    const urls = execFileSync(cli, ["subscription", "urls", "-c", file], {
      encoding: "utf8",
    })
      .trim()
      .split(/\r?\n/);
    assert.equal(urls.length, 4);
    assert.ok(urls[0].startsWith("http://127.0.0.1:18080/sub/"));
    execFileSync(cli, ["generate", "-c", file, "-o", target]);
    const result = readFileSync(target, "utf8");
    assert.ok(!result.includes(urls[0].split("/").pop()));
    if (first) assert.ok(result === first, "credentials changed");
    first = result;
    assert.equal(JSON.parse(result).inbounds.length, 5);
    if (process.argv[3]) execFileSync(process.argv[3], ["check", "-c", target]);
    for (const [listen,public_host,domain,base] of [
      ["0.0.0.0","203.0.113.10","","http://203.0.113.10:18080"],
      ["127.0.0.1","","sub.example.org","https://sub.example.org"],
    ]) {
      const cfg={...d,subscription:{...d.subscription,listen,public_host,domain}};
      writeFileSync(file,output(cfg,fmt));
      execFileSync(cli,["subscription","token-reset","-c",file]);
      const links=execFileSync(cli,["subscription","urls","-c",file],{encoding:"utf8"}).trim().split(/\r?\n/);
      assert.equal(links.length,4);
      assert.ok(links.every(link=>link.startsWith(base+"/sub/")));
    }
    console.log(fmt, "OK");
  }
  const sock = createServer();
  sock.listen(0,"127.0.0.1");
  await once(sock,"listening");
  d.subscription.port=sock.address().port;
  sock.close();
  await once(sock,"close");
  const file=join(dir,"live.yaml");
  writeFileSync(file,output(d,"YAML"));
  const cli=process.argv[2];
  const child=spawn(cli,["subscription","serve","-c",file],{windowsHide:true});
  const done=once(child,"exit");
  try {
    await Promise.race([once(child.stdout,"data"),done.then(()=>{throw Error("serve failed")})]);
    const url=()=>execFileSync(cli,["subscription","urls","-c",file],{encoding:"utf8"}).split(/\r?\n/)[0];
    const base=url();
    for(const suffix of ["/base64","/mihomo","/singbox",""]){
      const response=await fetch(base+suffix,{signal:AbortSignal.timeout(5000)});
      assert.equal(response.status,200);
      assert.ok((await response.text()).length>0);
    }
    execFileSync(cli,["subscription","token-reset","-c",file]);
    assert.equal((await fetch(base)).status,404);
    assert.equal((await fetch(url())).status,200);
    console.log("HTTP and token rotation OK");
  } finally {child.kill();await done}
} finally {
  rmSync(dir, { recursive: true, force: true });
}
