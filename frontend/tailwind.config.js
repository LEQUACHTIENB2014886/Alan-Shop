/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50: '#fef3f0',
          100: '#fde4dc',
          200: '#fbc9ba',
          300: '#f7a28a',
          400: '#ef6f4e',
          500: '#e0553f',
          600: '#b8321f',
          700: '#972617',
          800: '#7d2217',
          900: '#672018',
        },
        gold: {
          400: '#f0c862',
          500: '#e9b949',
          600: '#d19c26',
        },
        cream: {
          50: '#fcfaf5',
          100: '#faf7f0',
          200: '#f1eadb',
          300: '#e6dfcd',
        },
      },
      fontFamily: {
        sans: ['"Be Vietnam Pro"', '"Noto Sans TC"', 'system-ui', '-apple-system', 'sans-serif'],
      },
    },
  },
  plugins: [],
}
