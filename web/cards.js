// Playing cards for the replay pages of every card game.
window.cards = (() => {
  const glyphs = {C: "♣", D: "♦", S: "♠", H: "♥"};
  const suitNames = {C: "梅花", D: "方塊", S: "黑桃", H: "紅心"};
  const rank = (card) => card.slice(0, -1);
  const suit = (card) => card.at(-1);

  function element(className, text = "") {
    const node = document.createElement("div");
    node.className = className;
    node.textContent = text;
    return node;
  }

  return {
    element,
    known: (card) => typeof card === "string" && /^(10|[2-9JQKA])[CDSH]$/.test(card),
    label: (card) => glyphs[suit(card)] + rank(card),
    name: (card) => suitNames[suit(card)] + rank(card),
    /** One card face up, or its back while nobody may know the card. */
    face(card, className = "") {
      const node = element(`card ${className}`.trim());
      node.setAttribute("role", "img");
      if (!card) {
        node.classList.add("back");
        node.setAttribute("aria-label", "蓋著的牌");
        return node;
      }
      if ("DH".includes(suit(card))) node.classList.add("red");
      node.setAttribute("aria-label", suitNames[suit(card)] + rank(card));
      node.append(element("rank", rank(card)), element("suit", glyphs[suit(card)]));
      return node;
    },
  };
})();
