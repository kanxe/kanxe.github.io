import {serveAssets} from './local-assets.js';

export default {
  appType:'mpa',
  plugins:[{name:'kanxe-preview-assets',configurePreviewServer:serveAssets}]
};
