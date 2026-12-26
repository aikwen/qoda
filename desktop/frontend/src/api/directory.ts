import { ListDirectories } from '../../bindings/github.com/aikwen/qoda/desktop/corebridge'
import type { Directory } from '../../bindings/github.com/aikwen/qoda/internal/files/models'

export type { Directory }

// 查询指定相对路径下的直属子目录。
export async function listDirectories(
    dir: string = '.'
): Promise<Directory[]> {
    return ListDirectories(dir)
}