'use strict';

const { requireAccount } = require('./_shared');

function handleGetLuckyWheelInfo(reqObj, ctx) {
  if (!requireAccount(ctx)) return {};
  const wheelId = (reqObj && reqObj.wheel_id) || 1;
  return {
    wheel_info: {
      wheel_id: wheelId,
      remain_free_refresh_times: 1,
      discount_info_list: [],
      current_shop_item_id_list: [],
      shop_item_info_list: []
    }
  };
}

module.exports = {
  endpoint: 'GetLuckyWheelInfo',
  reqType: 'CSGetLuckyWheelInfoReq',
  resType: 'CSGetLuckyWheelInfoRes',
  handler: handleGetLuckyWheelInfo
};
