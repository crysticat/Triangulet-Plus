# v75

- Discord rare-pull alerts now send Mystical pulls only; Chroma pulls are filtered out in the app and rejected by the Cloudflare relay script
- added a Mystical-only relay regression test
- updated the Cloudflare Worker script; redeploy it in Cloudflare for the server-side filter to take effect
- includes Windows and Mac packages (Intel and Apple Silicon)

For Discord alerts, replace the Worker code with docs/cloudflare-discord-relay-v75.js and redeploy. Keep the Discord webhook URL in the Cloudflare Secret named DISCORD_WEBHOOK_URL.
