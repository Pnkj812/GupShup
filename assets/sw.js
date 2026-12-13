const STATIC_CACHE = 'gupshup-static-v2';

self.addEventListener('install', e => {
  self.skipWaiting();
  e.waitUntil(caches.open(STATIC_CACHE).then(cache => {
    return cache.addAll([
      '/favicon.ico',
      '/icon.png',
      '/javascript/chat.js',
      '/javascript/peer.js',
      '/javascript/stream.js',
      '/javascript/viewer.js',
      '/font/v.eot',
      '/font/v.svg',
      '/font/v.ttf',
      '/font/v.woff',
      '/font/v.woff2',
      '/stylesheets/main.css',
      '/stylesheets/fonts.css',
      '/stylesheets/bulma/css/bulma.min.css'
    ])
  }))
});

self.addEventListener('activate', e => {
  e.waitUntil(
    caches.keys()
      .then(keys => Promise.all(keys
        .filter(key => key !== STATIC_CACHE)
        .map(key => caches.delete(key))))
      .then(() => self.clients.claim())
  );
});

self.addEventListener('fetch', (e) => {
  console.log(e.request.url);
  e.respondWith(
    caches.match(e.request).then((response) => response || fetch(e.request)),
  );
});
