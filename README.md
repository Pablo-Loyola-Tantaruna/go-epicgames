# go-epicgames

A Go client for the Epic Games services that hold a player's library: signing in, listing the
games and DLC an account owns, reading their catalog details, offers and prices, and reading
the player's achievements.

It is unofficial. It is not affiliated with, endorsed by or supported by Epic Games, and the
services it talks to are not a public API: Epic can change them without notice.

## Status

Early. There is no client yet. The work goes in this order:

1. [docs/epic-games-services.md](docs/epic-games-services.md) describes how the services work.
2. A prototype checks every statement in it against Epic.
3. The client is written from the checked description.

Until a `v1`, any release may change the interface.

## Scope

The client reads. It signs in with an authorization code the player gets from Epic, keeps that
sign-in fresh, and reads the library, the catalog, the store's offers and achievements. It does not install, launch
or update games.

It keeps nothing between calls: the caller holds the sign-in, supplies the HTTP client, and
decides what to store and where.

## Origin

go-epicgames was first written for [Nexorious](https://github.com/drzero42/nexorious), a
self-hosted game collection manager, and does not depend on it.

## Licence

MIT. See [LICENSE](LICENSE).
