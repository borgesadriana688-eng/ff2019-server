'use strict';

const { requireAccount } = require('./_shared');

function handleGetLuckyWheelDesc(reqObj, ctx) {
  if (!requireAccount(ctx)) return {};
  const wheelId = (reqObj && reqObj.wheel_id) || 1;
  const now = Math.floor(Date.now() / 1000);
  return {
    wheel_desc: {
      wheel_id: wheelId,
      start_time_stamp: now - 86400,
      end_time_stamp: now + 86400 * 30,
      total_free_refresh_times: 1,
      refresh_currency_amount: 10,
      is_show_weight: false,
      discount_desc_list: [],
      shop_item_desc_list: []
    }
  };
}

module.exports = {
  endpoint: 'GetLuckyWheelDesc',
  reqType: null,
  resType: 'CSGetLuckyWheelDescRes',
  handler: handleGetLuckyWheelDesc
};
