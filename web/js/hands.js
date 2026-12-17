// Shapes of the two hands, as SVG path data (SPEC 4.6). Pure: no DOM.
//
// A hand is computed as a left hand. The right one is the same computation on
// mirrored coordinates. Every path always has the same commands, so CSS can
// animate from one position to the next.

const KAPPA = 0.5523; // control point distance of a quarter circle
// How much of the reach of a finger the whole hand follows.
const FOLLOW = { x: 0.45, y: 0.4 };
// How much of the movement of the hand the resting fingertips follow.
const DRIFT = 0.4;

// Per finger, in key units: knuckle offset from the home key (x) and from the
// home row (y), width, and how far above or below the key centre the tip rests.
const SHAPE = {
  p: { x: 0.28, y: 1.32, width: 0.66, tip: 0.26 },
  r: { x: 0.1, y: 1.52, width: 0.73, tip: 0.14 },
  m: { x: -0.02, y: 1.6, width: 0.77, tip: 0.07 },
  i: { x: -0.2, y: 1.54, width: 0.79, tip: 0.16 },
};
const ORDER = ['p', 'r', 'm', 'i']; // from the outer side of the hand to the thumb

const add = (a, b, s = 1) => ({ x: a.x + b.x * s, y: a.y + b.y * s });
const sub = (a, b) => ({ x: a.x - b.x, y: a.y - b.y });

// Axis of a finger: direction to the tip and the normal pointing to the thumb side.
function axis(base, tip) {
  const v = sub(tip, base);
  const length = Math.hypot(v.x, v.y) || 1;
  const d = { x: v.x / length, y: v.y / length };
  return { d, n: { x: -d.y, y: d.x }, length };
}

function finger(base, tip, width) {
  const { d, n, length } = axis(base, tip);
  const r = width * 0.43;
  const apex = add(tip, d, r);
  const outerTip = add(tip, n, -r);
  const innerTip = add(tip, n, r);
  const middle = add(base, d, length * 0.5);
  return {
    base, tip, width, d, n, length, r, outerTip,
    outerBase: add(base, n, -width / 2),
    innerBase: add(base, n, width / 2),
    // Up the outer side, around the tip and back to the given point.
    around: (end) => [
      ['Q', add(middle, n, -width * 0.52), outerTip],
      ['C', add(outerTip, d, r * KAPPA), add(apex, n, -r * KAPPA), apex],
      ['C', add(apex, n, r * KAPPA), add(innerTip, d, r * KAPPA), innerTip],
      ['Q', add(middle, n, width * 0.52), end],
    ],
  };
}

function nail({ tip, d, n, r }) {
  const centre = add(tip, d, -r * 0.2); // low enough to leave the key label clear
  const long = r * 0.45;
  const short = r * 0.36;
  const top = add(centre, d, long);
  const bottom = add(centre, d, -long);
  const left = add(centre, n, -short);
  const right = add(centre, n, short);
  return [
    ['M', top],
    ['C', add(top, n, short * KAPPA), add(right, d, long * KAPPA), right],
    ['C', add(right, d, -long * KAPPA), add(bottom, n, short * KAPPA), bottom],
    ['C', add(bottom, n, -short * KAPPA), add(left, d, -long * KAPPA), left],
    ['C', add(left, d, long * KAPPA), add(top, n, -short * KAPPA), top],
  ];
}

function crease({ base, d, n, length, width }) {
  const at = add(base, d, length * 0.45);
  return [['M', add(at, n, -width * 0.22)], ['Q', add(at, d, width * 0.14), add(at, n, width * 0.22)]];
}

/**
 * side: 'l' or 'r'.
 * geometry: {unit, homes: {finger: {x, y}}, rowY, space: {x, y}}, in pixels.
 * targets: {finger: {x, y}} for the fingers that reach for a key; thumbs stay where they are.
 * Returns {outline, details, fingers: {finger: path}}.
 */
export function handPaths(side, geometry, targets = {}) {
  const { unit, rowY } = geometry;
  const mirror = side === 'l' ? 1 : -1;
  const local = (p) => ({ x: p.x * mirror, y: p.y });
  const write = (commands) => commands.map(([command, ...points]) => command + points
    .map((p) => `${(p.x * mirror).toFixed(1)} ${p.y.toFixed(1)}`).join(' ')).join('');

  const homes = Object.fromEntries(ORDER.map((f) => [f, local(geometry.homes[side + f])]));
  // Measured from the index finger, not from the space bar, so that both thumbs match.
  const thumbHome = { x: homes.i.x + unit * 0.9, y: geometry.space.y + unit * 0.3 };

  // The hand moves part of the way towards the key; the finger does the rest.
  // Hands slide sideways more readily than up and down.
  let move = { x: 0, y: 0 };
  for (const f of ORDER) {
    if (!targets[side + f]) continue;
    const reach = sub(local(targets[side + f]), homes[f]);
    move = add(move, { x: reach.x * FOLLOW.x, y: reach.y * FOLLOW.y });
  }
  // A tip on its key stays below the centre, so that the label can still be read.
  const tipOf = (name, rest, low) => (targets[side + name]
    ? add(local(targets[side + name]), { x: 0, y: low * unit })
    : add(rest, move, DRIFT));

  const fingers = ORDER.map((f) => {
    const shape = SHAPE[f];
    const base = add({ x: homes[f].x + shape.x * unit, y: rowY + shape.y * unit }, move);
    const rest = add(homes[f], { x: 0, y: shape.tip * unit });
    return finger(base, tipOf(f, rest, shape.tip), shape.width * unit);
  });
  const index = homes.i;
  const pinky = homes.p;
  const at = (x, y) => add({ x, y: rowY + y * unit }, move);
  // The thumb rests on the space bar, so pressing it moves nothing.
  const thumb = finger(at(index.x - 0.55 * unit, 2.85), add(thumbHome, move, DRIFT), 0.86 * unit);
  const wristOuter = at(pinky.x + 0.3 * unit, 3.7);
  const wristInner = at(index.x - 0.35 * unit, 3.7);

  // Where two fingers part, a little above their knuckles.
  const crotch = (a, b) => {
    const middle = add(a.innerBase, sub(b.outerBase, a.innerBase), 0.5);
    return add(middle, add(a.d, b.d), 0.15 * unit);
  };
  const crotches = [0, 1, 2].map((i) => crotch(fingers[i], fingers[i + 1]));
  const [little, , , pointer] = fingers;

  const outline = [
    ['M', wristOuter],
    ['C', add(wristOuter, { x: -0.25 * unit, y: -0.8 * unit }),
      add(little.outerBase, { x: -0.3 * unit, y: unit }), little.outerBase],
    ...fingers.flatMap((f, i) => f.around(crotches[i] ?? f.innerBase)),
    // The web between the index finger and the thumb.
    ['C', add(pointer.innerBase, { x: 0, y: 0.45 * unit }),
      add(thumb.outerTip, thumb.d, -0.35 * unit), thumb.outerTip],
    ...thumb.around(add(thumb.base, thumb.n, thumb.width / 2)).slice(1, 3),
    // The ball of the thumb, down to the wrist.
    ['C', add(add(thumb.tip, thumb.n, thumb.r), thumb.d, -0.9 * unit),
      add(wristInner, { x: 0.55 * unit, y: -0.85 * unit }), wristInner],
  ];

  const all = [...fingers, thumb];
  const names = [...ORDER, 't'];
  return {
    outline: write(outline),
    details: write([...all.flatMap(nail), ...fingers.flatMap(crease)]),
    fingers: Object.fromEntries(all.map((f, i) => [side + names[i], write([
      ['M', f.outerBase], ...f.around(f.innerBase), ['Q', add(f.base, f.d, -f.width * 0.25), f.outerBase], ['Z'],
    ])])),
  };
}
