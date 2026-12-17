package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Official GoVex brand palette (cyan #00d4ff -> royal blue #0057ff + midnight navy #0b1120).
// Keeping design tokens and reusable styles in a dedicated Go package keeps .gox components clean and readable.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "0",
		Padding:    "16px 0 40px",
		Bg:         "#f3f7fc",
		Color:      "#0f172a",
		FontFamily: "system-ui, -apple-system, sans-serif",
		Extra: map[string]string{
			"box-sizing":       "border-box",
			"background-image": "radial-gradient(circle 260px at 10% 14%, rgba(0,212,255,.32) 0%, rgba(0,212,255,.16) 50%, transparent 74%), radial-gradient(circle 300px at 88% 78%, rgba(0,87,255,.22) 0%, rgba(0,87,255,.10) 50%, transparent 74%), radial-gradient(circle 180px at 84% 16%, rgba(56,189,248,.22) 0%, rgba(56,189,248,.09) 48%, transparent 72%)",
		},
		Dark: &goxstyles.Style{
			Bg:    "#0b1120",
			Color: "#ecf4ff",
			Extra: map[string]string{
				"box-sizing":       "border-box",
				"background-image": "radial-gradient(circle 260px at 10% 14%, rgba(0,212,255,.26) 0%, rgba(0,212,255,.11) 50%, transparent 74%), radial-gradient(circle 300px at 88% 78%, rgba(0,87,255,.32) 0%, rgba(0,87,255,.14) 50%, transparent 74%), radial-gradient(circle 180px at 84% 16%, rgba(56,189,248,.18) 0%, rgba(56,189,248,.07) 48%, transparent 72%)",
			},
		},
	}
	Header = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "920px",
		Margin:         "0 auto",
		Padding:        "12px 18px",
		Border:         "1px solid rgba(0,87,255,.12)",
		Radius:         "12px",
		Bg:             "#ffffff",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "#111b2e"},
	}
	Brand = goxstyles.Style{
		FontWeight: "700",
		FontSize:   "18px",
		Color:      "#0b1120",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#ecf4ff"},
	}
	Nav = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	}
	Link = goxstyles.Style{
		Padding:    "6px 12px",
		Radius:     "8px",
		Color:      "#0369a1",
		FontSize:   "14px",
		FontWeight: "600",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.1)"},
		Dark:       &goxstyles.Style{Color: "#7dd3fc"},
	}
	ActiveLink = Link.Merge(goxstyles.Style{
		Bg:    "#0057ff",
		Color: "#ffffff",
		Hover: &goxstyles.Style{Bg: "#0044cc", Color: "#ffffff"},
		Dark:  &goxstyles.Style{Bg: "#0284c7", Color: "#ffffff"},
	})
	ThemeBtn = goxstyles.Style{
		Padding: "6px 10px",
		Border:  "1px solid rgba(0,87,255,.24)",
		Radius:  "8px",
		Bg:      "transparent",
		Color:   "#0057ff",
		Cursor:  "pointer",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(125,211,252,.26)", Color: "#7dd3fc"},
	}
	Main = goxstyles.Style{
		Width:    "calc(100% - 32px)",
		MaxWidth: "920px",
		Margin:   "24px auto 0",
	}
	Card = goxstyles.Style{
		Padding: "28px",
		Radius:  "12px",
		Border:  "1px solid rgba(0,87,255,.1)",
		Bg:      "#ffffff",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(56,189,248,.16)", Bg: "#111b2e"},
	}
	CenterCard = Card.Merge(goxstyles.Style{
		Padding:   "32px",
		TextAlign: "center",
	})
	Row = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "10px",
		Margin:     "16px 0 0",
	}
	Btn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "0",
		Bg:         "#0057ff",
		Color:      "#ffffff",
		FontWeight: "600",
		Cursor:     "pointer",
		Hover:      &goxstyles.Style{Bg: "#0044cc"},
		Dark:       &goxstyles.Style{Bg: "#0284c7", Hover: &goxstyles.Style{Bg: "#0ea5e9"}},
	}
	GhostBtn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "1px solid rgba(0,87,255,.26)",
		Bg:         "transparent",
		Color:      "#0057ff",
		FontWeight: "600",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Hover:      &goxstyles.Style{Bg: "rgba(0,180,240,.08)"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(125,211,252,.28)", Color: "#7dd3fc"},
	}
)
