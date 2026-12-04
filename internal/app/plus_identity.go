package app

import "github.com/egoist/mygo"

func isLiltPlus() bool {
	name := mygo.App.Name()
	return name == "Lilt Plus" || name == "Lilt Plus Dev"
}

func songCacheAppFolder() string {
	if isLiltPlus() {
		return "Lilt Plus"
	}
	return "Lilt"
}
