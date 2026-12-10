const { createBaseApp, finalizeApp } = require('./base');
const createProtocolRouter = require('../protocol/router');
const { AUTH_COMMANDS } = require('../protocol/authCommands');
const path = require('path');

// main server (port 3002): the AES/protobuf router for every NON-auth endpoint,
// plus the legacy JSON /api routes. The protocol router is mounted at '/' FIRST
// (before /api and before any body parser) so its express.raw() owns the raw
// game-protocol bodies; it calls next() for anything it doesn't match (auth
// commands, /api, /health).
module.exports = function createMainApp() {
  const app = createBaseApp();
  // Public custom banner asset used by the login splash.
  app.use('/assets', require('express').static(path.join(__dirname, '../../assets')));
  app.use('/', createProtocolRouter({ filter: (cmd) => !AUTH_COMMANDS.has(cmd) }));
  app.use('/api', require('../routes/index'));
  app.use('/', require('../routes/downloads'));
  return finalizeApp(app, 'main');
};
