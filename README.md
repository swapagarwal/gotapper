# Go Tapper

A terminal clone of Don't Tap the White Tile, in Go.

Press the arrow key corresponding to the black tile as quickly as possible.

### Installation

```
go get -u github.com/swapagarwal/gotapper
$GOPATH/bin/gotapper
```

### Controls

Use the arrow keys to tap the black tiles. Press the arrow key corresponding to the column in which the lowermost black tile is present.

(Alternate key bindings to arrow keys: h/j/k/l, a/s/d/f and z/x/c/v)

Game ends when you press the wrong key or time expires, whichever is earlier.

### Endless mode

Run `gotapper -endless` to play until your first wrong tap. The timer displays
**Endless** and correct taps still score points. Press Ctrl+C to quit.

<a href="https://asciinema.org/a/1oe4ougk3f4hff6e8p2h5c1fb?autoplay=1" target="_blank" title="Demo">
  ![Demo](https://asciinema.org/a/1oe4ougk3f4hff6e8p2h5c1fb.png)
</a>
