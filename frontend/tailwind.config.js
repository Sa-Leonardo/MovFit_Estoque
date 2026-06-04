export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#09090B',
        panel: '#141416',
        line: '#27272A',
        accent: '#E11D48',
        brand: '#E11D48',
      },
      boxShadow: {
        soft: '0 18px 50px rgba(0,0,0,.28)',
      },
    },
  },
  plugins: [],
};
