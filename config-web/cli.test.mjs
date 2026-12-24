// Run from config-web after building the CLI. Only synthetic data leaves the model.
import {initial,output} from "./model.ts";
import {execFileSync} from "node:child_process";
import {mkdtempSync,writeFileSync,readFileSync,rmSync} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import assert from "node:assert/strict";
const dir=mkdtempSync(join(tmpdir(),"sbts-test-"));
try {
  const d=initial();
  d.tailscale.auth_key="tskey-auth-test-only";
  d.tailscale.exit_node="100.64.0.1";
  const target=join(dir,"sing-box.json");
  let first;
  for(const fmt of ["YAML","JSON"]){
    const file=join(dir,"config."+fmt.toLowerCase());
    writeFileSync(file,output(d,fmt));
    const cli=process.argv[2];
    execFileSync(cli,["validate","-c",file]);
    execFileSync(cli,["generate","-c",file,"-o",target]);
    const result=readFileSync(target,"utf8");
    if(first)assert.ok(result===first,"credentials changed");
    first=result;
    assert.equal(JSON.parse(result).inbounds.length,5);
    if(process.argv[3])execFileSync(process.argv[3],["check","-c",target]);
    console.log(fmt,"OK");
  }
} finally {rmSync(dir,{recursive:true,force:true});}
