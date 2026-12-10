'use strict';

const { requireAccount } = require('./_shared');

function handleGetNewVaultItemDesc(reqObj, ctx) {
  if (!requireAccount(ctx)) return {};
  return { new_vault_items: [] };
}

module.exports = {
  endpoint: 'GetNewVaultItemDesc',
  reqType: null,
  resType: 'CSGetNewVaultItemDescRes',
  handler: handleGetNewVaultItemDesc
};
