import { readFileSync, readdirSync, realpathSync, mkdirSync, copyFileSync, existsSync } from 'node:fs';
import { resolve, join, extname, dirname, sep } from 'node:path';
import { createHash } from 'node:crypto';
import { parse } from 'yaml';
import { z } from 'zod';
import { render } from './markdown.js';

const slug = z.string().regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/);
const label = z.string().trim().min(1);
const url = z.url({protocol:/^https?$/});
const profile = z.object({name:label, bio:label.default(""), github:url.optional(), avatar:label.optional(), homepage:url.optional()});
const schema = z.object({
  id:slug, title:label, date:z.iso.date(), summary:label, updated:z.iso.date().optional(),
  authors:z.array(slug).min(1).refine(a => new Set(a).size === a.length, '重复署名'),
  format:z.enum(['markdown','quarto','verso','external']),
  tags:z.array(label).default([]), url:url.optional(), cover:label.optional(), pdf:label.optional(),
  lineArt:z.boolean().default(false), embed:url.optional(),
  source:url.optional(), doi:label.optional(), draft:z.boolean().default(false)
});

export const contentRoot = realpathSync(resolve(process.env.CONTENT_ROOT || '../content'));
export const assetRoot = resolve('asset-dist');
const assetBase = (process.env.ASSET_BASE || '/content/assets').replace(/\/$/, '');
if (!/^\/(?!\/)/.test(assetBase)) url.parse(assetBase);

function local(path) {
  const actual = realpathSync(path);
  if (!actual.startsWith(contentRoot + sep) || actual !== path) throw Error('内容路径越界 ' + path);
  return actual;
}

function resourceFor(id) {
  return address => {
    if (/^https?:\/\//i.test(address)) return url.parse(address);
    const name = decodeURIComponent(address).replace(/^\.\//, '');
    const parts = name.split('/');
    if (parts.shift() !== 'assets' || parts.some(p => !p || p.startsWith('.') || p.includes('\\'))) {
      throw Error('附件路径无效 ' + address);
    }
    const file = local(join(contentRoot,'entries',id,name));
    const ext = extname(file);
    if (!/^\.(png|webp|jpe?g|gif|avif|pdf|json|csv|tsv|svg)$/i.test(ext)) {
      throw Error('不支持的附件格式 ' + address);
    }
    const hash = createHash('sha256').update(readFileSync(file)).digest('hex').slice(0,16);
    const filename = parts.pop();
    const relative = [id,...parts,filename.slice(0,-ext.length)+'.'+hash+ext];
    const target = join(assetRoot,...relative);
    mkdirSync(dirname(target), {recursive:true});
    copyFileSync(file,target);
    return assetBase + '/' + relative.map(encodeURIComponent).join('/');
  };
}

export async function load() {
  mkdirSync(assetRoot, {recursive:true});
  const profiles = parse(readFileSync(local(join(contentRoot,'authors.yml')),'utf8'));
  const authors = z.record(slug,profile).parse(profiles);
  for (const [id,profile] of Object.entries(authors)) {
    const github = /^https?:\/\/(?:www\.)?github\.com\/([A-Za-z0-9][A-Za-z0-9-]{0,38})\/?$/i;
    const match = github.exec(profile.github || profile.homepage || '');
    if (profile.github && !match) throw Error('authors.yml 的 GitHub 主页地址无效：' + id);
    if (match) {
      profile.github = 'https://github.com/' + match[1];
      profile.photo = profile.github + '.png?size=128';
    }
    profile.fallback = profile.avatar || '/avatar.svg';
    profile.hue = profile.avatar ? 0 : createHash('sha256').update(id).digest().readUInt16BE(0) % 360;
    profile.path = '/authors/'+id+'/';
    if (profile.avatar && !/^\/[\w.-]+$/.test(profile.avatar)) throw Error('authors.yml 头像路径无效');
  }
  const entries = [];
  const ids = new Set();
  const root = local(join(contentRoot,'entries'));
  for (const dir of readdirSync(root, {withFileTypes:true})) {
    if (!dir.isDirectory() || dir.name.startsWith('.')) continue;
    const directory = join(root,dir.name);
    const inputs = ['index.md','entry.yml'].filter(name => existsSync(join(directory,name)));
    if (inputs.length !== 1) throw Error(directory + ' 必须有且仅有一个入口');
    const file = join(directory,inputs[0]);
    try {
      const text = readFileSync(local(file),'utf8').replaceAll('\r\n','\n');
      const markdown = file.endsWith('.md');
      const match = markdown && /^---\n([\s\S]*?)\n---(?:\n|$)/.exec(text);
      if (markdown && !match) throw Error('缺少 YAML 文件头');
      const data = parse(markdown ? match[1] : text);
      if (data?.draft === true) continue;
      const item = schema.parse(data);
      if (ids.has(item.id)) throw Error('重复 ID ' + item.id);
      ids.add(item.id);
      if (item.id !== dir.name) throw Error('ID 必须与目录名一致');
      if (markdown !== (item.format === 'markdown') || (!markdown && !item.url)) throw Error('入口格式或外部 URL 有误');
      item.people = item.authors.map(id => {
        if (!Object.hasOwn(authors,id)) throw Error('未知作者 ' + id);
        return authors[id];
      });
      item.path = '/posts/'+item.id+'/';
      const resource = resourceFor(item.id);
      if (item.cover) item.cover = resource(item.cover);
      if (item.pdf) item.pdf = resource(item.pdf);
      if (markdown) {
        const modules = new Map();
        const modulePath = (kind,name) => {
          if (modules.has(name) && modules.get(name)!==kind) throw Error('模块重名 '+name);
          modules.set(name,kind);
          local(join(directory,'modules',name,kind==='lean'?'Proof.lean':'index.qmd'));
          return '/modules/'+item.id+'/'+name+'/?kanxe=inline';
        };
        Object.assign(item, await render(text.slice(match[0].length),resource,modulePath));
        item.modules = [...modules.keys()];
      }
      entries.push(item);
    } catch (error) {
      throw Error(file + ': ' + error.message, {cause:error});
    }
  }
  entries.sort((a,b) => b.date.localeCompare(a.date) || a.id.localeCompare(b.id));
  return {authors,entries};
}
