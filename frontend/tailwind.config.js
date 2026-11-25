module.exports = {
  content: ["./templates/**/*.html", "./frontend/src/**/*.js"],
  darkMode: "class",
  theme: {
    extend: {
      fontFamily: { sans: ['"Plus Jakarta Sans"', "sans-serif"] },
      colors: {
        brand: {
          primary: "#4F46E5",
          secondary: "#0D9488",
          dark: "#0F172A"
        }
      }
    }
  },
  plugins: [require("@tailwindcss/typography")]
};
