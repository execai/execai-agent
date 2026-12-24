// Package messages/zh_folder — Chinese strings for the choice of the project
// folder in execai ui. Merged into the "zh" catalog via i18n.Register.
package messages

import "github.com/velesbsdllc/agent-vbai/internal/i18n"

var zhFolderMessages = map[string]string{
	"folder.ui.title":      "项目文件夹",
	"folder.ui.titleFirst": "选择项目文件夹",
	"folder.ui.intro":      "智能体将在此文件夹中工作：读取其中的文件，并在你允许后修改。",
	"folder.ui.menu":       "打开文件夹…",
	"folder.ui.current":    "项目文件夹：",
	"folder.ui.up":         "上一级",
	"folder.ui.path":       "文件夹路径",
	"folder.ui.go":         "前往",
	"folder.ui.home":       "主文件夹",
	"folder.ui.recent":     "最近使用",
	"folder.ui.drives":     "驱动器",
	"folder.ui.hidden":     "显示隐藏文件夹",
	"folder.ui.empty":      "里面没有文件夹。",
	"folder.ui.here":       "在此打开",
	"folder.ui.hereNow":    "停止工作并在此打开",
	"folder.ui.new":        "在新窗口中打开",
	"folder.ui.open":       "打开",
	"folder.ui.close":      "关闭",
	"folder.ui.isOpen":     "已打开",
	"folder.ui.loading":    "正在读取文件夹…",
	"folder.ui.list":       "子文件夹",
	"folder.ui.restarting": "面板正在所选文件夹中启动，会出现在新窗口或标签页里，此页可以关闭。如果没有打开，请从运行 execai ui 的终端复制地址，或在该文件夹中运行 execai ui --code。",
	"folder.ui.lost":       "面板没有响应，请检查 execai ui 是否在运行。",
	"folder.moving":        "正在另一个文件夹中启动面板：%s",
	"folder.more":          "未显示全部文件夹，仅显示 %d 个。要进入其他文件夹，请在上方输入路径。",
	"folder.busy":          "智能体正在工作（聊天数：%d）。在此打开其他文件夹会停止这些工作。",
	"folder.same":          "此文件夹已在本窗口中打开。",
	"folder.shown":         "该文件夹的面板已经打开，其窗口已显示在前面。",
	"folder.noWindow":      "该文件夹的面板已在运行，但没有窗口：%s。要获取登录码，请在该文件夹中运行 execai ui --code。",
	"folder.starting":      "该文件夹的面板正在启动。",
	"folder.started":       "“%s”正在单独的窗口中打开。",
	"folder.no.root":       "磁盘根目录不能作为项目：智能体会处理其中的全部内容。请选择里面的文件夹。",
	"folder.no.home":       "主文件夹本身不能作为项目：智能体会处理你的所有文件。请选择里面的文件夹。",
	"folder.no.aboveHome":  "此文件夹不能作为项目：你的主文件夹及所有文件都在其中。请选择其他文件夹。",
	"folder.err.none":      "没有这个文件夹：%s",
	"folder.err.notFolder": "这不是文件夹：%s",
	"folder.err.notFull":   "需要完整路径，从磁盘根目录或 ~ 开始。",
	"folder.err.noAccess":  "没有读取此文件夹的权限：%s",
	"folder.err.other":     "无法读取文件夹 %s：%v",
	"folder.err.slow":      "磁盘没有响应。如果是网络文件夹，请检查连接。",
	"folder.err.start":     "面板未能在 %s 中启动。要查看原因，请在终端中进入该文件夹运行 execai ui。",
}

func init() { i18n.Register("zh", zhFolderMessages) }
