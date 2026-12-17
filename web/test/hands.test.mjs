import assert from 'node:assert/strict';
import { test } from 'node:test';
import { handPaths } from '../js/hands.js';

// A keyboard with 50px units, as keyboard.js would measure it.
const U = 50;
const at = (x, y) => ({ x: x * U, y: y * U });
const geometry = {
  unit: U,
  homes: {
    lp: at(2.25, 2), lr: at(3.25, 2), lm: at(4.25, 2), li: at(5.25, 2),
    ri: at(8.25, 2), rm: at(9.25, 2), rr: at(10.25, 2), rp: at(11.25, 2),
  },
  rowY: 2 * U,
  space: at(6.875, 3.6),
};

const points = (path) => [...path.matchAll(/(-?[\d.]+) (-?[\d.]+)/g)].map((m) => ({ x: Number(m[1]), y: Number(m[2]) }));
const commands = (path) => path.replace(/[^A-Z]/g, '');
// The point of a finger path farthest from its base, the first point of the path.
const tipOf = (path) => {
  const all = points(path);
  const from = (p) => Math.hypot(p.x - all[0].x, p.y - all[0].y);
  return all.reduce((a, b) => (from(b) > from(a) ? b : a));
};
const near = (a, b, distance, message) => assert.ok(Math.hypot(a.x - b.x, a.y - b.y) <= distance,
  `${message}: ${JSON.stringify(a)} is far from ${JSON.stringify(b)}`);

test('at rest each fingertip is on its home key and the thumbs are on the space bar', () => {
  for (const side of ['l', 'r']) {
    const hand = handPaths(side, geometry);
    assert.deepEqual(Object.keys(hand.fingers), ['p', 'r', 'm', 'i', 't'].map((f) => side + f));
    for (const f of ['p', 'r', 'm', 'i']) near(tipOf(hand.fingers[side + f]), geometry.homes[side + f], 0.8 * U, side + f);
    near(tipOf(hand.fingers[`${side}t`]), geometry.space, 1.5 * U, `${side}t`);
    for (const path of [hand.outline, hand.details, ...Object.values(hand.fingers)]) {
      assert.match(path, /^M/);
      assert.doesNotMatch(path, /NaN|Infinity|undefined/);
    }
  }
});

test('the right hand mirrors the left one', () => {
  // Homes placed symmetrically around x = 0.
  const mirrored = (side) => Object.fromEntries(['p', 'r', 'm', 'i'].map((f, i) => [side[0] + f, at(side[1] * (4.5 - i), 2)]));
  const symmetric = { ...geometry, homes: { ...mirrored(['l', -1]), ...mirrored(['r', 1]) }, space: at(0, 3.6) };
  const left = points(handPaths('l', symmetric).outline);
  const right = points(handPaths('r', symmetric).outline);
  assert.deepEqual(right, left.map((p) => ({ x: -p.x, y: p.y })));
});

test('the active finger moves to the key, and the paths stay animatable', () => {
  const rest = handPaths('l', geometry);
  const key = at(1.5, 0); // the "1" key
  const reaching = handPaths('l', geometry, { lp: key });
  near(tipOf(reaching.fingers.lp), key, 0.8 * U, 'pinky');
  assert.notEqual(reaching.outline, rest.outline);
  assert.equal(commands(reaching.outline), commands(rest.outline));
  assert.equal(commands(reaching.details), commands(rest.details));
  for (const finger of Object.keys(rest.fingers)) assert.equal(commands(reaching.fingers[finger]), commands(rest.fingers[finger]));
  // The other hand, and a key press by a thumb, move nothing.
  assert.deepEqual(handPaths('r', geometry, { lp: key }), handPaths('r', geometry));
  assert.deepEqual(handPaths('r', geometry, { rt: geometry.space }), handPaths('r', geometry));
});
