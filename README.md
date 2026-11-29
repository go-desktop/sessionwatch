# sessionwatch

One session and power event API over macOS, Linux and Windows: the screen
locked or unlocked, the machine going to sleep or waking, the machine shutting
down. A program that holds something unlocked (a decrypted container, an open
vault, a mounted volume) closes it when the person has gone.

```go
import "github.com/go-desktop/sessionwatch"

ch, err := sessionwatch.Watch(ctx)
if err != nil {
	// Nothing is watched. A caller that guards a secret fails closed here.
	// errors.Is(err, sessionwatch.ErrUnsupported): this system has no source.
	return err
}
for ev := range ch {
	if ev.Gone() { // Lock, Sleep or Shutdown
		closeTheVault()
	}
}
```

Pure Go, `CGO_ENABLED=0`, one module per backend:

| System  | Source                                   | Events                                  |
|---------|------------------------------------------|-----------------------------------------|
| Linux   | [go-freedesktop/logind] (D-Bus)          | Lock, Unlock, Sleep, Resume, Shutdown   |
| Windows | [go-mswin/sessionwatch] (WTS and power)  | Lock, Unlock, Sleep, Resume, Shutdown   |
| macOS   | [go-macos/sessionwatch] (notifications)  | Lock (also a switched-out session), Sleep |
| other   | none: `Watch` returns `ErrUnsupported`   |                                         |

[go-freedesktop/logind]: https://github.com/go-freedesktop/logind
[go-mswin/sessionwatch]: https://github.com/go-mswin/sessionwatch
[go-macos/sessionwatch]: https://github.com/go-macos/sessionwatch

## API

- `type Event`: `Lock`, `Unlock`, `Sleep`, `Resume`, `Shutdown`; `String()`;
  `Gone()` is true for Lock, Sleep and Shutdown.
- `Watch(ctx) (<-chan Event, error)`: returns once the source is in place, closes
  the channel when `ctx` ends or the source goes away.
- `ErrUnsupported`: no source on this system (also 32-bit Windows).
- `Logf`, `LogTo(w)`: which source is active; silent by default.

## Fail closed

An error from `Watch` always means "nothing is being watched". An error that
wraps `ErrUnsupported` says the system has no source at all; any other is a
source that exists and could not be reached (no system bus, no login session, no
run loop on macOS). A caller that must not leave a secret unprotected refuses to
proceed on either, unless the person opted out.

## What differs by system

- macOS delivers one departure (Lock or Sleep) and then closes the channel, and
  needs the main thread's run loop, which the caller runs (`objc.RunMainLoop`).
  Without it the source falls back to polling.
- Linux and Windows keep delivering until the context ends. A reader that falls
  behind loses the newest events on Windows (16 buffered) and holds the watcher
  back on Linux, so read promptly.

## Tests

The mapping of every backend is tested at 100 % of statements on its own
operating system (darwin, linux and windows lanes of CI), the real source is
started and stopped there, and every other platform must compile and answer
`ErrUnsupported`. CI also runs `govulncheck` on all three systems.

## License

BSD-3-Clause.
