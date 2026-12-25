export interface SettingsConfig {
    dataPath: string
    shortcut: string
}

const settings: SettingsConfig = {
    dataPath: 'C:\\Users\\kwen\\Desktop\\doc',
    shortcut: 'Ctrl+Alt+9',
}

// 获取当前配置。
export async function getSettings(): Promise<SettingsConfig> {
    return { ...settings }
}

// 修改数据目录。
export async function setDataPath(path: string): Promise<void> {
    settings.dataPath = path
}

// 修改全局快捷键。
export async function setShortcut(shortcut: string): Promise<void> {
    settings.shortcut = shortcut
}