package clipboard

import (
	"log"
	"os"
	"os/exec"
	"strings"
//	"time"
)

type DisplayServer int

const (
	X11 DisplayServer = iota
	Wayland
	Unknown
)

type Clipboard struct {
	server DisplayServer
}

func detectDisplayServer() DisplayServer {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if _, err := exec.LookPath("ydotool"); err == nil {
			return Wayland
		}
	}
	// Default to X11
	return X11
}

func New() *Clipboard {
	return &Clipboard{
		server: detectDisplayServer(),
	}
}

func (c *Clipboard) ReadClipboard() (string, error) {
	log.Printf("ReadClipboard: server=%v", c.server)
	if c.server == Wayland {
		cmd := exec.Command("wl-paste")
		out, err := cmd.Output()
		if err != nil {
			log.Printf("ReadClipboard wl-paste error: %v", err)
			return "", nil
		}
		return string(out), nil
	}

	cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
	out, err := cmd.Output()
	if err != nil {
		log.Printf("ReadClipboard xclip error: %v", err)
		return "", nil
	}
	log.Printf("ReadClipboard: got %d bytes", len(out))
	return string(out), nil
}

func (c *Clipboard) WriteClipboard(text string) error {
	log.Printf("WriteClipboard: text=%q", text)
	if c.server == Wayland {
		cmd := exec.Command("wl-copy")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	cmd := exec.Command("xclip", "-selection", "clipboard", "-i")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func (c *Clipboard) Paste() error {
	log.Printf("Paste: server=%v", c.server)
	if c.server == Wayland {
		cmd := exec.Command("ydotool", "key", "42")
		return cmd.Run()
	}
	//time.Sleep(50 * time.Millisecond)
	cmd := exec.Command("xdotool", "key", "ctrl+v")
	return cmd.Run()
}
