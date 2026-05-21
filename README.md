# img-to-text

Pipe a PNG screenshot through stdin, get extracted text back via OpenCode Go (qwen3.6-plus).

## Dependencies

- Go 1.21+
- Fyne system deps: `libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev`
- `wl-copy` (for clipboard on Wayland)

## Build

```
go build -buildvcs=false -o img-to-text .
```

## Setup

Store your OpenCode API key:

```
mkdir -p ~/.config/img-to-text
echo "your-api-key" > ~/.config/img-to-text/key
chmod 600 ~/.config/img-to-text/key
```

Or export it: `export OPENCODE_API_KEY=your-api-key`

## Usage

```
grim -g "$(slurp)" - | img-to-text
```

Select a region — the window opens with a spinner while processing, then shows the extracted text with a Copy button (uses `wl-copy`).
