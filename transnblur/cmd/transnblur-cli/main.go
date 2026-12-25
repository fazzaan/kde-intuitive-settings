package main

import (
	"fmt"
	"os"

	trblcore "transnblur/internal/transnblur-core"
)

func main() {
	cmd := "probe"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	kw, err := trblcore.NewKWinClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer kw.Close()

	switch cmd {
	case "probe":
		rep, err := trblcore.Probe(kw)
		if err != nil {
			fmt.Fprintf(os.Stderr, "probe failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Widget style : %s\n", rep.WidgetStyle)
		fmt.Printf("Union found  : %v\n\n", rep.UnionPresent)
		fmt.Println("Discovered capabilities:")
		for _, c := range rep.Capabilities {
			note := ""
			if c.Note != "" {
				note = " (" + c.Note + ")"
			}
			fmt.Printf("  [%-11s] %-20s %s%s\n", c.State, c.ID, c.Kind, note)
		}

	case "get":
		for _, spec := range trblcore.ListSettings() {
			spec, val, explicit, err := trblcore.GetSetting(spec.ID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%-24s ERROR: %v\n", spec.ID, err)
				continue
			}
			src := "default"
			if explicit {
				src = spec.File
			}
			fmt.Printf("%-24s = %-4s (%s)  // %s\n", spec.ID, val, src, spec.Note)
			if spec.KCMPath != "" {
				fmt.Printf("  ℹ️  %s\n", spec.KCMPath)
			}
		}

	case "set":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: transnblur-cli set <id> <value>")
			os.Exit(2)
		}
		if err := trblcore.SetSetting(kw, os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintf(os.Stderr, "set failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("updated %s = %s\n", os.Args[2], os.Args[3])

	case "introspect":
		xml, err := kw.IntrospectEffects()
		if err != nil {
			fmt.Fprintf(os.Stderr, "introspect failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(xml)

	case "linked":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: transnblur-cli linked <blur|opacity_menu> <0..100>")
			os.Exit(2)
		}
		level := 0
		if _, err := fmt.Sscanf(os.Args[3], "%d", &level); err != nil {
			fmt.Fprintf(os.Stderr, "invalid level %q (expected integer 0..100)\n", os.Args[3])
			os.Exit(2)
		}
		switch os.Args[2] {
		case "blur":
			t, err := trblcore.SetLinkedBlur(kw, level)
			if err != nil {
				fmt.Fprintf(os.Stderr, "linked blur failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("linked blur = %d%% -> BlurStrength=%d, NoiseStrength=%d\n", level, t.Strength, t.Noise)
		case "opacity_menu":
			t, err := trblcore.SetLinkedMenuOpacity(kw, level)
			if err != nil {
				fmt.Fprintf(os.Stderr, "linked menu failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("linked menu = %d%% -> Breeze=%d, Menus=%d, Dropdowns=%d, Popups=%d\n",
				level, t.BreezeOpacity, t.Menus, t.Dropdowns, t.Popups)
		default:
			fmt.Fprintf(os.Stderr, "unknown linked group %q (use: blur | opacity_menu)\n", os.Args[2])
			os.Exit(2)
		}
	case "patch-install":
		if err := trblcore.InstallTranslucencyPatch(kw); err != nil {
			fmt.Fprintf(os.Stderr, "patch-install failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("installed translucency patch under ~/.local/share/kwin/effects/translucency/")

	case "patch-remove":
		if err := trblcore.RemoveTranslucencyPatch(kw); err != nil {
			fmt.Fprintf(os.Stderr, "patch-remove failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("removed translucency patch (falling back to upstream)")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s (use: probe | get | set | linked | introspect)\n", cmd)
		os.Exit(2)
	}
}
