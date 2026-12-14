// GupShup is a real-time application and must not run stale signalling code.
// Previous versions used cache-first for peer.js and also attempted to cache
// missing icon files, which could prevent a new service worker from installing.
self.addEventListener('install', () => {
  self.skipWaiting();
});

self.addEventListener('activate', e => {
  e.waitUntil(
    caches.keys()
      .then(keys => Promise.all(keys.map(key => caches.delete(key))))
      .then(() => self.clients.claim())
  );
});

// No fetch handler on purpose: signalling JavaScript always comes from the
// network so every participant runs the same deployed version.
