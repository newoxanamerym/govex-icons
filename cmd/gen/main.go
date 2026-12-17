package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

type svgDoc struct {
	XMLName xml.Name  `xml:"svg"`
	Nodes   []svgNode `xml:",any"`
}

type svgNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
}

func main() {
	srcDir := flag.String("src", "", "Path to directory containing Lucide .svg files")
	outDir := flag.String("out", ".", "Output directory for govex-icons package")
	version := flag.String("version", "0.1.0", "Package version for _mod.gox")
	limit := flag.Int("limit", 0, "Optional max number of icons to generate (0 = all)")
	flag.Parse()

	icons, err := loadSVGs(*srcDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "govex-icons gen error: %v\n", err)
		os.Exit(1)
	}
	if *limit > 0 && len(icons) > *limit {
		icons = icons[:*limit]
	}

	if err := generatePackage(*outDir, *version, icons); err != nil {
		fmt.Fprintf(os.Stderr, "govex-icons write error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated %d icon components in %s\n", len(icons), *outDir)
}

type iconSVG struct {
	Name string
	Data []byte
}

func loadSVGs(srcDir string) ([]iconSVG, error) {
	if srcDir != "" {
		entries, err := os.ReadDir(srcDir)
		if err != nil {
			return nil, err
		}
		var out []iconSVG
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(srcDir, e.Name()))
			if err != nil {
				return nil, err
			}
			out = append(out, iconSVG{
				Name: strings.TrimSuffix(e.Name(), ".svg"),
				Data: data,
			})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return out, nil
	}

	// Download official lucide-icons/lucide tarball via pure Go HTTP.
	const lucideTarURL = "https://github.com/lucide-icons/lucide/archive/refs/heads/main.tar.gz"
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(lucideTarURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, lucideTarURL)
	}

	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	var out []iconSVG
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		// Match `lucide-main/icons/<name>.svg` (direct children of `icons/`).
		parts := strings.Split(filepath.ToSlash(hdr.Name), "/")
		if len(parts) == 3 && parts[1] == "icons" && strings.HasSuffix(parts[2], ".svg") {
			data, err := io.ReadAll(tr)
			if err != nil {
				return nil, err
			}
			out = append(out, iconSVG{
				Name: strings.TrimSuffix(parts[2], ".svg"),
				Data: data,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func generatePackage(outDir, version string, icons []iconSVG) error {
	var modEntries []string
	var indexExports []string

	for _, ic := range icons {
		var doc svgDoc
		if err := xml.Unmarshal(ic.Data, &doc); err != nil {
			return fmt.Errorf("parse %s.svg: %w", ic.Name, err)
		}

		compName := toPascalCase(ic.Name)
		snakeName := toSnakeCase(ic.Name)
		modAlias := "icon_" + snakeName

		iconDir := filepath.Join(outDir, "icons", snakeName)
		if err := os.MkdirAll(iconDir, 0o755); err != nil {
			return err
		}

		var body strings.Builder
		for _, node := range doc.Nodes {
			tag := node.XMLName.Local
			if tag == "" {
				continue
			}
			body.WriteString("            <")
			body.WriteString(tag)
			for _, a := range node.Attrs {
				fmt.Fprintf(&body, " %s=%q", a.Name.Local, a.Value)
			}
			body.WriteString(" />\n")
		}

		goxSrc := fmt.Sprintf(`mod %s

export component %s(size int = 24, color string = "currentColor", strokeWidth int = 2) {
    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="none"
            stroke={color}
            stroke-width={strokeWidth}
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
%s        </svg>
    )
}
`, modAlias, compName, body.String())

		if err := os.WriteFile(filepath.Join(iconDir, compName+".gox"), []byte(goxSrc), 0o644); err != nil {
			return err
		}

		modEntries = append(modEntries, fmt.Sprintf("    %s -> %q", modAlias, "./icons/"+snakeName+"/"))
		indexExports = append(indexExports, fmt.Sprintf("from %q export { %s }", modAlias, compName))
	}

	var modBuf bytes.Buffer
	fmt.Fprintf(&modBuf, "pkg {\n    name    -> \"icons\"\n    version -> %q\n    entry   -> \"./index.gox\"\n}\n\nmap {\n%s\n}\n",
		version, strings.Join(modEntries, "\n"))
	if err := os.WriteFile(filepath.Join(outDir, "_mod.gox"), modBuf.Bytes(), 0o644); err != nil {
		return err
	}

	indexSrc := fmt.Sprintf("mod icons\n\n%s\n", strings.Join(indexExports, "\n"))
	return os.WriteFile(filepath.Join(outDir, "index.gox"), []byte(indexSrc), 0o644)
}

func toPascalCase(kebab string) string {
	var b strings.Builder
	for _, part := range strings.Split(kebab, "-") {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	res := b.String()
	if res == "" || unicode.IsDigit(rune(res[0])) {
		return "Icon" + res
	}
	return res
}

func toSnakeCase(kebab string) string {
	return strings.ReplaceAll(strings.ToLower(kebab), "-", "_")
}
