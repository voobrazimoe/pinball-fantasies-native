// The page around the engine: clock, picture, sound and touch controls. The
// game itself, its rules and its timing, is the same Go code as in the apps.
'use strict';
(() => {
  const $ = id => document.getElementById(id);
  const [STARTUP, SELECTOR, SELECTOR_TEXT, OPTIONS, ATTRACT, PLAYING, PAUSED, QUESTION, , INITIALS, , QUIT] = Array(13).keys();
  const LEFT = 0, RIGHT = 1, SPRING = 2, TILT = 3;
  const KEY = {esc: 1, enter: 28, space: 57, up: 72, down: 80, y: 21, n: 49, p: 25, m: 50, f1: 59, any: 127};
  const LETTERS = 'QWERTYUIOPASDFGHJKLZXCVBNM';
  const MAKES = [16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 30, 31, 32, 33, 34, 35, 36, 37, 38, 44, 45, 46, 47, 48, 49, 50];

  // ---- Text in the game's 8x8 alphabet ----
  const SPECIAL = {'↑': 0x18, '↓': 0x19, '→': 0x1a, '←': 0x1b, '▲': 0x1e, '▼': 0x1f, '−': 45, '’': 39};
  function draw(element, text, size, width) {
    const label = text;
    text = text.toUpperCase(); // the alphabet has no small letters
    const columns = width ? Math.max(1, Math.floor(width / (8 * size))) : Infinity;
    const lines = [''];
    for (const word of text.split(' ')) {
      const last = lines[lines.length - 1];
      if (last && last.length + 1 + word.length > columns) lines.push(word);
      else lines[lines.length - 1] = last ? last + ' ' + word : word;
    }
    const canvas = document.createElement('canvas');
    canvas.className = 'glyphs';
    canvas.width = 8 * Math.max(...lines.map(l => l.length));
    canvas.height = 11 * lines.length - 3;
    canvas.style.width = canvas.width * size + 'px';
    canvas.style.height = canvas.height * size + 'px';
    const g = canvas.getContext('2d');
    g.fillStyle = getComputedStyle(element).color;
    lines.forEach((line, row) => [...line].forEach((char, column) => {
      const at = (SPECIAL[char] || char.charCodeAt(0)) * 16;
      for (let y = 0; y < 8; y++) {
        const bits = parseInt(FONT.substr(at + y * 2, 2), 16) || 0;
        for (let x = 0; x < 8; x++) if (bits & 128 >> x) g.fillRect(column * 8 + x, row * 11 + y, 1, 1);
      }
    }));
    canvas.setAttribute('aria-hidden', 'true');
    element.replaceChildren(canvas);
    element.setAttribute('aria-label', label);
  }
  function write(element, text) {
    element.dataset.text = text;
    draw(element, text, +element.dataset.size, element.tagName === 'P' ? element.clientWidth : 0);
  }
  function button(label, press, primary, size = 2) {
    const b = document.createElement('button');
    if (primary) b.className = 'primary';
    b.dataset.label = label;
    b.addEventListener('click', press);
    b.fit = () => {
      let s = size;
      const room = b.clientWidth - 12, longest = Math.max(...label.split(' ').map(w => w.length));
      while (s > 1 && longest * 8 * s > room) s--;
      draw(b, label, s, room);
    };
    return b;
  }
  const writeAll = () => document.querySelectorAll('[data-text]').forEach(e => write(e, e.dataset.text));

  // ---- Engine calls ----
  let pinball; // the engine's calls, set when it has started
  const engineReady = new Promise(ok => { window.pinballLoaded = () => { pinball = window.pinball; ok(); }; });
  function call(name, ...args) {
    const result = pinball[name](...args);
    if (result instanceof Error) throw result;
    return result;
  }
  const now = () => performance.now();

  // ---- Sound ----
  let audio, speaker, soundReport = {gaps: 0, low: 0, queued: 0};
  async function startAudio() {
    // Without this an iPhone plays web audio as an effect: the ring switch mutes it.
    if (navigator.audioSession) navigator.audioSession.type = 'playback';
    if (!audio) {
      audio = new AudioContext({latencyHint: 'interactive', sampleRate: 48000});
      const resumed = audio.resume(); // inside the tap, before anything is awaited
      await audio.audioWorklet.addModule('audio-worklet.js');
      speaker = new AudioWorkletNode(audio, 'pinball', {numberOfInputs: 0, outputChannelCount: [2]});
      speaker.port.onmessage = e => { soundReport = e.data; };
      speaker.connect(audio.destination);
      await Promise.race([resumed, new Promise(ok => setTimeout(ok, 500))]);
    } else if (audio.state !== 'running') audio.resume().catch(() => {});
  }
  function hear(pcm) {
    if (!speaker || audio.state !== 'running') return;
    const block = pcm.slice().buffer;
    speaker.port.postMessage(block, [block]);
  }

  // ---- Start page ----
  const FULL = '/data/full', full = () => call('ready', FULL);
  function startPage(message = '') {
    running = false;
    $('game').hidden = true;
    $('start').hidden = false;
    const have = full();
    write($('help'), have ? 'Your copy of the game is imported.'
      : 'Play the official 10-minute Party Land demo, or import your own copy: the DOS game files, a zip with them or the GOG installer.');
    const choices = have
      ? [button('Play', () => play(false), true), button('Remove my copy', removeCopy)]
      : [button('Play 10-minute demo', () => play(true), true), button('Import my copy', () => $('picker').click())];
    $('choices').replaceChildren(...choices);
    choices.forEach(b => b.fit());
    writeAll();
    write($('message'), message);
  }
  function busy(text) {
    $('choices').querySelectorAll('button').forEach(b => { b.disabled = true; });
    write($('message'), text);
    return new Promise(ok => setTimeout(ok, 50)); // let the page show it
  }
  let removing = 0;
  async function removeCopy() {
    if (now() - removing > 4000) {
      removing = now();
      write($('message'), 'Press again to remove the game files from this browser. Scores stay.');
      return;
    }
    files.remove(FULL);
    await files.save();
    startPage();
  }
  $('picker').addEventListener('change', async e => {
    const chosen = [...e.target.files];
    if (!chosen.length) return;
    let message = '';
    try {
      await busy('Importing...');
      files.remove('/tmp/chosen');
      for (const f of chosen) files.put('/tmp/chosen/' + f.name.replaceAll('/', '_'), new Uint8Array(await f.arrayBuffer()));
      call('import', '/tmp/chosen', FULL);
      await files.save();
      if (navigator.storage && navigator.storage.persist) navigator.storage.persist().catch(() => {});
    } catch (error) {
      console.warn(error);
      message = 'Import failed: ' + error.message;
    }
    files.remove('/tmp/chosen');
    e.target.value = '';
    startPage(message);
  });
  async function play(isDemo) {
    try {
      const sound = startAudio();
      await busy('Starting...');
      await sound.catch(error => console.warn('sound', error));
      demo = isDemo;
      const data = demo ? call('demo') : FULL;
      if (speaker) speaker.port.postMessage('clear');
      call('load', data, demo ? '/state/demo' : '/state/full', now(), hear);
      $('start').hidden = true;
      $('game').hidden = false;
      state.mode = -1; tick = -1; shown = ''; menuOpen = false;
      running = true;
      layout();
      resume();
      requestAnimationFrame(loop);
    } catch (error) {
      console.warn(error);
      startPage('Could not start: ' + error.message);
    }
  }

  // ---- Clock and picture ----
  let running = false, suspended = false, demo = false, tick = -1, turned = true;
  let image, imageOf, source = {w: 320, h: 609};
  const context = $('screen').getContext('2d', {alpha: false});
  const state = {mode: -1, table: 0, plunger: false, done: false};
  function readState() {
    const s = call('state'), low = s % 4096;
    const mode = low >> 4 & 15, plunger = !!(low & 4);
    const same = mode === state.mode && plunger === state.plunger && (low >> 8) === state.table;
    if (mode === ATTRACT && state.mode !== ATTRACT) players = 1;
    state.mode = mode; state.table = low >> 8; state.plunger = plunger; state.done = !!(low & 2);
    if (!same) modeChanged();
    return Math.floor(s / 4096);
  }
  function loop() {
    if (!running) return;
    requestAnimationFrame(loop);
    if (suspended) return;
    const start = now();
    try {
      call('advance', start);
      const at = readState();
      if (state.done || state.mode === QUIT) return leave();
      if (at !== tick || turned) { tick = at; turned = false; present(); }
    } catch (error) {
      console.warn(error);
      running = false;
      return startPage('The game stopped: ' + error.message);
    }
    measure(start, now());
  }
  function present() {
    const size = call('frame'), w = size >> 16, h = size & 65535;
    if (imageOf !== pinball.pixels) {
      imageOf = pinball.pixels;
      image = new ImageData(new Uint8ClampedArray(imageOf.buffer), w, h);
    }
    if (source.w !== w || source.h !== h || $('screen').width !== w || $('screen').height !== h) {
      $('screen').width = w; $('screen').height = h;
      source = {w, h};
      layout();
    }
    context.putImageData(image, 0, 0);
  }
  async function leave() {
    running = false;
    try { call('close'); } catch (error) { console.warn(error); }
    if (speaker) speaker.port.postMessage('clear');
    await files.save().catch(error => console.warn(error));
    startPage();
  }
  // The system may end a page in the background without a word, so the game in
  // progress is kept each time the page is hidden, and comes back paused.
  function suspend() {
    if (!running || suspended) return;
    suspended = true;
    clearTouches();
    try { call('suspend'); } catch (error) { console.warn(error); }
    if (audio) audio.suspend().catch(() => {});
    files.save().catch(error => console.warn(error));
  }
  function resume() {
    if (!running || document.hidden) return;
    if (speaker) speaker.port.postMessage('clear');
    startAudio();
    if (suspended) call('resume', now());
    suspended = false;
  }
  document.addEventListener('visibilitychange', () => document.hidden ? suspend() : resume());
  addEventListener('pagehide', suspend);
  addEventListener('pageshow', resume);

  // ---- Measurements ----
  let samples = [], statsAt = 0;
  function measure(start, end) {
    if ($('stats').hidden) return;
    samples.push({start, cost: end - start});
    if (start - statsAt < 1000) return;
    const gaps = samples.slice(1).map((s, i) => s.start - samples[i].start).sort((a, b) => a - b);
    const costs = samples.map(s => s.cost).sort((a, b) => a - b), sum = a => a.reduce((x, y) => x + y, 0);
    if (gaps.length) $('stats').textContent =
      `picture ${(1000 / (sum(gaps) / gaps.length)).toFixed(0)}/s, worst wait ${gaps.at(-1).toFixed(0)} ms\n` +
      `engine  ${(sum(costs) / costs.length).toFixed(1)} ms, worst ${costs.at(-1).toFixed(1)} ms\n` +
      (audio ? `sound   ${soundReport.queued.toFixed(0)} + ${(1000 * (audio.outputLatency || audio.baseLatency || 0)).toFixed(0)} ms, ` +
        `gaps ${soundReport.gaps}\n        ${audio.sampleRate} Hz, ${audio.state}` : 'no sound');
    samples = [samples.at(-1)];
    statsAt = start;
  }

  // ---- Layout, in the proportions of the Android app ----
  let zones = {}, frame, safe;
  function insets() {
    const probe = document.createElement('div');
    probe.style.cssText = 'position:fixed;visibility:hidden;padding:env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left)';
    document.body.append(probe);
    const s = getComputedStyle(probe), v = side => parseFloat(s['padding' + side]) || 0;
    const result = {top: v('Top'), right: v('Right'), bottom: v('Bottom'), left: v('Left')};
    probe.remove();
    return result;
  }
  const rect = (left, top, right, bottom) => ({left, top, right: Math.max(left, right), bottom: Math.max(top, bottom)});
  const inside = (r, x, y) => x >= r.left && x < r.right && y >= r.top && y < r.bottom;
  function put(element, r) {
    Object.assign(element.style, {left: r.left + 'px', top: r.top + 'px', width: r.right - r.left + 'px', height: r.bottom - r.top + 'px'});
  }
  function layout() {
    if ($('game').hidden) return;
    const w = innerWidth, h = innerHeight, tall = h >= w, i = insets();
    safe = rect(i.left, i.top, w - i.right, h - i.bottom);
    call('fullTable', tall);
    turned = true;
    // The 640x240 screens have doubled lines.
    const across = source.w, down = source.w === 640 && source.h === 240 ? 480 : source.h;
    const width = safe.right - safe.left, height = h - i.top; // the table may reach below the home bar
    const scale = Math.min(width / across, height / down);
    const left = safe.left + (width - across * scale) / 2, top = i.top + (height - down * scale) / 2;
    frame = rect(left, top, left + across * scale, top + down * scale);
    put($('screen'), frame);

    const safeWidth = width, safeHeight = safe.bottom - safe.top;
    const zoneHeight = Math.min(safeHeight * .3, 160);
    const zoneWidth = tall ? Math.min(safeWidth * .46, 200)
      : Math.min(safeWidth * .4, 240, Math.max(160, frame.left - safe.left + 48));
    zones.left = rect(safe.left, safe.bottom - zoneHeight, safe.left + zoneWidth, h);
    zones.right = rect(safe.right - zoneWidth, safe.bottom - zoneHeight, safe.right, h);
    const neutral = Math.min(frame.bottom, zones.left.top - 24) - 8;
    const matrix = frame.top + (frame.bottom - frame.top) * 33 / Math.max(33, source.h);
    zones.plunger = rect(frame.right - Math.min((frame.right - frame.left) * .25, 96), matrix + 8, frame.right, neutral);
    zones.nudge = rect(frame.left + 8, frame.top + 8, zones.plunger.left - 8, neutral);
    put($('left'), zones.left); put($('right'), zones.right); put($('pull'), zones.plunger);
    const tabLeft = Math.min(frame.right - 52, safe.right - 48), tabTop = Math.min(matrix + 4, safe.bottom - 40);
    put($('tab'), rect(tabLeft, tabTop, tabLeft + 48, tabTop + 40));
    Object.assign($('stats').style, {left: frame.left + 4 + 'px', top: matrix + 6 + 'px'});
    placePanel();
  }
  addEventListener('resize', layout);
  if (window.visualViewport) visualViewport.addEventListener('resize', layout);

  // ---- Panels ----
  let players = 1, menuOpen = false, shown = '';
  function tap(code) {
    if (suspended || !running) return;
    if (code === KEY.enter) call('release');
    call('key', code);
  }
  const press = code => () => { menuOpen = false; tap(code); showPanel(); };
  function contents() {
    const stats = ['Measurements', () => { $('stats').hidden = !$('stats').hidden; samples = []; menuOpen = false; showPanel(); }];
    if (menuOpen) {
      const list = [];
      if (state.mode === PLAYING) list.push(['Pause', press(KEY.p)], ['Music', press(KEY.m)]);
      if (state.mode === ATTRACT) list.push(['Back to tables', press(KEY.esc)]);
      if (state.mode === SELECTOR || state.mode === SELECTOR_TEXT) list.push(['Exit game', press(KEY.esc)]);
      return {columns: 1, list: [...list, stats]};
    }
    switch (state.mode) {
      case STARTUP: return {columns: 1, list: [['Tap to continue', press(KEY.space)]]};
      case SELECTOR: case SELECTOR_TEXT:
        if (demo) return {columns: 1, list: [['Party Land', press(KEY.f1), true]]};
        return {columns: 2, list: ['Party Land', 'Speed Devils', 'Billion Dollar Gameshow', "Stones 'N Bones", 'Options'].map((name, i) => [name, press(KEY.f1 + i)])};
      case ATTRACT:
        if (demo) return {columns: 1, list: [['Play', press(KEY.f1), true]]};
        return {columns: 4, list: [['−', () => count(-1)], [String(players), () => count(1)], ['+', () => count(1)], ['Play', () => press(KEY.f1 + players - 1)(), true]]};
      case OPTIONS: return {columns: 2, list: [['↑', press(KEY.up)], ['↓', press(KEY.down)], ['Select', press(KEY.enter)], ['Back', press(KEY.esc)]]};
      case PAUSED: return {columns: 2, list: [['Resume', press(KEY.enter), true], ['Exit table', press(KEY.esc)]]};
      case QUESTION: return {columns: 2, list: [['Yes', press(KEY.y)], ['No', press(KEY.n)]]};
      case INITIALS: return {columns: 7, list: [...LETTERS].sort().map(c => [c, press(MAKES[LETTERS.indexOf(c)])]).concat([['*', press(KEY.space)]])};
    }
    return {columns: 1, list: []};
  }
  function count(by) { players = Math.max(1, Math.min(8, players + by)); shown = ''; showPanel(); }
  function showPanel() {
    const {columns, list} = contents(), id = JSON.stringify([columns, list.map(l => l[0])]);
    if (id === shown) return;
    shown = id;
    $('panel').hidden = !list.length;
    $('panel').style.gridTemplateColumns = `repeat(${columns}, minmax(0, 1fr))`;
    $('panel').replaceChildren(...list.map(([label, act, primary]) => button(label, act, primary)));
    write($('tab').firstElementChild, menuOpen ? '▲' : '▼');
    placePanel();
  }
  function placePanel() {
    const panel = $('panel');
    if (panel.hidden || !frame) return;
    const width = Math.min(safe.right - safe.left - 24, menuOpen ? 240 : 360);
    panel.style.width = width + 'px';
    [...panel.children].forEach(b => b.fit());
    const height = panel.offsetHeight, tab = $('tab').getBoundingClientRect();
    const left = menuOpen ? Math.max(safe.left + 8, tab.right - width) : safe.left + (safe.right - safe.left - width) / 2;
    const top = menuOpen ? tab.bottom + 4 : Math.max(safe.top, Math.min(safe.bottom, frame.bottom + height + 8) - height - 8);
    panel.style.left = left + 'px'; panel.style.top = top + 'px';
  }
  function modeChanged() {
    menuOpen = false;
    if (state.mode !== PLAYING) clearTouches();
    $('left').hidden = $('right').hidden = state.mode !== PLAYING;
    $('pull').hidden = !(state.mode === PLAYING && state.plunger);
    showPanel();
  }
  $('tab').addEventListener('click', () => { menuOpen = !menuOpen; showPanel(); });

  // ---- Touch, by the rules of the Android app ----
  const SLOP = 8, TAP_MS = 300, NUDGE_MS = 50;
  const touches = new Map(), held = [false, false, false, false], keys = new Set();
  let nudging = 0;
  function actions() {
    const next = [keys.has(LEFT), keys.has(RIGHT), keys.has(SPRING), keys.has(TILT) || !!nudging];
    for (const t of touches.values()) if (t.does === LEFT || t.does === RIGHT) next[t.does] = true;
    next.forEach((down, action) => {
      if (down === held[action]) return;
      held[action] = down;
      if (running && !suspended) call('action', action, down);
    });
  }
  const pulling = () => [...touches.values()].find(t => t.does === 'pull');
  function touchDown(id, x, y, time) {
    if (!running || suspended || state.mode !== PLAYING) return;
    if (menuOpen) { menuOpen = false; showPanel(); return; }
    const t = {x, y, time, tap: true, at: 0};
    if (inside(zones.left, x, y)) t.does = LEFT;
    else if (inside(zones.right, x, y)) t.does = RIGHT;
    else if (state.plunger && inside(zones.plunger, x, y)) { if (pulling()) return; t.does = 'maybe pull'; }
    else if (inside(zones.nudge, x, y)) t.does = 'maybe nudge';
    else return;
    touches.set(id, t);
    actions();
    if (t.does === LEFT || t.does === RIGHT) call('key', KEY.any);
  }
  function touchMove(id, x, y) {
    const t = touches.get(id);
    if (!t) return;
    const dx = x - t.x, dy = y - t.y;
    if (dx * dx + dy * dy > SLOP * SLOP) t.tap = false;
    if (t.does === 'maybe pull' && state.plunger && dy > SLOP && dy > Math.abs(dx) && !pulling()) t.does = 'pull';
    if (t.does !== 'pull') return;
    const at = Math.round(Math.max(0, Math.min(1, dy / Math.max(2 * SLOP, (safe.bottom - safe.top) * .25))) * 32);
    if (at !== t.at) { t.at = at; call('plungerTarget', at); $('pull').firstElementChild.style.height = at * 4 + 'px'; }
  }
  function touchUp(id, time) {
    const t = touches.get(id);
    if (!t) return;
    touches.delete(id);
    if (t.does === 'pull') { call('plungerFire'); $('pull').firstElementChild.style.height = 0; }
    if (t.does === 'maybe nudge' && t.tap && time - t.time <= TAP_MS) {
      clearTimeout(nudging);
      nudging = setTimeout(() => { nudging = 0; actions(); }, NUDGE_MS);
      actions();
      call('key', KEY.space);
    }
    actions();
  }
  function clearTouches() {
    if (pulling() && running && !suspended) call('plungerTarget', 0);
    touches.clear(); keys.clear();
    clearTimeout(nudging); nudging = 0;
    $('pull').firstElementChild.style.height = 0;
    actions();
    held.fill(false);
  }
  const surface = $('game'), onButton = e => e.target.closest && e.target.closest('button, #panel');
  function touch(name, act) {
    surface.addEventListener(name, e => {
      if (onButton(e)) return;
      e.preventDefault();
      for (const t of e.changedTouches) act(t.identifier, t.clientX, t.clientY, e.timeStamp);
      if (name === 'touchend' && audio && audio.state !== 'running') startAudio(); // only a tap may restart sound
    }, {passive: false});
  }
  touch('touchstart', touchDown);
  touch('touchmove', touchMove);
  touch('touchend', (id, x, y, time) => touchUp(id, time));
  surface.addEventListener('touchcancel', clearTouches);
  document.addEventListener('gesturestart', e => e.preventDefault());
  document.addEventListener('contextmenu', e => e.preventDefault());

  // ---- Keyboard, for a computer or a tablet with one ----
  const CODES = {
    ShiftLeft: LEFT, KeyZ: LEFT, ArrowLeft: LEFT, ShiftRight: RIGHT, Slash: RIGHT, ArrowRight: RIGHT, ArrowDown: SPRING, Space: TILT,
  };
  const MAKE = {Escape: 1, Enter: 28, Space: 57, ArrowUp: 72, ArrowDown: 80};
  [...LETTERS].forEach((c, i) => { MAKE['Key' + c] = MAKES[i]; });
  for (let i = 1; i <= 8; i++) MAKE['F' + i] = MAKE['Digit' + i] = 58 + i;
  addEventListener('keydown', e => {
    if (!running || suspended || e.metaKey || e.ctrlKey || e.altKey) return;
    if (!(e.code in CODES) && !(e.code in MAKE)) return;
    e.preventDefault();
    if (e.repeat) return;
    if (e.code in CODES) { keys.add(CODES[e.code]); actions(); }
    tap(MAKE[e.code] || KEY.any);
  });
  addEventListener('keyup', e => { if (e.code in CODES) { keys.delete(CODES[e.code]); actions(); } });

  // ---- Start ----
  (async () => {
    writeAll();
    write($('help'), 'Loading...');
    try {
      await files.restore().catch(error => console.warn('storage', error));
      const go = new Go();
      const bytes = fetch('pinball.wasm').then(r => { if (!r.ok) throw new Error('HTTP ' + r.status); return r.arrayBuffer(); });
      const {instance} = await WebAssembly.instantiate(await bytes, go.importObject);
      go.run(instance);
      await engineReady;
      startPage();
    } catch (error) {
      console.warn(error);
      write($('help'), 'The game could not be loaded: ' + error.message);
    }
  })();
})();
