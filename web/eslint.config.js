// ESLint: JavaScript ve React kuralları (npm run lint)
import js from '@eslint/js';
import react from '@eslint-react/eslint-plugin';
import hooks from 'eslint-plugin-react-hooks';
import a11y from 'eslint-plugin-jsx-a11y-x';
import globals from 'globals';

export default [
  { ignores: ['dist/', 'node_modules/'] },
  js.configs.recommended,
  {
    files: ['src/**/*.{js,jsx}'],
    ...react.configs.recommended,
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      parserOptions: { ecmaFeatures: { jsx: true } },
      globals: globals.browser,
    },
  },
  { files: ['src/**/*.{js,jsx}'], ...hooks.configs.flat['recommended-latest'] },
  { files: ['src/**/*.{js,jsx}'], ...a11y.configs.strict },
  {
    files: ['src/**/*.{js,jsx}'],
    rules: {
      'no-unused-vars': ['error', { varsIgnorePattern: '^_', argsIgnorePattern: '^_', caughtErrors: 'none' }],
      eqeqeq: ['error', 'smart'],
      'prefer-const': 'error',
      'no-var': 'error',
      'object-shorthand': 'error',
      'no-console': 'error',
      // aynı kurallar resmi react-hooks eklentisinde de var: iki kez raporlanmasın
      '@eslint-react/exhaustive-deps': 'off',
      '@eslint-react/rules-of-hooks': 'off',
      '@eslint-react/set-state-in-effect': 'off',
    },
  },
  { files: ['api/**/*.js'], languageOptions: { globals: globals.node } },
  { files: ['public/yonetim/*.js'], languageOptions: { sourceType: 'script', globals: globals.browser } },
  {
    files: ['vite.config.js', 'eslint.config.js'],
    languageOptions: { globals: globals.node },
  },
];
