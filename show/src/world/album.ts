type Kept<T> = {picture: T; bytes: number; used: number};
/** Pictures of people, who all look different: those not seen for the longest time make room for others. */
export class Album<T> {
  private readonly kept = new Map<string, Kept<T>>();
  bytes = 0;
  readonly most: number;
  private readonly fresh: number;
  /** `fresh` is for how many milliseconds a picture still counts as being on the screen. */
  constructor(most: number, fresh = 1500) { this.most = most; this.fresh = fresh; }
  get size() { return this.kept.size; }

  get(key: string, now: number): T | undefined {
    const found = this.kept.get(key);
    if (!found) return undefined;
    found.used = now;
    // The one used last goes to the end.
    this.kept.delete(key); this.kept.set(key, found);
    return found.picture;
  }

  add(key: string, picture: T, bytes: number, now: number) {
    this.kept.set(key, {picture, bytes, used: now});
    this.bytes += bytes;
    for (const [old, one] of this.kept) {
      if (this.bytes <= this.most || now - one.used < this.fresh) break;
      this.kept.delete(old);
      this.bytes -= one.bytes;
    }
  }

  /** True while what is on the screen alone fills it. Then everybody gets one picture, without the steps in between. */
  full(now: number, /** Bytes of the pictures that are being made. */ coming = 0) {
    let bytes = this.bytes + coming;
    for (const one of this.kept.values()) {
      if (bytes < this.most) return false;
      if (now - one.used < this.fresh) return true;
      bytes -= one.bytes;
    }
    return bytes >= this.most;
  }
}
