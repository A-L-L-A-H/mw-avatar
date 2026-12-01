import firebaseRulesPlugin from '@firebase/eslint-plugin-security-rules'

export default [
  {
    ignores: [
      '**/node_modules/**',
      '**/dist/**',
      '**/.next/**',
      'apps/**',
      'packages/**',
    ],
  },
  firebaseRulesPlugin.configs['flat/recommended'],
]
