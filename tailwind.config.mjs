/** @type {import('tailwindcss').Config} */
export default {
  // Ini adalah saklar untuk mengaktifkan Dark Mode manual
  darkMode: 'class', 
  
  // Memberitahu Tailwind di mana mencari class-class CSS kita
  content: ['./src/**/*.{astro,html,js,jsx,md,mdx,svelte,ts,tsx,vue}'],
  
  theme: {
    extend: {},
  },
  plugins: [],
}