import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";
import unicorn from "eslint-plugin-unicorn";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  {
    plugins: { unicorn },
    rules: {
      "no-console": "warn",
      "unicorn/filename-case": [
        "error",
        {
          cases: { pascalCase: true, camelCase: true },
          // Next.js App Router reserved filenames are always lowercase.
          ignore: [
            /^page\.tsx?$/,
            /^layout\.tsx?$/,
            /^loading\.tsx?$/,
            /^error\.tsx?$/,
            /^not-found\.tsx?$/,
            /^route\.tsx?$/,
            /^middleware\.tsx?$/,
            /^global-error\.tsx?$/,
          ],
        },
      ],
    },
  },
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    ".next/**",
    "out/**",
    "build/**",
    "next-env.d.ts",
  ]),
]);

export default eslintConfig;
