# QW Commander (qwc)

Browse [QuakeWorld Hub](https://hub.quakeworld.nu/) servers, players and demos
in your terminal. Build and run with Go 1.26 or newer.

```sh
go build .
./qwc
```

Run `./qwc -local-demos` to browse your local demo archive offline.

On first run, qwc copies [qwc.conf](qwc.conf) to `~/.config/qwc/qwc.conf`.
Edit it to set up downloads, hide demos by server name or remap keys.
