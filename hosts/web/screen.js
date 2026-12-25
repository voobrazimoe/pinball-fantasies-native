// Draws the engine's frames: with WebGL, which also gives the CRT profiles of
// the apps (crt.glsl is trilogy/crt/shader.glsl), else on a plain canvas.
'use strict';
function makeScreen(canvas, redraw) {
  const options = {alpha: false, antialias: false, depth: false, stencil: false};
  const gl2 = canvas.getContext('webgl2', options), gl = gl2 || canvas.getContext('webgl', options);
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
  // CRT light: the look of the three profiles from a single filtered read per
  // pixel, about the work of the plain picture. One read between two lines
  // gives their mix, and the scanline is a gain on it. Unlike the shared shader
  // it mixes the colours without linearising them.
  const LIGHT = `
    #ifdef GL_FRAGMENT_PRECISION_HIGH
    precision highp float;
    #else
    precision mediump float;
    #endif
    varying vec2 vTexCoord; uniform sampler2D uTexture; uniform vec2 uSource; uniform int uMode; uniform float uStrength;
    float smooth01(float x) { x = clamp(x, 0.0, 1.0); return x * x * (3.0 - 2.0 * x); }
    float cosine(float d) { return (0.5 + 0.5 * cos(6.2831853 * min(0.5, d * 0.64))) * 1.28; }
    vec2 beams(float f, float width) {
      vec2 d = vec2(f, 1.0 - f), d2 = d * d;
      return exp(-d2 / (2.0 * width * width)) * (1.0 - d2 * d2) / (2.38 * width);
    }
    void main() {
      vec2 position = vTexCoord * uSource - 0.5, base = floor(position), f = position - base;
      float across = uMode == 1 ? mix(0.1, 0.9, smooth01(f.x)) : uMode == 2 ? smooth01(f.x) : smooth01((f.x - 0.24) / 0.52);
      vec2 even = vec2(1.0 - f.y, f.y), lines;
      if (uMode == 1) lines = vec2(cosine(f.y), cosine(1.0 - f.y));
      else if (uMode == 2) lines = beams(f.y, 0.4);
      else { float energy = 1.0 + 0.11 * cos(6.2831853 * f.y), b = smooth01(f.y) * energy; lines = vec2(energy - b, b); }
      lines = mix(even, lines, uStrength);
      vec3 c = texture2D(uTexture, (base + 0.5 + vec2(across, lines.y / (lines.x + lines.y))) / uSource).rgb;
      if (uMode == 2) { // a brighter line draws a wider beam
        float bright = max(c.r, max(c.g, c.b));
        lines = mix(even, beams(f.y, 0.28 + 0.19 * bright * bright), uStrength);
      }
      gl_FragColor = vec4(c * pow(lines.x + lines.y, 0.4545), 1.0);
    }`;
  let crtSource, light, plain, crt, passes, frames, wide;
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
  // The shared shader reads and linearises eight texels for every pixel of the
  // display, too much for an older phone. WebGL 2 does the same in two passes,
  // each source line stretched to the display's width and then the lines
  // blended, and its sRGB textures do the conversions in hardware.
  function split(source) {
    const cut = (text, from, to) => {
      if (!text || text.split(from).length !== 2) return null;
      return text.replace(from, () => to);
    };
    const main = 'void main() {';
    let across = cut(source, 'return toLinear(texture2D(uTexture, vec2((x + 0.5) / uSource.x, (y + 0.5) / uSource.y)).rgb);',
      'return texture2D(uTexture, vec2((x + 0.5) / uSource.x, (y + 0.5) / uSource.y)).rgb;');
    across = across && across.includes(main) && across.slice(0, across.indexOf(main)) + `${main}
      float x = vTexCoord.x * uSource.x - 0.5, base = floor(x);
      gl_FragColor = vec4(scanline(floor(vTexCoord.y * uSource.y), base, horizontal(x - base)), 1.0);
    }`;
    // The stretched lines lie in the texture from the bottom up.
    let down = cut(source, main, `vec3 line(float y) { return texture2D(uTexture, vec2(vTexCoord.x, 1.0 - (y + 0.5) / uSource.y)).rgb; }\n${main}`);
    down = cut(down, 'vec3 first = scanline(clamp(base.y, 0.0, uSource.y - 1.0), base.x, w);', 'vec3 first = line(clamp(base.y, 0.0, uSource.y - 1.0));');
    down = cut(down, 'vec3 second = scanline(clamp(base.y + 1.0, 0.0, uSource.y - 1.0), base.x, w);', 'vec3 second = line(clamp(base.y + 1.0, 0.0, uSource.y - 1.0));');
    down = cut(down, 'vec4 w = horizontal(f.x);', '');
    // Square roots stand in for the sRGB power curve, within a step of 255.
    down = cut(down, 'gl_FragColor = vec4(toDisplay(first * weightA + second * weightB), 1.0);', `
      vec3 c = clamp(first * weightA + second * weightB, 0.0, 1.0), r = sqrt(c), rr = sqrt(r), rrr = sqrt(rr);
      vec3 curve = 0.662002687 * r + 0.68412206 * rr - 0.323583601 * rrr - 0.022541147 * c;
      gl_FragColor = vec4(mix(12.92 * c, curve, step(vec3(0.0031309), c)), 1.0);`);
    const result = across && down ? {across: program(across), down: program(down)} : null;
    if (result && result.across && result.down) return result;
    console.warn('CRT in one pass');
    return null;
  }
  function texture(filtering = gl.NEAREST) {
    const t = {id: gl.createTexture(), size: ''};
    gl.bindTexture(gl.TEXTURE_2D, t.id);
    for (const filter of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, filter, filtering);
    for (const wrap of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, wrap, gl.CLAMP_TO_EDGE);
    return t;
  }
  function upload(t, format, pixels, w, h) {
    gl.bindTexture(gl.TEXTURE_2D, t.id);
    if (t.size !== w + 'x' + h) {
      t.size = w + 'x' + h;
      gl.texImage2D(gl.TEXTURE_2D, 0, format, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, pixels);
    } else if (pixels) gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, w, h, gl.RGBA, gl.UNSIGNED_BYTE, pixels);
  }
  function setUp() {
    plain = program(PLAIN);
    light = program(LIGHT);
    passes = gl2 && crtSource ? split(crtSource) : null;
    crt = crtSource && !passes ? program(crtSource) : null;
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
    frames = {plain: texture(), linear: texture(), soft: texture(gl.LINEAR)};
    wide = passes && {...texture(), frame: gl.createFramebuffer()};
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
    light: false, // CRT light instead of the shared shader
    resize(width, height) { // in CSS pixels; the canvas gets the display's own
      const ratio = devicePixelRatio;
      const w = Math.max(1, Math.round(width * ratio)), h = Math.max(1, Math.round(height * ratio));
      if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
    },
    show(pixels, w, h, profile) {
      if (gl.isContextLost()) return;
      const draw = (use, rows) => {
        gl.viewport(0, 0, canvas.width, rows);
        gl.useProgram(use.p);
        gl.uniform2f(use.at.uSource, w, h);
        gl.uniform1i(use.at.uMode, profile);
        gl.uniform1f(use.at.uStrength, strength(h, canvas.height));
        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
      };
      if (profile && light && screen.light) {
        upload(frames.soft, gl.RGBA, pixels, w, h);
        draw(light, canvas.height);
      } else if (profile && passes) {
        const resized = wide.size !== canvas.width + 'x' + h;
        upload(wide, gl.SRGB8_ALPHA8, null, canvas.width, h);
        gl.bindFramebuffer(gl.FRAMEBUFFER, wide.frame);
        if (resized) gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, wide.id, 0);
        upload(frames.linear, gl.SRGB8_ALPHA8, pixels, w, h);
        draw(passes.across, h);
        gl.bindFramebuffer(gl.FRAMEBUFFER, null);
        gl.bindTexture(gl.TEXTURE_2D, wide.id);
        draw(passes.down, canvas.height);
      } else {
        upload(frames.plain, gl.RGBA, pixels, w, h);
        draw(profile && crt || plain, canvas.height);
      }
    },
  };
  screen.ready = fetch('crt.glsl').then(r => r.ok ? r.text() : null).catch(() => null).then(text => {
    crtSource = text;
    setUp();
    screen.crt = !!(crt || passes);
  });
  return screen;
}
