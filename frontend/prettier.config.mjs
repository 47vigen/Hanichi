/** @type {import('prettier').Config} */
export default {
  printWidth: 110,
  singleQuote: true,
  bracketSpacing: false,
  trailingComma: 'none',
  plugins: ['@ianvs/prettier-plugin-sort-imports'],
  importOrder: [
    '<BUILTIN_MODULES>',
    '<THIRD_PARTY_MODULES>',
    '',
    '^@(API|Layouts|Login|Home|Error)/',
    '',
    '^@(components|hooks|utils|libs|constants|assets)/',
    '',
    '^[.]'
  ]
};
