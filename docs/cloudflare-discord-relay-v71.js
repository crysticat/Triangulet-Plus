// Cloudflare Worker for Triangulet Plus Discord rare-pull relay.
// Configure a Worker Secret named DISCORD_WEBHOOK_URL and a Rate Limiting
// binding named RATE_LIMITER (2 requests per 60 seconds per IP).

const allowedRarities = new Set(["Mystical", "Chroma"]);

function reply(status, body) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "content-type": "application/json; charset=utf-8",
      "cache-control": "no-store",
      "access-control-allow-origin": "*",
      "access-control-allow-methods": "POST, OPTIONS",
      "access-control-allow-headers": "content-type",
    },
  });
}

function clean(value, max = 80) {
  return String(value ?? "")
    .replace(/[\r\n\t]/g, " ")
    .replace(/@everyone/gi, "@ everyone")
    .replace(/@here/gi, "@ here")
    .replace(/<@/g, "< @")
    .trim()
    .slice(0, max);
}

export default {
  async fetch(request, env) {
    if (request.method === "OPTIONS") return new Response(null, {
      status: 204,
      headers: {
        "access-control-allow-origin": "*",
        "access-control-allow-methods": "POST, OPTIONS",
        "access-control-allow-headers": "content-type",
      },
    });
    if (request.method === "GET") return new Response("Triangulet Plus Discord relay is online.", {
      headers: { "cache-control": "no-store" },
    });
    if (request.method !== "POST") return reply(405, { error: "POST required" });

    const length = Number(request.headers.get("content-length") || 0);
    if (length > 4096) return reply(413, { error: "request too large" });

    let data;
    try {
      data = await request.json();
    } catch {
      return reply(400, { error: "invalid JSON" });
    }

    let discordPayload;
    if (data?.type === "test") {
      discordPayload = {
        username: "Triangulet Plus",
        content: "Triangulet Plus Discord relay test — rare pulls will appear here.",
        allowed_mentions: { parse: [] },
        embeds: [{
          title: "Relay connected",
          description: "The Discord relay is working.",
          color: 0x3B8CFF,
        }],
      };
    } else {
      const rarity = clean(data?.rarity, 20);
      if (!allowedRarities.has(rarity)) return reply(400, { error: "only Mystical or Chroma pulls are accepted" });

      const username = clean(data?.username, 40) || "Triangulet player";
      const trian = clean(data?.trian, 80);
      const capsule = clean(data?.capsule, 50);
      if (!trian || !capsule) return reply(400, { error: "trian and capsule are required" });

      discordPayload = {
        username: "Triangulet Plus",
        content: "**" + username + "** just pulled a **" + rarity + "**!",
        allowed_mentions: { parse: [] },
        embeds: [{
          title: rarity + " pulled!",
          description: "**" + trian + "** from the **" + capsule + "** capsule",
          color: rarity === "Chroma" ? 0x50F0E6 : 0xFF64BE,
        }],
      };
    }

    if (!env.DISCORD_WEBHOOK_URL) return reply(503, { error: "relay webhook secret is not configured" });
    if (!env.RATE_LIMITER) return reply(503, { error: "rate limiter binding is not configured" });

    const ip = request.headers.get("CF-Connecting-IP") || "unknown";
    const limited = await env.RATE_LIMITER.limit({ key: ip });
    if (!limited.success) return reply(429, { error: "rate limit exceeded" });

    let target;
    try {
      target = new URL(env.DISCORD_WEBHOOK_URL);
    } catch {
      return reply(503, { error: "relay webhook secret is invalid" });
    }
    if (target.protocol !== "https:" || !["discord.com", "discordapp.com"].includes(target.hostname.toLowerCase()) ||
        !target.pathname.startsWith("/api/webhooks/")) {
      return reply(503, { error: "relay webhook secret is invalid" });
    }

    let response;
    try {
      response = await fetch(target.toString(), {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(discordPayload),
      });
    } catch {
      return reply(502, { error: "could not reach Discord" });
    }
    if (!response.ok) return reply(502, { error: "Discord returned HTTP " + response.status });
    return reply(200, { ok: true });
  },
};
