# 音效與環境音的來源

範圍：`web/sounds/` 的 73 個檔案。

- 全部由 `show/sound/` 的程式逐點算出來：用正弦波、濾過的亂數雜訊和衰減的共鳴合成。程式不讀任何音檔，也不連網路。
- 沒有錄音、取樣、音效庫、別人的 MIDI 或樂譜。裡面的人聲（歡呼、笑聲、市集的人聲）也是合成的，沒有語言。
- 只用到 numpy 與 scipy 計算，最後用 ffmpeg 的 libmp3lame 轉成 MP3。
- 重新產生：在 `show/sound` 執行 `python build.py <WAV 資料夾> [名稱…]`，版本見 `requirements.txt`。
- 小樂句與 `parade` 的曲子是為樂園新寫的，沒有參考特定歌曲；沒有另外比對是否碰巧和某首既有的曲子相似。

| 檔案 | 種類 | 產生的程式 | 內容（程式裡的說明） | 用到別人的素材 | SHA-256 |
|---|---|---|---|---|---|
| `arch.mp3` | 環境音（循環） | `show/sound/park.py` 的 `arch` | Under the big arch: a mild wind, and strings of glass lamps that touch in small bunches when it reaches them. | 沒有 | `94dd5c282bc1876d4282581b66c5f20a2c992ffc26c45f7d3a7d4f5dc721811d` |
| `beach.mp3` | 環境音（循環） | `show/sound/park.py` 的 `beach` | Small waves run up the sand: each one rolls in, turns into fizzing foam and sinks away between the grains. | 沒有 | `5cdde83cbdf9f188d951e56c0d7d0357c5cda1933f2db57714759b4b00d1a544` |
| `bell.mp3` | 音效 | `show/sound/park.py` 的 `bell` | The tower bell is struck once and heard over the whole island: the clapper, five main tones in pairs that beat slowly, and the air between. | 沒有 | `87fb18ad4ad2d5048bddb6d2640e296b54e7026b22071fe87dbf5c3cb8cd8722` |
| `bells.mp3` | 音效 | `show/sound/sounds.py` 的 `bells` | Two shakes of a string of sleigh bells. | 沒有 | `e624dd3fa5aa0edf2db3561345b13ac8f3eec785485fadf5b434011e1217b2a3` |
| `belltower.mp3` | 環境音（循環） | `show/sound/park.py` 的 `belltower` | High in the tower: thin wind around the top, and inside a train of wooden gears that turns a little, slows down and rests. | 沒有 | `5482b6c964e0229809c6ffd8bd14e5299a3dff9b4cad9368c81b58cc63aa598c` |
| `birds.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `birds` | Day: gulls far out over the water, and now and then a small bird in a palm tree. | 沒有 | `eeadf96b9720b943d3832697cf8ad17220870123cd6c88191fdf8de56bed48b2` |
| `blub.mp3` | 音效 | `show/sound/sounds.py` 的 `blub` | Somebody blows a bubble. | 沒有 | `fda94c04988f5b6b79f1ebdc5c30541100ed15881d91af34433788ed47d24e43` |
| `boat_land.mp3` | 音效 | `show/sound/park.py` 的 `boat_land` | A small boat comes in: water runs ahead of the bow, the hull bumps the pier, and somebody hops onto the boards. | 沒有 | `fb43139841e9f1a166aaa0c007f8d493f4ed52936a0d57f1dc20aea589166427` |
| `boat_leave.mp3` | 音效 | `show/sound/park.py` 的 `boat_leave` | A boat goes: a foot pushes off from the board, the hull rubs along the pier, and an oar dips in and pulls. | 沒有 | `1f2cd77f3428ef6a9e476e601c91e88465f2aaf433e28e9cef2b71f31b1554ee` |
| `boing.mp3` | 音效 | `show/sound/sounds.py` 的 `boing` | Two round characters bump into each other. | 沒有 | `8694ce6bb66e219dc7fdf6d32b0b56e5803287c91b93d961ada14a1fa483320b` |
| `bonk.mp3` | 音效 | `show/sound/sounds.py` 的 `bonk` | The count hits somebody on the head: a hollow knock, then a spring, then they sit down. | 沒有 | `0d4ab1c4012fe133236cd0d8f859eb2e6e5c5aeeb7c2b16965a6301a8c0540c7` |
| `bubble.mp3` | 音效 | `show/sound/sounds.py` 的 `bubble` | A character is caught in a bubble: it closes with a round, wet pop and a clear note. | 沒有 | `52cb0d2b5d0dd27c371d6e91ec88e32398e820b943d89fa9d7b1b21fd3ee0a23` |
| `call.mp3` | 音效 | `show/sound/sounds.py` 的 `call` | Caught? Somebody bangs the table twice. | 沒有 | `671431fe0b2a82cae578b09ae83052f6576880b15767abfcd981ebea348484b9` |
| `card.mp3` | 音效 | `show/sound/sounds.py` 的 `card` | One card slides over the table and lands. | 沒有 | `c07a2133eda1b00fb13bb3ef51a5b97171c20c99e09a28758a7ec9a7fb7d2700` |
| `caught.mp3` | 音效 | `show/sound/sounds.py` 的 `caught` | The lie is out: a cymbal, and a voice without words that slips off a banana peel. | 沒有 | `ed71e2cf924b424b52ce157c838d7b0ef1afca5f5889f190beedbcb020ab4cc1` |
| `cheer.mp3` | 音效 | `show/sound/sounds.py` 的 `cheer` | A goal: a small crowd without words, clapping, and three notes on top. | 沒有 | `f59cb06db18251cf28b78f15366ca75aafd6ed6f71a8fcd002c7fca835ff904a` |
| `chimes.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `chimes` | The island of Reversi: a wooden wind chime that a breeze reaches a few times. | 沒有 | `cdf094ef296029f6fa0c231885628a0fdaf0c2c3997f9becc7255e2e8cb564ad` |
| `clang.mp3` | 音效 | `show/sound/sounds.py` 的 `clang` | The post: a metal pipe that rings on. | 沒有 | `67cb7048ccc289105043fc78352d422f73489a60bda11a467f8b75798c835605` |
| `cliff.mp3` | 環境音（循環） | `show/sound/park.py` 的 `cliff` | On top of a cliff: far below a big wave breaks on the rocks, its spray falls back, and the wind comes up the wall. | 沒有 | `8077d06938adb28f3fed10efa174634f0786880734e50597ec2ffe4e8cb2bef2` |
| `corner.mp3` | 音效 | `show/sound/sounds.py` 的 `corner` | A heavier disc and two bright bells, a fifth apart. | 沒有 | `4e394ba74838e94238c5eb236227aaf0e87ff2119217b0879eeedbe5f3512776` |
| `count.mp3` | 音效 | `show/sound/sounds.py` 的 `count` | The number on the table goes up: two quick ticks. The page plays them higher the closer it is to 99. | 沒有 | `015a02eb53d05526cb26bfafbd8a288f8e57d4331a77eaacc7b5126ab5ac2bff` |
| `crickets.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `crickets` | Night: six crickets, each with its own note, speed and place, that take rests. | 沒有 | `8bca9052893f4a5d8b1c1dbd7050878562e72de8a9bcceabec380979c485cc58` |
| `crowd_walk.mp3` | 環境音（循環） | `show/sound/park.py` 的 `crowd_walk` | Many people walk, none of them to be made out: the soft steps of sixteen, each at a pace of their own that wanders. | 沒有 | `e0343a99d45969539ff659ca984ef23681d4b0e7e357d36507babf4075b4e47a` |
| `deal.mp3` | 音效 | `show/sound/sounds.py` 的 `deal` | Thirteen quick cards, going round the table. | 沒有 | `1018552bb82fd042222aabac82fdf4aa193e503aef96e8d48785261e468711cf` |
| `disc.mp3` | 音效 | `show/sound/sounds.py` 的 `disc` | A wooden disc set on a wooden board: four short tones and a click. | 沒有 | `13bb5fe2502d627ae3f2c01d6e8fe4a8b871acd1b004b5b81937988e641e81bf` |
| `drink.mp3` | 音效 | `show/sound/park.py` 的 `drink` | A cold drink is handed over: it is poured, the ice knocks on the glass, and two gulps follow. | 沒有 | `e0e429e66e34cd55c631677bc9fc9d0badd7a8b497dd835672ab702cff598edc` |
| `finish.mp3` | 音效 | `show/sound/sounds.py` 的 `finish` | The match is over, whoever won: a short happy ending and a shaken tambourine. | 沒有 | `93c911278b951dc815451e024a50345ff44d63b9c37276db93b0f906a62ed700` |
| `finished.mp3` | 音效 | `show/sound/park.py` 的 `finished` | All eaten up: the empty cup is put down, and two warm wooden notes nod: that was good. | 沒有 | `800a7e4dead0990b2e99fed6ed724cf1d368219b786d8fa307937af534b2db93` |
| `flag.mp3` | 音效 | `show/sound/sounds.py` 的 `flag` | A flag changes hands: cloth in the wind and two notes. | 沒有 | `31ba7eadf52a19bbb2af93f880fc5e57d7bd9d35b3f6c569bbfa58886254fc04` |
| `flip.mp3` | 音效 | `show/sound/sounds.py` 的 `flip` | One marimba note. The page plays it higher for every ring of discs that turns. | 沒有 | `79d1e2ac2db344e04d781564026c35dea2e55a2b2965c0a506cd4a1ee08cd6cc` |
| `flips.mp3` | 音效 | `show/sound/sounds.py` 的 `flips` | Nine marimba notes running up, then a chord that opens to both sides. | 沒有 | `712a219bb6d9dc6cf8b0af967fb476488fde9168704d97534b09de0764b80aad` |
| `gasp.mp3` | 音效 | `show/sound/sounds.py` 的 `gasp` | The table holds its breath. | 沒有 | `2452e9144d797726fae538f7e8ab0fa46284d684123d1b0da6c085512adfa9dc` |
| `gather.mp3` | 音效 | `show/sound/sounds.py` 的 `gather` | Four cards swept into one pile. | 沒有 | `c67ee0ba6d5d52a09fd51f9bb801395268b5611f69ccd4fc3fe121161f7a0c6d` |
| `give.mp3` | 音效 | `show/sound/sounds.py` 的 `give` | Three cards pushed to the next player. | 沒有 | `9c44cea56f97e0a03713dcf15c8a61e539e5bb0464f06c0f73aa7e8496f405ef` |
| `honest.mp3` | 音效 | `show/sound/sounds.py` 的 `honest` | It was the truth: two proud notes, then the caller's small and awkward one. | 沒有 | `de619037d2c369616f3189ae83a5781640f284950a4bf2154d95ef2141ff8c3a` |
| `hush.mp3` | 音效 | `show/sound/sounds.py` 的 `hush` | A soft drum roll that grows until the verdict, the same for truth and lie. | 沒有 | `a4d0ffb88647e6e4fabcb1612d795f9199c13aa17d5996a1137e9ee96a559600` |
| `jail.mp3` | 環境音（循環） | `show/sound/park.py` 的 `jail` | A small stone cell: water drips and echoes, and now and then an iron bar gives a dull ring. | 沒有 | `4361143a89143f02dbb30599c8b10791ea2e8a4453711455e355796bd91f3ceb` |
| `juicebar.mp3` | 環境音（循環） | `show/sound/park.py` 的 `juicebar` | A juice bar in the open: ice drops into glasses, glasses touch, juice is poured, and twice the blender runs behind the counter. | 沒有 | `fe82ea20530a1a70ea18466300935b321c58e4426aec17765ee45d179037625e` |
| `kick.mp3` | 音效 | `show/sound/sounds.py` 的 `kick` | A foot meets a leather ball. | 沒有 | `f768eafab1157d7fb1ce12af002851409de23ebc3748ddb8ff3030e86c73386e` |
| `laugh.mp3` | 音效 | `show/sound/sounds.py` 的 `laugh` | The stands laugh kindly: eight small voices without words. | 沒有 | `11a1132d15ae6d1612cda3ddc9a8198c98be863efef52ae4570ec7d16d1bbe44` |
| `lead.mp3` | 音效 | `show/sound/sounds.py` 的 `lead` | Two notes that jump up, played twice as if to say: look! | 沒有 | `c18f23f3ecf69b6d373f59505e1abbae1d273eb60064870637bd8f0a35436b26` |
| `limit.mp3` | 音效 | `show/sound/sounds.py` 的 `limit` | Ninety-nine: a small gong and two notes that do not agree. | 沒有 | `0cb565104cf9d62ad7d9a6e41f93e3b38aa8045e0b0fe1f458c6cb9f1d40b912` |
| `market.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `market` | The island of the night market: a crowd without words, a hot pan and a ladle on a wok. | 沒有 | `89a1d9bdb26347078cd0b34099007b864cb0362a2bfa4afb0a4b246f9fc1755a` |
| `moon.mp3` | 音效 | `show/sound/sounds.py` 的 `moon` | All the points with one player: three trembling voices climb and stop in the air. | 沒有 | `6a12ea50525dcdaad628a712c9d00cf5627b263fc39285b58500e2288b52b396` |
| `moon_broken.mp3` | 音效 | `show/sound/sounds.py` 的 `moon_broken` | The same climb gives up: it slips down and leaks out like a balloon. | 沒有 | `616dbecc275fd2615109927c27970fc43f13428f4150986417440294edace625` |
| `moon_done.mp3` | 音效 | `show/sound/sounds.py` 的 `moon_done` | All 26 points: a small brass fanfare with bells on top. | 沒有 | `6f46320778e1e3dc96ae57e6a477e3c5090d80deb0ca1d12f2bafd40d5bbdd94` |
| `munch.mp3` | 音效 | `show/sound/sounds.py` 的 `munch` | Popcorn: three crunchy bites. | 沒有 | `16df22f41c67a001a4bcd1e0ee98ca1d2ccd3286d2b05f6a30d2f828cb70aed8` |
| `notes.mp3` | 環境音（循環） | `show/sound/park.py` 的 `notes` | A wall full of paper notes: a light breeze goes along it, and slips of paper flutter, here one, there a few. | 沒有 | `324fff6da4765eb64295c6ae7ee9ba9218861870c598390efa90bc1e9c73fc79` |
| `onsen.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `onsen` | The island of hot springs: a thin stream of water and bubbles that rise in the pools. | 沒有 | `fc4654de1b532ab33fc7fdcae66121ecdedabff66fb187bee9cef3008890b8da` |
| `parade.mp3` | 短片用的小曲 | `show/sound/sounds.py` 的 `parade` | A lively own tune of 16 bars, exactly 30 seconds, for short films: marimba, strings, bass, claps and a whistle. | 沒有 | `0e24309227c741bc19b369ae229f4763fada7061923a717942cc0eae9d8c7c80` |
| `pier.mp3` | 環境音（循環） | `show/sound/park.py` 的 `pier` | Under the boards of a pier: water moves between the piles, wood and rope creak, a buoy rings far out. | 沒有 | `400b43011aaabf42cbbce91ddb251f54bcdc03d4a78765c01aecb3e8ea9868ff` |
| `plaza.mp3` | 環境音（循環） | `show/sound/park.py` 的 `plaza` | A stone square with a fountain: a column of water falls back into its basin, and now and then a flag moves. | 沒有 | `8e7ef2fdb497c09729b7fc819ea07df52fd0bc234da47ed4d55071f70e33e6e8` |
| `promenade.mp3` | 環境音（循環） | `show/sound/park.py` 的 `promenade` | A path along the sea wall: a fresh wind in gusts, and waves that slap the wall under the railing and spray. | 沒有 | `5dbdbe58ea666ccacefb58d34347bf75d80098ced822b417b6c105d971ed8da6` |
| `queen.mp3` | 音效 | `show/sound/sounds.py` 的 `queen` | Somebody has to take her: a muted horn says wah, wah, wah and sinks. | 沒有 | `9446ec483a8a22f40bc8015221a879466dcad18ed34aa3654d5cd30fec4a44a3` |
| `queen_out.mp3` | 音效 | `show/sound/sounds.py` 的 `queen_out` | The queen of spades is on the table: a drum, two knocks on wood, a dark chord, and everybody draws a breath. | 沒有 | `fef709353a8314602b27ca1dafed0152a3295bc499c780adfd860ccec2018922` |
| `relief.mp3` | 音效 | `show/sound/sounds.py` 的 `relief` | Phew: air goes out and three notes walk down. | 沒有 | `a8b92c660fa769a40eabe8f4c33da45afb1c290d6f23fce9e6d48cc4f107c814` |
| `sit.mp3` | 音效 | `show/sound/park.py` 的 `sit` | Somebody sits down: clothes rub, the seat takes the weight, and the wood answers. | 沒有 | `c8723483078f18771a6b207ff6f975f8640b5f73a550e1cc82e5ced98853a8e5` |
| `sly.mp3` | 音效 | `show/sound/sounds.py` 的 `sly` | Nobody noticed: a sneaky little walk on low wood, and a wink. | 沒有 | `4788fa1020ea8176e470d187b5aad181090dc69d4e567cf45f8ee9d036de9d28` |
| `snow.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `snow` | Wind muffled by snow, a stove that crackles, and now and then a sleigh far away. | 沒有 | `09f3506a42116cfa37cde85af09f62361e946cdcfdf7354a22ec2eea82bf2649` |
| `snow_step.mp3` | 音效 | `show/sound/sounds.py` 的 `snow_step` | A step in deep snow: many tiny grains break, first under the heel and then under the toes. | 沒有 | `4d8ccf78a477863e45e21dd93c585d2f9c5c3446587c0c597128cd3da3e3ddd4` |
| `stand.mp3` | 音效 | `show/sound/park.py` 的 `stand` | Somebody gets up: the seat is let go with a short creak that rises, then clothes fall straight. | 沒有 | `671669dbc91c47fee9191ce13cfe857ade3b577ee99ed5ff21e2dced44810394` |
| `step_grass.mp3` | 音效 | `show/sound/park.py` 的 `step_grass` | A step in short grass: the blades brush along the shoe, the ground under them is soft. | 沒有 | `ff5bedab01fd32a1bad0231f3eef182af8fc656cb04752c2552f40eac665ae88` |
| `step_ice.mp3` | 音效 | `show/sound/park.py` 的 `step_ice` | A careful step on a frozen lake: a small glassy tick, the hollow plate under it, and a short slip of the sole. | 沒有 | `74980a384ae17ae242b61e39f0f87a3a7691a8941b52215ac2e9721a4dc5805a` |
| `step_rock.mp3` | 音效 | `show/sound/park.py` 的 `step_rock` | A step on bare rock: hard and short, and a few loose crumbs roll away. | 沒有 | `9b777d116a8e1c370086a373a50fa7d8b5e964ca9e5fc85db0339d35d293b939` |
| `step_sand.mp3` | 音效 | `show/sound/park.py` 的 `step_sand` | A step in dry sand: the heel sinks in with a dull push, then the grains slide back. | 沒有 | `105658c8d0010be03b510aef18e9739d32993dbb57264d39455dc033372fc065` |
| `step_stone.mp3` | 音效 | `show/sound/park.py` 的 `step_stone` | A step on paving stones: short and dry, mostly the sole. | 沒有 | `9b61857d274d7cfd44ffea570eae9a44c5e5e6830b794b31c647221599aa146f` |
| `step_wood.mp3` | 音效 | `show/sound/park.py` 的 `step_wood` | A step on the boards of a pier, hollow because there is only water under them. | 沒有 | `ed26883c936198c3eaaefb262a83ae55835157e4a9ddacb7726df7212a2a9f83` |
| `thud.mp3` | 音效 | `show/sound/sounds.py` 的 `thud` | Gloves on a ball, or a tackle on grass. | 沒有 | `43ffc7bc261907e68b567a42d1692da31a9b327e8dcb963dfa0e59f24e0c9892` |
| `ting.mp3` | 音效 | `show/sound/sounds.py` 的 `ting` | Somebody picks a character: one small, short bell. | 沒有 | `6b4964c37f158fee83e7d940104cfbf44b9ff366956208c3c86a9eafacb118cc` |
| `waves.mp3` | 環境音（循環） | `show/sound/sounds.py` 的 `waves` | Sea and breeze: seamless noise. Nine waves of different size and length swell and draw back; the water hisses more the higher the wave stands. | 沒有 | `e61aafc4edd158feb7a334b9108bbac1fcf624f395cba683c72dbd66ef7ad81e` |
| `whistle.mp3` | 音效 | `show/sound/sounds.py` 的 `whistle` | The referee starts the match: one short blow of a pea whistle. | 沒有 | `9068087adac3ab8dbe0840c2166ba3d68eeb6ad620a3fc62a39ee97a512d400c` |
| `whistle_long.mp3` | 音效 | `show/sound/sounds.py` 的 `whistle_long` | The half or the match is over: two short blows and a long one. | 沒有 | `65c39a283842f35a5af31e41cfac9cb259b07b5748e539037b606a25db35ad0a` |
| `whoosh.mp3` | 音效 | `show/sound/sounds.py` 的 `whoosh` | The foot misses: air, and nothing else; then the player lands on the seat of the trousers. | 沒有 | `fc75f1cb7c642f2ad12a9cbd260ed4798b51b2e667960b7758d7e9f53c277ab7` |
