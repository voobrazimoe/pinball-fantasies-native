// Draws the engine's frames: with WebGL, which also gives the CRT profiles of
// the apps (crt.glsl is trilogy/crt/shader.glsl), else on a plain canvas.
'use strict';
function makeScreen(canvas, redraw) {
  const gl = canvas.getContext('webgl', {alpha: false, antialias: false, depth: false, stencil: false});
  if (!gl) {
    const context = canvas.getContext('2d', {alpha: false});
    let image, of;
    return {
      crt: false, ready: Promise.resolve(), resize() {},
      show(pixels, w, h) {
        if (of !== pixels) { of = pixels; image = new ImageData(new Uint8ClampedArray(pixels.buffer), w, h); }
        if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
        context.putImageData(image, 0, 0);
      },
    };
  }

  const VERTEX = `attribute vec2 aPosition; varying vec2 vTexCoord;
    void main() { vTexCoord = vec2(aPosition.x, 1.0 - aPosition.y); gl_Position = vec4(aPosition * 2.0 - 1.0, 0.0, 1.0); }`;
  const PLAIN = `precision mediump float; varying vec2 vTexCoord; uniform sampler2D uTexture;
    void main() { gl_FragColor = vec4(texture2D(uTexture, vTexCoord).rgb, 1.0); }`;
  let crtSource, plain, crt, size;
  function program(fragment) {
    const p = gl.createProgram();
    for (const [type, text] of [[gl.VERTEX_SHADER, VERTEX], [gl.FRAGMENT_SHADER, fragment]]) {
      const shader = gl.createShader(type);
      gl.shaderSource(shader, text);
      gl.compileShader(shader);
      gl.attachShader(p, shader);
    }
    gl.bindAttribLocation(p, 0, 'aPosition');
    gl.linkProgram(p);
    if (!gl.getProgramParameter(p, gl.LINK_STATUS)) {
      if (!gl.isContextLost()) console.warn('shader', gl.getProgramInfoLog(p));
      return null;
    }
    const at = {};
    for (const name of ['uSource', 'uMode', 'uStrength']) at[name] = gl.getUniformLocation(p, name);
    return {p, at};
  }
  function setUp() {
    plain = program(PLAIN);
    crt = crtSource ? program(crtSource) : null;
    size = '';
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
    gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
    for (const filter of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, filter, gl.NEAREST);
    for (const wrap of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, wrap, gl.CLAMP_TO_EDGE);
  }
  // A phone may take the context away while the page is in the background.
  canvas.addEventListener('webglcontextlost', e => e.preventDefault());
  canvas.addEventListener('webglcontextrestored', () => { setUp(); redraw(); });

  // Scanlines fade in as each line gets more than one row and out where the
  // pattern would alias, as crt.ScanlineStrength does.
  function strength(lines, rows) {
    const scale = rows / lines, x = Math.max(0, Math.min(1, (scale - 1.05) / 1.25)), footprint = Math.PI / scale;
    return x * x * (3 - 2 * x) * Math.max(0, Math.sin(footprint) / footprint);
  }
  const screen = {
    crt: false,
    resize(width, height) { // in CSS pixels; the canvas gets the display's own
      const w = Math.max(1, Math.round(width * devicePixelRatio)), h = Math.max(1, Math.round(height * devicePixelRatio));
      if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
    },
    show(pixels, w, h, profile) {
      if (gl.isContextLost()) return;
      if (size !== w + 'x' + h) {
        size = w + 'x' + h;
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, pixels);
      } else gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, pixels);
      const use = profile && crt || plain;
      gl.viewport(0, 0, canvas.width, canvas.height);
      gl.useProgram(use.p);
      if (use === crt) {
        gl.uniform2f(crt.at.uSource, w, h);
        gl.uniform1i(crt.at.uMode, profile);
        gl.uniform1f(crt.at.uStrength, strength(h, canvas.height));
      }
      gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
    },
  };
  screen.ready = fetch('crt.glsl').then(r => r.ok ? r.text() : null).catch(() => null).then(text => {
    crtSource = text;
    setUp();
    screen.crt = !!crt;
  });
  return screen;
}
