export interface Directory {
    name: string
    path: string
}

const directories: Directory[] = [
    'algorithm',
    'architecture',
    'database',
    'dev',
    'distributed',
    'docker',
    'git',
    'go',
    'java',
    'kafka',
    'linux',
    'network',
    'python',
    'redis',
    'security',
    'system',
].map(name => ({
    name,
    path: name,
}))

// 查询指定目录下的直属子目录，"." 表示根目录。
export async function listDirectories(
    dir: string = '.',
): Promise<Directory[]> {
    if (dir !== '.') {
        return []
    }

    return directories.map(item => ({ ...item }))
}