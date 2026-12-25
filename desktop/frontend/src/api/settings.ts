import {
    GetSettings,
    SetDataPath,
    SetShortcut,
    ChooseDirectory,
} from '../../bindings/github.com/aikwen/qoda/desktop/settingsservice'

import type {
    Settings as SettingsConfig,
} from '../../bindings/github.com/aikwen/qoda/desktop/models'

export type { SettingsConfig }

// 获取当前实际生效的配置。
export async function getSettings(): Promise<SettingsConfig> {
    return GetSettings()
}

// 修改数据目录。
export async function setDataPath(
    path: string
): Promise<void> {
    return SetDataPath(path)
}

// 修改全局快捷键。
export async function setShortcut(
    shortcut: string
): Promise<void> {
    return SetShortcut(shortcut)
}

// 打开系统目录选择器，取消选择时返回空字符串。
export async function chooseDirectory(): Promise<string> {
    return ChooseDirectory()
}