# ok

`ok` is a small cross-platform CLI tool that plays a sound effect based on a numeric argument.

## Behavior

- `ok` uses only the first command-line argument and ignores the rest.
- If no argument is provided, `ok` behaves as if `0` was provided.
- If the first argument cannot be parsed as a number, `ok` behaves as if `127` was provided.
- `0` plays `wavs/good.wav`.
- Any non-zero numeric value plays `wavs/bad.wav`.

The WAV files are embedded into the binary at build time.

## Audio Playback

`ok` writes the embedded sound to a temporary file and plays it with the platform audio command:

- macOS: `afplay /path/to/file`
- Windows: `powershell -c "(New-Object Media.SoundPlayer 'C:\path\file.wav').PlaySync()"`
- Linux: `aplay /path/to/file`

## Build

```sh
go build -o ok .
```

## Examples

```sh
ok
ok 0
ok 1
ok failed
```

## License

The `ok` command implementation is licensed under the MIT License. See [LICENSE](LICENSE).

The WAV sound files in `wavs/` were composed by the repository owner. They are available under a Creative Commons license that allows modification and redistribution.
