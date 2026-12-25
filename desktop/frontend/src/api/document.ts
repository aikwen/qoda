export interface Document {
    name: string
    path: string
}

const documents: Record<string, string[]> = {
    database: [
        'mysql.adoc',
        'redis.adoc',
    ],
    dev: [
        'toolkit.adoc',
        'environment.adoc',
        'git.adoc',
        'terminal.adoc',
        'editor.adoc',
        'vscode.adoc',
        'zed.adoc',
        'winc.adoc',
        'rio.adoc',
        'miniconda.adoc',
        'codex.adoc',
        'opencode.adoc',
        'aider.adoc',
        'taskfile.adoc',
        'powershell.adoc',
        'bash.adoc',
        'cmake.adoc',
        'makefile.adoc',
        '你好.adoc',
        '你好好好哈哈哈哈哈哈啊哈哈.adoc',
        'windows-development-environment-configuration.adoc',
        'cross-platform-desktop-application-development.adoc',
    ],
    go: [
        'context.adoc',
        'channel.adoc',
        'goroutine.adoc',
    ],
    kafka: [
        'producer.adoc',
        'consumer.adoc',
        'rebalance.adoc',
    ],
    linux: [
        'shell.adoc',
        'docker.adoc',
        'systemd.adoc',
    ],
}

// 查询指定目录下的直属文档，返回已排序的文件列表。
export async function listDocuments(
    dir: string,
): Promise<Document[]> {
    const files = documents[dir] ?? []

    return files.map(name => ({
        name,
        path: dir === '.' ? name : `${dir}/${name}`,
    }))
}