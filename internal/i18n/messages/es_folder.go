// Package messages/es_folder — Spanish strings for the choice of the project
// folder in execai ui. Merged into the "es" catalog via i18n.Register.
package messages

import "github.com/velesbsdllc/agent-vbai/internal/i18n"

var esFolderMessages = map[string]string{
	"folder.ui.title":      "Carpeta del proyecto",
	"folder.ui.titleFirst": "Elige la carpeta del proyecto",
	"folder.ui.intro":      "El agente trabajará en esta carpeta: leerá sus archivos y, con tu permiso, los cambiará.",
	"folder.ui.menu":       "Abrir una carpeta…",
	"folder.ui.current":    "Carpeta del proyecto: ",
	"folder.ui.up":         "Subir un nivel",
	"folder.ui.path":       "Ruta de la carpeta",
	"folder.ui.go":         "Ir",
	"folder.ui.home":       "Carpeta personal",
	"folder.ui.recent":     "Recientes",
	"folder.ui.drives":     "Unidades",
	"folder.ui.hidden":     "Mostrar carpetas ocultas",
	"folder.ui.empty":      "No hay carpetas dentro.",
	"folder.ui.here":       "Abrir aquí",
	"folder.ui.hereNow":    "Detener el trabajo y abrir aquí",
	"folder.ui.new":        "Abrir en una ventana nueva",
	"folder.ui.open":       "Abrir",
	"folder.ui.close":      "Cerrar",
	"folder.ui.isOpen":     "abierta",
	"folder.ui.loading":    "Leyendo la carpeta…",
	"folder.ui.list":       "Carpetas dentro",
	"folder.ui.restarting": "El panel se inicia en la carpeta elegida, en una ventana o pestaña nueva; esta se puede cerrar. Si no se abrió nada, toma la dirección del terminal donde se ejecuta execai ui o ejecuta execai ui --code en esa carpeta.",
	"folder.ui.lost":       "El panel no responde: comprueba que execai ui esté en marcha.",
	"folder.moving":        "Inicio el panel en otra carpeta: %s",
	"folder.more":          "No se muestran todas las carpetas, solo %d. Para llegar a otra, escribe su ruta arriba.",
	"folder.busy":          "El agente está trabajando (chats: %d). Abrir aquí otra carpeta detendrá ese trabajo.",
	"folder.same":          "Esta carpeta ya está abierta en esta ventana.",
	"folder.shown":         "El panel de esta carpeta ya está abierto; su ventana está ahora delante.",
	"folder.noWindow":      "El panel de esta carpeta ya funciona, sin ventana: %s. Para obtener un código de acceso, ejecuta execai ui --code en esa carpeta.",
	"folder.starting":      "El panel de esta carpeta ya se está iniciando.",
	"folder.started":       "«%s» se abre en su propia ventana.",
	"folder.no.root":       "La raíz de un disco no puede ser el proyecto: el agente trabajaría con todo lo que contiene. Elige una carpeta de dentro.",
	"folder.no.home":       "La carpeta personal no puede ser el proyecto: el agente trabajaría con todos tus archivos. Elige una carpeta de dentro.",
	"folder.no.aboveHome":  "Esta carpeta no puede ser el proyecto: contiene tu carpeta personal con todos tus archivos. Elige otra.",
	"folder.err.none":      "No existe esta carpeta: %s",
	"folder.err.notFolder": "Esto no es una carpeta: %s",
	"folder.err.notFull":   "Hace falta la ruta completa, desde la raíz del disco o desde ~.",
	"folder.err.noAccess":  "Sin permiso para leer esta carpeta: %s",
	"folder.err.other":     "No se pudo leer la carpeta %s: %v",
	"folder.err.slow":      "El disco no responde. Si es una carpeta de red, comprueba la conexión.",
	"folder.err.start":     "El panel no se inició en %s. Para ver por qué, ejecuta execai ui en un terminal, en esa carpeta.",
}

func init() { i18n.Register("es", esFolderMessages) }
