"""Building blocks for every sound of the park. Nothing is sampled or downloaded:
all of it starts from sine waves and seeded noise."""
import numpy as np
from scipy.signal import butter, fftconvolve, sosfilt, sosfiltfilt

SR = 48000


def times(seconds):
    return np.arange(round(seconds * SR)) / SR


def hz(note):
    """Frequency of a MIDI note number; 69 is the A of 440 Hz."""
    return 440 * 2 ** ((note - 69) / 12)


def noise(seconds, rng):
    return rng.standard_normal(round(seconds * SR))


def band(x, low=None, high=None, order=2):
    if low and high:
        sos = butter(order, [low, high], "band", fs=SR, output="sos")
    elif low:
        sos = butter(order, low, "high", fs=SR, output="sos")
    else:
        sos = butter(order, high, "low", fs=SR, output="sos")
    return sosfilt(sos, x)


def ring_noise(seconds, rng, tilt, low, high):
    """Noise that repeats without a seam, because it is drawn as a whole number of waves.
    `tilt` is how fast it falls towards high notes: 0 is white, 1 is pink, 2 is brown."""
    n = round(seconds * SR)
    f = np.fft.rfftfreq(n, 1 / SR)
    f[0] = 1
    size = f ** (-tilt / 2) / (1 + (low / f) ** 4) ** 0.5 / (1 + (f / high) ** 4) ** 0.5
    size[0] = 0
    x = np.fft.irfft(size * np.exp(2j * np.pi * rng.random(len(f))), n)
    return x / np.sqrt(np.mean(x ** 2))


def struck(freq, seconds, partials, attack=0.002):
    """Something hit once. `partials` are (multiple of freq, size, seconds to fade by 60 dB)."""
    t = times(seconds)
    x = sum(size * np.sin(2 * np.pi * freq * ratio * t) * 10 ** (-3 * t / fade) for ratio, size, fade in partials if freq * ratio < SR * 0.45)
    return ends(x * np.minimum(1, t / attack), 0, 0.02)


def marimba(note, seconds=0.9, soft=0.5):
    f = hz(note)
    long = 0.9 * (hz(65) / f) ** 0.4
    x = struck(f, seconds, [(1, 1, long), (3.93, 0.22 * (1 - soft / 2), long * 0.3), (9.2, 0.08 * (1 - soft), long * 0.12)], 0.003)
    return x


def bell(note, seconds=1.6):
    return struck(hz(note), seconds, [(1, 1, 1.4), (2.76, 0.35, 0.7), (5.4, 0.14, 0.35), (8.9, 0.05, 0.15)], 0.002)


def pluck(note, seconds, rng, bright=0.5):
    """A plucked string: a burst of noise that runs around a loop and loses its high notes."""
    f = hz(note)
    period = SR / f - 0.5
    n = int(period)
    x = np.zeros(round(seconds * SR))
    burst = band(rng.uniform(-1, 1, n * 3), None, 1500 + 6000 * bright)[n:2 * n]
    x[:n] = burst - burst.mean()
    part = period - n
    lose = 0.996 if f < 250 else 0.993
    # y[i] = x[i] + lose * average of two neighbours, one period back, read between samples.
    for start in range(n + 2, len(x), n - 1):
        stop = min(start + n - 1, len(x))
        at = np.arange(start, stop)
        back = (1 - part) * x[at - n] + part * x[at - n - 1]
        x[at] += lose * 0.5 * (back + (1 - part) * x[at - n - 1] + part * x[at - n - 2])
    return ends(x, 0.001, 0.03)


def reed(freq, voice, seconds):
    """A buzzing tone with a mouth in front of it. `freq` may change over time, `voice` too."""
    t = times(seconds)
    freq, voice = np.broadcast_to(freq, t.shape), np.broadcast_to(voice, t.shape)
    phase = 2 * np.pi * np.cumsum(freq) / SR
    x = np.zeros_like(t)
    for k in range(1, 24):
        f = k * freq
        x += np.sin(k * phase) / k ** 0.7 * np.exp(-((f - voice) / (voice * 0.45)) ** 2) + 0.35 * np.sin(k * phase) / k ** 1.6
    return x


def ends(x, fade_in, fade_out):
    x = x.copy()
    a, b = round(fade_in * SR), round(fade_out * SR)
    if a:
        x[:a] *= np.sin(np.linspace(0, np.pi / 2, a)) ** 2
    if b:
        x[-b:] *= np.cos(np.linspace(0, np.pi / 2, b)) ** 2
    return x


def curve(seconds, *points):
    """A line through (time, value) points."""
    at, value = zip(*points)
    return np.interp(times(seconds), at, value)


def pan(x, where=0.0):
    """-1 is left, 1 is right."""
    angle = (where + 1) * np.pi / 4
    return np.stack([x * np.cos(angle), x * np.sin(angle)]) * np.sqrt(2)


def put(track, x, at, gain=1.0, wrap=False):
    """Adds x to a stereo track. On a loop, what runs over the end comes back at the start."""
    if x.ndim == 1:
        x = pan(x)
    start = round(at * SR)
    n = track.shape[1]
    if wrap:
        start %= n
        whole = x[:, :n - start]
        track[:, start:start + whole.shape[1]] += gain * whole
        rest = x[:, n - start:]
        track[:, :rest.shape[1]] += gain * rest
    else:
        x = x[:, :max(0, n - start)]
        track[:, start:start + x.shape[1]] += gain * x


def room(x, rng, seconds=0.9, mix=0.15, wrap=False):
    """The echo of a wooden pavilion. On a loop the echo of the end is heard at the start."""
    n = round(seconds * SR)
    t = times(seconds)
    out = np.empty_like(x)
    for side in range(2):
        tail = band(rng.standard_normal(n), 250, 5000) * 10 ** (-3 * t / seconds)
        tail[:round(0.012 * SR)] = 0
        tail /= np.sqrt(np.sum(tail ** 2))
        if wrap:
            size = x.shape[1]
            whole = np.zeros(size)
            whole[:n] = tail
            wet = np.fft.irfft(np.fft.rfft(x[side]) * np.fft.rfft(whole), size)
        else:
            wet = fftconvolve(x[side], tail)[:x.shape[1]]
        out[side] = x[side] + mix * wet
    return out


# Loudness as in ITU-R BS.1770: the ear hardly hears deep notes and is sharp at high ones.
def weighted(x):
    f = np.fft.rfftfreq(x.shape[-1] + SR, 1 / SR)
    z = np.exp(-2j * np.pi * f / SR)
    shelf = (1.53512485958697 - 2.69169618940638 * z + 1.19839281085285 * z ** 2) / (1 - 1.69065929318241 * z + 0.73248077421585 * z ** 2)
    deep = (1 - 2 * z + z ** 2) / (1 - 1.99004745483398 * z + 0.99007225036621 * z ** 2)
    return np.fft.irfft(np.fft.rfft(x, x.shape[-1] + SR) * shelf * deep)[..., :x.shape[-1]]


def loudness(x, window=0.4):
    """LUFS of the loudest `window` seconds, or of everything when window is None."""
    power = np.sum(weighted(x) ** 2, axis=0)
    n = round(window * SR) if window else len(power)
    if len(power) < n:
        power = np.pad(power, (0, n - len(power)))
    total = np.cumsum(np.insert(power, 0, 0))
    return -0.691 + 10 * np.log10(np.max(total[n:] - total[:-n]) / n + 1e-20)


def peak(x):
    """Highest point in dBFS, also between two samples."""
    n = x.shape[-1]
    wide = np.fft.irfft(np.fft.rfft(x), n * 4) * 4
    return 20 * np.log10(np.max(np.abs(wide)) + 1e-20)


def smooth(x, cutoff):
    return sosfiltfilt(butter(2, cutoff, "low", fs=SR, output="sos"), x)
