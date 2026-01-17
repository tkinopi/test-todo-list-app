/** @type {import('next').NextConfig} */
const nextConfig = {
  webpack: (config) => {
    // .js imports in generated proto files should resolve to .ts files
    config.resolve.extensionAlias = {
      ".js": [".ts", ".tsx", ".js", ".jsx"],
    };
    return config;
  },
};

module.exports = nextConfig;
