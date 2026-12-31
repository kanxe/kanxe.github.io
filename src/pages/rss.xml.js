import rss from '@astrojs/rss';
import {entries} from '../catalog.js';
export function GET({site}) {
  return rss({
    title:'kanxe · 合取', description:'数学与计算札记', site,
    items:entries.map(item => ({
      title:item.title, description:item.summary, link:item.path,
      pubDate:new Date(item.date), categories:item.tags
    }))
  });
}
