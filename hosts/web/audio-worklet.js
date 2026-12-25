// Plays the engine's 48 kHz stereo blocks from a short queue.
'use strict';
const RING = 48000; // frames, one second
const LEAST = 0.009 * 48000, MOST = 0.03 * 48000, STEP = 0.003 * 48000; // the margin
const BLOCK = 0.015 * 48000; // a little over one tick of the game
const STALL = 0.06 * 48000 / 128; // blocks
class Pinball extends AudioWorkletProcessor {
  constructor() {
    super();
    this.left = new Float32Array(RING);
    this.right = new Float32Array(RING);
    this.head = 0;     // frames written, ever
    this.at = 0;       // the playing position, with a fraction
    this.playing = false;
    this.gaps = 0;     // times the queue ran dry
    this.low = Infinity; // least queued frames since the last report
    this.blocks = 0;
    // The game delivers in steps of up to two ticks, so the queue swings. What
    // guards against a gap is its lowest point, which is held at the margin;
    // a gap raises it a little, and quiet seconds lower it again. A long
    // silence is a stall, such as a table being loaded, which no margin helps.
    this.margin = LEAST;
    this.silence = 0;  // blocks since the queue ran dry, 0 when it has not
    this.settled = 0;  // blocks since the start or the last stall
    this.calm = 0;     // seconds without a gap
    this.bottom = Infinity;
    this.speed = 1;
    this.port.onmessage = e => {
      if (e.data === 'clear') { this.at = this.head; this.playing = false; this.silence = 0; this.settled = 0; return; }
      const pcm = new Int16Array(e.data);
      for (let i = 0; i < pcm.length; i += 2) {
        const to = this.head++ % RING;
        this.left[to] = pcm[i] / 32768;
        this.right[to] = pcm[i + 1] / 32768;
      }
      // After a stall the game catches up at once: skip what is now late.
      if (this.head - this.at > 0.12 * 48000) this.at = this.head - this.start();
    };
  }
  start() { return this.margin + 0.02 * 48000; }
  process(_, [out]) {
    const left = out[0], right = out[1] || out[0], n = left.length;
    const queued = this.head - this.at;
    if (!this.playing && queued >= this.start()) {
      this.playing = true;
      // What came late in one piece would stay as a delay: skip it in the silence.
      this.at = Math.max(this.at, Math.floor(this.head - this.start() - BLOCK));
      if (this.silence && this.silence < STALL) {
        this.gaps++;
        this.calm = 0;
        // The first second after a stall says little about the device.
        if (this.settled > 375) this.margin = Math.min(this.margin + STEP, MOST);
      } else if (this.silence) this.settled = 0;
      this.silence = 0;
    } else if (this.silence) this.silence++;
    if (this.playing) {
      this.low = Math.min(this.low, queued);
      this.bottom = Math.min(this.bottom, queued);
      // Too long a queue, or a drift between the display's and the sound card's
      // clocks, is taken up by a change of speed too small to hear.
      const step = 48000 / sampleRate * this.speed;
      if (step === 1) this.at = Math.round(this.at);
      for (let i = 0; i < n; i++) {
        if (this.at + 1 >= this.head) { this.playing = false; this.silence = 1; break; }
        const whole = Math.floor(this.at), part = this.at - whole, a = whole % RING, b = (whole + 1) % RING;
        left[i] = this.left[a] + (this.left[b] - this.left[a]) * part;
        right[i] = this.right[a] + (this.right[b] - this.right[a]) * part;
        this.at += step;
      }
    }
    this.settled++;
    if (++this.blocks % 94 === 0 && this.playing) { // four times a second
      const spare = this.bottom - this.margin;
      this.speed = spare > 0.003 * 48000 ? 1.003 : spare < -0.003 * 48000 ? 0.997 : 1;
      this.bottom = Infinity;
    }
    if (this.blocks % 375 === 0) {
      if (++this.calm % 20 === 0) this.margin = Math.max(LEAST, this.margin - STEP); // each second
      this.port.postMessage({gaps: this.gaps, low: this.low === Infinity ? 0 : this.low / 48, queued: queued / 48});
      this.low = Infinity;
    }
    return true;
  }
}
registerProcessor('pinball', Pinball);
