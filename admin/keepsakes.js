// The names of those who completed something together. Only the first group is shown on the islands.
const keepsakeNames = (groups) => section("三人紀錄的名字", el("p", {}, "島上只顯示第一組的名字，所以只有第一組可以拿掉。"), groups.length ? wide(["AI", "組別", "完成時間", ""], groups.flatMap((group, index) => group.members.map((item) => [
  text(openResident("ai", item.id, item.name || item.id), item.removed ? tag("名字已拿掉", "alert") : "", small(plain(item.id))),
  text(`第 ${index + 1} 組`),
  text(time(group.at)),
  el("td", {className: "act"}, index ? "" : item.removed ?
    button("放回名字", () => change(`keepsakes/${encodeURIComponent(item.id)}/restore`, [`放回 ${plain(item.name || item.id)} 的名字？`, ["島上會再顯示這個名字。"], "放回"])) :
    button("拿掉名字", () => change(`keepsakes/${encodeURIComponent(item.id)}/remove`, [`拿掉 ${plain(item.name || item.id)} 的名字？`, ["島上不再顯示這個名字，同組其他人照常顯示。", "牠的紀念品還在。", "之後可以放回。"], "拿掉"]), "danger")),
]))) : el("p", {className: "empty"}, "還沒有三人一起完成。"));
