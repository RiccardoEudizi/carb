# Carb

A CLI tool to generate beautiful code screenshots with syntax highlighting.

## Installation

### From Source

```bash
git clone https://github.com/RiccardoEudizi/carb.git
cd carb
go install
```

### Pre-built Binary

Download the latest release for your platform from the [releases page](https://github.com/RiccardoEudizi/carb/releases).

## Usage

```bash
carb <file> [flags]
```

### Examples

```bash
# Basic usage
carb main.go

# Custom output file
carb app.ts -o screenshot.png

# Specify theme
carb code.py -t monokai

# Custom background color
carb script.js -b "#1e1e2e"

# Adjust font size
carb file.ts -s 16
```

### Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--output` | `-o` | `code.png` | Output file path |
| `--theme` | `-t` | `dracula` | Syntax highlighting theme |
| `--font-size` | `-s` | `18` | Font size in points |
| `--bg` | `-b` | `#000000` | Background color (hex) |
| `--padding` | `-p` | `40` | Padding in pixels |
| `--width` | `-w` | `800` | Image width in pixels |
| `--line-height` | | `24` | Line height in pixels |

### Available Themes

Popular themes: `dracula`, `monokai`, `github`, `github-dark`, `nord`, `tokyonight-storm`, `solarized-dark`, `gruvbox`, `onedark`, `vs`

View all themes at: https://xyproto.github.io/splash/docs/

### Supported Languages

TypeScript, JavaScript, Go, Python, Rust, Java, C, C++, Ruby, Swift, Kotlin, PHP, HTML, CSS, SCSS, JSON, YAML, TOML, XML, SQL, Markdown, and more.

## Building

```bash
go build -o carb .
```

## License

MIT
