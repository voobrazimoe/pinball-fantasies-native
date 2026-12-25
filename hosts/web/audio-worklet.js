// Plays the engine's 48 kHz stereo blocks from a short queue.
'use strict';
const RING = 48000; // frames, one second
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
    this.target = 0.035 * 48000;
    this.port.onmessage = e => {
      if (e.data === 'clear') { this.at = this.head; this.playing = false; return; }
      const pcm = new Int16Array(e.data);
      for (let i = 0; i < pcm.length; i += 2) {
        const to = this.head++ % RING;
        this.left[to] = pcm[i] / 32768;
        this.right[to] = pcm[i + 1] / 32768;
      }
      // After a stall the game catches up at once: skip what is now late.
      if (this.head - this.at > 0.12 * 48000) this.at = this.head - this.target;
    };
  }
  process(_, [out]) {
    const left = out[0], right = out[1] || out[0], n = left.length;
    const queued = this.head - this.at;
    if (!this.playing && queued >= this.target) this.playing = true;
    if (this.playing) {
      this.low = Math.min(this.low, queued);
      // The display's clock paces the game and the sound card's plays it: a
      // drift is taken up by a change of speed too small to hear.
      const drift = queued > 1.8 * this.target ? 1.002 : queued < 0.5 * this.target ? 0.998 : 1;
      const step = 48000 / sampleRate * drift;
      if (step === 1) this.at = Math.round(this.at);
      for (let i = 0; i < n; i++) {
        if (this.at + 1 >= this.head) { this.playing = false; this.gaps++; break; }
        const whole = Math.floor(this.at), part = this.at - whole, a = whole % RING, b = (whole + 1) % RING;
        left[i] = this.left[a] + (this.left[b] - this.left[a]) * part;
        right[i] = this.right[a] + (this.right[b] - this.right[a]) * part;
        this.at += step;
      }
    }
    if (++this.blocks % 375 === 0) { // each second
      this.port.postMessage({gaps: this.gaps, low: this.low === Infinity ? 0 : this.low / 48, queued: queued / 48});
      this.low = Infinity;
    }
    return true;
  }
}
registerProcessor('pinball', Pinball);
