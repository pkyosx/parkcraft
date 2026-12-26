let pressed = false;
/** What an iPhone is told. Whoever pressed the button hears the park even with the switch on the side set to silent, where the button would otherwise say that it plays. A mere tap on the picture respects that switch, and the music of other apps. */
export function askPhone(button = false) {
  pressed ||= button;
  const {audioSession} = navigator as {audioSession?: {type: string}};
  if (audioSession) audioSession.type = pressed ? "playback" : "ambient";
}
