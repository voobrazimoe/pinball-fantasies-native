// The game's file system: ordinary paths kept in memory, answered at once, in
// the form Go's WebAssembly runtime expects of Node's fs module. What lies
// below a kept folder is also written to IndexedDB, in this browser only.
'use strict';
(() => {
  const DIR = 0o040000, FILE = 0o100000;
  let nextFd = 10, nextIno = 1;
  const nodes = new Map([['/', dir()], ['/tmp', dir()]]);
  const open = new Map();
  function dir() { return {dir: true, ino: nextIno++, mtime: Date.now()}; }
  function file() { return {data: new Uint8Array(0), size: 0, ino: nextIno++, mtime: Date.now()}; }

  function clean(path) {
    const out = [];
    for (const part of String(path).split('/')) {
      if (part === '..') out.pop();
      else if (part && part !== '.') out.push(part);
    }
    return '/' + out.join('/');
  }
  const parent = path => clean(path + '/..');
  function fail(code) { const e = new Error(code); e.code = code; return e; }
  function get(path) {
    const node = nodes.get(clean(path));
    if (!node) throw fail('ENOENT');
    return node;
  }
  function children(path) {
    const prefix = path === '/' ? '/' : path + '/';
    return [...nodes.keys()].filter(p => p !== '/' && p.startsWith(prefix) && !p.slice(prefix.length).includes('/'))
      .map(p => p.slice(prefix.length));
  }
  function place(path) {
    const up = nodes.get(parent(path));
    if (!up) throw fail('ENOENT');
    if (!up.dir) throw fail('ENOTDIR');
  }
  function resize(node, size) {
    if (size > node.data.length) {
      const grown = new Uint8Array(Math.max(size, node.data.length * 2));
      grown.set(node.data.subarray(0, node.size));
      node.data = grown;
    } else if (size < node.size) node.data.fill(0, size, node.size);
    node.size = size;
    node.mtime = Date.now();
  }
  function stat(node) {
    const ms = node.mtime;
    return {
      dev: 1, ino: node.ino, mode: node.dir ? DIR | 0o700 : FILE | 0o600, nlink: 1, uid: 0, gid: 0, rdev: 0,
      size: node.dir ? 0 : node.size, blksize: 4096, blocks: Math.ceil((node.size || 0) / 512),
      atimeMs: ms, mtimeMs: ms, ctimeMs: ms, isDirectory: () => !!node.dir,
    };
  }
  function handle(fd) {
    const h = open.get(fd);
    if (!h) throw fail('EBADF');
    return h;
  }

  const C = {O_RDONLY: 0, O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536};
  let line = '';
  const text = new TextDecoder();
  const calls = {
    open(path, flags) {
      path = clean(path);
      let node = nodes.get(path);
      if (node && (flags & C.O_CREAT) && (flags & C.O_EXCL)) throw fail('EEXIST');
      if (!node) {
        if (!(flags & C.O_CREAT)) throw fail('ENOENT');
        place(path);
        nodes.set(path, node = file());
        changed(path);
      }
      if (node.dir && (flags & 3)) throw fail('EISDIR');
      if (!node.dir && (flags & C.O_DIRECTORY)) throw fail('ENOTDIR');
      if (!node.dir && (flags & C.O_TRUNC)) { resize(node, 0); changed(path); }
      open.set(nextFd, {path, node, at: 0, append: !!(flags & C.O_APPEND)});
      return nextFd++;
    },
    close(fd) { handle(fd); open.delete(fd); },
    read(fd, buffer, offset, length, position) {
      const h = handle(fd);
      if (h.node.dir) throw fail('EISDIR');
      const from = position === null ? h.at : position;
      const n = Math.max(0, Math.min(length, h.node.size - from));
      buffer.set(h.node.data.subarray(from, from + n), offset);
      if (position === null) h.at += n;
      return n;
    },
    write(fd, buffer, offset, length, position) {
      if (fd === 1 || fd === 2) {
        line += text.decode(buffer.subarray(offset, offset + length));
        const end = line.lastIndexOf('\n');
        if (end >= 0) { console.log(line.slice(0, end)); line = line.slice(end + 1); }
        return length;
      }
      const h = handle(fd);
      const to = position !== null ? position : h.append ? h.node.size : h.at;
      if (to + length > h.node.size) resize(h.node, to + length);
      h.node.data.set(buffer.subarray(offset, offset + length), to);
      h.node.mtime = Date.now();
      if (position === null) h.at = to + length;
      changed(h.path);
      return length;
    },
    fstat(fd) { return stat(handle(fd).node); },
    stat(path) { return stat(get(path)); },
    lstat(path) { return stat(get(path)); },
    ftruncate(fd, size) { const h = handle(fd); resize(h.node, size); changed(h.path); },
    truncate(path, size) { resize(get(path), size); changed(clean(path)); },
    mkdir(path) {
      path = clean(path);
      if (nodes.has(path)) throw fail('EEXIST');
      place(path);
      nodes.set(path, dir());
    },
    readdir(path) {
      if (!get(path).dir) throw fail('ENOTDIR');
      return children(clean(path));
    },
    rename(from, to) {
      from = clean(from); to = clean(to);
      const node = get(from), old = nodes.get(to);
      if (from === to) return;
      place(to);
      if (old && old.dir && (!node.dir || children(to).length)) throw fail(node.dir ? 'ENOTEMPTY' : 'EISDIR');
      if (old && !old.dir && node.dir) throw fail('ENOTDIR');
      for (const path of [...nodes.keys()]) if (path === from || path.startsWith(from + '/')) {
        const moved = to + path.slice(from.length);
        nodes.set(moved, nodes.get(path));
        nodes.delete(path);
        changed(path); changed(moved);
      }
    },
    unlink(path) {
      if (get(path).dir) throw fail('EISDIR');
      nodes.delete(clean(path));
      changed(clean(path));
    },
    rmdir(path) {
      if (!get(path).dir) throw fail('ENOTDIR');
      if (children(clean(path)).length) throw fail('ENOTEMPTY');
      nodes.delete(clean(path));
    },
    utimes(path, atime, mtime) { get(path).mtime = mtime * 1000; },
    fsync() {}, chmod(path) { get(path); }, fchmod() {}, chown() {}, fchown() {}, lchown() {},
    readlink(path) { get(path); throw fail('EINVAL'); },
    symlink() { throw fail('ENOSYS'); }, link() { throw fail('ENOSYS'); },
  };
  const fs = {constants: C};
  for (const [name, call] of Object.entries(calls)) fs[name] = (...args) => {
    const done = args.pop();
    let result;
    try { result = call(...args); } catch (e) {
      if (!e.code) throw e;
      return done(e);
    }
    done(null, result);
  };
  globalThis.fs = fs;
  globalThis.path = {resolve: (...parts) => clean(parts.reduce((a, b) => b.startsWith('/') ? b : a + '/' + b, '/'))};
  globalThis.process = {
    getuid: () => 0, getgid: () => 0, geteuid: () => 0, getegid: () => 0, getgroups: () => [],
    pid: 1, ppid: 0, umask: () => 0, cwd: () => '/', chdir() { throw fail('ENOSYS'); },
  };

  // What outlives the page.
  const kept = ['/data/', '/state/'];
  const dirty = new Set();
  let db, timer, saving = Promise.resolve();
  function changed(path) {
    if (!kept.some(k => path.startsWith(k))) return;
    dirty.add(path);
    if (!timer) timer = setTimeout(() => files.save().catch(e => console.warn('save', e)), 300);
  }
  const request = r => new Promise((ok, no) => { r.onsuccess = () => ok(r.result); r.onerror = () => no(r.error); });
  const files = globalThis.files = {
    // restore brings back what earlier visits kept.
    async restore() {
      for (const k of kept) nodes.set(clean(k), dir());
      const opening = indexedDB.open('pinball-fantasies', 1);
      opening.onupgradeneeded = () => opening.result.createObjectStore('files');
      db = await request(opening);
      const store = db.transaction('files').objectStore('files');
      const [names, contents] = await Promise.all([request(store.getAllKeys()), request(store.getAll())]);
      names.forEach((name, i) => files.put(name, contents[i]));
      dirty.clear();
    },
    // save writes what changed, in one transaction.
    save() {
      clearTimeout(timer); timer = 0;
      if (!db || !dirty.size) return saving;
      const paths = [...dirty];
      dirty.clear();
      const transaction = db.transaction('files', 'readwrite'), store = transaction.objectStore('files');
      for (const path of paths) {
        const node = nodes.get(path);
        if (node && !node.dir) store.put(node.data.slice(0, node.size), path);
        else store.delete(path);
      }
      return saving = new Promise((ok, no) => {
        transaction.oncomplete = () => ok();
        transaction.onabort = () => { paths.forEach(p => dirty.add(p)); no(transaction.error); };
      });
    },
    put(path, data) {
      path = clean(path);
      for (let up = parent(path), missing = []; ; up = parent(up)) {
        if (nodes.has(up)) { missing.reverse().forEach(p => nodes.set(p, dir())); break; }
        missing.push(up);
      }
      const node = file();
      node.data = data; node.size = data.length;
      nodes.set(path, node);
      changed(path);
    },
    remove(path) {
      path = clean(path);
      for (const p of [...nodes.keys()]) if (p === path || p.startsWith(path + '/')) { nodes.delete(p); changed(p); }
    },
  };
})();
