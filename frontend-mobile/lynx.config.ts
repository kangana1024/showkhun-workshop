import { defineConfig } from '@lynx-js/rspeedy'

import { pluginQRCode } from '@lynx-js/qrcode-rsbuild-plugin'
import { pluginReactLynx } from '@lynx-js/react-rsbuild-plugin'
import { pluginTypeCheck } from '@rsbuild/plugin-type-check'

export default defineConfig({
  source: {
    define: {
      // Backend base URL is injected at build time from the environment so no
      // host or credential is ever baked into source. Falls back to the local
      // docker-compose backend during development.
      'process.env.SHOWKHUN_API_BASE_URL': JSON.stringify(
        process.env.SHOWKHUN_API_BASE_URL ?? 'http://localhost:3000',
      ),
    },
  },
  plugins: [
    pluginQRCode({
      schema(url) {
        return `${url}?fullscreen=true`
      },
    }),
    pluginReactLynx(),
    pluginTypeCheck(),
  ],
})
