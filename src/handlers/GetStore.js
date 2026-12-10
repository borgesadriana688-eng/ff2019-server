'use strict';

const fs = require('fs');
const path = require('path');
const { requireAccount } = require('./_shared');

// Build a catalogue from real weapon-skin IDs present in the bundled CSV so the
// store is not limited to a handful of hand-picked entries.
function loadStoreItems() {
  const items = [];
  const seen = new Set();
  try {
    const csvPath = path.join(__dirname, '..', '..', 'protocol', 'WeaponSkin.csv');
    const raw = fs.readFileSync(csvPath, 'utf8');
    const lines = raw.split(/\r?\n/);
    for (const line of lines.slice(1)) {
      const sid = (line.split(',')[0] || '').trim();
      if (!/^\d+$/.test(sid)) continue;
      const id = Number(sid);
      if (seen.has(id)) continue;
      seen.add(id);
      items.push([id, 1200 + (items.length % 8) * 100, 0]);
      if (items.length >= 60) break;
    }
  } catch (e) {
    // fall back to a small static list if the CSV is unavailable
  }
  if (items.length === 0) {
    items.push([102000001, 0, 0], [203000001, 1500, 0], [907000010, 2500, 0]);
  }
  return items;
}

const STORE = loadStoreItems();

function handleGetStore(reqObj, ctx) {
  const account = requireAccount(ctx);
  if (!account) return {};

  return {
    store_items: STORE.map(([item_id, coins_price, gems_price], i) => ({
      store_id: 1,
      sort_id: i + 1,
      item_id,
      added_time: '2020-01-01 00:00:00',
      expire_time: '2030-12-31 23:59:59',
      coins_price,
      gems_price,
      tag_type: i < 2 ? 3 : 0,
      tag_value: 0,
      limited_purchase_times: 0,
      purchase_times: 0,
      is_new: i < 2,
      is_original_type_remain: true,
      is_recommended: i < 4,
      language: reqObj.language || 'en'
    }))
  };
}

module.exports = {
  endpoint: 'GetStore',
  reqType: 'CSGetStoreReq',
  resType: 'CSGetStoreRes',
  handler: handleGetStore
};
