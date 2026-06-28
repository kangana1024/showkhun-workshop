/// <reference types="@lynx-js/rspeedy/client" />

declare module '@lynx-js/types' {
  // eslint-disable-next-line @typescript-eslint/no-empty-object-type
  interface GlobalProps {
    /**
     * Global properties exposed through `lynx.__globalProps`.
     */
  }
}

declare global {
  namespace NodeJS {
    interface ProcessEnv {
      /** Backend base URL, injected at build time (see lynx.config.ts). */
      readonly SHOWKHUN_API_BASE_URL: string
    }
  }
}

// This export makes the file a module
export {}
