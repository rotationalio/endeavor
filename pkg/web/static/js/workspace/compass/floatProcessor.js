/**
 * AudioWorkletProcessor subclass that captures raw microphone input and
 * forwards it to the main thread as mono Float32Array chunks.
 *
 * This is necessary for Whisper via Transformers.js for two reasons:
 *
 * 1. FORMAT: Transformers.js's WhisperFeatureExtractor expects raw PCM audio
 *    as a Float32Array at 16kHz. It internally converts this to a mel
 *    spectrogram before passing it to the Whisper model. MediaRecorder
 *    (the alternative) produces compressed WebM/Opus which would need to
 *    be decoded to raw PCM first before the feature extractor could use it.
 *
 * 2. TIMING: AudioWorkletProcessor runs on a dedicated audio thread, firing
 *    every 128 samples (~8ms). This is the only browser API that provides
 *    continuous low-latency access to raw microphone samples, which we
 *    accumulate on the main thread until we have enough audio (e.g. 3s)
 *    to pass to the transcriber.
 */

class FloatProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this._targetRate = 16000;
  }

  process(inputs) {
    const input = inputs[0];
    if (input.length > 0) {
      const ch0 = input[0];
      const len = ch0.length;

      // Mix to mono
      const mono = new Float32Array(len);
      if (input.length > 1 && input[1].length === len) {
        for (let i = 0; i < len; i++) mono[i] = (ch0[i] + input[1][i]) / 2;
      } else {
        mono.set(ch0);
      }

      // Downsample from AudioContext rate to 16kHz
      const ratio = sampleRate / this._targetRate; // sampleRate is a global in AudioWorkletProcessor
      const outLen = Math.floor(len / ratio);
      const downsampled = new Float32Array(outLen);
      for (let i = 0; i < outLen; i++) {
        downsampled[i] = mono[Math.floor(i * ratio)];
      }

      this.port.postMessage(downsampled, [downsampled.buffer]);
    }
    return true;
  }
}

registerProcessor("float-processor", FloatProcessor);