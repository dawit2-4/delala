/** @type {import('next').NextConfig} */
const nextConfig = {
  eslint: {
    ignoreDuringBuilds: true,
  },
  images: {
    // Property media URLs come from the API and can point at hosts we do not
    // control (Cloudinary, demo/stock URLs, or a local backend), so image
    // optimization is disabled: next/image renders the remote URL as-is
    // instead of failing on an unlisted host.
    unoptimized: true,
    // If `unoptimized` is ever turned off, these are the remote hosts the
    // app is expected to load property images from. Keep this list in sync
    // with wherever media is actually hosted.
    remotePatterns: [
      { protocol: 'https', hostname: 'res.cloudinary.com' },
      { protocol: 'https', hostname: 'images.unsplash.com' },
      // Local backend-served media during development.
      { protocol: 'http', hostname: 'localhost', port: '8080' },
      { protocol: 'http', hostname: '127.0.0.1', port: '8080' },
    ],
  },
  // Note: `output: 'standalone'` is intentionally not set. The Docker image
  // (Dockerfile.frontend) runs the regular `npm start`, which works the same
  // locally and in the container; standalone would only shrink the image.
};

module.exports = nextConfig;
