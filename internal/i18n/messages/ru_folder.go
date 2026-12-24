// Package messages/ru_folder — Russian strings for the choice of the project
// folder in execai ui. Merged into the "ru" catalog via i18n.Register.
package messages

import "github.com/velesbsdllc/agent-vbai/internal/i18n"

var ruFolderMessages = map[string]string{
	"folder.ui.title":      "Папка проекта",
	"folder.ui.titleFirst": "Выбери папку проекта",
	"folder.ui.intro":      "Агент будет работать в этой папке: читать её файлы и с твоего разрешения менять их.",
	"folder.ui.menu":       "Открыть папку…",
	"folder.ui.current":    "Папка проекта: ",
	"folder.ui.up":         "На папку выше",
	"folder.ui.path":       "Путь к папке",
	"folder.ui.go":         "Перейти",
	"folder.ui.home":       "Домашняя папка",
	"folder.ui.recent":     "Недавние",
	"folder.ui.drives":     "Диски",
	"folder.ui.hidden":     "Показывать скрытые папки",
	"folder.ui.empty":      "Папок внутри нет.",
	"folder.ui.here":       "Открыть здесь",
	"folder.ui.hereNow":    "Остановить работу и открыть здесь",
	"folder.ui.new":        "Открыть в новом окне",
	"folder.ui.open":       "Открыть",
	"folder.ui.close":      "Закрыть",
	"folder.ui.isOpen":     "открыта",
	"folder.ui.loading":    "Читаю папку…",
	"folder.ui.list":       "Папки внутри",
	"folder.ui.restarting": "Панель запускается в выбранной папке, в новом окне или вкладке, эту можно закрыть. Если ничего не открылось, возьми адрес в терминале, где работает execai ui, или выполни execai ui --code в той папке.",
	"folder.ui.lost":       "Панель не отвечает — проверь, запущен ли execai ui.",
	"folder.moving":        "Перезапускаю панель в другой папке: %s",
	"folder.more":          "Показаны не все папки, а только %d. В остальные можно попасть, вписав путь выше.",
	"folder.busy":          "Агент сейчас работает (чатов: %d). Если открыть здесь другую папку, эта работа остановится.",
	"folder.same":          "Эта папка уже открыта в этом окне.",
	"folder.shown":         "Панель этой папки уже открыта, её окно показано.",
	"folder.noWindow":      "Панель этой папки уже работает, но без окна: %s. Код для входа даст команда execai ui --code в той папке.",
	"folder.starting":      "Панель этой папки уже запускается.",
	"folder.started":       "Папка «%s» открывается в отдельном окне.",
	"folder.no.root":       "Корень диска проектом быть не может: агент работал бы со всем, что на нём есть. Выбери папку внутри.",
	"folder.no.home":       "Сама домашняя папка проектом быть не может: агент работал бы со всеми твоими файлами. Выбери папку внутри.",
	"folder.no.aboveHome":  "Эта папка проектом быть не может: в ней лежит домашняя папка со всеми твоими файлами. Выбери другую.",
	"folder.err.none":      "Такой папки нет: %s",
	"folder.err.notFolder": "Это не папка: %s",
	"folder.err.notFull":   "Нужен полный путь — от корня диска или от ~.",
	"folder.err.noAccess":  "Нет прав на чтение этой папки: %s",
	"folder.err.other":     "Не удалось прочитать папку %s: %v",
	"folder.err.slow":      "Диск не отвечает. Если это сетевая папка, проверь подключение.",
	"folder.err.start":     "Панель в папке %s не запустилась. Причину покажет команда execai ui в терминале, в той папке.",
}

func init() { i18n.Register("ru", ruFolderMessages) }
