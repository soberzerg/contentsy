/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: {
          50: '#f0f9fa',
          100: '#d0f0f4',
          200: '#a1e0e9',
          300: '#6bcad6',
          400: '#35bdc5',
          500: '#2aa3ab',
          600: '#22838a',
          700: '#1e6a70',
          800: '#1d555a',
          900: '#1c474c',
        },
      },
    },
  },
  plugins: [],
};
