import { cpSync, existsSync, lstatSync, readdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { load, contentRoot } from '../src/load.js';

const {entries} = await load();
for (const entry of entries) {
  for (const name of entry.modules || []) {
    const source = join(contentRoot,'.kanxe','build',entry.id,name);
    if (!existsSync(join(source,'index.html'))) throw Error('先运行 kanxe render '+entry.id+' · '+name);
    for (const file of readdirSync(source,{recursive:true})) {
      if (lstatSync(join(source,file)).isSymbolicLink()) throw Error('拒绝模块符号链接');
    }
    cpSync(source,join('dist','modules',entry.id,name),{recursive:true});
  }
}
if (/^[0-9a-f]{40}$/.test(process.env.CONTENT_SHA || '')) {
  writeFileSync('dist/kanxe-release.json',JSON.stringify(process.env.CONTENT_SHA));
}
