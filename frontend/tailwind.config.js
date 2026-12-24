/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,ts,svelte}'],
  theme: {
    extend: {
      colors: {
        // palet mengacu tampilan AdminLTE
        sidebar: { DEFAULT: '#343a40', hover: '#494e53', active: '#007bff' },
        primary: { DEFAULT: '#007bff', dark: '#0069d9' },
        page: '#f4f6f9'
      }
    }
  },
  plugins: []
};
