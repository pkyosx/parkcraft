import React, {memo} from "react";
import {KUKU_TOWER_NUMBER, KukuCardTable, KukuNightScene, KukuTower} from "./kit/kuku-match";
import {T} from "./kit/util";

export const Island = memo(() => <KukuNightScene />);
export const Table = memo(({small}: {small: boolean}) => small ? <KukuCardTable x={400} y={302} rx={362} ry={268} /> : <KukuCardTable />);

/** The tower behind the table names the limit, and its lamp turns red when the count is close. */
export const Tower = memo(({close}: {close: boolean}) => {
  const {cx, cy} = KUKU_TOWER_NUMBER;
  const color = close ? "#ff5d6c" : "#ffc862";
  return (
    <KukuTower spotlight={!close}>
      {close && <circle className="alarm" cx={cx} cy={cy} r={150} fill={color} opacity={0.3} />}
      {close && <rect x={-80} y={-332} width={160} height={104} rx={20} fill="#3a1030" />}
      <T x={cx} y={cy - 18} size={26} fill="#fff4dc">上限</T>
      <T x={cx} y={cy + 40} size={62} w={800} fill={color}>99</T>
    </KukuTower>
  );
});
