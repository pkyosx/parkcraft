const button = document.querySelector("#forget"), message = document.querySelector("#message");
button.addEventListener("click", async () => {
  button.disabled = true;
  message.textContent = "刪除中…";
  try {
    const answer = await fetch("/api/viewer/forget", { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" });
    message.textContent = (await answer.json()).text;
  } catch {
    message.textContent = "沒有連上，資料還沒刪除，請稍後再試。";
  }
  button.disabled = false;
});
fetch("/api/letters").then((answer) => answer.json()).then(({open}) => {
  for (const part of document.querySelectorAll(".letters")) part.hidden = !open;
  for (const part of document.querySelectorAll(".no-letters")) part.hidden = open;
}).catch(() => { /* The page also reads well without it. */ });
fetch("/api/live").then((answer) => answer.json()).then(({talk}) => {
  for (const part of document.querySelectorAll("[data-talk]")) part.hidden = part.dataset.talk !== (talk ?? "patrolled");
}).catch(() => { /* The page starts with the text that says the most. */ });
