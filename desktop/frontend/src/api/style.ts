import { ReadStyle } from '../../bindings/github.com/aikwen/qoda/desktop/corebridge'

// 读取当前数据目录下的全局文档样式。
export async function readStyle(): Promise<string> {
    return ReadStyle()
}