import io
import json
import wave
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from threading import BoundedSemaphore, Lock

from piper_tts import PiperVoice, SynthesisConfig

VOICES = {
    "fa_IR-amir-medium": "امیر",
    "fa_IR-ganji-medium": "گنجی",
    "fa_IR-gyro-medium": "ژیرو",
    "fa_IR-reza_ibrahim-medium": "رضا ابراهیم",
}
models = {}
model_lock = Lock()
slots = BoundedSemaphore(3)


class Handler(BaseHTTPRequestHandler):
    def respond(self, content_type, body):
        self.send_response(200)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path != "/voices":
            self.send_error(404)
            return
        voices = [{"id": voice, "label": label} for voice, label in VOICES.items()]
        self.respond("application/json", json.dumps(voices, ensure_ascii=False).encode())

    def do_POST(self):
        if self.path != "/synthesize":
            self.send_error(404)
            return
        self.connection.settimeout(15)
        try:
            size = int(self.headers.get("Content-Length", 0))
            if not 0 < size <= 8192:
                raise ValueError
            payload = json.loads(self.rfile.read(size))
            text, voice, speed = payload["text"], payload["voice"], payload.get("speed", 1)
            if not isinstance(text, str) or not text.strip() or len(text) > 500:
                raise ValueError
            if voice not in VOICES or not 0.5 <= speed <= 2:
                raise ValueError
        except (KeyError, ValueError, TypeError, AttributeError, TimeoutError):
            self.send_error(400)
            return

        if not slots.acquire(timeout=45):
            self.send_error(503)
            return
        try:
            with model_lock:
                if voice not in models:
                    models[voice] = PiperVoice.load(f"/voices/{voice}.onnx")
                model = models[voice]
            audio = io.BytesIO()
            with wave.open(audio, "wb") as output:
                model.synthesize_wav(text, output, syn_config=SynthesisConfig(length_scale=1 / speed))
        except Exception:
            self.send_error(500)
            return
        finally:
            slots.release()
        self.respond("audio/wav", audio.getvalue())


ThreadingHTTPServer(("", 5000), Handler).serve_forever()
