FROM python:3.12-slim

WORKDIR /app
RUN pip install --no-cache-dir piper-tts==1.9.1

ARG VOICES_REVISION=58a8b9408e89ae616f72cdef2df05ebce43aa58d
RUN mkdir /voices && python - "$VOICES_REVISION" <<'PY'
import hashlib
import pathlib
import sys
import time
import urllib.request

voices = {
    "amir": ("0cfeb811a08d52261882ee03f3f1d6e8", "de12ba86fefd33427a4780dd25d9a653"),
    "ganji": ("b50577af60b986135b37edaeaabb01b9", "717462455e6abf8a4b8ea2365faaa41c"),
    "gyro": ("e8ce094894c8ec2a77bfd0397b45d112", "15bcedc4117870524b30b0e07bdee27f"),
    "reza_ibrahim": ("b9d4059c794df8336060fb7f36264a43", "2b6d6de83d6ea01f161e992b6a1edc8e"),
}

revision = sys.argv[1]
base = f"https://huggingface.co/rhasspy/piper-voices/resolve/{revision}/fa/fa_IR"
for voice, digests in voices.items():
    for extension, expected in zip((".onnx", ".onnx.json"), digests):
        name = f"fa_IR-{voice}-medium{extension}"
        for attempt in range(3):
            try:
                with urllib.request.urlopen(f"{base}/{voice}/medium/{name}?download=true", timeout=90) as response:
                    data = response.read()
                if hashlib.md5(data).hexdigest() != expected:
                    raise ValueError(f"voice checksum mismatch: {name}")
                pathlib.Path("/voices", name).write_bytes(data)
                break
            except (OSError, ValueError):
                if attempt == 2:
                    raise
                time.sleep(2 ** attempt)
PY

COPY server.py .
USER 10001:10001
EXPOSE 5000
CMD ["python", "-u", "server.py"]
