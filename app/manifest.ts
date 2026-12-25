import type { MetadataRoute } from 'next';

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: 'Menoria — Find Your Next Home in Ethiopia',
    short_name: 'Menoria',
    description:
      'Ethiopia’s trusted real estate marketplace. Browse houses, apartments, villas and land with a licensed Menoria broker.',
    start_url: '/',
    display: 'standalone',
    background_color: '#faf7f0',
    theme_color: '#19573a',
    icons: [
      {
        src: '/icon.svg',
        sizes: 'any',
        type: 'image/svg+xml',
      },
    ],
  };
}
