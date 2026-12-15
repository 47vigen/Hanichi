import {createAppleSplashScreens, defineConfig, minimal2023Preset} from '@vite-pwa/assets-generator/config';

/**
 * Icons and iOS splash screens from `public/logo.svg`:
 *   pnpm pwa:assets
 * Output: `public/icons/*` and `public/splash_screens/*` (paper background, like the app).
 */
const BACKGROUND = '#f6f2ea';

export default defineConfig({
  preset: {
    ...minimal2023Preset,
    transparent: {
      sizes: [64, 192, 512],
      favicons: [[48, 'favicon.ico']],
      padding: 0.1,
      resizeOptions: {background: BACKGROUND, fit: 'contain'}
    },
    maskable: {sizes: [512], padding: 0.25, resizeOptions: {background: BACKGROUND, fit: 'contain'}},
    apple: {sizes: [180], padding: 0.14, resizeOptions: {background: BACKGROUND, fit: 'contain'}},
    assetName: (type, size) => {
      if (type === 'apple') return 'icons/apple-touch-icon-180x180.png';
      if (type === 'maskable') return 'icons/maskable-icon-512x512.png';
      return `icons/icon-${size.width}x${size.height}.png`;
    },
    appleSplashScreens: createAppleSplashScreens({
      padding: 0.7,
      resizeOptions: {background: BACKGROUND, fit: 'contain'},
      linkMediaOptions: {log: true, addMediaScreen: true, basePath: '/', xhtml: false},
      png: {compressionLevel: 9, quality: 60},
      name: (landscape, size) =>
        `splash_screens/apple-splash-${landscape ? 'landscape' : 'portrait'}-${size.width}x${size.height}.png`
    })
  },
  images: ['public/logo.svg']
});
