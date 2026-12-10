'use strict';

const { requireAccount } = require('./_shared');

function handleMajorModifyNickname(reqObj, ctx) {
  const account = requireAccount(ctx);
  if (!account) return {};
  const name = reqObj && reqObj.nickname ? String(reqObj.nickname).trim() : '';
  if (name) {
    account.nickname = name;
    ctx.savePlayer();
  }
  return { nickname: account.nickname || name || '' };
}

module.exports = {
  endpoint: 'MajorModifyNickname',
  reqType: 'CSModifyNicknameReq',
  resType: 'CSModifyNicknameRes',
  handler: handleMajorModifyNickname
};
