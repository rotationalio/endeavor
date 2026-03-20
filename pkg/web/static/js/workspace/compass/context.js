document.addEventListener("DOMContentLoaded", () => {
  document.querySelectorAll(".captured-context-show-toggle").forEach((btn) => {
    btn.addEventListener("click", () => {
      const card = btn.closest(".captured-context-card");
      const full = card && card.querySelector(".captured-conversation-full");
      const preview = card && card.querySelector(".captured-conversation-preview");
      if (!full || !preview) return;
      const expanded = btn.getAttribute("aria-expanded") === "true";
      if (expanded) {
        full.classList.add("d-none");
        preview.classList.remove("d-none");
        btn.setAttribute("aria-expanded", "false");
        btn.textContent = "Show more";
      } else {
        full.classList.remove("d-none");
        preview.classList.add("d-none");
        btn.setAttribute("aria-expanded", "true");
        btn.textContent = "Show less";
      }
    });
  });
});

// -----------------------------------------------------------------------------
// Audio Recording Toggling
// -----------------------------------------------------------------------------

let stream;
let transformersModel;
let transformersAudioContext;
let transformersWorkletNode;
let audioChunks = [];
const CHUNK_SIZE = 16000 * 3;
let isTranscribing = false;

const recordBttn = document.getElementById("record-bttn");
const startCol = document.getElementById("start-col");
const transcriptCol = document.getElementById("transcript-col");
const startControls = document.getElementById("start-controls");
const stopControls = document.getElementById("stop-controls");
const stopBttn = document.getElementById("stop-bttn");
const transcript = document.getElementById("transcript");
const transcriptHeading = document.getElementById("transcript-heading");

// Start recording and transcribe audio.
recordBttn.addEventListener("click", async () => {
  startCol.classList.add("col-lg-5");
  transcriptCol.classList.remove("d-none");
  startControls.classList.add("d-none");
  stopControls.classList.remove("d-none");
  transcriptHeading.innerHTML = `Transcribing<span class="recording-dot">.</span><span class="recording-dot">.</span><span class="recording-dot">.</span>`;
  await recordAndTranscribeAudio();
});

// Stop recording and close the audio context.
stopBttn.addEventListener("click", async () => {
  await stopRecording();
  startControls.classList.remove("d-none");
  stopControls.classList.add("d-none");
  transcriptHeading.textContent = "Transcript";
});

// -----------------------------------------------------------------------------
// Transcribe Audio with Transformers.js
// -----------------------------------------------------------------------------

async function loadTransformersModel() {
  const { pipeline } = await import(
    "https://cdn.jsdelivr.net/npm/@xenova/transformers"
  );

  // Run the model on GPU if its supported in the browser.
  const device = (await navigator.gpu?.requestAdapter()) ? "webgpu" : "wasm";

  transformersModel = await pipeline(
    "automatic-speech-recognition",
    "Xenova/whisper-tiny.en", {
    device: device
  }
  );
}

async function recordAndTranscribeAudio() {
  // Prompt user for permission to use microphone.
  stream = await navigator.mediaDevices.getUserMedia({ audio: true });

  // Create an audio context at 16kHz to match Whisper's expected sample rate,
  // and add the FloatProcessor worklet to capture raw PCM samples.
  // The FloatProcessor is necessary because the Transformers.js pipeline expects
  // raw PCM audio as a Float32Array. The alternative (MediaRecorder) produces
  // compressed WebM/Opus which would require an additional decode step first.
  transformersAudioContext = new AudioContext({ sampleRate: 16000 });
  await transformersAudioContext.audioWorklet.addModule(
    new URL("./floatProcessor.js", import.meta.url)
  );

  // Create a media stream source from the microphone stream and connect it to the float processor worklet
  // for continuous sample capture.
  const source = transformersAudioContext.createMediaStreamSource(stream);
  transformersWorkletNode = new AudioWorkletNode(transformersAudioContext, "float-processor");
  source.connect(transformersWorkletNode);

  // Accumulate raw PCM samples from the worklet into audioChunks.
  // Whisper requires a minimum amount of audio to transcribe accurately,
  // so 3 seconds worth of samples will be collected before passing them to the model.
  transformersWorkletNode.port.onmessage = async (event) => {
    // Listen for messages from the float processor worklet and add the audio chunks to the audioChunks array.
    audioChunks.push(...event.data);
    if (audioChunks.length < CHUNK_SIZE || isTranscribing) return;
    isTranscribing = true;

    // Splice removes the consumed samples from audioChunks, so any samples
    // that arrived during transcription are preserved for the next chunk.
    const audio = new Float32Array(audioChunks.splice(0, CHUNK_SIZE));

    try {
      // Transcribe the audio chunk and display in the UI.
      const output = await transformersModel(audio, { sampling_rate: 16000 }); // The sampling rate must match the AudioContext sample rate.
      transcript.value += output.text.trim() + " ";
    } catch (err) {
      transcript.value += `[Error: ${err.message}] `;
    } finally {
      isTranscribing = false;
    }
  };
}

async function stopRecording() {
  // Disconnect the worklet node to stop capturing audio samples.
  if (transformersWorkletNode) transformersWorkletNode.disconnect();

  // Collect any remaining audio samples that were not processed.
  const tailAudio = new Float32Array(audioChunks);
  audioChunks.length = 0;

  // Close the audio context and stop the microphone stream.
  if (transformersAudioContext) await transformersAudioContext.close();
  if (stream) stream.getTracks().forEach((t) => t.stop());

  // Transcribe any remaining audio samples that were not processed.
  if (tailAudio.length > 0 && transformersModel) {
    try {
      const output = await transformersModel(tailAudio, { sampling_rate: 16000 });
      transcript.value += output.text.trim() + " ";
    } catch (err) {
      transcript.value += `[Error: ${err.message}] `;
    }
  }
}

// -----------------------------------------------------------------------------
// Preload Transoformers.js model (runs once at module load)
// -----------------------------------------------------------------------------
await loadTransformersModel();
