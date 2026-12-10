/** PurchaseGacha (CSLotteryReq -> CSLotteryRes). Free test Lucky Royale draws. */
'use strict';
const { requireAccount } = require('./_shared');
const AWARD_TYPE_ITEM = 1;
const POOL = [211000000, 203000001, 203000166, 204000001, 205000001, 102000005, 102000006, 907192401, 907192411, 907192501, 907192601, 907192701, 907192801];
const RARE = 102000005;

function handlePurchaseGacha(reqObj, ctx) {
  const account = requireAccount(ctx);
  if (!account) return {};
  const count = Number(reqObj.gacha_type) === 2 ? 10 : 1;
  const won = [];
  for (let i = 0; i < count; i++) won.push(POOL[Math.floor(Math.random() * POOL.length)]);

  account.backpack = account.backpack || { items: [] };
  account.backpack.items = Array.isArray(account.backpack.items) ? account.backpack.items : [];
  for (const id of won) {
    const existing = account.backpack.items.find(x => Number(x.id) === id);
    if (existing) existing.cnt = Number(existing.cnt || 0) + 1;
    else account.backpack.items.push({ id, cnt: 1, item_status: 1, left_use_times: -1, history_owned_cnt: 1, expire_time: 0, left_expire_time: 0 });
  }
  ctx.savePlayer();

  return {
    lottery_goods: won.map(id => ({
      origin_award_type: AWARD_TYPE_ITEM, origin_award_id: id, origin_award_num: 1,
      dest_award_type: AWARD_TYPE_ITEM, dest_award_id: id, dest_award_num: 1
    })),
    reward_goods: [], extra_one_goods: [], lottery_count_weekly: count,
    next_free_time: 0, limit_purchase_count_one: 9999, limit_purchase_count_ten: 9999,
    not_got_num: 0, first_draw_reward_num: 0, exchange_item_num: [],
    has_big_reward: won.includes(RARE), act_goods_ids: [], act_progress: 0,
    energy_gacha_buff_display_one: 0, energy_gacha_buff_display_ten: 0
  };
}
module.exports = { endpoint: 'PurchaseGacha', reqType: 'CSLotteryReq', resType: 'CSLotteryRes', handler: handlePurchaseGacha };
