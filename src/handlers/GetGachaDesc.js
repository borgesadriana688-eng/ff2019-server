/** GetGachaDesc (CSGetGachaDescRes) — stable Lucky Royale catalogue. */
'use strict';

const { requireAccount } = require('./_shared');

const CHEST_ID = 1001;
const ITEMS = [
  [203000181, 3], [203000001, 2], [203000166, 2],
  [204000001, 1], [205000001, 1], [211000000, 1],
  [102000005, 1], [102000006, 0],
  [907192401, 2], [907192411, 2], [907192501, 2], [907192601, 2], [907192701, 2], [907192801, 2]
];

function handleGetGachaDesc(reqObj, ctx) {
  if (!requireAccount(ctx)) return {};
  return {
    gacha_desc_list: [{
      chest_id: CHEST_ID,
      chest_type: {
        chest_id: CHEST_ID,
        priority: 1,
        coin_type: 2,
        start_time_stamp: 0,
        end_time_stamp: 0,
        once_price: 0,
        ten_price: 0,
        once_num: 1,
        ten_num: 10,
        color_id: 2,
        extra_reward: false
      },
      item_list_with_jackpot: [{
        jackpot: 0,
        items: ITEMS.map(([item_id, reward_level], i) => ({
          item_id,
          is_show: true,
          item_num: 1,
          reward_level,
          id: i + 1,
          weight: reward_level >= 3 ? 1 : 10
        }))
      }]
    }]
  };
}

module.exports = {
  endpoint: 'GetGachaDesc',
  reqType: null,
  resType: 'CSGetGachaDescRes',
  handler: handleGetGachaDesc
};
