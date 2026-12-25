// Keeps the page's own files for playing without a network. The build puts the
// version and the list of files in, so every build is stored as a whole.
'use strict';
const VERSION = '843595a122bf9dc9', FILES = ['./', 'audio-worklet.js', 'crt.glsl', 'files.js', 'font.js', 'host.js', 'icon-256.png', 'icon-512.png', 'manifest.webmanifest', 'pad.js', 'pinball.wasm', 'screen.js', 'style.css', 'wasm_exec.js', ];
const CACHE = 'pinball-fantasies-' + VERSION;
addEventListener('install', e => e.waitUntil(
  caches.open(CACHE).then(cache => cache.addAll(FILES.map(f => new Request(f, {cache: 'reload'}))))));
addEventListener('activate', e => e.waitUntil(caches.keys()
  .then(names => Promise.all(names.filter(n => n.startsWith('pinball-fantasies-') && n !== CACHE).map(n => caches.delete(n))))
  .then(() => clients.claim())));
addEventListener('message', e => { if (e.data === 'activate') skipWaiting(); });
addEventListener('fetch', e => {
  if (e.request.method !== 'GET' || new URL(e.request.url).origin !== location.origin) return;
  e.respondWith(caches.open(CACHE).then(cache => cache.match(e.request, {ignoreSearch: true})).then(hit => hit || fetch(e.request)));
});
