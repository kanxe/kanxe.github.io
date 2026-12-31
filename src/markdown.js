import { unified } from 'unified';
import parse from 'remark-parse';
import gfm from 'remark-gfm';
import math from 'remark-math';
import rehype from 'remark-rehype';
import mathjax from 'rehype-mathjax';
import stringify from 'rehype-stringify';
import { visit } from 'unist-util-visit';
import { codeToHast, bundledLanguages } from 'shiki';

function plainText(node) {
  return node.value ?? node.children?.map(plainText).join('') ?? '';
}

export async function render(body, resource, modulePath) {
  const headings = [];
  const processor = unified().use(parse).use(gfm).use(math)
    .use(rehype, {footnoteLabel: '脚注'})
    .use(() => async tree => {
      const highlights = [];
      visit(tree, 'element', node => {
        if (node.tagName === 'p' && node.children.length === 1 && node.children[0].type === 'text') {
          const match = /^::(quarto|lean)\[([a-z0-9]+(?:-[a-z0-9]+)*)\]$/.exec(plainText(node).trim());
          if (match) {
            const [,kind,name] = match;
            node.tagName = 'div';
            node.properties = {className:['research-view']};
            node.children = [{type:'element',tagName:'iframe',properties:{
              title:kind+' · '+name, src:modulePath(kind,name), loading:'lazy',
              referrerPolicy:'strict-origin-when-cross-origin'
            },children:[]}];
          }
        }
        if (node.tagName === 'img') {
          node.properties.src = resource(node.properties.src);
          node.properties.className = ['plot'];
        }
        if (node.tagName === 'a' && /^\.?\/?assets\//.test(node.properties.href)) {
          node.properties.href = resource(node.properties.href);
        }
        if (node.tagName === 'h2' && !node.properties.id) {
          node.properties.id = 'section-' + (headings.length + 1);
          headings.push({ id: node.properties.id, text: plainText(node) });
        }
        if (node.tagName === 'p' && node.children.length === 1 && node.children[0].tagName === 'img') {
          const caption = node.children[0].properties.title;
          node.tagName = 'figure';
          if (caption) node.children.push({type:'element',tagName:'figcaption',properties:{},children:[{type:'text',value:caption}]});
        }
        if (node.tagName === 'pre') {
          const code = node.children[0];
          const lang = code.properties?.className?.[0]?.replace(/^language-/, '');
          if (Object.hasOwn(bundledLanguages, lang)) {
            highlights.push(codeToHast(plainText(code).trimEnd(), {lang, theme:'github-dark'})
              .then(result => Object.assign(node, result.children[0])));
          }
        }
      });
      await Promise.all(highlights);
    }).use(mathjax, {svg:{fontCache:'none'}}).use(stringify);
  return {html:String(await processor.process(body)), headings};
}
