import { Render } from '../../bindings/github.com/aikwen/qoda/desktop/corebridge'

// 渲染指定相对路径的 AsciiDoc 文档。
// force 为 true 时跳过后端渲染缓存。
export async function render(
    path: string,
    force = false
): Promise<string> {
    return Render(path, force)
}