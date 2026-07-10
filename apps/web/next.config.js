/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // Allow importing the shared TS package directly from the monorepo.
  transpilePackages: ["@date-planner/shared"],
};

module.exports = nextConfig;
