package main

import (
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/s-geissler/cliptran/pkg/clipboard"
	"github.com/s-geissler/cliptran/pkg/config"
	"github.com/s-geissler/cliptran/pkg/translator"
)

func main() {
	translateFlag := flag.Bool("translate", false, "Translate clipboard content and paste")
	flag.Parse()

	if !*translateFlag {
		log.Println("Usage: cliptran --translate")
		log.Println("  Copy text with Ctrl+C, then run this command to translate and paste.")
		return
	}

	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(os.Getenv("HOME"), ".config")
	}
	cfgPath := filepath.Join(configHome, "cliptran", "config.toml")
	os.MkdirAll(filepath.Dir(cfgPath), 0755)

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	doTranslate(cfg)
}

func notifySend(title, body string) {
	exec.Command("notify-send", title, body).Run()
}

func doTranslate(cfg *config.Config) {
	log.Println("doTranslate: starting")

	// Wait briefly for user to release Ctrl+C
	time.Sleep(300 * time.Millisecond)

	t := translator.NewDeepL(cfg.APIKey)
	clip := clipboard.New()

	log.Println("doTranslate: reading clipboard")
	text, err := clip.ReadClipboard()
	if err != nil {
		log.Printf("doTranslate: ReadClipboard error: %v", err)
	}
	if text == "" {
		log.Println("doTranslate: empty clipboard, skipping")
		notifySend("cliptran Error", "No text in clipboard - press Ctrl+C first")
		return
	}
	log.Printf("doTranslate: got text (%d chars): %s", len(text), text)

	// Use first language as target
	targetLang := cfg.Languages[0]

	result, err := t.Translate(text, targetLang)
	if err != nil {
		notifySend("cliptran Error", err.Error())
		return
	}

	log.Printf("doTranslate: translation: %s", result)

	log.Printf("doTranslate: writing result to clipboard")
	if err := clip.WriteClipboard(result); err != nil {
		notifySend("cliptran Error", "clipboard write failed: "+err.Error())
		return
	}

	log.Printf("doTranslate: triggering paste")
	clip.Paste()

	time.Sleep(100 * time.Millisecond)
	notifySend("cliptran", "Translated to "+targetLang)
	log.Println("doTranslate: done")
}
