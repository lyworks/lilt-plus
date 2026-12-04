//go:build !darwin

package app

type menuBarLyrics struct{}

func (a *app) syncMenuBarLyrics()    {}
func (a *app) refreshMenuBarLyrics() {}
func (a *app) destroyMenuBarLyrics() {}
