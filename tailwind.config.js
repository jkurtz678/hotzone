/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        'hotzone-red': '#FF4444',
        'hotzone-orange': '#FF6B35',
        'hotzone-gold': '#D4AF37',
        'hotzone-teal': '#4ECDC4',
        'hotzone-dark': '#0A0A0A',
      },
    },
  },
  plugins: [],
}
