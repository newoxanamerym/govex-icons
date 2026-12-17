# govex-icons

2,199 [Lucide](https://lucide.dev/) SVG icon components for [GoVex](https://github.com/newoxanamerym/GoVex), with default props and automatic import-level tree-shaking.

## Install

```sh
govex add github.com/newoxanamerym/govex-icons@latest # for latest version
# or
govex add github.com/newoxanamerym/govex-icons@v0.1.0 # for specific version
```

## Usage

```go
mod pages

from "icons" use { Activity, AlarmClock, Check }

export component Home() {
    return (
        <div>
            <Check />
            <Activity size={20} color="#16a34a" />
            <AlarmClock size={32} color="#2563eb" strokeWidth={3} />
        </div>
    )
}
```

### Default Props

Every icon component accepts optional props with Lucide defaults:

- `size int = 24`
- `color string = "currentColor"`
- `strokeWidth int = 2`

Only the icons you import are compiled into your GoVex binary.

## Regenerating from Lucide

```sh
go run ./scripts/gen.go -out . -version 0.1.0
```

## License

ISC License — icon SVG paths from [Lucide](https://github.com/lucide-icons/lucide) (ISC).
