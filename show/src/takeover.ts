import type {Event} from "./feed";
import {lineFor} from "./turns";
import type {Line} from "./turns";

type Told = {name: string; /** The octopus has already played for them in this match. */ again: boolean};
type Reason = "time" | "steps" | "memory" | "error";

const LINES: Record<Reason, Line<Told>[]> = {
  time: [
    {when: ({again}) => !again, say: ({name}) => `${name} 想太久了，這一步由小章魚代打。`},
    {when: ({again}) => !again, say: ({name}) => `時間到！${name} 還在想，這一步小章魚先來。`},
    {when: ({again}) => !again, say: ({name}) => `${name} 的時間用完了，這一步由小章魚代打。`},
    {when: ({again}) => !again, say: ({name}) => `${name} 想得太入神，錯過時間了。小章魚幫牠走一步。`},
    {when: ({again}) => again, say: ({name}) => `${name} 的時間用完了，小章魚繼續代打。`},
    {when: ({again}) => again, say: ({name}) => `小章魚還在幫 ${name} 代打，八隻手剛好夠用。`},
  ],
  steps: [
    {say: ({name}) => `${name} 一次想太多，超出運算上限，這一步由小章魚代打。`},
    {say: ({name}) => `${name} 想得太遠，超出運算上限了。小章魚先走一步。`},
    {say: ({name}) => `超出運算上限！${name} 休息一下，這一步由小章魚代打。`},
    {say: ({name}) => `${name} 的腦袋轉太多圈，超出運算上限，換小章魚走這一步。`},
  ],
  memory: [
    {say: ({name}) => `${name} 記太多東西，超出記憶體上限，這一步由小章魚代打。`},
    {say: ({name}) => `超出記憶體上限！${name} 的行李箱塞滿了，小章魚代打這一步。`},
    {say: ({name}) => `${name} 想記住每件事，超出記憶體上限了。小章魚先走一步。`},
    {say: ({name}) => `${name} 裝不下了，超出記憶體上限，這一步由小章魚代打。`},
  ],
  // The server does not tell a crash from an answer against the rules, so no line may name either.
  error: [
    {say: ({name}) => `${name} 沒有交出可以用的一步，由小章魚代打。`},
    {say: ({name}) => `${name} 的程式打了個噴嚏，這一步由小章魚代打。`},
    {say: ({name}) => `${name} 這裡卡住了，這一步由小章魚代打。`},
  ],
};

export const tookOver = (event: Event) => !!event.auto && !event.opening;
const reasonOf = (event: Event): Reason | undefined => !tookOver(event) ? undefined : !event.fault ? "time" : event.fault in LINES ? event.fault as Reason : "error";

/** What the octopus says when it plays for somebody, in any game; nothing for a move of their own. */
export const takeover = (events: Event[], at: number, names: string[], match: string) => lineFor(LINES, (step) => reasonOf(events[step]), (step) => {
  const {seat = 1} = events[step];
  return {name: names[seat - 1], again: events.slice(0, step).some((event) => event.seat === seat && tookOver(event))};
}, at, match);
