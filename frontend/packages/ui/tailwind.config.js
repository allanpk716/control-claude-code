/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{js,ts,jsx,tsx}'],
  corePlugins: {
    preflight: false, // Host app provides base styles
  },
  theme: {
    extend: {
      colors: {
        'ccc-primary': 'var(--ccc-primary-color)',
        'ccc-bg': 'var(--ccc-bg-primary)',
        'ccc-text': 'var(--ccc-text-primary)',
      },
    },
  },
  plugins: [],
}
