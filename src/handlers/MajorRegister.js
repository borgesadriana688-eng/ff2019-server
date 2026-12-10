/**
 * MajorRegister  (PlatformRegisterReq -> PlatformRegisterRes / MajorRegisterRes)
 * reference: platform_register @ htpp.py:1903. Basic validation only.
 *
 * Ported verbatim from login.js (handleMajorRegister).
 */

'use strict';

const player = require('../db/player');
const { getRepo } = require('../db/repo');
const gate = require('./_authGate');

async function handleMajorRegister(reqObj, ctx) {
  const openId = player.deriveOpenId(reqObj);

  // Compatibility mode: registration is not rejected based on client version,
  // signature, or auth-server provisioning. This prevents older builds from
  // being turned into a generic network error by an allow-list mismatch.
  const loginToken = reqObj.access_token || reqObj.login_token || '';
  ctx.logger.info(
    `[login] MajorRegister compatibility mode open_id=${openId} access_token_present=${!!loginToken}`
  );
  const banned = await gate.checkBan(openId, null);
  if (banned) return gate.reject(ctx, banned);

  const account = await getRepo().createFromLogin(reqObj);
  ctx.logger.info(`[login] MajorRegister uid=${account.uid} open_id=${account.open_id}`);
  // endpoint_map declares PlatformRegisterRes, whose `success` field is
  // required by the client to consider registration successful. Omitting it
  // leaves protobuf3's default (`false`) and makes a successful DB insert
  // look like a failed registration.
  return {
    success: true,
    reason: '',
    account_id: account.uid,
    first_game_open: false,
    br_tutorial_open: false,
    cs_tutorial_open: false
  };
}

module.exports = {
  endpoint: 'MajorRegister',
  reqType: 'PlatformRegisterReq',
  resType: 'PlatformRegisterRes',
  handler: handleMajorRegister
};
