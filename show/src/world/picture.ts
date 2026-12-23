/** Where the islands are in the picture of the whole park, as shares of its width and height. From the layout.json that comes with the pictures. */
export type Place = {id: string; /** The middle of the waterline. */ x: number; y: number; /** How wide the shore is. */ shore: number; /** Everything that belongs to the island: left, top, width, height. */ box: [number, number, number, number]; /** Where its name goes, when below the island is not a good place. */ sign?: [number, number]};
type Picture = {w: number; h: number; places: Place[]; /** Open water for boats: from, to. */ lanes: [number, number, number, number][]; /** For islands the picture does not know: x, y, shore. */ spare: [number, number, number][]};

export const WIDE: Picture = {
  w: 1920, h: 1080,
  places: [
    {id: "gate", x: 0.5, y: 0.7859, shore: 0.386, box: [0.3151, 0.465, 0.3811, 0.483]},
    {id: "reversi", x: 0.176, y: 0.6076, shore: 0.31, box: [0.0229, 0.1937, 0.3067, 0.4795]},
    {id: "hearts", x: 0.8354, y: 0.6208, shore: 0.273, box: [0.7042, 0.3657, 0.2721, 0.3168]},
    {id: "lighthouse", x: 0.6372, y: 0.5011, shore: 0.128, box: [0.5724, 0.3, 0.1277, 0.2146], sign: [0.637, 0.262]},
    {id: "ninetynine", x: 0.7472, y: 0.4425, shore: 0.139, box: [0.6749, 0.24, 0.157, 0.2094]},
    {id: "bluff", x: 0.392, y: 0.4818, shore: 0.211, box: [0.284, 0.2844, 0.2163, 0.2105], sign: [0.37, 0.505]},
    {id: "snow", x: 0.8578, y: 0.8834, shore: 0.257, box: [0.7333, 0.6926, 0.2531, 0.2685], sign: [0.79, 0.94]},
    {id: "market", x: 0.1491, y: 0.8798, shore: 0.262, box: [0.0132, 0.7214, 0.2839, 0.2338], sign: [0.21, 0.94]},
  ],
  lanes: [[0.33, 0.545, 0.43, 0.56], [0.3, 0.975, 0.45, 0.965], [0.73, 0.98, 0.56, 0.97]],
  spare: [[0.34, 0.665, 0.13], [0.62, 0.62, 0.1], [0.1, 0.84, 0.14], [0.9, 0.86, 0.14], [0.55, 0.38, 0.05]],
};
export const TALL: Picture = {
  w: 1080, h: 1920,
  places: [
    {id: "gate", x: 0.5, y: 0.7761, shore: 0.676, box: [0.1794, 0.5931, 0.6702, 0.2923], sign: [0.5, 0.888]},
    {id: "reversi", x: 0.2849, y: 0.5471, shore: 0.461, box: [0.0628, 0.3365, 0.4555, 0.2474], sign: [0.27, 0.59]},
    {id: "hearts", x: 0.733, y: 0.6017, shore: 0.466, box: [0.5019, 0.4588, 0.4615, 0.1887], sign: [0.8, 0.652]},
    {id: "lighthouse", x: 0.4549, y: 0.4368, shore: 0.201, box: [0.3545, 0.3372, 0.1977, 0.1072], sign: [0.455, 0.312]},
    {id: "ninetynine", x: 0.1434, y: 0.4104, shore: 0.257, box: [0.0087, 0.2871, 0.2816, 0.1292], sign: [0.16, 0.262]},
    {id: "bluff", x: 0.7081, y: 0.4863, shore: 0.461, box: [0.4766, 0.3492, 0.4787, 0.1516], sign: [0.73, 0.324]},
    {id: "snow", x: 0.771, y: 0.9255, shore: 0.384, box: [0.5836, 0.8346, 0.3791, 0.1442], sign: [0.69, 0.822]},
    {id: "market", x: 0.2252, y: 0.9239, shore: 0.381, box: [0.0358, 0.8545, 0.4002, 0.1209], sign: [0.2, 0.836]},
  ],
  lanes: [[0.02, 0.6, 0.48, 0.597], [0.02, 0.815, 0.17, 0.81], [0.45, 0.975, 0.57, 0.97]],
  spare: [[0.15, 0.71, 0.27], [0.87, 0.71, 0.2], [0.2, 0.93, 0.26], [0.8, 0.94, 0.26], [0.55, 0.33, 0.1]],
};
