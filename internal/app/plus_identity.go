package app

import "github.com/egoist/mygo"

const (
	plusMaintainer = "Ly"
	plusRepository = "https://github.com/lyworks/lilt-plus"
	plusReleases   = plusRepository + "/releases"
	plusIssues     = plusRepository + "/issues"
)

func showPlusAbout() {
	mygo.App.ShowAboutPanel(mygo.AboutPanelOptions{
		ApplicationName:    mygo.App.Name(),
		ApplicationVersion: mygo.App.Version(),
		Copyright:          "Maintained by " + plusMaintainer,
	})
}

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
