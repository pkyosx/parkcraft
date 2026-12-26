// The phone code of an owner, for logins from outside. It can only be set up here, on the
// main machine; the server refuses it from anywhere else. qrcode.js is qrcode-generator 2.0.4.
function codePicture(address) {
  const code = qrcode(0, "M");
  code.addData(address);
  code.make();
  const count = code.getModuleCount(), quiet = 4, svg = "http://www.w3.org/2000/svg";
  let dark = "";
  for (let y = 0; y < count; y++) for (let x = 0; x < count; x++) if (code.isDark(y, x)) dark += `M${x + quiet} ${y + quiet}h1v1h-1z`;
  const picture = document.createElementNS(svg, "svg"), ground = document.createElementNS(svg, "rect"), path = document.createElementNS(svg, "path");
  const whole = count + 2 * quiet;
  for (const [name, value] of Object.entries({viewBox: `0 0 ${whole} ${whole}`, width: 240, height: 240, role: "img", "aria-label": "手機驗證碼的 QR code", "shape-rendering": "crispEdges"})) picture.setAttribute(name, value);
  ground.setAttribute("width", whole);
  ground.setAttribute("height", whole);
  ground.setAttribute("fill", "#fff");
  path.setAttribute("d", dark);
  path.setAttribute("fill", "#000");
  picture.append(ground, path);
  return picture;
}

function codeForm({secret, address}, who) {
  const password = el("input", {type: "password", autocomplete: "current-password", required: true}), code = el("input", {inputMode: "numeric", autocomplete: "one-time-code", maxLength: 7, required: true});
  const form = el("form", {className: "stack"},
    el("p", {}, "1. 打開手機的驗證器 App，掃這個 QR code。iPhone 內建的「密碼」和 Google Authenticator 都可以。"),
    codePicture(address),
    el("details", {}, el("summary", {}, "不能掃的話，手動輸入"), el("p", {}, el("code", {}, secret.match(/.{1,4}/g).join(" ")))),
    el("p", {}, "2. 輸入後台密碼，和 App 顯示的 6 位數字。"),
    el("label", {}, "後台密碼", password), el("label", {}, "驗證碼", code),
    el("div", {className: "actions"}, el("button", {type: "submit"}, "開始使用"), button("取消", () => show("desk-code"))));
  form.onsubmit = (event) => {
    event.preventDefault();
    guard(async () => {
      await api("desk-code/set", {password: password.value, code: code.value});
      await show("desk-code");
      select("message").textContent = `設定好了。${who} 從外面登入時，要輸入手機上的驗證碼。`;
    });
  };
  return form;
}

DESK.first["desk-code"] = "從外面登入";
DESK.loaders["desk-code"] = () => api("desk-code");
DESK.drawers["desk-code"] = ({who, set, since, long_password: long, address, open}) => {
  const draw = async () => {
    if (set && !await confirmed("換一組手機驗證碼？", [`${who} 從外面的登入會馬上失效，舊的驗證碼不能再用。`, "新的設定完成以前，舊的照常可以用。"], "換一組")) return;
    const drawn = await api("desk-code/draw", {});
    select("list").replaceChildren(heading("從外面登入", `設定 ${who} 的手機驗證碼`, {}), codeForm(drawn, who));
  };
  return [
    heading("從外面登入", open ? "現在可以從外面登入" : "現在關著", {}, "從外面登入要密碼加手機驗證碼，通過後同一個瀏覽器 7 天內不用再輸入驗證碼。這裡的登入不用驗證碼"),
    address ? el("p", {}, `網址：${plain(address)}`) : "",
    el("ul", {},
      el("li", {}, long ? "後台密碼夠長。" : "後台密碼要先換成 16 個字以上，才能從外面登入。在主機上執行 octopark password。"),
      el("li", {}, set ? `${plain(who)} 的手機驗證碼在 ${time(since)} 設定好了。` : `${plain(who)} 還沒設定手機驗證碼。每個人要用自己的名字登入，各設定一次。`)),
    el("div", {className: "actions"}, button(set ? "手機弄丟了，換一組" : "設定手機驗證碼", draw)),
  ];
};
