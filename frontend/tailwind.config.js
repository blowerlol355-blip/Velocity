/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        trueblack: '#0A0A0A',
        surface: '#171717',
        primary: '#00ADD8',
        success: '#10B981',
        warning: '#F59E0B',
        textmain: '#FAFAFA',
        textsecondary: '#A3A3A3',
        borderline: '#262626',
      }
    },
  },
  plugins: [],
}
