import { createHash } from 'node:crypto';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, sep } from 'node:path';

const files = dir => readdirSync(dir,{recursive:true}).filter(path => statSync(join(dir,path)).isFile());
const size = files('dist').reduce((bytes,file) => bytes+statSync(join('dist',file)).size,0);
console.log('主站产物',size,'bytes');
if (size > 1_000_000_000) throw Error('主站产物超过 1 GB');

if (process.argv.includes('--remote')) {
  const base = new URL(process.env.ASSET_BASE.replace(/\/$/,'')+'/');
  const sha = data => createHash('sha256').update(data).digest('hex');
  for (const name of files('asset-dist')) {
    const url = new URL(name.split(sep).map(encodeURIComponent).join('/'),base);
    const response = await fetch(url, {signal:AbortSignal.timeout(30000)});
    if (!response.ok || sha(new Uint8Array(await response.arrayBuffer())) !== sha(readFileSync(join('asset-dist',name)))) {
      throw Error('远程附件缺失或版本不一致 '+url);
    }
    console.log('已验证',name);
  }
}
