// Package ui draws the terminal output.
package ui

import (
	"fmt"
	"os"
	"time"

	"charm.land/lipgloss/v2"
)

var (
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	red    = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	dim    = lipgloss.NewStyle().Faint(true)
	title  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("13"))
)

// Interactive is true when stdout is a terminal.
func Interactive() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Title prints a heading.
func Title(s string) { lipgloss.Println(title.Render("✝ Lázaro") + dim.Render("  "+s)) }

// Line prints a result line.
func Line(ok bool, name, detail string, d time.Duration) {
	extra := ""
	if d >= 100*time.Millisecond {
		extra = dim.Render(fmt.Sprintf("  %.1fs", d.Seconds()))
	}
	if ok {
		if detail != "" {
			name += dim.Render("  " + detail)
		}
		lipgloss.Println("  " + green.Render("✔") + " " + name + extra)
		return
	}
	lipgloss.Println("  " + red.Render("✘") + " " + name + extra)
	if detail != "" {
		lipgloss.Println(lipgloss.NewStyle().PaddingLeft(6).Render(red.Render(detail)))
	}
}

// Warn prints a warning.
func Warn(s string) { lipgloss.Println("  " + yellow.Render("! "+s)) }

// Hint prints a secondary message.
func Hint(s string) { lipgloss.Println(dim.Render(s)) }

// Verdict prints the final result.
func Verdict(ok bool, d time.Duration) {
	msg := green.Render("RESUCITA") + ": el backup se puede restaurar"
	if !ok {
		msg = red.Render("SIGUE MUERTO") + ": el backup no ha superado la verificación"
	}
	lipgloss.Println("\n" + msg + dim.Render(fmt.Sprintf("  (%.1fs)", d.Seconds())))
}

// Spin animates a label until the returned function is called.
func Spin(label string) (stop func()) {
	if !Interactive() {
		return func() {}
	}
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		t := time.NewTicker(90 * time.Millisecond)
		defer t.Stop()
		for i := 0; ; i++ {
			select {
			case <-quit:
				fmt.Print("\r\033[2K")
				return
			case <-t.C:
				fmt.Printf("\r  %c %s", frames[i%len(frames)], label)
			}
		}
	}()
	return func() { close(quit); <-done }
}
