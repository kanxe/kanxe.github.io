import { load } from './load.js';
export const {authors,entries} = await load();
export const nav = {'':'首页',articles:'文章',authors:'作者'};
