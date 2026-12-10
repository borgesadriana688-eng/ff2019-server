'use strict';

/**
 * GAMEOPENINGINFO: the mode-select catalogue exposed to the 1.70 client.
 *
 * The important contract is that each entry keeps its own map_id/game_mode/
 * match_mode.  Ranked BR is match_mode 5; ranked CS is match_mode 6.
 * Normal BR is match_mode 1.  Training/Lone Wolf keep their own game modes. Lone Wolf uses Fight Club map 11 / game mode 43.
 */
const { EProtocol, EMatchmaking } = require('../protocol');

const OPEN = (map_id, game_mode, match_mode, sort_id, tips, limit = '48') => ({
  map_id,
  game_mode,
  match_mode,
  sort_id,
  start_time: '00:00',
  end_time: '23:59',
  is_new: false,
  is_live_open: true,
  config_start_time: '2020-01-01 00:00:00',
  config_end_time: '2035-12-31 23:59:59',
  weekday: '1;2;3;4;5;6;7',
  tips,
  language: 'en',
  limited_count: 0,
  tag: 1,
  player_count_limit: limit,
  difficulty: '1',
  visual_map: 'https://foices.github.io/minhas_resources/contra_squad.png'
});

// BR maps known by the 1.70 configuration: Bermuda=1, Purgatory=3,
// Alpine=22, Kalahari=14, and the fifth BR rotation map=4.
const BR_MAPS = [1, 3, 22, 14, 4];

const OPEN_MODES = [
  // Battle Royale — normal and ranked, each map is its own queue.
  ...BR_MAPS.map((map, i) => OPEN(map, 1, 1, i, 'Battle Royale', '48')),
  ...BR_MAPS.map((map, i) => OPEN(map, 1, 5, 10 + i, 'Ranked Battle Royale', '48')),

  // Clash Squad — normal and ranked are separate queues.
  OPEN(1, 15, 1, 20, 'Clash Squad', '8'),
  OPEN(1, 15, 6, 21, 'Ranked Clash Squad', '8'),

  // Other supported standalone modes.
  OPEN(7, 23, 5, 22, 'Training', '8'),
  OPEN(11, 43, 1, 23, 'Lone Wolf - Iron Cage', '2')
];

function handler(reqObj, ctx) {
  ctx.logger.info(
    `[tcp] GameOpeningInfo region="${reqObj.region || ''}" lang="${reqObj.language || ''}" ` +
    `-> ${OPEN_MODES.length} open mode(s)`
  );
  return {
    opening_info_list: { gameOpeningInfos: OPEN_MODES },
    timezone_offset_secs: -new Date().getTimezoneOffset() * 60
  };
}

module.exports = {
  protocol: EProtocol.MATCHMAKING,
  subcmd: EMatchmaking.GAMEOPENINGINFO,
  reqType: 'GameOpeningInfoReq',
  resType: 'GameOpeningInfoRes',
  handler
};
