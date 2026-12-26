export interface Shortcut {
    code: string
    ctrl?: boolean
    shift?: boolean
    alt?: boolean
    meta?: boolean
}

type ShortcutHandler = () => void
type ShortcutTarget = Window | Document

const handlers = new Map<string, ShortcutHandler>()

// 生成唯一的快捷键标识。
function getKey(shortcut: Shortcut): string {
    return [
        shortcut.ctrl ? 'Ctrl' : '',
        shortcut.shift ? 'Shift' : '',
        shortcut.alt ? 'Alt' : '',
        shortcut.meta ? 'Meta' : '',
        shortcut.code,
    ].filter(Boolean).join('+')
}

// 注册快捷键。
export function register(
    shortcut: Shortcut,
    handler: ShortcutHandler,
) {
    handlers.set(getKey(shortcut), handler)
}

// 注销快捷键。
export function unregister(shortcut: Shortcut) {
    handlers.delete(getKey(shortcut))
}

// 统一处理键盘事件。
function handleKeyDown(event: Event) {
    const e = event as KeyboardEvent

    if (e.defaultPrevented || e.isComposing) return

    const key = getKey({
        code: e.code,
        ctrl: e.ctrlKey,
        shift: e.shiftKey,
        alt: e.altKey,
        meta: e.metaKey,
    })

    const handler = handlers.get(key)

    if (!handler) return

    e.preventDefault()

    // 避免长按快捷键导致重复触发。
    if (e.repeat) return

    handler()
}

// 绑定键盘事件来源。
export function attach(target: ShortcutTarget) {
    target.addEventListener('keydown', handleKeyDown)
}

// 解绑键盘事件来源。
export function detach(target: ShortcutTarget) {
    target.removeEventListener('keydown', handleKeyDown)
}