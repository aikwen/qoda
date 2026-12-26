import { ListDocuments } from '../../bindings/github.com/aikwen/qoda/desktop/corebridge'
import type { Document } from '../../bindings/github.com/aikwen/qoda/internal/files/models'

export type { Document }

// 查询指定相对路径下的 AsciiDoc 文档。
export async function listDocuments(
    dir: string
): Promise<Document[]> {
    return ListDocuments(dir)
}