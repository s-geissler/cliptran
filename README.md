# cliptran

A simple Linux tool that translates selected text via DeepL and pastes the result.

## How it works

1. Select text in any application
2. Press **Ctrl+C** to copy
3. Run **`./cliptran --translate`** (bind to a hotkey in your window manager)
4. The translated text replaces your selection

## Setup

### 1. Build

```bash
go build -o cliptran ./cmd/main.go
```

### 2. Configure

Create or edit `~/.config/cliptran/config.toml`:

```toml
api_key = "your-deepL-api-key"
languages = ["EN", "DE"]  # Target languages (first one is default)
```

To get a DeepL API key, sign up at https://www.deepl.com/pro-api

### 3. Set up hotkey

In your window manager (XFCE, GNOME, KDE, etc.), bind a hotkey to:

```
/path/to/cliptran --translate
```

For example, in XFCE: Settings → Keyboard → Application Shortcuts:
- Name: `cliptran`
- Command: `/home/user/path/to/cliptran --translate`
- Shortcut: `Ctrl+Shift+T`

## Supported languages

DeepL supports all major languages including regional variants:
- `EN-US`, `EN-GB`, `DE`, `DE-FORMAL`, `FR`, `ES`, `IT`, `NL`, `PL`, `RU`, `JA`, `ZH`, etc.

## Requirements

- Linux (X11 or Wayland)
- `xclip` (for X11 clipboard operations)
- `xdotool` (for paste simulation)
- DeepL API key (free tier available at https://www.deepl.com/pro-api)

For Wayland: `wl-paste`, `wl-copy`, `ydotool`

## How it works (technical)

1. Waits 300ms for Ctrl+C to complete
2. Reads from X11 CLIPBOARD (`xclip -selection clipboard -o`)
3. Sends text to DeepL API with target language
4. Writes result to clipboard (`xclip -selection clipboard -i`)
5. Simulates `Ctrl+V` to paste (`xdotool key ctrl+v`)
6. Shows desktop notification with result

## Troubleshooting

**"No text in clipboard"**
- Make sure you pressed Ctrl+C before running the command
- The hotkey trigger happens before the copy completes — 300ms delay helps

**Translation fails**
- Check your `api_key` is correct in config.toml
- Check DeepL API status at https://www.deepl.com

**Paste doesn't work in some apps**
- Some apps don't respond to Ctrl+V from xdotool
- Try running with `WAYLAND_DISPLAY` set if on Wayland

## Clean exit

The tool exits after each translation. No daemon running.

## License

MIT