import React, {useEffect, useState} from "react";
import {inTime} from "../outage";

type Staff = {posts: {post: string; does: string; /** Only while the work is not as usual. */ status?: string}[]};
/** What the server says changes when a switch does. */
const AGAIN = 60_000;

/** What somebody on the staff is there for, in the words of the server. Nothing while they cannot be read. */
export function Job({post}: {post: string}) {
  const [staff, setStaff] = useState<Staff | null>(null);
  useEffect(() => {
    let gone = false;
    const read = () => { if (!document.hidden) fetch("/api/staff", {signal: inTime()}).then((answer) => answer.ok ? answer.json() : null).then((told: Staff | null) => { if (told && !gone) setStaff(told); }).catch(() => {}); };
    read(); const timer = setInterval(read, AGAIN);
    return () => { gone = true; clearInterval(timer); };
  }, []);
  const job = staff?.posts.find((one) => one.post === post);
  return job ? <><p className="job">{job.does}</p>{job.status && <p className="job now">{job.status}</p>}</> : null;
}
