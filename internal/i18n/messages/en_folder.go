// Package messages/en_folder — English strings for the choice of the project
// folder in execai ui. Merged into the "en" catalog via i18n.Register.
package messages

import "github.com/velesbsdllc/agent-vbai/internal/i18n"

var enFolderMessages = map[string]string{
	"folder.ui.title":      "Project folder",
	"folder.ui.titleFirst": "Choose a project folder",
	"folder.ui.intro":      "The agent will work in this folder: read its files and, with your permission, change them.",
	"folder.ui.menu":       "Open a folder…",
	"folder.ui.current":    "Project folder: ",
	"folder.ui.up":         "Up one folder",
	"folder.ui.path":       "Folder path",
	"folder.ui.go":         "Go",
	"folder.ui.home":       "Home",
	"folder.ui.recent":     "Recent",
	"folder.ui.drives":     "Drives",
	"folder.ui.hidden":     "Show hidden folders",
	"folder.ui.empty":      "No folders inside.",
	"folder.ui.here":       "Open here",
	"folder.ui.hereNow":    "Stop the work and open here",
	"folder.ui.new":        "Open in a new window",
	"folder.ui.open":       "Open",
	"folder.ui.close":      "Close",
	"folder.ui.isOpen":     "open",
	"folder.ui.loading":    "Reading the folder…",
	"folder.ui.list":       "Folders inside",
	"folder.ui.restarting": "The panel is starting in the chosen folder, in a new window or tab; this one can be closed. If nothing opened, take the address from the terminal where execai ui runs, or run execai ui --code in that folder.",
	"folder.ui.lost":       "The panel does not answer — check that execai ui is running.",
	"folder.moving":        "Starting the panel in another folder: %s",
	"folder.more":          "Not all folders are shown, only %d. To reach another one, type its path above.",
	"folder.busy":          "The agent is working now (chats: %d). Opening another folder here stops that work.",
	"folder.same":          "This folder is already open in this window.",
	"folder.shown":         "This folder already has its panel open: its window is in front now.",
	"folder.noWindow":      "The panel of this folder already runs, without a window: %s. For a sign-in code, run execai ui --code in that folder.",
	"folder.starting":      "The panel of this folder is starting already.",
	"folder.started":       "“%s” is opening in a window of its own.",
	"folder.no.root":       "The top of a disk cannot be the project: the agent would work with everything on it. Choose a folder inside.",
	"folder.no.home":       "The home folder itself cannot be the project: the agent would work with all your files. Choose a folder inside.",
	"folder.no.aboveHome":  "This folder cannot be the project: your home folder lies in it, with all your files. Choose another one.",
	"folder.err.none":      "There is no such folder: %s",
	"folder.err.notFolder": "This is not a folder: %s",
	"folder.err.notFull":   "The full path is needed, from the top of the disk or from ~.",
	"folder.err.noAccess":  "No permission to read this folder: %s",
	"folder.err.other":     "Could not read the folder %s: %v",
	"folder.err.slow":      "The disk does not answer. If this is a network folder, check the connection.",
	"folder.err.start":     "The panel did not start in %s. To see why, run execai ui in that folder in a terminal.",
}

func init() { i18n.Register("en", enFolderMessages) }
