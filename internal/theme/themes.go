package theme

// All is the ordered theme catalog. All[0] is the fallback theme.
func init() {
	All = []Theme{
		mk("Match Omarchy (Retro Stripes)", true,
			"#1c1714", "#e8d5b7", "#7a6a58", "#3d3129", "#d7875f", "#1c1714", "#251e19",
			"#d7875f", "#7f9fbf", "#87a977", "#c96b6b", "#d4a75f", "#a98bb8", "#6fa8a3", "#c98a9c"),
		mk("Catppuccin Mocha", true,
			"#1e1e2e", "#cdd6f4", "#6c7086", "#313244", "#cba6f7", "#1e1e2e", "#181825",
			"#fab387", "#89b4fa", "#a6e3a1", "#f38ba8", "#f9e2af", "#cba6f7", "#94e2d5", "#f5c2e7"),
		mk("Catppuccin Macchiato", true,
			"#24273a", "#cad3f5", "#6e738d", "#363a4f", "#c6a0f6", "#24273a", "#1e2030",
			"#f5a97f", "#8aadf4", "#a6da95", "#ed8796", "#eed49f", "#c6a0f6", "#8bd5ca", "#f5bde6"),
		mk("Catppuccin Frappé", true,
			"#303446", "#c6d0f5", "#737994", "#414559", "#ca9ee6", "#303446", "#292c3c",
			"#ef9f76", "#8caaee", "#a6d189", "#e78284", "#e5c890", "#ca9ee6", "#81c8be", "#f4b8e4"),
		mk("Catppuccin Latte", false,
			"#eff1f5", "#4c4f69", "#8c8fa1", "#ccd0da", "#8839ef", "#eff1f5", "#e6e9ef",
			"#fe640b", "#1e66f5", "#40a02b", "#d20f39", "#df8e1d", "#8839ef", "#179299", "#ea76cb"),
		mk("Tokyo Night", true,
			"#1a1b26", "#c0caf5", "#565f89", "#292e42", "#7aa2f7", "#1a1b26", "#16161e",
			"#ff9e64", "#7aa2f7", "#9ece6a", "#f7768e", "#e0af68", "#bb9af7", "#7dcfff", "#ff75a0"),
		mk("Tokyo Night Storm", true,
			"#24283b", "#c0caf5", "#565f89", "#2f3549", "#7aa2f7", "#24283b", "#1f2335",
			"#ff9e64", "#7aa2f7", "#9ece6a", "#f7768e", "#e0af68", "#bb9af7", "#7dcfff", "#ff75a0"),
		mk("Tokyo Night Day", false,
			"#e1e2e7", "#3760bf", "#848cb5", "#c4c8da", "#2e7de9", "#e1e2e7", "#d0d2dd",
			"#b15c00", "#2e7de9", "#587539", "#f52a65", "#8c6c3e", "#9854f1", "#007197", "#d20065"),
		mk("Rosé Pine", true,
			"#191724", "#e0def4", "#6e6a86", "#26233a", "#c4a7e7", "#191724", "#1f1d2e",
			"#ebbcba", "#31748f", "#9ccfd8", "#eb6f92", "#f6c177", "#c4a7e7", "#9ccfd8", "#c4a7e7"),
		mk("Rosé Pine Moon", true,
			"#232136", "#e0def4", "#6e6a86", "#393552", "#c4a7e7", "#232136", "#2a273f",
			"#ea9a97", "#3e8fb0", "#9ccfd8", "#eb6f92", "#f6c177", "#c4a7e7", "#9ccfd8", "#c4a7e7"),
		mk("Rosé Pine Dawn", false,
			"#faf4ed", "#575279", "#9893a5", "#f2e9e1", "#907aa9", "#faf4ed", "#fffaf3",
			"#d7827e", "#56949f", "#286983", "#b4637a", "#ea9d34", "#907aa9", "#56949f", "#c489a5"),
		mk("Gruvbox Dark", true,
			"#282828", "#ebdbb2", "#928374", "#3c3836", "#d79921", "#282828", "#32302f",
			"#d65d0e", "#458588", "#98971a", "#cc241d", "#d79921", "#b16286", "#689d6a", "#d3869b"),
		mk("Gruvbox Light", false,
			"#fbf1c7", "#3c3836", "#928374", "#ebdbb2", "#b57614", "#fbf1c7", "#f2e5bc",
			"#af3a03", "#076678", "#79740e", "#9d0006", "#b57614", "#8f3f71", "#427b58", "#b16286"),
		mk("Nord", true,
			"#2e3440", "#d8dee9", "#6d7f96", "#3b4252", "#88c0d0", "#2e3440", "#3b4252",
			"#d08770", "#81a1c1", "#a3be8c", "#bf616a", "#ebcb8b", "#b48ead", "#8fbcbb", "#b48ead"),
		mk("Dracula", true,
			"#282a36", "#f8f8f2", "#6272a4", "#44475a", "#bd93f9", "#282a36", "#313343",
			"#ffb86c", "#8be9fd", "#50fa7b", "#ff5555", "#f1fa8c", "#bd93f9", "#8be9fd", "#ff79c6"),
		mk("One Dark", true,
			"#282c34", "#abb2bf", "#5c6370", "#3e4451", "#61afef", "#282c34", "#2c313c",
			"#d19a66", "#61afef", "#98c379", "#e06c75", "#e5c07b", "#c678dd", "#56b6c2", "#c678dd"),
		mk("Solarized Dark", true,
			"#002b36", "#93a1a1", "#586e75", "#073642", "#268bd2", "#002b36", "#073642",
			"#cb4b16", "#268bd2", "#859900", "#dc322f", "#b58900", "#6c71c4", "#2aa198", "#d33682"),
		mk("Solarized Light", false,
			"#fdf6e3", "#586e75", "#93a1a1", "#eee8d5", "#268bd2", "#fdf6e3", "#eee8d5",
			"#cb4b16", "#268bd2", "#859900", "#dc322f", "#b58900", "#6c71c4", "#2aa198", "#d33682"),
	}
}

// mk builds a theme; slots follow SlotOrder.
func mk(name string, dark bool, bg, fg, dim, border, accent, accentFg, surface string, slots ...string) Theme {
	t := Theme{Name: name, Dark: dark, Bg: bg, Fg: fg, Dim: dim, Border: border,
		Accent: accent, AccentFg: accentFg, Surface: surface, Slots: map[Slot]string{}}
	for i, s := range SlotOrder {
		if i < len(slots) {
			t.Slots[s] = slots[i]
		}
	}
	return t
}
