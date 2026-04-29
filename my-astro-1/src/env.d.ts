/// <reference types="astro/client" />

// Tailwind CSS v4
declare module '*.css' {
  const content: string;
  export default content;
}

interface ImportMetaEnv {
  readonly PUBLIC_API_URL: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

