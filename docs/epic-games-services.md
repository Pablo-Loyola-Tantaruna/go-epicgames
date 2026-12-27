# Epic Games services

How the Epic Games services that hold a player's library work, as far as this client needs
them. The client is written from this page.

**Nothing here is validated yet.** Each statement is our understanding until the prototype has
seen Epic do it. A statement Epic confirms gets `[validated YYYY-MM-DD]` after it; one Epic
contradicts is corrected first. [Not yet known](#not-yet-known) lists what we could not settle
without calling Epic.

## Client identity

Every call presents itself as the Epic Games Launcher.

- **Client id:** `34a02cf8f4414e29b15921876da36f9a`
- **Client secret:** `daafbccc737745039dffe53d94fc76cf`
- **User-agent, all services but the store's GraphQL:**
  `UELauncher/11.0.1-14907503+++Portal+Release-Live Windows/10.0.19041.1.256.64bit`
- **User-agent, the store's GraphQL:** `EpicGamesLauncher/14.0.8-22004686+++Portal+Release-Live`

A sign-in belongs to the client id it was made with: it can only be renewed with the same id
and secret.

The user-agents matter. Epic has refused or challenged requests over them before; see
[What has changed before](#what-has-changed-before).

## Signing in

### Getting an authorization code

The player opens this address in a browser where they are signed in to Epic:

```
https://www.epicgames.com/id/api/redirect?clientId=34a02cf8f4414e29b15921876da36f9a&responseType=code
```

Epic answers with a JSON document whose `authorizationCode` is the code. A player who is not
signed in is sent there through Epic's login page:

```
https://www.epicgames.com/id/login?redirectUrl=<the address above, URL-encoded>
```

The code is short-lived and works once.

### Exchanging the code

```
POST https://account-public-service-prod03.ol.epicgames.com/account/api/oauth/token
Authorization: Basic <client id:client secret>
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&code=<code>&token_type=eg1
```

The answer is a JSON document. The fields this client uses:

| Field | Meaning |
|---|---|
| `access_token` | Sent as `Authorization: bearer <token>` on every other call |
| `expires_at` | When the access token stops working |
| `refresh_token` | Exchanged for a new sign-in |
| `refresh_expires_at` | When the refresh token stops working |
| `account_id` | The player's Epic account id |
| `displayName` | The player's display name |

### Renewing

Same request, with `grant_type=refresh_token&refresh_token=<token>&token_type=eg1`. The answer
has the same shape as a new sign-in and replaces it whole.

Each renewal appears to give a new refresh token and to end the old one. So one sign-in cannot
be used from two places: whichever renews first leaves the other with a dead token. A caller
must store the renewed sign-in before doing anything else with it.

### Checking a sign-in

```
GET https://account-public-service-prod03.ol.epicgames.com/account/api/oauth/verify
Authorization: bearer <access token>
```

answers with the token's details while the access token is good.

### A refused sign-in

Epic reports a failure as a JSON document with an `errorCode`. The ones that matter:

- `errors.com.epicgames.account.auth_token.invalid_refresh_token`: the refresh token is spent,
  expired or revoked. The player must sign in again.
- `errors.com.epicgames.oauth.corrective_action_required`: Epic wants the player to do
  something first, such as accept a new EULA or privacy policy, on Epic's own site. The
  sign-in is not dead; it is refused until they have.

## The library

Two services list what an account owns.

### Launcher assets

```
GET https://launcher-public-service-prod06.ol.epicgames.com/launcher/api/public/assets/Windows?label=Live
```

One answer, not paged: a list of the things the account can install on that platform. Each
has `appName`, `namespace`, `catalogItemId`, `buildVersion`, `assetId`, `labelName`,
`metadata` and `sidecarRvn`. `Windows` in the address is the platform: others (`Mac`, …) are
asked for the same way, and the caller chooses which.

It lists only what can be installed, so it misses whatever an account owns that has nothing to
download.

### Library items

```
GET https://library-service.live.use1a.on.epicgames.com/library/api/public/items?includeMetadata=true
```

Paged: the answer's `responseMetadata.nextCursor`, when present, is sent back as `cursor` for
the next page. Each record has `namespace`, `catalogItemId`, `appName` (not always present),
`productId`, `sandboxName`, `sandboxType`, `recordType`, `acquisitionDate` and `dependencies`.
The service also takes `limit`, `platform`, `excludeNs`, `includeNs` and `includeCategories`.

`acquisitionDate` is when the account got the thing.

Records worth knowing about:

- **Namespace `ue`** is Unreal Engine marketplace content, not games.
- **`sandboxType` `PRIVATE`** is something not released to the public; the catalog refuses to
  describe it (see below).
- **No `appName`**, or an `appName` of `1`: nothing a launcher could start. The account still
  owns it, so the client lists it and says what it is.

### Entitlements

```
GET https://entitlement-public-service-prod08.ol.epicgames.com/entitlement/api/account/<account id>/entitlements?start=<n>&count=1000
```

Paged by `start` and `count`. Lists what the account is entitled to, which is wider than
either list above.

### Which to use

Not decided. The client needs the one that gives every game and DLC an account owns with the
fewest calls; the prototype compares them on a real library.

## The catalog

Neither library list says what a thing is called or what kind of thing it is. The catalog
does, for one namespace at a time.

### Items

```
GET https://catalog-public-service-prod06.ol.epicgames.com/catalog/api/shared/namespace/<namespace>/bulk/items?id=<catalog item id>&includeDLCDetails=true&includeMainGameDetails=true&country=US&locale=en
```

`country` and `locale` are the caller's choice: they decide the language of the texts and
which regional details Epic gives.

The answer is a JSON object keyed by catalog item id. The fields we expect on an item:

| Field | Meaning |
|---|---|
| `id`, `namespace`, `title` | What it is |
| `description`, `longDescription` | Its texts, in the locale asked for |
| `developer`, `publisher` (or a seller) | Who made and sells it |
| `keyImages` | Its pictures, each with a `type` (cover, logo, …) and an address |
| `creationDate`, `lastModifiedDate` | When the catalog entry was made and last changed |
| `categories` | A list of `{"path": …}`: `games`, `applications`, `software`, `digitalextras`, `mods`, … |
| `mainGameItem` | Present on DLC: the game it belongs to, whose `id` is that game's catalog item id |
| `dlcItemList` | On a game: its DLC |
| `releaseInfo` | Per-platform release details, including the app's name |
| `customAttributes` | Free-form details, such as a third-party launcher the game needs |

**DLC** is an item with a `mainGameItem`. Its parent is the item with that id.

The table is what we expect, not a complete list: the prototype records every field Epic
gives.

The name `bulk` suggests several `id` parameters in one request. Whether that works, and up to
how many, is [not yet known](#not-yet-known), and it decides how expensive a large library is:
one request per item, sent many at a time, is what Epic rate-limits.

The catalog answers 403 for an item in a `PRIVATE` sandbox.

### Offers

```
GET https://catalog-public-service-prod06.ol.epicgames.com/catalog/api/shared/namespace/<namespace>/offers?start=<n>&count=1000
```

Paged by `start` and `count`. Lists what the store sells in a namespace: the base game, its
editions, its DLC. An offer is what a store page shows, and is a different thing from the
catalog item an account owns.

### Prices

An offer has a price, which depends on the country and changes with sales. Where the price is
read from (the offer itself, or the store's GraphQL service), and whether it needs a sign-in,
is [not yet known](#not-yet-known).

## Achievements

Achievements come from the store's GraphQL service, with the store user-agent:

```
POST https://launcher.store.epicgames.com/graphql
Authorization: bearer <access token>
```

Epic keeps achievements per namespace (which it also calls a sandbox), and answers for one at
a time.

The client offers everything Epic says about achievements, not only the counts.

### A game's achievements

`Achievement.productAchievementsRecordBySandbox`, given `sandboxId` and `locale`. We expect it
to hold:

- **For the game:** `totalAchievements`, `totalProductXP`, the achievement sets it is divided
  into (the base game's and each DLC's), and the platinum award with its rarity.
- **For each achievement:** its `name` (the identifier), whether it is `hidden`, the display
  name and description shown while locked and once unlocked, a flavour text, the locked and
  unlocked icon addresses, its `XP`, its tier (bronze, silver, gold, platinum), and its
  rarity: the share of players who have it.

The texts come in the `locale` asked for.

### A player's progress

`PlayerAchievement.playerAchievementGameRecordsBySandbox`, given `epicAccountId` and
`sandboxId`. We expect it to hold:

- **For the game:** `totalUnlocked`, `totalXP`, the player's progress per achievement set, and
  the awards the player holds, such as platinum, with the date each was earned.
- **For each achievement the player has touched:** its `achievementName`, whether it is
  `unlocked`, the `unlockDate`, the `progress` towards it, and its `XP`.

A namespace the player has never played has no record.

The field names above are what we expect, not what we have seen: the prototype reads the
service's answers and corrects this list. Write each query for every field Epic offers here.

## Hours played

We believe Epic keeps how long an account has played each game, and that the library service
gives it for the whole account in one call:

```
GET https://library-service.live.use1a.on.epicgames.com/library/api/public/playtime/account/<account id>/all
```

with one record per game holding its identifier and the total time. Both the address and the
shape are for the prototype to confirm.

## The wishlist

The store keeps a wishlist per account. We expect it can be read from the store's GraphQL
service with the player's sign-in. How is [not yet known](#not-yet-known).

## Rate limits

Epic publishes no limits. What is known:

- A limited request is answered **429**.
- Epic's own services may instead answer with the error code
  `errors.com.epicgames.common.throttled`, whose message says how many seconds to wait.
- The GraphQL host sits behind a separate limit, applied before Epic's service sees the
  request. It has been reached after about 180 achievement requests in a row, and about 25 in
  a row has been safe.
- The launcher assets and catalog services have both answered 429 to bursts.

## What has changed before

These services have changed about once a year in ways that broke clients:

- **December 2021:** the GraphQL service began to need its own user-agent.
- **September 2022:** a store user-agent newer than `14.0.8` got a captcha page, not an answer.
- **November 2023:** the catalog began answering 403 for items in a `PRIVATE` sandbox.
- **December 2023:** the web login began to need the launcher's user-agent.
- **December 2024 onward:** sign-ins refused with `corrective_action_required` until the
  player accepts a new EULA or privacy policy.
- **October 2025:** the GraphQL service moved host, to `launcher.store.epicgames.com`.
- **October 2026 onward:** achievement requests rate-limited as described above.

So the client should fail in a way that says which service answered what, and a caller should
be able to tell "Epic changed" from "the player must sign in again".

## Not yet known

For the prototype to settle:

- **Token lifetimes.** How long an access token and a refresh token last for this client id.
- **Renewal.** Whether every renewal really ends the old refresh token, and how soon.
- **A refused renewal.** The HTTP status that comes with `invalid_refresh_token`, and whether
  an expired token and a revoked one look the same.
- **Several ids per catalog request.** Whether `bulk/items` takes more than one `id`, the
  most it takes, and what it answers when one of them is refused.
- **The right library list.** Which of the three gives every owned game and DLC, and what
  each misses.
- **Hours played.** Whether the playtime call above exists as written, what it returns, and
  whether it counts play outside Epic's launcher.
- **The wishlist.** Whether and how a player's wishlist can be read.
- **Prices.** Where an offer's current and regular price come from, for a given country, and
  whether reading them needs a sign-in.
- **Every field.** What the catalog, the library lists and the achievement queries return
  beyond what this page lists.
- **Limits in numbers.** How many catalog and achievement requests Epic takes, how fast, what
  it sends with a 429 (a `Retry-After`?), and how long a limit lasts.
- **The answer to a wrong authorization code.** Status and error code, so a caller can tell a
  mistyped code from Epic being unreachable.
- **How a change would show.** What each service answers to a user-agent it no longer accepts.
