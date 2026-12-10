/** GetGachaInfo — state for the stable Lucky Royale chest. */
'use strict';
const { requireAccount } = require('./_shared');
const CHEST_ID = 1001;

function handleGetGachaInfo(reqObj, ctx) {
  if (!requireAccount(ctx)) return {};
  const chestId = Number(reqObj.chest_id) || CHEST_ID;
  return {
    gacha_info_list: [{
      chest_id: chestId,
      lottery_count_weekly: 0,
      exchanged_reward_list: [],
      next_free_time: 0,
      not_got_num: 0,
      limit_purchase_count_one: 9999,
      limit_purchase_count_ten: 9999,
      first_draw_reward_num: 0
    }],
    completion_backpack_list: []
  };
}
module.exports = { endpoint: 'GetGachaInfo', reqType: null, resType: 'CSGetGachaInfoRes', handler: handleGetGachaInfo };
