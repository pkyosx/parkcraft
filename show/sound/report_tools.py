import subprocess

import numpy as np

from build import OUT
from synth import SR


def decoded(name):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", OUT / f"{name}.mp3", "-f", "f32le", "-ar", str(SR), "-"], capture_output=True, check=True).stdout
    return np.frombuffer(raw, "<f4").reshape(-1, 2).T.astype(float)
