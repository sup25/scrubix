import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  async rewrites() {
    const BACKEND_URL =
      process.env.BACKEND_API_URL || "https://scrubix-server.fly.dev";

    return [
      {
        source: "/api/:path*",
        destination: `${BACKEND_URL}/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
