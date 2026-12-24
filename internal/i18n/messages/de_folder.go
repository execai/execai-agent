// Package messages/de_folder — German strings for the choice of the project
// folder in execai ui. Merged into the "de" catalog via i18n.Register.
package messages

import "github.com/velesbsdllc/agent-vbai/internal/i18n"

var deFolderMessages = map[string]string{
	"folder.ui.title":      "Projektordner",
	"folder.ui.titleFirst": "Projektordner wählen",
	"folder.ui.intro":      "Der Agent arbeitet in diesem Ordner: Er liest die Dateien und ändert sie mit deiner Erlaubnis.",
	"folder.ui.menu":       "Ordner öffnen…",
	"folder.ui.current":    "Projektordner: ",
	"folder.ui.up":         "Eine Ebene höher",
	"folder.ui.path":       "Pfad des Ordners",
	"folder.ui.go":         "Gehe zu",
	"folder.ui.home":       "Home-Ordner",
	"folder.ui.recent":     "Zuletzt benutzt",
	"folder.ui.drives":     "Laufwerke",
	"folder.ui.hidden":     "Versteckte Ordner zeigen",
	"folder.ui.empty":      "Keine Unterordner.",
	"folder.ui.here":       "Hier öffnen",
	"folder.ui.hereNow":    "Arbeit anhalten und hier öffnen",
	"folder.ui.new":        "In neuem Fenster öffnen",
	"folder.ui.open":       "Öffnen",
	"folder.ui.close":      "Schließen",
	"folder.ui.isOpen":     "offen",
	"folder.ui.loading":    "Ordner wird gelesen…",
	"folder.ui.list":       "Unterordner",
	"folder.ui.restarting": "Das Panel startet im gewählten Ordner, in einem neuen Fenster oder Tab; dieses kann geschlossen werden. Hat sich nichts geöffnet, nimm die Adresse aus dem Terminal, in dem execai ui läuft, oder führe in jenem Ordner execai ui --code aus.",
	"folder.ui.lost":       "Das Panel antwortet nicht — prüfe, ob execai ui läuft.",
	"folder.moving":        "Das Panel startet in einem anderen Ordner: %s",
	"folder.more":          "Es werden nicht alle Ordner gezeigt, nur %d. Für einen anderen gib oben den Pfad ein.",
	"folder.busy":          "Der Agent arbeitet gerade (Chats: %d). Einen anderen Ordner hier zu öffnen, hält diese Arbeit an.",
	"folder.same":          "Dieser Ordner ist in diesem Fenster schon offen.",
	"folder.shown":         "Für diesen Ordner ist das Panel schon offen; sein Fenster ist jetzt vorn.",
	"folder.noWindow":      "Das Panel dieses Ordners läuft schon, ohne Fenster: %s. Einen Anmeldecode gibt execai ui --code in jenem Ordner.",
	"folder.starting":      "Das Panel dieses Ordners startet bereits.",
	"folder.started":       "„%s“ wird in einem eigenen Fenster geöffnet.",
	"folder.no.root":       "Das oberste Verzeichnis eines Laufwerks kann nicht das Projekt sein: Der Agent würde mit allem darauf arbeiten. Wähle einen Ordner darin.",
	"folder.no.home":       "Der Home-Ordner selbst kann nicht das Projekt sein: Der Agent würde mit all deinen Dateien arbeiten. Wähle einen Ordner darin.",
	"folder.no.aboveHome":  "Dieser Ordner kann nicht das Projekt sein: Darin liegt dein Home-Ordner mit all deinen Dateien. Wähle einen anderen.",
	"folder.err.none":      "Diesen Ordner gibt es nicht: %s",
	"folder.err.notFolder": "Das ist kein Ordner: %s",
	"folder.err.notFull":   "Es braucht den vollen Pfad, ab dem Laufwerk oder ab ~.",
	"folder.err.noAccess":  "Keine Berechtigung, diesen Ordner zu lesen: %s",
	"folder.err.other":     "Der Ordner %s ließ sich nicht lesen: %v",
	"folder.err.slow":      "Der Datenträger antwortet nicht. Ist es ein Netzwerkordner, prüfe die Verbindung.",
	"folder.err.start":     "Das Panel ist in %s nicht gestartet. Den Grund zeigt execai ui im Terminal, in jenem Ordner.",
}

func init() { i18n.Register("de", deFolderMessages) }
