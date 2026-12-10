const express = require('express');
const router = express.Router();

// Base publica do servidor (Render usa LIVE_DOMAIN; local usa o host da request).
function baseUrl(req) {
  const env = process.env.LIVE_DOMAIN || process.env.SERVER_URL || '';
  if (env) return env.replace(/\/+$/, '');
  return `${req.protocol}://${req.get('host')}`;
}

// O cliente pede /downloads/freefire/<versao>/localconfig.json no boot.
// Sem isso ele 404 e fecha antes de criar a pasta de dados.
router.get('/downloads/freefire/:version/localconfig.json', (req, res) => {
  res.json({ verAddr: baseUrl(req) + '/live/' });
});

// Manifest vazio: o cliente só precisa de 200 pra seguir.
router.get('/downloads/freefire/:version/manifest.json', (req, res) => {
  res.json({
    version: process.env.GAME_VERSION || '1.68.1',
    files: []
  });
});

module.exports = router;
